// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere_test

import (
	"math"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestIcosphere(t *testing.T) {
	for level := range 6 {
		c := check.New(t)
		m := sphere.NewIcosphere(level)
		cells := 10*(1<<(2*level)) + 2
		c.Equal(level, m.Level)
		c.Equal(cells, len(m.Pos), "level %d cells", level)
		c.Equal(cells, len(m.IDs), "level %d IDs", level)
		c.Equal(20*(1<<(2*level)), len(m.Tris), "level %d triangles", level)
		start, end := m.Added(level)
		c.Equal(int32(cells), end, "level %d end", level)
		if level > 0 {
			c.Equal(int32(10*(1<<(2*(level-1)))+2), start, "level %d start", level)
		}

		ids := slices.Clone(m.IDs)
		slices.Sort(ids)
		c.Equal(cells, len(slices.Compact(ids)), "level %d has duplicate IDs", level)

		for _, tri := range m.Tris {
			a, b, o := m.Pos[tri[0]], m.Pos[tri[1]], m.Pos[tri[2]]
			if a.Dot(b.Cross(o)) <= 0 {
				t.Fatalf("level %d: triangle %v is not counter-clockwise", level, tri)
			}
		}

		pentagons := 0
		var area, apart float64
		var steps int
		for i := range int32(cells) {
			c.True(m.Complete(i))
			c.True(math.Abs(m.Pos[i].Length()-1) < 1e-15)
			area += m.Area[i]
			neighbors := m.Neighbors(i)
			for _, n := range neighbors {
				apart += m.Pos[i].AngleTo(m.Pos[n])
				steps++
			}
			switch len(neighbors) {
			case 5:
				pentagons++
			case 6:
			default:
				t.Fatalf("level %d: cell %d has %d neighbors", level, i, len(neighbors))
			}
			for at, n := range neighbors {
				if !slices.Contains(m.Neighbors(n), i) {
					t.Fatalf("level %d: cell %d borders %d, but not the reverse", level, i, n)
				}
				// Each neighbor must be a counter-clockwise turn around the cell from the one before it.
				next := neighbors[(at+1)%len(neighbors)]
				if m.Pos[i].Dot(m.Pos[n].Cross(m.Pos[next])) <= 0 {
					t.Fatalf("level %d: the neighbors of cell %d are not counter-clockwise", level, i)
				}
			}
			if edge := m.Edge[i]; edge[0] != sphere.NoVertex {
				want := m.Pos[edge[0]].Add(m.Pos[edge[1]]).Normalize()
				c.Equal(want, m.Pos[i], "level %d: cell %d is not midway between %v", level, i, edge)
				c.True(m.IDs[edge[0]] < m.IDs[edge[1]] && edge[0] < i && edge[1] < i)
			} else {
				c.True(i < 12)
			}
		}
		c.Equal(12, pentagons, "level %d pentagons", level)
		c.True(math.Abs(area-4*math.Pi) < 1e-11, "level %d area %v", level, area)
		if level > 1 {
			apart /= float64(steps)
			c.True(math.Abs(sphere.Spacing(level)/apart-1) < 0.02, "level %d cells are %v apart", level, apart)
		}
	}
}

// TestIcosphereNests checks that a finer sphere starts with the vertices of a coarser one, so that a cell's index and ID
// survive a change of level.
func TestIcosphereNests(t *testing.T) {
	c := check.New(t)
	coarse := sphere.NewIcosphere(2)
	fine := sphere.NewIcosphere(4)
	c.Equal(coarse.IDs, fine.IDs[:len(coarse.IDs)])
	c.Equal(coarse.Pos, fine.Pos[:len(coarse.Pos)])
	c.Equal(sphere.Vec3{Z: 1}, fine.Pos[0])
	c.Equal(sphere.Vec3{Z: -1}, fine.Pos[11])
}
