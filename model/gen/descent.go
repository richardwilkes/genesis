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
	"slices"

	"github.com/richardwilkes/genesis/model/sphere"
)

// descent brings the layers of a map down to the cells of a mesh refined from the map's own, which is the parent here.
type descent struct {
	parent  *sphere.Mesh
	mesh    *sphere.Mesh
	lineage *sphere.Lineage
	// involved holds the parent's cells that have a say in a cell of the mesh: those carried over and their neighbors.
	involved []int32
	// slot holds each parent cell's index in involved, or None.
	slot []int32
	// reach holds, for each involved cell, the square of the distance its say reaches, which is as far as the nearest
	// of its neighbors.
	reach []float64
}

func newDescent(parent, mesh *sphere.Mesh) *descent {
	d := &descent{
		parent:  parent,
		mesh:    mesh,
		lineage: mesh.Lineage(),
		slot:    make([]int32, len(parent.Pos)),
	}
	for i := range d.slot {
		d.slot[i] = None
	}
	involve := func(cell int32) {
		if d.slot[cell] == None {
			d.slot[cell] = int32(len(d.involved))
			d.involved = append(d.involved, cell)
		}
	}
	for _, source := range mesh.Source {
		involve(source)
		for _, neighbor := range parent.Neighbors(source) {
			involve(neighbor)
		}
	}
	d.reach = make([]float64, len(d.involved))
	parallel(len(d.involved), func(start, end int) {
		for i := start; i < end; i++ {
			cell := d.involved[i]
			for k, neighbor := range parent.Neighbors(cell) {
				offset := parent.Pos[neighbor].Sub(parent.Pos[cell])
				if distance := offset.Dot(offset); k == 0 || distance < d.reach[i] {
					d.reach[i] = distance
				}
			}
		}
	})
	return d
}

// weigh returns the value at a cell of the mesh of a layer that has one value for each of the parent's cells, taken
// straight from the corners of the parent's triangle that holds the cell. Unlike bring, it puts creases along the
// parent's edges, so it is for layers that are used rather than seen.
func (d *descent) weigh(layer []float64, cell int) float64 {
	var value float64
	for k, corner := range d.lineage.Corners[cell] {
		if corner != sphere.NoVertex {
			value += d.lineage.Weights[cell][k] * layer[d.mesh.Source[corner]]
		}
	}
	return value
}

// bring returns each of the layers, which have one value for each of the parent's cells, as a layer of the mesh. A
// cell that was carried over keeps its value. The rest blend the planes that best fit the layer around each parent
// cell near them, which leaves no crease along the parent's edges.
func (d *descent) bring(layers ...[]float64) [][]float64 {
	// The plane around a parent cell is its value and how fast the layer rises from there in each direction.
	slopes := make([][]sphere.Vec3, len(layers))
	for i, layer := range layers {
		slopes[i] = make([]sphere.Vec3, len(d.involved))
		parallel(len(d.involved), func(start, end int) {
			for k := start; k < end; k++ {
				cell := d.involved[k]
				east, north := sphere.Tangent(d.parent.Pos[cell])
				eastward, northward := d.parent.Gradient(layer, cell)
				slopes[i][k] = east.Scale(eastward).Add(north.Scale(northward))
			}
		})
	}
	brought := make([][]float64, len(layers))
	for i := range brought {
		brought[i] = make([]float64, len(d.mesh.Pos))
	}
	parallel(len(d.mesh.Pos), func(start, end int) {
		sums := make([]float64, len(layers))
		for cell := start; cell < end; cell++ {
			corners := d.lineage.Corners[cell]
			if corners[1] == sphere.NoVertex {
				for i, layer := range layers {
					brought[i][cell] = layer[d.mesh.Source[corners[0]]]
				}
				continue
			}
			// Those with a say are among the corners of the parent's triangle and their neighbors.
			var near [21]int32
			count := 0
			for _, corner := range corners {
				if corner == sphere.NoVertex {
					break
				}
				source := d.mesh.Source[corner]
				if !slices.Contains(near[:count], source) {
					near[count] = source
					count++
				}
				for _, neighbor := range d.parent.Neighbors(source) {
					if !slices.Contains(near[:count], neighbor) {
						near[count] = neighbor
						count++
					}
				}
			}
			clear(sums)
			var total float64
			p := d.mesh.Pos[cell]
			for _, one := range near[:count] {
				k := d.slot[one]
				offset := p.Sub(d.parent.Pos[one])
				share := 1 - offset.Dot(offset)/d.reach[k]
				if share <= 0 {
					continue
				}
				// A say that falls smoothly to nothing at the edge of its reach.
				share *= share
				total += share
				for i, layer := range layers {
					sums[i] += share * (layer[one] + slopes[i][k].Dot(offset))
				}
			}
			for i, layer := range layers {
				if total > 0 {
					brought[i][cell] = sums[i] / total
				} else {
					brought[i][cell] = d.weigh(layer, cell)
				}
			}
		}
	})
	return brought
}
