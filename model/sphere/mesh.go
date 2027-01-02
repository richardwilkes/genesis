// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

import (
	"math"
	"math/bits"
)

// NoVertex is the index that stands for no vertex.
const NoVertex = -1

// Mesh is all or part of a sphere divided into triangles by subdividing an icosahedron. Each vertex is the center of a
// cell, the patch of surface around it, and it is those cells that maps hold data for. A vertex and its cell share an
// index. Cells are hexagons, except the twelve around the icosahedron's own vertices, which are pentagons. Treat every
// field as read-only.
type Mesh struct {
	// IDs holds each vertex's ID, which is the same in every mesh the vertex appears in, whatever its index there.
	IDs []uint64
	// Pos holds each vertex's position on the unit sphere, which is also the same in every mesh.
	Pos []Vec3
	// Edge holds the two vertices each vertex was created midway between, lower ID first. Both precede it in the
	// mesh. The vertices the mesh started with have none, and hold NoVertex twice.
	Edge [][2]int32
	// Tris holds the triangles as vertex indexes, counter-clockwise as seen from outside the sphere.
	Tris [][3]int32
	// Area holds the area of each cell on the unit sphere, in steradians: a third of each triangle around its vertex.
	// Only the cells Complete reports as whole have their full area.
	Area []float64
	// Source holds, for a mesh made by Refine, the index each vertex carried over had in the mesh Refine was called
	// on. Those vertices come first, in the same order.
	Source []int32
	// Level is the number of times the icosahedron was subdivided to make the triangles.
	Level     int
	baseLevel int
	// ends holds the vertex count at baseLevel and then after each further subdivision.
	ends      []int32
	neighbors [][6]int32
	degree    []uint8
	complete  []bool
}

// NewIcosphere returns the whole sphere, with the icosahedron subdivided level times. It has 10·4^level + 2 cells.
func NewIcosphere(level int) *Mesh {
	root5 := math.Sqrt(5)
	ringZ := 1 / root5
	ringR := 2 / root5
	cos36 := (1 + root5) / 4
	sin36 := math.Sqrt(10-float64(2*root5)) / 4
	cos72 := (root5 - 1) / 4
	sin72 := math.Sqrt(10+float64(2*root5)) / 4
	// A vertex at each pole, a ring of five at longitudes 0°, 72°, ... in the north and another at 36°, 108°, ... in
	// the south.
	upper := [5][2]float64{{1, 0}, {cos72, sin72}, {-cos36, sin36}, {-cos36, -sin36}, {cos72, -sin72}}
	lower := [5][2]float64{{cos36, sin36}, {-cos72, sin72}, {-1, 0}, {-cos72, -sin72}, {cos36, -sin36}}
	m := &Mesh{
		IDs:  make([]uint64, 12),
		Pos:  make([]Vec3, 12),
		Edge: make([][2]int32, 12),
		Tris: make([][3]int32, 0, 20),
	}
	m.Pos[0] = Vec3{Z: 1}
	m.Pos[11] = Vec3{Z: -1}
	for i := range 5 {
		m.Pos[1+i] = Vec3{X: float64(ringR * upper[i][0]), Y: float64(ringR * upper[i][1]), Z: ringZ}.Normalize()
		m.Pos[6+i] = Vec3{X: float64(ringR * lower[i][0]), Y: float64(ringR * lower[i][1]), Z: -ringZ}.Normalize()
	}
	for i := range m.IDs {
		m.IDs[i] = uint64(i)
		m.Edge[i] = [2]int32{NoVertex, NoVertex}
	}
	for i := range int32(5) {
		next := (i + 1) % 5
		m.Tris = append(m.Tris,
			[3]int32{0, 1 + i, 1 + next},
			[3]int32{1 + i, 6 + i, 1 + next},
			[3]int32{6 + i, 6 + next, 1 + next},
			[3]int32{11, 6 + next, 6 + i},
		)
	}
	m.divide(level)
	return m
}

// Spacing returns the angle, in radians, between the middles of neighboring cells of a mesh of the given level, taking
// every cell to be a hexagon of the same area.
func Spacing(level int) float64 {
	cells := float64(10*math.Pow(4, float64(level))) + 2
	return math.Sqrt(8 * math.Pi / (math.Sqrt(3) * cells))
}

// Neighbors returns the cells that border cell i, counter-clockwise as seen from outside the sphere. For a whole cell,
// the list starts with the neighbor that has the lowest ID, so it is the same in every mesh.
func (m *Mesh) Neighbors(i int32) []int32 {
	return m.neighbors[i][:m.degree[i]]
}

// Complete reports whether all of cell i lies within the mesh, as every cell of a whole sphere does. A cell on the rim
// of a mesh made by Refine is missing some of its neighbors and part of its area.
func (m *Mesh) Complete(i int32) bool {
	return m.complete[i]
}

// Added returns the range [start, end) of the vertices that subdividing to the given level added to the mesh. For the
// level the mesh started from, that is the vertices it started with. Other levels the mesh does not span give an empty
// range.
func (m *Mesh) Added(level int) (start, end int32) {
	switch step := level - m.baseLevel; {
	case step < 0 || step >= len(m.ends):
		return 0, 0
	case step == 0:
		return 0, m.ends[0]
	default:
		return m.ends[step-1], m.ends[step]
	}
}

// ordered returns two vertices with the one that has the lower ID first. It does so without a branch, which would be
// guessed wrong half the time, since an ID is as good as random.
func (m *Mesh) ordered(a, b int32) (low, high int32) {
	_, swap := bits.Sub64(m.IDs[b], m.IDs[a], 0)
	flip := (a ^ b) & -int32(swap)
	return a ^ flip, b ^ flip
}

// childID returns the ID of the vertex midway between the vertices with the given IDs, of which low is the lower.
func childID(low, high uint64) uint64 {
	return mix(mix(low+0x9e3779b97f4a7c15) ^ (high + 0xd1b54a32d192ed03))
}

// mix is the SplitMix64 finalizer.
func mix(z uint64) uint64 {
	z ^= z >> 30
	z *= 0xbf58476d1ce4e5b9
	z ^= z >> 27
	z *= 0x94d049bb133111eb
	return z ^ z>>31
}

// triangleArea returns the area of a triangle on the unit sphere. The corners are taken in ID order so that the result
// is the same in every mesh.
func (m *Mesh) triangleArea(tri [3]int32) float64 {
	a, b := m.ordered(tri[0], tri[1])
	b, c := m.ordered(b, tri[2])
	a, b = m.ordered(a, b)
	pa, pb, pc := m.Pos[a], m.Pos[b], m.Pos[c]
	return 2 * math.Atan2(math.Abs(pa.Dot(pb.Cross(pc))), 1+pa.Dot(pb)+pb.Dot(pc)+pc.Dot(pa))
}
