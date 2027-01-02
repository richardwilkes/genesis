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
	"testing"

	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestLocate(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(3)
	patch := whole.Refine([]int32{100}, 1, 1)
	r := seed.New("locate").Rand()
	hint := int32(0)
	inPatch := 0
	for range 2000 {
		var p sphere.Vec3
		for p.Length() < 0.1 || p.Length() > 1 {
			p = sphere.Vec3{X: 2*r.Float64() - 1, Y: 2*r.Float64() - 1, Z: 2*r.Float64() - 1}
		}
		p = p.Normalize()

		// The first corner is the nearest vertex of all, whatever the hint.
		cells, weights, ok := whole.Locate(p, hint)
		c.True(ok)
		hint = cells[0]
		nearest := int32(0)
		for i := range whole.Pos {
			if p.Dot(whole.Pos[i]) > p.Dot(whole.Pos[nearest]) {
				nearest = int32(i)
			}
		}
		c.Equal(nearest, cells[0])
		c.Equal(nearest, whole.Nearest(p, int32(r.Intn(len(whole.Pos)))))

		// The weights are a blend of the corners that gives back the point.
		var blend sphere.Vec3
		var total float64
		for i, cell := range cells {
			c.True(weights[i] >= 0)
			total += weights[i]
			blend = blend.Add(whole.Pos[cell].Scale(weights[i]))
		}
		c.True(near(1, total))
		c.True(blend.Normalize().Sub(p).Length() < 1e-9, "%v is not within %v", p, cells)

		// A patch locates the points within its whole cells, in a triangle of its own that also holds them.
		if cells, weights, ok = patch.Locate(p, 0); ok {
			inPatch++
			blend = sphere.Vec3{}
			for i, cell := range cells {
				blend = blend.Add(patch.Pos[cell].Scale(weights[i]))
			}
			c.True(blend.Normalize().Sub(p).Length() < 1e-9)
		} else {
			c.True(p.AngleTo(whole.Pos[100]) > 0.1)
		}
	}
	c.True(inPatch > 0 && inPatch < 200, "%d points were in the patch", inPatch)
}

// TestLocateNear pins that LocateNear returns what Locate does, to the last bit, for points that follow one another
// closely, as the pixels of a row do, and for points at a cell and on the line between two: on a whole sphere, and on
// a patch, where a point may be in no whole cell.
func TestLocateNear(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(3)
	patch := whole.Refine([]int32{100}, 1, 2)
	r := seed.New("locate near").Rand()
	for _, mesh := range []*sphere.Mesh{whole, patch} {
		var fix sphere.Fix
		hint, cell := int32(0), int32(0)
		p := mesh.Pos[0]
		found, kept, turned := 0, 0, 0
		var last [3]int32
		for i := range 20000 {
			switch i % 50 {
			case 0:
				// A cell of the mesh, which is at a corner of each triangle around it.
				cell = int32(r.Intn(len(mesh.Pos)))
				p = mesh.Pos[cell]
			case 1:
				// Midway to one of the cells around that one, which is on the side that two triangles share.
				p = p.Add(mesh.Pos[mesh.Neighbors(cell)[0]]).Normalize()
			default:
				// A step of about a tenth of the way from one cell of the patch to the next.
				p = p.Add(sphere.Vec3{X: r.Float64() - 0.5, Y: r.Float64() - 0.5, Z: r.Float64() - 0.5}.Scale(0.01)).Normalize()
			}
			cells, weights, ok := mesh.Locate(p, hint)
			gotCells, gotWeights, gotOK := mesh.LocateNear(p, hint, &fix)
			if ok != gotOK || cells != gotCells || weights != gotWeights {
				t.Fatalf("point %d: %v, %v and %v, not %v, %v and %v", i, gotCells, gotWeights, gotOK, cells, weights, ok)
			}
			if ok {
				found++
				if same := cells[0] == last[0] || cells[0] == last[1] || cells[0] == last[2]; same &&
					(cells[1] == last[0] || cells[1] == last[1] || cells[1] == last[2]) &&
					(cells[2] == last[0] || cells[2] == last[1] || cells[2] == last[2]) {
					kept++
					if cells[0] != last[0] {
						turned++
					}
				}
				hint, last = cells[0], cells
			}
		}
		// The points are found in the triangle that the one before was in, with the same cell first and with another,
		// and in others, and on the patch some are in no whole cell.
		c.True(kept > found/4 && kept < found, "%d of %d were in the triangle of the one before", kept, found)
		c.True(turned > kept/20, "%d of %d had another cell first", turned, kept)
		if mesh == patch {
			c.True(found < 19000, "%d points were found", found)
		}
	}

	// A walk does not cross a gap in a mesh, so a point is not found from a hint on the far side of one, whatever
	// triangle is kept.
	other := int32(0)
	for i := range whole.Pos {
		if whole.Pos[i].Dot(whole.Pos[100]) < whole.Pos[other].Dot(whole.Pos[100]) {
			other = int32(i)
		}
	}
	apart := whole.Refine([]int32{100, other}, 1, 1)
	here, there := apart.Carried(100), apart.Carried(other)
	p := apart.Pos[there].Add(apart.Pos[apart.Neighbors(there)[0]].Scale(0.2)).Add(apart.Pos[apart.Neighbors(there)[1]].Scale(0.1))
	p = p.Normalize()
	var fix sphere.Fix
	cells, _, ok := apart.LocateNear(p, there, &fix)
	c.True(ok)
	c.Equal(there, cells[0])
	_, _, ok = apart.Locate(p, here)
	c.False(ok)
	_, _, ok = apart.LocateNear(p, here, &fix)
	c.False(ok)
}
