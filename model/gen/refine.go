// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// patchHalo is how many rings of the parent's cells around a node's own its map takes in.
	patchHalo = 3
	// detailBase is the height, in meters, of the detail added to level ground where the parent's mesh is of
	// detailLevel, detailRelief the further height added for each meter the parent's cell stands above or below its
	// neighbors, and detailLimit the most the two come to. Land is less rough the closer it is looked at, so the
	// detail on level ground is detailFiner as high for each level finer that the parent's mesh is.
	detailBase   = 60
	detailLevel  = 7
	detailFiner  = 0.6
	detailRelief = 0.5
	detailLimit  = 900
	// detailFeature is the width of the widest features of the detail, in cells of the parent.
	detailFeature = 1.5
	// icosahedronEdge is the angle, in radians, between neighboring vertices of an icosahedron, which each level of
	// subdivision halves.
	icosahedronEdge = 1.1071487177940904
)

// refineContinent makes the mesh of a continent's map, which is the part of the world's mesh the continent and the
// sea around it cover, refined to the continent mesh level, and gives its cells their heights.
func refineContinent(ctx *StageCtx) error {
	m := ctx.Map
	i := slices.IndexFunc(ctx.Parent.Continents, func(one Continent) bool { return one.ID == m.Path.ID() })
	if i < 0 {
		return errs.New(i18n.Text("the world has no %q", string(m.Path)))
	}
	continent := &ctx.Parent.Continents[i]
	m.Name = continent.Name
	return refine(ctx, continent.Cells, m.Params.ContinentMeshLevel-ctx.Parent.Mesh.Level)
}

// refineRegion makes the mesh of a region's map, which is the part of its continent's mesh the region and the land and
// sea around it cover, refined to the region mesh level, and gives its cells their heights.
func refineRegion(ctx *StageCtx) error {
	m := ctx.Map
	i := slices.IndexFunc(ctx.Parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() })
	if i < 0 {
		return errs.New(i18n.Text("the continent has no %q", string(m.Path)))
	}
	region := &ctx.Parent.Regions[i]
	m.Name = region.Name
	return refine(ctx, region.Cells, m.Params.RegionMeshLevel-ctx.Parent.Mesh.Level)
}

// refine makes the mesh of a node's map from the given cells of its parent's and a halo of the cells around them,
// subdivided the given number of levels, and gives its cells their heights. Those are the parent's, brought down
// without creases, with detail too fine for the parent's mesh added. A cell carried over from the parent keeps the
// height it has there. The detail is rougher where the parent's relief is, and fades out across the halo so that the
// map meets its parent's at its edge.
func refine(ctx *StageCtx, cells []int32, levels int) error {
	m := ctx.Map
	parent := ctx.Parent
	m.Mesh = parent.Mesh.Refine(cells, patchHalo, levels)
	mesh := m.Mesh
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.4)

	// How strong the detail is at each of the parent's cells.
	ring := rings(parent.Mesh, cells, patchHalo)
	down := newDescent(parent.Mesh, mesh)
	level := detailBase * math.Pow(detailFiner, float64(parent.Mesh.Level-detailLevel))
	strength := make([]float64, len(parent.Mesh.Pos))
	parallel(len(mesh.Source), func(start, end int) {
		for i := start; i < end; i++ {
			source := mesh.Source[i]
			if ring[source] < 0 || ring[source] >= patchHalo {
				continue
			}
			fade := min(float64(patchHalo-int(ring[source]))/(patchHalo-1), 1)
			east, north := parent.Mesh.Gradient(parent.Elevation, source)
			relief := math.Hypot(east, north) * math.Sqrt(down.reach[down.slot[source]])
			strength[source] = fade * min(level+detailRelief*relief, detailLimit)
		}
	})
	source := noise.New(ctx.Seed)
	fractal := noise.Fractal{
		Octaves:    levels,
		Frequency:  math.Pow(2, float64(parent.Mesh.Level)) / (icosahedronEdge * detailFeature),
		Lacunarity: 2,
		Gain:       0.5,
	}
	detail := func(cell int) float64 {
		amount := down.weigh(strength, cell)
		if amount <= 0 {
			return 0
		}
		p := mesh.Pos[cell]
		return amount * source.FBM(fractal, p.X, p.Y, p.Z)
	}

	// The detail at the parent's cells is taken off before their heights are brought down, and all of it put back
	// afterward. What is added is then only what the parent's mesh could not show.
	base := slices.Clone(parent.Elevation)
	parallel(len(mesh.Source), func(start, end int) {
		for i := start; i < end; i++ {
			base[mesh.Source[i]] -= detail(i)
		}
	})
	m.Elevation = down.bring(base)[0]
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.7)
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			if i < len(mesh.Source) {
				m.Elevation[i] = parent.Elevation[mesh.Source[i]]
			} else {
				m.Elevation[i] += detail(i)
			}
		}
	})
	drainPuddles(m)
	return ctx.Canceled()
}

// rings returns how many steps each cell of the mesh is from the nearest of the given cells, for those within limit
// steps, and -1 for the rest.
func rings(mesh *sphere.Mesh, cells []int32, limit int) []int8 {
	ring := make([]int8, len(mesh.Pos))
	for i := range ring {
		ring[i] = -1
	}
	frontier := make([]int32, 0, len(cells))
	for _, cell := range cells {
		if ring[cell] < 0 {
			ring[cell] = 0
			frontier = append(frontier, cell)
		}
	}
	for step := 1; step <= limit; step++ {
		var next []int32
		for _, cell := range frontier {
			for _, neighbor := range mesh.Neighbors(cell) {
				if ring[neighbor] < 0 {
					ring[neighbor] = int8(step)
					next = append(next, neighbor)
				}
			}
		}
		frontier = next
	}
	return ring
}

// drainPuddles raises to sea level the cells below it that the detail did not join to the sea, or that a course has cut
// off from it. The sea is what lies below sea level and reaches a cell that the parent has in the sea, or the edge of
// the map.
func drainPuddles(m *Map) {
	mesh := m.Mesh
	sea := make([]bool, len(mesh.Pos))
	var pending []int32
	for i := range int32(len(mesh.Pos)) {
		if m.Elevation[i] < 0 && (int(i) < len(mesh.Source) || !mesh.Complete(i)) {
			sea[i] = true
			pending = append(pending, i)
		}
	}
	for len(pending) > 0 {
		last := len(pending) - 1
		cell := pending[last]
		pending = pending[:last]
		for _, neighbor := range mesh.Neighbors(cell) {
			if !sea[neighbor] && m.Elevation[neighbor] < 0 {
				sea[neighbor] = true
				pending = append(pending, neighbor)
			}
		}
	}
	for i, wet := range sea {
		if !wet && m.Elevation[i] < 0 {
			m.Elevation[i] = 0
		}
	}
}
