// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

// Nearest returns the cell whose vertex is nearest to the direction p, which is the cell that holds the point of the
// sphere in that direction. The search walks there from the hint, any cell of the mesh, so a hint that is already
// close, such as the result for a neighboring point, makes it fast. On a mesh that is only part of a sphere, the walk
// stops at the rim when p lies beyond it, and can also stop there when p is within the mesh but across a gap or a bay
// in its outline from the hint. The hint must then be a cell with no gap or bay between it and p.
func (m *Mesh) Nearest(p Vec3, hint int32) int32 {
	best := hint
	bestDot := p.Dot(m.Pos[best])
	for {
		from := best
		for _, neighbor := range m.Neighbors(from) {
			if dot := p.Dot(m.Pos[neighbor]); dot > bestDot {
				best = neighbor
				bestDot = dot
			}
		}
		if best == from {
			return best
		}
	}
}

// Locate returns the triangle that holds the point of the sphere in the direction p, as the cells at its three corners,
// along with the weight to give each corner's value to interpolate a value for the point. The weights sum to 1. The
// first corner is the cell that holds the point. ok is false when the point is not within a whole cell of the mesh, or
// when the walk from the hint, which is as for Nearest, stops at the rim before it reaches the point.
func (m *Mesh) Locate(p Vec3, hint int32) (cells [3]int32, weights [3]float64, ok bool) {
	return m.around(p, m.Nearest(p, hint))
}

// around returns what Locate does for a point whose nearest cell is v.
func (m *Mesh) around(p Vec3, v int32) (cells [3]int32, weights [3]float64, ok bool) {
	if !m.complete[v] {
		return cells, weights, false
	}
	// The point is in one of the triangles around the cell: the one where it is on the inner side of all three edges.
	// Rounding can leave it just outside all of them, so the one it is least outside of is used.
	neighbors := m.Neighbors(v)
	pv := m.Pos[v]
	var worst float64
	for i, a := range neighbors {
		b := neighbors[(i+1)%len(neighbors)]
		pa := m.Pos[a]
		pb := m.Pos[b]
		wv := p.Dot(pa.Cross(pb))
		wa := p.Dot(pb.Cross(pv))
		wb := p.Dot(pv.Cross(pa))
		lowest := min(wv, wa, wb)
		if i != 0 && lowest <= worst {
			continue
		}
		worst = lowest
		cells = [3]int32{v, a, b}
		weights = [3]float64{max(wv, 0), max(wa, 0), max(wb, 0)}
		if lowest >= 0 {
			break
		}
	}
	total := weights[0] + weights[1] + weights[2]
	if total <= 0 {
		return cells, [3]float64{1, 0, 0}, true
	}
	return cells, [3]float64{weights[0] / total, weights[1] / total, weights[2] / total}, true
}

// sureInside is how far inside a triangle a point has to be, as the least of the weights that Locate works out for
// it before they are made to sum to 1, for it to be taken as inside that triangle and no other. Rounding moves such a
// weight by far less, and the triangles of the finest mesh give weights of ten thousand times as much.
const sureInside = 1e-12

// Fix is the triangle of a mesh that a point was last found in, which LocateNear looks in first. The zero value holds
// none.
type Fix struct {
	// cells holds the cells at the corners of the triangle as Locate returned them, pos where each is, and normals what
	// a point within the triangle is on the positive side of, for the side opposite each corner.
	cells   [3]int32
	pos     [3]Vec3
	normals [3]Vec3
	held    bool
}

// Forget has the fix hold no triangle.
func (f *Fix) Forget() {
	f.held = false
}

// LocateNear returns what Locate does, and keeps the triangle that it found in at, which holds none if ok is false.
// It is quicker than Locate for a point that is in the triangle that at holds, if the hint is the first cell that was
// returned for that one, and otherwise for a point that is well within a triangle.
func (m *Mesh) LocateNear(p Vec3, hint int32, at *Fix) (cells [3]int32, weights [3]float64, ok bool) {
	if at.held && at.cells[0] == hint {
		// A walk from a corner of the triangle that holds the point ends at the corner nearest to it, and the triangle
		// is the only one around that corner that the point is inside of.
		w := [3]float64{p.Dot(at.normals[0]), p.Dot(at.normals[1]), p.Dot(at.normals[2])}
		if w[0] > sureInside && w[1] > sureInside && w[2] > sureInside {
			d := [3]float64{p.Dot(at.pos[0]), p.Dot(at.pos[1]), p.Dot(at.pos[2])}
			first := -1
			switch {
			case d[0] > d[1] && d[0] > d[2]:
				first = 0
			case d[1] > d[0] && d[1] > d[2]:
				first = 1
			case d[2] > d[0] && d[2] > d[1]:
				first = 2
			}
			if first == 0 || first > 0 && m.complete[at.cells[first]] {
				if first != 0 {
					second, third := (first+1)%3, (first+2)%3
					at.cells = [3]int32{at.cells[first], at.cells[second], at.cells[third]}
					at.pos = [3]Vec3{at.pos[first], at.pos[second], at.pos[third]}
					at.normals = [3]Vec3{at.normals[first], at.normals[second], at.normals[third]}
					w = [3]float64{w[first], w[second], w[third]}
				}
				total := w[0] + w[1] + w[2]
				return at.cells, [3]float64{w[0] / total, w[1] / total, w[2] / total}, true
			}
		}
	}
	at.held = false
	// The walk is that of Nearest, which keeps how near the point is to each cell around the one that it ends at.
	var near [6]float64
	v := hint
	nearest := p.Dot(m.Pos[v])
	for {
		from := v
		for i, neighbor := range m.Neighbors(from) {
			dot := p.Dot(m.Pos[neighbor])
			near[i] = dot
			if dot > nearest {
				v = neighbor
				nearest = dot
			}
		}
		if v == from {
			break
		}
	}
	if !m.complete[v] {
		return cells, weights, false
	}
	// The point is as a rule in the triangle between the cell and the two nearest to it of those around the cell, which
	// follow one another. If it is well within that one, it is outside the rest.
	neighbors := m.Neighbors(v)
	count := len(neighbors)
	best := 0
	for i := 1; i < count; i++ {
		if near[i] > near[best] {
			best = i
		}
	}
	before, after := (best+count-1)%count, (best+1)%count
	if near[before] > near[after] {
		best, after = before, best
	}
	a, b := neighbors[best], neighbors[after]
	pv, pa, pb := m.Pos[v], m.Pos[a], m.Pos[b]
	nv, na, nb := pa.Cross(pb), pb.Cross(pv), pv.Cross(pa)
	wv, wa, wb := p.Dot(nv), p.Dot(na), p.Dot(nb)
	if wv <= sureInside || wa <= sureInside || wb <= sureInside {
		return m.around(p, v)
	}
	at.cells = [3]int32{v, a, b}
	at.pos = [3]Vec3{pv, pa, pb}
	at.normals = [3]Vec3{nv, na, nb}
	at.held = true
	total := wv + wa + wb
	return at.cells, [3]float64{wv / total, wa / total, wb / total}, true
}
