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

const tolerance = 1e-12

func near(a, b float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestLatLon(t *testing.T) {
	for _, tc := range []struct {
		name string
		lat  float64
		lon  float64
		want sphere.Vec3
	}{
		{name: "origin", want: sphere.Vec3{X: 1}},
		{name: "east", lon: 90, want: sphere.Vec3{Y: 1}},
		{name: "west", lon: -90, want: sphere.Vec3{Y: -1}},
		{name: "date line", lon: 180, want: sphere.Vec3{X: -1}},
		{name: "north pole", lat: 90, want: sphere.Vec3{Z: 1}},
		{name: "south pole", lat: -90, want: sphere.Vec3{Z: -1}},
		{name: "north east", lat: 45, lon: 45, want: sphere.Vec3{X: 0.5, Y: 0.5, Z: math.Sqrt2 / 2}},
		{name: "south west", lat: -30, lon: -120, want: sphere.Vec3{X: -math.Sqrt(3) / 4, Y: -0.75, Z: -0.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			got := sphere.FromLatLon(tc.lat, tc.lon)
			c.True(near(tc.want.X, got.X) && near(tc.want.Y, got.Y) && near(tc.want.Z, got.Z), "got %v", got)
			lat, lon := got.LatLon()
			c.True(near(tc.lat, lat), "latitude %v", lat)
			c.True(near(tc.lon, lon), "longitude %v", lon)
		})
	}

	// A point on the date line, or too close to its east side to tell apart from it, is at 180, never -180.
	c := check.New(t)
	for _, y := range []float64{math.Copysign(0, -1), -1e-300, sphere.FromLatLon(0, -180).Y} {
		_, lon := sphere.Vec3{X: -1, Y: y}.LatLon()
		c.Equal(180.0, lon, "longitude for a Y of %v", y)
	}
}

func TestAngleTo(t *testing.T) {
	c := check.New(t)
	london := sphere.FromLatLon(51.5, 0)
	for _, tc := range []struct {
		name string
		a    sphere.Vec3
		b    sphere.Vec3
		want float64
	}{
		{name: "same point", a: london, b: london, want: 0},
		{name: "quarter turn", a: sphere.Vec3{X: 1}, b: sphere.Vec3{Z: 1}, want: math.Pi / 2},
		{name: "antipodes", a: london, b: sphere.FromLatLon(-51.5, 180), want: math.Pi},
		{name: "along a meridian", a: london, b: sphere.FromLatLon(21.5, 0), want: 30 * math.Pi / 180},
		{name: "not unit length", a: sphere.Vec3{X: 3}, b: sphere.Vec3{X: 2, Y: 2}, want: math.Pi / 4},
		{name: "tiny", a: sphere.FromLatLon(0, 0), b: sphere.FromLatLon(0, 1e-9), want: 1e-9 * math.Pi / 180},
	} {
		got := tc.a.AngleTo(tc.b)
		c.True(math.Abs(got-tc.want) <= tolerance*max(tc.want, 1e-6), "%s: got %v", tc.name, got)
	}
}
