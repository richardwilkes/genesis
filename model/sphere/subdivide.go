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
	"math/bits"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

const (
	// noSide is the side that stands for none.
	noSide = -1
	// grain is the least number of indexes that shares and parallel give a goroutine, and turns how many ranges
	// parallel splits the indexes into for each goroutine that takes them.
	grain = 4096
	turns = 8
)

// after and before hold the corner of a triangle that follows each and the one that comes before it.
var (
	after  = [3]int32{1, 2, 0}
	before = [3]int32{2, 0, 1}
)

// seams is how the triangles of a mesh meet, which is what subdividing it and deriving its cells go by. A side is an
// edge of a triangle, which runs from one of its corners to the next: the index of the triangle times four, plus that
// of the corner. A mesh therefore has under 2^29 triangles.
//
// Once the mesh has been subdivided for the last time, the seams are still those of the triangles that it had before
// that, since the cells of the mesh can be derived from those and from the vertices in the middle of their edges.
type seams struct {
	// tris holds the triangles that the seams are of.
	tris [][3]int32
	// across holds, for each side of each triangle, the side that is the same edge in the triangle beyond it, or noSide
	// on the rim of the mesh.
	across [][3]int32
	// mids holds the vertex in the middle of each side of each triangle, once the mesh has been subdivided for the
	// last time.
	mids [][3]int32
	// at holds, for each vertex of the triangles, a side that starts at it, or noSide for a vertex that none has.
	at []int32
	// rim holds the sides that have no triangle beyond them, those that start at any one vertex in the order of their
	// triangles.
	rim []int32
}

// around is the neighbors of a whole cell in the order that a walk around it comes to them, counter-clockwise.
type around struct {
	// ring holds the neighbors, and through the triangle that lies between each and the next. Each holds them twice
	// over, so that they can be read from any of them on without turning back.
	ring    [12]int32
	through [12]int32
	size    int
}

func side(tri, corner int) int32 {
	return int32(tri<<2 | corner)
}

// divide subdivides a mesh that has only its vertices and its triangles the given number of times, and derives the
// rest of it.
func (m *Mesh) divide(levels int) {
	s := m.link()
	vertices, tris, edges := len(m.Pos), len(m.Tris), (3*len(m.Tris)+len(s.rim))/2
	for range levels {
		vertices += edges
		edges = 2*edges + 3*tris
		tris *= 4
	}
	m.IDs = reserve(m.IDs, vertices)
	m.Pos = reserve(m.Pos, vertices)
	m.Edge = reserve(m.Edge, vertices)
	m.ends = append(make([]int32, 0, levels+1), int32(len(m.Pos)))
	for i := range levels {
		m.subdivide(s, i == levels-1)
	}
	m.finish(s)
}

// reserve returns the slice with room for the given number of elements in all.
func reserve[T any](s []T, total int) []T {
	if cap(s) >= total {
		return s
	}
	grown := make([]T, len(s), total)
	copy(grown, s)
	return grown
}

// link works out how the triangles of the mesh meet, from the triangles alone.
func (m *Mesh) link() *seams {
	count := len(m.Pos)
	s := &seams{tris: m.Tris, across: make([][3]int32, len(m.Tris)), at: make([]int32, count)}
	for i := range s.at {
		s.at[i] = noSide
	}
	// leaving holds the sides that start at each vertex, one for each of the triangles around it.
	leaving := make([][6]int32, count)
	left := make([]uint8, count)
	for t, tri := range m.Tris {
		for k, v := range tri {
			one := side(t, k)
			leaving[v][left[v]] = one
			left[v]++
			s.at[v] = one
		}
	}
	for t, tri := range m.Tris {
		for k, v := range tri {
			// The triangle beyond the edge from v to the next corner has the same edge start at that corner and end at v.
			next := tri[after[k]]
			beyond := int32(noSide)
			for _, other := range leaving[next][:left[next]] {
				if m.Tris[other>>2][after[other&3]] == v {
					beyond = other
					break
				}
			}
			s.across[t][k] = beyond
			if beyond == noSide {
				s.rim = append(s.rim, side(t, k))
			}
		}
	}
	return s
}

