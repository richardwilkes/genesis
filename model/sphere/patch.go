// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

import "math/bits"

// Refine returns the part of the mesh around the given cells, subdivided the given number of further levels. The part
// taken is every triangle that touches one of the cells or a cell within halo steps of one. The cells and their halo
// are therefore whole in the result, as is everything inside them, while the cells just beyond the halo form an
// incomplete rim.
//
// The result starts with the vertices carried over from this mesh, in the order they have here, which Source maps
// back to it. Every vertex has the ID and position it would have in a whole sphere of the same level.
func (m *Mesh) Refine(cells []int32, halo, levels int) *Mesh {
	selected := newMarks(len(m.Pos))
	frontier := make([]int32, 0, len(cells))
	for _, cell := range cells {
		if !selected.has(cell) {
			selected.add(cell)
			frontier = append(frontier, cell)
		}
	}
	for range halo {
		var next []int32
		for _, cell := range frontier {
			for _, neighbor := range m.Neighbors(cell) {
				if !selected.has(neighbor) {
					selected.add(neighbor)
					next = append(next, neighbor)
				}
			}
		}
		frontier = next
	}

	tris := gather(len(m.Tris), func(from, to int) [][3]int32 {
		var found [][3]int32
		for _, tri := range m.Tris[from:to] {
			if selected.has(tri[0]) || selected.has(tri[1]) || selected.has(tri[2]) {
				found = append(found, tri)
			}
		}
		return found
	})
	keep := newMarks(len(m.Pos))
	for _, tri := range tris {
		keep.add(tri[0])
		keep.add(tri[1])
		keep.add(tri[2])
	}
	// earlier holds how many of the vertices that are kept come before those of each word of the marks, which with
	// the word gives the index that a vertex has among them.
	earlier := make([]int32, len(keep))
	count := 0
	for i, word := range keep {
		earlier[i] = int32(count)
		count += bits.OnesCount64(word)
	}
	p := &Mesh{
		IDs:       make([]uint64, 0, count),
		Pos:       make([]Vec3, 0, count),
		Edge:      make([][2]int32, 0, count),
		Tris:      tris,
		Source:    make([]int32, 0, count),
		Level:     m.Level,
		baseLevel: m.Level,
	}
	for i, word := range keep {
		for ; word != 0; word &= word - 1 {
			source := int32(i<<6 | bits.TrailingZeros64(word))
			p.Source = append(p.Source, source)
			p.IDs = append(p.IDs, m.IDs[source])
			p.Pos = append(p.Pos, m.Pos[source])
			p.Edge = append(p.Edge, [2]int32{NoVertex, NoVertex})
		}
	}
	for i := range tris {
		for k, v := range tris[i] {
			tris[i][k] = earlier[v>>6] + int32(bits.OnesCount64(keep[v>>6]&(1<<(v&63)-1)))
		}
	}
	p.divide(levels)
	return p
}

// marks is a set of the indexes of a mesh's vertices.
type marks []uint64

func newMarks(count int) marks {
	return make(marks, (count+63)/64)
}

func (s marks) has(i int32) bool {
	return s[i>>6]>>(i&63)&1 != 0
}

func (s marks) add(i int32) {
	s[i>>6] |= 1 << (i & 63)
}
