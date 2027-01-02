// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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
	// refineStage is the name of the stage that gives a map its mesh and its heights, and openDetail names the source
	// of the detail of those of a parent's cells that are none of its children's.
	refineStage = "refine"
	openDetail  = "open"
)

// refineContinent makes the mesh of a continent's map, which is the part of the world's mesh the continent and the
// sea around it cover, refined to the continent mesh level, and gives its cells their heights.
func refineContinent(ctx *StageCtx) error {
	m := ctx.Map
	all := ctx.Parent.Continents
	i := slices.IndexFunc(all, func(one Continent) bool { return one.ID == m.Path.ID() })
	if i < 0 {
		return errs.New(i18n.Text("the world has no %q", string(m.Path)))
	}
	ids := make([]string, len(all))
	for k := range all {
		ids[k] = all[k].ID
	}
	return refine(ctx, ids, ctx.Parent.Continent, i, all[i].Cells, m.Params.ContinentMeshLevel-ctx.Parent.Mesh.Level)
}

// refineRegion makes the mesh of a region's map, which is the part of its continent's mesh the region and the land and
// sea around it cover, refined to the region mesh level, and gives its cells their heights.
func refineRegion(ctx *StageCtx) error {
	m := ctx.Map
	all := ctx.Parent.Regions
	i := slices.IndexFunc(all, func(one Region) bool { return one.ID == m.Path.ID() })
	if i < 0 {
		return errs.New(i18n.Text("the continent has no %q", string(m.Path)))
	}
	ids := make([]string, len(all))
	for k := range all {
		ids[k] = all[k].ID
	}
	return refine(ctx, ids, ctx.Parent.Region, i, all[i].Cells, m.Params.RegionMeshLevel-ctx.Parent.Mesh.Level)
}

