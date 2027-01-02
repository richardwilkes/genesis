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
	// involved holds the parent's cells that have a say in a cell of the mesh: those carried over, in the order that
	// the mesh has them, and then those of their neighbors that were not. A cell that was carried over is therefore
	// at its index in the mesh.
	involved []int32
	// slot holds each parent cell's index in involved, or None.
	slot []int32
	// beside holds, for each cell carried over, the indexes in involved of its neighbors in the parent's mesh, in the
	// order that it has them there, with None after the last.
	beside [][6]int32
	// pos holds where each involved cell is, and reach the square of the distance its say reaches, which is as far as
	// the nearest of its neighbors.
	pos   []sphere.Vec3
	reach []float64
}

// layer gives a value for each cell of a map, by the cell's index.
type layer func(cell int32) float64

// whole returns the layer that a value for every cell makes.
func whole(values []float64) layer {
	return func(cell int32) float64 { return values[cell] }
}

// newDescent returns what brings the layers of a map with the mesh parent down to the cells of mesh, which was
// refined from it and has the given lineage.
func newDescent(parent, mesh *sphere.Mesh, lineage *sphere.Lineage) *descent {
	d := &descent{
		parent:   parent,
		mesh:     mesh,
		lineage:  lineage,
		involved: slices.Grow(slices.Clone(mesh.Source), len(mesh.Source)/4),
		slot:     make([]int32, len(parent.Pos)),
		beside:   make([][6]int32, len(mesh.Source)),
	}
	for i := range d.slot {
		d.slot[i] = None
	}
	for i, source := range mesh.Source {
		d.slot[source] = int32(i)
	}
	for i, source := range mesh.Source {
		beside := &d.beside[i]
		for k := range beside {
			beside[k] = None
		}
		for k, neighbor := range parent.Neighbors(source) {
			at := d.slot[neighbor]
			if at == None {
				at = int32(len(d.involved))
				d.slot[neighbor] = at
				d.involved = append(d.involved, neighbor)
			}
			beside[k] = at
		}
	}
	d.pos = make([]sphere.Vec3, len(d.involved))
	d.reach = make([]float64, len(d.involved))
	parallel(len(d.involved), func(start, end int) {
		for i := start; i < end; i++ {
			cell := d.involved[i]
			d.pos[i] = parent.Pos[cell]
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

// plane is the plane that best fits a layer around one of the parent's cells: its value there and how fast the layer
// rises from there in each direction.
type plane struct {
	value float64
	slope sphere.Vec3
}

// nearby is the involved cells with a say in the cells of the mesh that have the given corners: the corners and
// their neighbors, each once, in the order that the corners and then the parent's mesh have them.
type nearby struct {
	corners [3]int32
	slots   [21]int32
	count   int
}

// add gives an involved cell a say, unless it has one.
func (n *nearby) add(slot int32) {
	if !slices.Contains(n.slots[:n.count], slot) {
		n.slots[n.count] = slot
		n.count++
	}
}

// bring returns each of the layers of the parent's map as a layer of the mesh. A cell that was carried over keeps its
// value. The rest blend the planes that best fit the layer around each parent cell near them, which leaves no crease
// along the parent's edges. A layer is asked only for its values at the involved cells and at their neighbors.
func (d *descent) bring(layers ...layer) [][]float64 {
	// The planes of an involved cell are together, one for each layer.
	each := len(layers)
	planes := make([]plane, each*len(d.involved))
	parallel(len(d.involved), func(start, end int) {
		for k := start; k < end; k++ {
			cell := d.involved[k]
			east, north := sphere.Tangent(d.pos[k])
			for i, one := range layers {
				eastward, northward := d.parent.GradientOf(one, cell)
				planes[k*each+i] = plane{value: one(cell), slope: east.Scale(eastward).Add(north.Scale(northward))}
			}
		}
	})
	brought := make([][]float64, each)
	for i := range brought {
		brought[i] = make([]float64, len(d.mesh.Pos))
	}
	parallel(len(d.mesh.Pos), func(start, end int) {
		sums := make([]float64, each)
		// The cells that follow one another mostly lie in the same triangle of the parent's, or on one of its sides,
		// so those with a say in the last few are kept.
		var kept [4]nearby
		for i := range kept {
			kept[i].corners[0] = sphere.NoVertex
		}
		oldest := 0
		for cell := start; cell < end; cell++ {
			corners := d.lineage.Corners[cell]
			if corners[1] == sphere.NoVertex {
				at := int(corners[0]) * each
				for i := range brought {
					brought[i][cell] = planes[at+i].value
				}
				continue
			}
			var near *nearby
			for i := range kept {
				if kept[i].corners == corners {
					near = &kept[i]
					break
				}
			}
			if near == nil {
				near = &kept[oldest]
				oldest = (oldest + 1) % len(kept)
				near.corners = corners
				near.count = 0
				for _, corner := range corners {
					if corner == sphere.NoVertex {
						break
					}
					near.add(corner)
					for _, neighbor := range d.beside[corner] {
						if neighbor == None {
							break
						}
						near.add(neighbor)
					}
				}
			}
			clear(sums)
			var total float64
			p := d.mesh.Pos[cell]
			for _, k := range near.slots[:near.count] {
				offset := p.Sub(d.pos[k])
				share := 1 - offset.Dot(offset)/d.reach[k]
				if share <= 0 {
					continue
				}
				// A say that falls smoothly to nothing at the edge of its reach.
				share *= share
				total += share
				for i, one := range planes[int(k)*each : int(k)*each+each] {
					sums[i] += share * (one.value + one.slope.Dot(offset))
				}
			}
			for i := range brought {
				if total > 0 {
					brought[i][cell] = sums[i] / total
					continue
				}
				var value float64
				for k, corner := range corners {
					if corner != sphere.NoVertex {
						value += d.lineage.Weights[cell][k] * planes[int(corner)*each+i].value
					}
				}
				brought[i][cell] = value
			}
		}
	})
	return brought
}
