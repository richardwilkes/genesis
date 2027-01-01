// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

// Refine returns the part of the mesh around the given cells, subdivided the given number of further levels. The part
// taken is every triangle that touches one of the cells or a cell within halo steps of one. The cells and their halo
// are therefore whole in the result, as is everything inside them, while the cells just beyond the halo form an
// incomplete rim.
//
// The result starts with the vertices carried over from this mesh, in the order they have here, which Source maps
// back to it. Every vertex has the ID and position it would have in a whole sphere of the same level.
func (m *Mesh) Refine(cells []int32, halo, levels int) *Mesh {
	selected := make([]bool, len(m.Pos))
	frontier := make([]int32, 0, len(cells))
	for _, cell := range cells {
		if !selected[cell] {
			selected[cell] = true
			frontier = append(frontier, cell)
		}
	}
	for range halo {
		var next []int32
		for _, cell := range frontier {
			for _, neighbor := range m.Neighbors(cell) {
				if !selected[neighbor] {
					selected[neighbor] = true
					next = append(next, neighbor)
				}
			}
		}
		frontier = next
	}

	keep := make([]bool, len(m.Pos))
	var tris [][3]int32
	for _, tri := range m.Tris {
		if selected[tri[0]] || selected[tri[1]] || selected[tri[2]] {
			keep[tri[0]] = true
			keep[tri[1]] = true
			keep[tri[2]] = true
			tris = append(tris, tri)
		}
	}
	p := &Mesh{Level: m.Level, baseLevel: m.Level}
	index := make([]int32, len(m.Pos))
	for i, kept := range keep {
		if !kept {
			continue
		}
		index[i] = int32(len(p.Source))
		p.Source = append(p.Source, int32(i))
		p.IDs = append(p.IDs, m.IDs[i])
		p.Pos = append(p.Pos, m.Pos[i])
		p.Edge = append(p.Edge, [2]int32{NoVertex, NoVertex})
	}
	for i, tri := range tris {
		tris[i] = [3]int32{index[tri[0]], index[tri[1]], index[tri[2]]}
	}
	p.Tris = tris
	p.ends = []int32{int32(len(p.Pos))}
	for range levels {
		p.subdivide()
	}
	p.finish()
	return p
}