// subdivide splits every triangle into four, adding a vertex at the middle of each edge. The vertices are added in the
// order that the sides of the triangles first come to their edges. Each triangle becomes one at each of its corners,
// in their order and with that corner first, and then one in its middle, whose corners are the new vertices in the
// order of the sides that they are on. Unless it is the last time, the seams become those of the new triangles.
func (m *Mesh) subdivide(s *seams, last bool) {
	tris := m.Tris
	first := len(m.Pos)
	end := first + (3*len(tris)+len(s.rim))/2
	m.IDs = m.IDs[:end]
	m.Pos = m.Pos[:end]
	m.Edge = m.Edge[:end]
	if !last {
		s.at = reserve(s.at, end)[:end]
	}

	// An edge is come to first from the earlier of its two triangles, which is where its vertex is added. The
	// triangles are shared out, and those of each share add the vertices that follow the ones which the shares before
	// it add.
	bounds := shares(len(tris))
	starts := make([]int32, len(bounds))
	starts[0] = int32(first)
	abreast(bounds, func(share, from, to int) {
		var added int32
		for t := from; t < to; t++ {
			for _, beyond := range s.across[t] {
				if beyond == noSide || int(beyond>>2) > t {
					added++
				}
			}
		}
		starts[share+1] = added
	})
	for i := 1; i < len(starts); i++ {
		starts[i] += starts[i-1]
	}
	mids := make([][3]int32, len(tris))
	abreast(bounds, func(share, from, to int) {
		next := starts[share]
		for t := from; t < to; t++ {
			for k, beyond := range s.across[t] {
				if beyond != noSide && int(beyond>>2) < t {
					continue
				}
				a, b := m.ordered(tris[t][k], tris[t][after[k]])
				mids[t][k] = next
				m.IDs[next] = childID(m.IDs[a], m.IDs[b])
				m.Pos[next] = m.Pos[a].Add(m.Pos[b]).Normalize()
				m.Edge[next] = [2]int32{a, b}
				if !last {
					// A side that starts at the vertex is the second of the triangle at the corner where the edge starts.
					s.at[next] = side(4*t+k, 1)
				}
				next++
			}
		}
	})
	split := make([][3]int32, 4*len(tris))
	var across [][3]int32
	if !last {
		across = make([][3]int32, len(split))
	}
	abreast(bounds, func(_, from, to int) {
		for t := from; t < to; t++ {
			tri, mid := tris[t], &mids[t]
			for k, beyond := range s.across[t] {
				if beyond != noSide && int(beyond>>2) < t {
					mid[k] = mids[beyond>>2][beyond&3]
				}
			}
			base := 4 * t
			split[base] = [3]int32{tri[0], mid[0], mid[2]}
			split[base+1] = [3]int32{tri[1], mid[1], mid[0]}
			split[base+2] = [3]int32{tri[2], mid[2], mid[1]}
			split[base+3] = *mid
			if last {
				continue
			}
			// The triangle in the middle meets each of the others along that one's second side.
			across[base+3] = [3]int32{side(base+1, 1), side(base+2, 1), side(base, 1)}
			across[base][1] = side(base+3, 2)
			across[base+1][1] = side(base+3, 0)
			across[base+2][1] = side(base+3, 1)
			// Each half of an edge meets the half that shares its end, in the triangle beyond. The half at the start
			// of the edge is the first side of the triangle at that corner, and the half at its end is the third side
			// of the triangle at the next corner. Beyond the edge it is the other way about.
			for k, beyond := range s.across[t] {
				starts, ends := int32(noSide), int32(noSide)
				if beyond != noSide {
					far := 4 * int(beyond>>2)
					starts = side(far+int(after[beyond&3]), 2)
					ends = side(far+int(beyond&3), 0)
				}
				across[base+k][0] = starts
				across[base+int(after[k])][2] = ends
			}
		}
	})
	m.Tris = split
	m.Level++
	m.ends = append(m.ends, int32(end))
	if last {
		s.mids = mids
		return
	}
	// A corner of a triangle is the first of the triangle that is made there.
	parallel(first, func(from, to int) {
		for v := from; v < to; v++ {
			if one := s.at[v]; one != noSide {
				s.at[v] = one << 2
			}
		}
	})
	// Of the halves of a side on the rim, the first starts at the vertex that the side does.
	rim := make([]int32, 0, 2*len(s.rim))
	for _, one := range s.rim {
		t, k := int(one>>2), int(one&3)
		rim = append(rim, side(4*t+k, 0), side(4*t+int(after[k]), 2))
	}
	s.tris, s.across, s.rim = split, across, rim
}

