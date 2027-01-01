// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render_test

import (
	"math"
	"testing"

	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestProjections(t *testing.T) {
	facing := sphere.FromLatLon(35, -40)
	for _, tc := range []struct {
		projection render.Projection
		// hidden reports whether the projection cannot show a point.
		hidden    func(p sphere.Vec3) bool
		name      string
		equalArea bool
	}{
		{name: "equirectangular", projection: render.Equirectangular{}},
		{name: "lambert", projection: render.NewLambert(sphere.FromLatLon(35, -100)), equalArea: true},
		{name: "lambert at a pole", projection: render.NewLambert(sphere.FromLatLon(-90, 0)), equalArea: true},
		{
			name:       "orthographic",
			projection: render.NewOrthographic(facing),
			hidden:     func(p sphere.Vec3) bool { return p.Dot(facing) < 0 },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			halfWidth, halfHeight := tc.projection.Extent()
			for lat := -85.0; lat <= 85; lat += 17 {
				for lon := -175.0; lon <= 175; lon += 25 {
					// Forward then inverse returns the point, and the point falls within the extent.
					p := sphere.FromLatLon(lat, lon)
					x, y, ok := tc.projection.Forward(p)
					if tc.hidden != nil && tc.hidden(p) {
						c.False(ok, "%v, %v is on the far side", lat, lon)
						continue
					}
					c.True(ok)
					c.True(math.Abs(x) <= halfWidth && math.Abs(y) <= halfHeight, "%v, %v is outside the extent", x, y)
					back, inverted := tc.projection.Inverse(x, y)
					c.True(inverted)
					c.True(back.Sub(p).Length() < 1e-12, "%v, %v came back as %v", lat, lon, back)

					// Away from the far side of the sphere, where the map is stretched without limit, a small triangle
					// covers the same area on the plane as on the sphere.
					if !tc.equalArea || math.Hypot(x, y) > 1.8 {
						continue
					}
					side := p.Cross(sphere.Vec3{X: 0.6, Y: -0.48, Z: 0.64}).Normalize()
					q := p.Add(side.Scale(1e-7)).Normalize()
					r := p.Add(p.Cross(side).Scale(1e-7)).Normalize()
					qx, qy, _ := tc.projection.Forward(q)
					rx, ry, _ := tc.projection.Forward(r)
					onPlane := math.Abs((qx-x)*(ry-y)-(rx-x)*(qy-y)) / 2
					onSphere := q.Sub(p).Cross(r.Sub(p)).Length() / 2
					c.True(math.Abs(onPlane/onSphere-1) < 1e-5, "the area at %v, %v is scaled by %v", lat, lon, onPlane/onSphere)
				}
			}
			_, _, ok := tc.projection.Forward(sphere.FromLatLon(0, 0))
			c.True(ok)
			_, ok = tc.projection.Inverse(2*halfWidth, 0)
			c.False(ok)
		})
	}

	// East is to the right and north is up at the center of a projection that has one.
	c := check.New(t)
	lambert := render.NewLambert(sphere.FromLatLon(35, -100))
	for _, projection := range []render.Projection{lambert, render.NewOrthographic(sphere.FromLatLon(35, -100))} {
		x, y, _ := projection.Forward(sphere.FromLatLon(35, -99))
		c.True(x > 0 && math.Abs(y) < 1e-3)
		x, y, _ = projection.Forward(sphere.FromLatLon(36, -100))
		c.True(y > 0 && math.Abs(x) < 1e-12)
	}
	_, _, ok := lambert.Forward(sphere.FromLatLon(-35, 80))
	c.False(ok)
}

// TestOrthographicTurned pins that turning a globe puts the point where it was asked to, by the shortest way round.
func TestOrthographicTurned(t *testing.T) {
	start := render.NewOrthographic(sphere.FromLatLon(10, 20))
	for _, tc := range []struct {
		name string
		// from and to are the positions on the plane that the point is turned from and to, and want where it ends up.
		from [2]float64
		to   [2]float64
		want [2]float64
	}{
		{name: "within the globe", from: [2]float64{0.3, -0.2}, to: [2]float64{-0.4, 0.5}, want: [2]float64{-0.4, 0.5}},
		{name: "to off the globe", from: [2]float64{0.3, -0.2}, to: [2]float64{3, 4}, want: [2]float64{0.6, 0.8}},
		{name: "from off the globe", from: [2]float64{0, -7}, to: [2]float64{0.1, 0.2}, want: [2]float64{0.1, 0.2}},
		{name: "across the globe", from: [2]float64{1, 0}, to: [2]float64{-1, 0}, want: [2]float64{-1, 0}},
		{name: "nowhere", from: [2]float64{0.3, -0.2}, to: [2]float64{0.3, -0.2}, want: [2]float64{0.3, -0.2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			p := start.At(tc.from[0], tc.from[1])
			turned := start.Turned(p, tc.to[0], tc.to[1])
			x, y, ok := turned.Forward(p)
			c.True(ok)
			c.True(math.Hypot(x-tc.want[0], y-tc.want[1]) < 1e-9, "the point is at %v, %v", x, y)

			// The points the shortest turn goes around stay where they are. One of the two faces the viewer.
			was := start.At(tc.want[0], tc.want[1])
			axis := was.Cross(p)
			if axis.Length() < 1e-9 {
				axis = start.At(0, 0)
			}
			axis = axis.Normalize()
			if _, _, ok = start.Forward(axis); !ok {
				axis = axis.Scale(-1)
			}
			beforeX, beforeY, _ := start.Forward(axis)
			afterX, afterY, ok := turned.Forward(axis)
			c.True(ok)
			c.True(math.Hypot(afterX-beforeX, afterY-beforeY) < 1e-9, "the turn was not the shortest")
		})
	}
}
