// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

import "slices"

// Lineage says where each vertex of a mesh lies among the vertices the mesh started with, which for a mesh made by
// Refine are those carried over from the mesh it was made from.
type Lineage struct {
	// Corners holds, for each vertex, the starting vertices it lies among, lowest index first: itself if it is one of
	// them, the two ends of the edge between them that it is on, or the three corners of the triangle of them that it
	// is inside. Unused entries hold NoVertex.
	Corners [][3]int32
	// Weights holds the weight to give each corner's value to interpolate a value for the vertex. They sum to 1, and
	// that of an unused corner is 0. They come from the subdivision alone, a vertex having the average of the weights
	// of the two it was created midway between, so they are exact.
	Weights [][3]float64
}

// Lineage returns the lineage of the mesh's vertices.
func (m *Mesh) Lineage() *Lineage {
	count := len(m.Pos)
	l := &Lineage{
		Corners: make([][3]int32, count),
		Weights: make([][3]float64, count),
	}
	// A vertex goes by the two that it was created midway between, which the levels before its own added, so the
	// vertices of a level can be shared among the cores once those of the levels before are done.
	for step := range m.ends {
		from := 0
		if step > 0 {
			from = int(m.ends[step-1])
		}
		parallel(int(m.ends[step])-from, func(start, stop int) {
			for i := from + start; i < from+stop; i++ {
				corners := [3]int32{NoVertex, NoVertex, NoVertex}
				var weights [3]float64
				if m.Edge[i][0] == NoVertex {
					corners[0] = int32(i)
					weights[0] = 1
				} else {
					// Two vertices that share an edge lie in or on the same starting triangle, so between them they have
					// no more than three corners.
					used := 0
					for _, end := range m.Edge[i] {
						for k, corner := range l.Corners[end] {
							if corner == NoVertex {
								break
							}
							at := slices.Index(corners[:used], corner)
							if at < 0 {
								at = used
								corners[at] = corner
								used++
							}
							weights[at] += float64(l.Weights[end][k] / 2)
						}
					}
					for a := 1; a < used; a++ {
						for b := a; b > 0 && corners[b] < corners[b-1]; b-- {
							corners[b], corners[b-1] = corners[b-1], corners[b]
							weights[b], weights[b-1] = weights[b-1], weights[b]
						}
					}
				}
				l.Corners[i] = corners
				l.Weights[i] = weights
			}
		})
	}
	return l
}

// LineageOf returns what Lineage has of one vertex, for what wants it of few.
func (m *Mesh) LineageOf(vertex int32) (corners [3]int32, weights [3]float64) {
	corners = [3]int32{NoVertex, NoVertex, NoVertex}
	if m.Edge[vertex][0] == NoVertex {
		corners[0] = vertex
		weights[0] = 1
		return corners, weights
	}
	used := 0
	for _, end := range m.Edge[vertex] {
		theirs, shares := m.LineageOf(end)
		for k, corner := range theirs {
			if corner == NoVertex {
				break
			}
			at := slices.Index(corners[:used], corner)
			if at < 0 {
				at = used
				corners[at] = corner
				used++
			}
			weights[at] += float64(shares[k] / 2)
		}
	}
	for a := 1; a < used; a++ {
		for b := a; b > 0 && corners[b] < corners[b-1]; b-- {
			corners[b], corners[b-1] = corners[b-1], corners[b]
			weights[b], weights[b-1] = weights[b-1], weights[b]
		}
	}
	return corners, weights
}

// Roots returns the triangles that the mesh started with, as vertex indexes, and how many of the triangles in Tris each
// of them has become. Tris holds those of the first of them, then those of the second, and so on.
func (m *Mesh) Roots() (roots [][3]int32, each int) {
	levels := m.Level - m.baseLevel
	if levels == 0 {
		return slices.Clone(m.Tris), 1
	}
	each = 1 << (2 * levels)
	roots = make([][3]int32, len(m.Tris)/each)
	for i := range roots {
		// Each subdivision puts the part of a triangle at each of its corners first, in the order of the corners,
		// with that corner as the first of the part's own.
		for k := range 3 {
			roots[i][k] = m.Tris[i*each+k*each/4][0]
		}
	}
	return roots, each
}

// Joined returns which of the vertices that the mesh started with an edge joined each of them to then: those of vertex
// i are joined[first[i]:first[i+1]]. In a mesh made by Refine, those of a vertex whose cell is whole are the vertices
// carried over from the cells that border its own in the mesh it was made from.
func (m *Mesh) Joined() (first, joined []int32) {
	count := int(m.ends[0])
	first = make([]int32, count+1)
	if len(m.ends) == 1 {
		// The mesh was never subdivided, so it has only the vertices that it started with.
		for i := range count {
			first[i+1] = first[i] + int32(m.degree[i])
		}
		joined = make([]int32, first[count])
		for i := range count {
			copy(joined[first[i]:], m.Neighbors(int32(i)))
		}
		return first, joined
	}
	// The first subdivision put a vertex midway between each two that an edge joined.
	midway := m.Edge[m.ends[0]:m.ends[1]]
	for _, ends := range midway {
		first[ends[0]+1]++
		first[ends[1]+1]++
	}
	for i := range count {
		first[i+1] += first[i]
	}
	joined = make([]int32, first[count])
	next := slices.Clone(first[:count])
	for _, ends := range midway {
		joined[next[ends[0]]] = ends[1]
		next[ends[0]]++
		joined[next[ends[1]]] = ends[0]
		next[ends[1]]++
	}
	return first, joined
}

// Carried returns the vertex of a mesh made by Refine that was carried over from the given vertex of the mesh it was
// made from, or NoVertex if that one was left out.
func (m *Mesh) Carried(source int32) int32 {
	if i, found := slices.BinarySearch(m.Source, source); found {
		return int32(i)
	}
	return NoVertex
}