// turn returns what the triangle at a side gives to the cell of the vertex that the side starts at: the neighbor that
// the cell has before the triangle and the one that it has after it, counter-clockwise, and the triangle of the mesh
// that lies between the two. Once the mesh has been subdivided for the last time, that is the triangle at the corner
// where the side starts, and the neighbors are the vertices in the middle of the two sides that meet there.
func (s *seams) turn(one int32) (from, to, through int32) {
	t, k := one>>2, one&3
	if s.mids == nil {
		return s.tris[t][after[k]], s.tris[t][before[k]], t
	}
	return s.mids[t][k], s.mids[t][before[k]], 4*t + k
}

// finish derives the neighbors, areas and completeness of the cells from the triangles.
func (m *Mesh) finish(s *seams) {
	count := len(m.Pos)
	thirds := make([]float64, len(m.Tris))
	parallel(len(m.Tris), func(from, to int) {
		for i := from; i < to; i++ {
			thirds[i] = m.triangleArea(m.Tris[i]) / 3
		}
	})
	m.Area = make([]float64, count)
	m.neighbors = make([][6]int32, count)
	m.degree = make([]uint8, count)
	m.complete = make([]bool, count)
	// The triangles around a whole cell form a ring. Around a vertex of the seams' triangles, the next of them is the
	// one beyond the side that ends at the vertex.
	parallel(len(s.at), func(from, to int) {
		var a around
		for v := from; v < to; v++ {
			one := s.at[v]
			if one == noSide {
				continue
			}
			a.size = 0
			for first := one >> 2; ; {
				neighbor, _, through := s.turn(one)
				a.add(neighbor, through)
				if one = s.across[one>>2][before[one&3]]; one == noSide || one>>2 == first {
					break
				}
			}
			if one != noSide {
				m.ring(v, &a, thirds)
			}
		}
	})
	if s.mids != nil {
		// A vertex that the last subdivision added is in the middle of an edge, so its cell has the three triangles
		// that meet there on either side of the edge, or on the one side if the edge is on the rim.
		parallel(len(s.tris), func(from, to int) {
			var a around
			for t := from; t < to; t++ {
				tri, mid := s.tris[t], s.mids[t]
				for k, beyond := range s.across[t] {
					v, near := mid[k], int32(4*t)
					if beyond == noSide {
						m.neighbors[v] = [6]int32{tri[after[k]], mid[after[k]], mid[before[k]], tri[k]}
						m.degree[v] = 4
						m.Area[v] = thirds[near+after[k]] + thirds[near+3] + thirds[near+int32(k)]
						continue
					}
					n, j := beyond>>2, beyond&3
					if int(n) < t {
						continue
					}
					far, farMid := 4*n, s.mids[n]
					a.size = 0
					a.add(tri[after[k]], near+after[k])
					a.add(mid[after[k]], near+3)
					a.add(mid[before[k]], near+int32(k))
					a.add(tri[k], far+after[j])
					a.add(farMid[after[j]], far+3)
					a.add(farMid[before[j]], far+j)
					m.ring(int(v), &a, thirds)
				}
			}
		})
	}
	// Around any other vertex of the seams' triangles they form one or more fans, each walked from the neighbor that
	// no triangle leads to, which is at the end of a side on the rim. The fans of a cell are taken in the order of the
	// triangles they start in.
	for _, one := range s.rim {
		v := s.tris[one>>2][one&3]
		for {
			neighbor, final, through := s.turn(one)
			m.neighbors[v][m.degree[v]] = neighbor
			m.degree[v]++
			m.Area[v] += thirds[through]
			if one = s.across[one>>2][before[one&3]]; one == noSide {
				m.neighbors[v][m.degree[v]] = final
				m.degree[v]++
				break
			}
		}
	}
}

