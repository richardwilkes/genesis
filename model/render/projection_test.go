// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
	for _, tc := range []struct {
		projection render.Projection
		name       string
		equalArea  bool
	}{
		{name: "equirectangular", projection: render.Equirectangular{}},
		{name: "lambert", projection: render.NewLambert(sphere.FromLatLon(35, -100)), equalArea: true},
		{name: "lambert at a pole", projection: render.NewLambert(sphere.FromLatLon(-90, 0)), equalArea: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			halfWidth, halfHeight := tc.projection.Extent()
			for lat := -85.0; lat <= 85; lat += 17 {
				for lon := -175.0; lon <= 175; lon += 25 {
					// Forward then inverse returns the point, and the point falls within the extent.
					p := sphere.FromLatLon(lat, lon)
					x, y, ok := tc.projection.Forward(p)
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

	// East is to the right and north is up at the center of a Lambert projection.
	c := check.New(t)
	lambert := render.NewLambert(sphere.FromLatLon(35, -100))
	x, y, _ := lambert.Forward(sphere.FromLatLon(35, -99))
	c.True(x > 0 && math.Abs(y) < 1e-3)
	x, y, _ = lambert.Forward(sphere.FromLatLon(36, -100))
	c.True(y > 0 && math.Abs(x) < 1e-12)
	_, _, ok := lambert.Forward(sphere.FromLatLon(-35, 80))
	c.False(ok)
}