// refine makes the mesh of a node's map from the cells of its parent's that are its own and a halo of the cells around
// them, subdivided the given number of levels, and gives its cells their heights. The node is the one at own among the
// siblings that the parent's map divides into, which have the given IDs, and whose holds the sibling that each of the
// parent's cells is part of, or None. The heights are the parent's, brought down without creases, with detail too
// fine for the parent's mesh added. A cell carried over from the parent keeps the height it has there. The detail is
// rougher where the parent's relief is.
//
// The detail around each of the parent's cells comes from the seed of the sibling whose cell it is, or that the cell
// lies beside, so a cell has the same height in the map of every sibling that has it: where two siblings meet, the
// detail of the one gives way to that of the other. Only in the outermost ring of the halo does a map differ, where
// the detail fades out so that the map meets its parent's at its edge.
func refine(ctx *StageCtx, ids []string, whose []int32, own int, cells []int32, levels int) error {
	m := ctx.Map
	parent := ctx.Parent
	m.Mesh = parent.Mesh.Refine(cells, patchHalo, levels)
	mesh := m.Mesh
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.4)

	lineage := ctx.lineage()
	down := ctx.descent()
	// What follows is kept for the involved cells alone, a map being a small part of its parent's. A cell that is no
	// sibling's takes after the first of its neighbors that is one's, so that the detail of a sibling runs on over its
	// shores.
	owner := make([]int32, len(down.involved))
	for k, cell := range down.involved {
		owner[k] = whose[cell]
		if owner[k] != None {
			continue
		}
		for _, neighbor := range parent.Mesh.Neighbors(cell) {
			if whose[neighbor] != None {
				owner[k] = whose[neighbor]
				break
			}
		}
	}
	// The source of the detail of each sibling that has a say in the map follows that of the cells that take after
	// none, which is the same for all of them.
	needed := make([]bool, len(ids))
	for _, one := range owner {
		if one != None {
			needed[one] = true
		}
	}
	sources := make([]noise.Noise, 1+len(ids))
	sources[0] = noise.New(parent.Seed.Derive(refineStage).Derive(openDetail))
	for k, id := range ids {
		switch {
		case k == own:
			sources[1+k] = noise.New(ctx.Seed)
		case needed[k]:
			sources[1+k] = noise.New(ctx.NodeSeed(m.Path.Parent().Child(id)).Derive(refineStage))
		}
	}
	fractal := noise.Fractal{
		Octaves:    levels,
		Frequency:  math.Pow(2, float64(parent.Mesh.Level)) / (icosahedronEdge * detailFeature),
		Lacunarity: 2,
		Gain:       0.5,
	}
	from := func(whose int32, p sphere.Vec3) float64 {
		return sources[1+whose].FBM(fractal, p.X, p.Y, p.Z)
	}

	// How strong the detail is at each involved cell, and the parent's height there less the detail. It is taken off
	// before the heights are brought down, and all of it put back afterward, so that what is added is only what the
	// parent's mesh could not show.
	level := detailBase * math.Pow(detailFiner, float64(parent.Mesh.Level-detailLevel))
	strength := make([]float64, len(down.involved))
	lowered := make([]float64, len(down.involved))
	parallel(len(down.involved), func(start, end int) {
		for k := start; k < end; k++ {
			cell := down.involved[k]
			east, north := parent.Mesh.Gradient(parent.Elevation, cell)
			relief := math.Hypot(east, north) * math.Sqrt(down.reach[k])
			strength[k] = min(level+detailRelief*relief, detailLimit)
			lowered[k] = parent.Elevation[cell] - strength[k]*from(owner[k], parent.Mesh.Pos[cell])
		}
	})
	base := func(cell int32) float64 {
		if k := down.slot[cell]; k != None {
			return lowered[k]
		}
		return parent.Elevation[cell]
	}
	// The detail at a cell is that of each sibling with one of the parent's cells around it, by how near that cell is.
	// Where it is of more than one, it is made as rough as that of one alone would be. A cell that was carried over
	// is at its own index among the involved.
	detail := func(cell int) float64 {
		var whose [3]int32
		var shares [3]float64
		count := 0
		for k, corner := range lineage.Corners[cell] {
			if corner == sphere.NoVertex {
				continue
			}
			i := slices.Index(whose[:count], owner[corner])
			if i < 0 {
				i = count
				whose[i] = owner[corner]
				count++
			}
			shares[i] += lineage.Weights[cell][k] * strength[corner]
		}
		p := mesh.Pos[cell]
		if count == 1 {
			return shares[0] * from(whose[0], p)
		}
		var sum, total, squares float64
		for i := range count {
			sum += shares[i] * from(whose[i], p)
			total += shares[i]
			squares += shares[i] * shares[i]
		}
		if squares == 0 {
			return 0
		}
		return sum * total / math.Sqrt(squares)
	}

	// The detail is whole at the cells carried over that are within the halo's last ring, and fades out across it.
	fade := make([]float64, len(mesh.Source))
	var ring, next []int32
	for _, cell := range cells {
		if at := down.slot[cell]; fade[at] == 0 {
			fade[at] = 1
			ring = append(ring, at)
		}
	}
	for step := 1; step < patchHalo; step++ {
		next = next[:0]
		for _, at := range ring {
			for _, neighbor := range down.beside[at] {
				if neighbor != None && fade[neighbor] == 0 {
					fade[neighbor] = 1
					next = append(next, neighbor)
				}
			}
		}
		ring, next = next, ring
	}
	brought := down.bring(base, whole(parent.Elevation))
	m.Elevation = brought[0]
	plain := brought[1]
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.7)
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			if i < len(mesh.Source) {
				m.Elevation[i] = parent.Elevation[mesh.Source[i]]
				continue
			}
			var kept float64
			for k, corner := range lineage.Corners[i] {
				if corner != sphere.NoVertex {
					kept += lineage.Weights[i][k] * fade[corner]
				}
			}
			if kept == 0 {
				m.Elevation[i] = plain[i]
				continue
			}
			m.Elevation[i] = kept*(m.Elevation[i]+detail(i)) + (1-kept)*plain[i]
		}
	})
	drainPuddles(m)
	return ctx.Canceled()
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
