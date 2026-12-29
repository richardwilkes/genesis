// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"math"

	"github.com/richardwilkes/genesis/model/sphere"
)

// Projection maps the unit sphere onto a plane and back. On the plane, x grows to the east and y to the north of the
// projection's center, and a distance of 1 is one radian of arc where the projection has no distortion.
type Projection interface {
	// Forward returns where on the plane the point p of the unit sphere falls. ok is false for a point the projection
	// cannot show.
	Forward(p sphere.Vec3) (x, y float64, ok bool)
	// Inverse returns the point of the unit sphere that falls at a position on the plane. ok is false for a position
	// outside the projected sphere.
	Inverse(x, y float64) (p sphere.Vec3, ok bool)
	// Extent returns the half width and half height of the area of the plane the whole sphere projects onto, which
	// is centered on the origin.
	Extent() (halfWidth, halfHeight float64)
}

// Equirectangular is the projection that uses longitude as x and latitude as y, for maps of the whole world. It
// stretches east to west more and more toward the poles.
type Equirectangular struct{}

// Forward implements Projection.
func (Equirectangular) Forward(p sphere.Vec3) (x, y float64, ok bool) {
	return math.Atan2(p.Y, p.X), math.Atan2(p.Z, math.Hypot(p.X, p.Y)), true
}

// Inverse implements Projection.
func (Equirectangular) Inverse(x, y float64) (p sphere.Vec3, ok bool) {
	if x < -math.Pi || x > math.Pi || y < -math.Pi/2 || y > math.Pi/2 {
		return sphere.Vec3{}, false
	}
	sinLat, cosLat := math.Sincos(y)
	sinLon, cosLon := math.Sincos(x)
	return sphere.Vec3{X: cosLat * cosLon, Y: cosLat * sinLon, Z: sinLat}, true
}

// Extent implements Projection.
func (Equirectangular) Extent() (halfWidth, halfHeight float64) {
	return math.Pi, math.Pi / 2
}

// Lambert is the Lambert azimuthal equal-area projection, for maps of a continent or region. Areas are true everywhere
// and shapes are true at the center, with distortion growing slowly away from it.
type Lambert struct {
	center sphere.Vec3
	east   sphere.Vec3
	north  sphere.Vec3
}

// NewLambert returns the projection centered on the point of the unit sphere in the given direction.
func NewLambert(center sphere.Vec3) *Lambert {
	center = center.Normalize()
	east := sphere.Vec3{Z: 1}.Cross(center)
	if east.Length() < 1e-9 {
		// At a pole every direction is south or north, so pick the one that puts longitude 0 at the bottom or top.
		east = sphere.Vec3{Y: 1}
	}
	east = east.Normalize()
	return &Lambert{center: center, east: east, north: center.Cross(east)}
}

// Forward implements Projection. Only the point opposite the center cannot be shown.
func (l *Lambert) Forward(p sphere.Vec3) (x, y float64, ok bool) {
	toward := p.Dot(l.center)
	if toward <= -1+1e-12 {
		return 0, 0, false
	}
	k := math.Sqrt(2 / (1 + toward))
	return k * p.Dot(l.east), k * p.Dot(l.north), true
}

// Inverse implements Projection.
func (l *Lambert) Inverse(x, y float64) (p sphere.Vec3, ok bool) {
	rr := x*x + y*y
	if rr > 4 {
		return sphere.Vec3{}, false
	}
	k := math.Sqrt(1 - rr/4)
	return l.east.Scale(k * x).Add(l.north.Scale(k * y)).Add(l.center.Scale(1 - rr/2)), true
}

// Extent implements Projection.
func (l *Lambert) Extent() (halfWidth, halfHeight float64) {
	return 2, 2
}