// add puts a neighbor after those that are already around the cell, along with the triangle that lies between it and
// the next.
func (a *around) add(neighbor, through int32) {
	a.ring[a.size] = neighbor
	a.through[a.size] = through
	a.size++
}

// ring gives a whole cell its neighbors, from the one with the lowest ID on, and its area, which is a third of each
// triangle around it in that order. The lowest ID is found without a branch, which would be guessed wrong as often as
// not, since an ID is as good as random.
func (m *Mesh) ring(v int, a *around, thirds []float64) {
	lowest := 0
	least := m.IDs[a.ring[0]]
	for i := 1; i < a.size; i++ {
		id := m.IDs[a.ring[i]]
		_, less := bits.Sub64(id, least, 0)
		least ^= (least ^ id) & -less
		lowest ^= (lowest ^ i) & -int(less)
	}
	copy(a.ring[a.size:], a.ring[:a.size])
	copy(a.through[a.size:], a.through[:a.size])
	var area float64
	for i := range a.size {
		m.neighbors[v][i] = a.ring[lowest+i]
		area += thirds[a.through[lowest+i]]
	}
	m.degree[v] = uint8(a.size)
	m.complete[v] = true
	m.Area[v] = area
}

// shares splits the indexes [0, n) into contiguous ranges, one for each goroutine that is to work on them, and returns
// where each starts, followed by n.
func shares(n int) []int {
	count := max(min(runtime.GOMAXPROCS(0), n/grain), 1)
	bounds := make([]int, count+1)
	for i := range bounds {
		bounds[i] = i * n / count
	}
	return bounds
}

// abreast calls fn with each of the ranges that shares returned, and which of them it is, on a goroutine of its own,
// returning once all have finished. What fn computes for an index must not depend on what it computes for any other,
// so that the way the indexes are split cannot change the result.
func abreast(bounds []int, fn func(share, from, to int)) {
	if len(bounds) == 2 {
		fn(0, bounds[0], bounds[1])
		return
	}
	var wg sync.WaitGroup
	for i := range len(bounds) - 1 {
		wg.Go(func() { fn(i, bounds[i], bounds[i+1]) })
	}
	wg.Wait()
}

// parallel splits the indexes [0, n) into contiguous ranges and calls fn with each, on as many goroutines as shares
// has ranges for them, returning once all have finished. A goroutine takes the next range that is left once it is
// done with one, so that a core which is slower than the others holds up no more than a range. What fn computes for
// an index must not depend on what it computes for any other.
func parallel(n int, fn func(from, to int)) {
	workers := max(min(runtime.GOMAXPROCS(0), n/grain), 1)
	if workers == 1 {
		fn(0, n)
		return
	}
	size := max(n/(workers*turns), grain/turns)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				from := int(next.Add(int64(size))) - size
				if from >= n {
					return
				}
				fn(from, min(from+size, n))
			}
		})
	}
	wg.Wait()
}

// gather is parallel for a fn that returns what it found in its range, in the order of the indexes. It returns what
// was found in all of them, in that order.
func gather[T any](n int, fn func(from, to int) []T) []T {
	bounds := shares(n)
	found := make([][]T, len(bounds)-1)
	abreast(bounds, func(share, from, to int) { found[share] = fn(from, to) })
	if len(found) == 1 {
		return found[0]
	}
	return slices.Concat(found...)
}
