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
