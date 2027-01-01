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
	"testing"

	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestEnclose(t *testing.T) {
	middle := sphere.FromLatLon(20, 30)
	east, north := sphere.Tangent(middle)
	// at returns the point that lies an angle from the middle, in the direction that is a turn from east.
	at := func(angle, turn float64) sphere.Vec3 {
		toward := east.Scale(math.Cos(turn)).Add(north.Scale(math.Sin(turn)))
		return middle.Scale(math.Cos(angle)).Add(toward.Scale(math.Sin(angle)))
	}
	ring := func(angle float64) []sphere.Vec3 {
		points := make([]sphere.Vec3, 12)
		for i := range points {
			points[i] = at(angle, 2*math.Pi*float64(i)/float64(len(points)))
		}
		return points
	}
	for _, tc := range []struct {
		name   string
		points []sphere.Vec3
		around sphere.Vec3
		// smallest is the cap that holds the points and is no larger than it need be.
		smallest sphere.Cap
	}{
		{
			name:     "a ring, from off its middle",
			points:   ring(0.3),
			around:   at(0.25, 1),
			smallest: sphere.Cap{Center: middle, Radius: 0.3},
		},
		{
			name:     "a ring and a point far outside it",
			points:   append(ring(0.2), at(0.9, 2)),
			around:   middle,
			smallest: sphere.Cap{Center: at(0.35, 2), Radius: 0.55},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			got := sphere.Enclose(tc.points, tc.around)
			for i, p := range tc.points {
				c.True(got.Center.AngleTo(p) <= got.Radius+tolerance, "point %d lies outside the cap", i)
			}
			c.True(got.Radius < 1.01*tc.smallest.Radius, "the cap has a radius of %v, and the smallest %v", got.Radius,
				tc.smallest.Radius)
			c.True(got.Center.AngleTo(tc.smallest.Center) < 0.05*tc.smallest.Radius, "the cap is centered %v from the smallest",
				got.Center.AngleTo(tc.smallest.Center))
		})
	}
}
