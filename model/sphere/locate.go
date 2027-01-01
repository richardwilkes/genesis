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
	v := m.Nearest(p, hint)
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
