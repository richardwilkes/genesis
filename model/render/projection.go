// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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
	center, east, north := axes(center)
	return &Lambert{center: center, east: east, north: north}
}

// axes returns the point of the unit sphere in the given direction, and the directions that are east and north there.
func axes(center sphere.Vec3) (at, east, north sphere.Vec3) {
	at = center.Normalize()
	east = sphere.Vec3{Z: 1}.Cross(at)
	if east.Length() < 1e-9 {
		// At a pole every direction is south or north, so pick the one that puts longitude 0 at the bottom or top.
		east = sphere.Vec3{Y: 1}
	}
	east = east.Normalize()
	return at, east, at.Cross(east)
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

// Orthographic is the projection that shows the sphere as it looks from far away: a globe, of which only the half that
// faces the viewer can be seen. Shapes are true at the center and flatten toward the edge.
type Orthographic struct {
	center sphere.Vec3 // The point that faces the viewer
	east   sphere.Vec3 // The directions on the sphere that are to the right and up there
	north  sphere.Vec3
}

// NewOrthographic returns the projection that has the point of the unit sphere in the given direction face the viewer,
// with north at the top.
func NewOrthographic(center sphere.Vec3) *Orthographic {
	center, east, north := axes(center)
	return &Orthographic{center: center, east: east, north: north}
}

// Forward implements Projection. The half of the sphere that faces away cannot be shown.
func (o *Orthographic) Forward(p sphere.Vec3) (x, y float64, ok bool) {
	if p.Dot(o.center) < 0 {
		return 0, 0, false
	}
	return p.Dot(o.east), p.Dot(o.north), true
}

// Inverse implements Projection.
func (o *Orthographic) Inverse(x, y float64) (p sphere.Vec3, ok bool) {
	rr := x*x + y*y
	if rr > 1 {
		return sphere.Vec3{}, false
	}
	return o.east.Scale(x).Add(o.north.Scale(y)).Add(o.center.Scale(math.Sqrt(1 - rr))), true
}

// Extent implements Projection.
func (o *Orthographic) Extent() (halfWidth, halfHeight float64) {
	return 1, 1
}

// At returns the point of the unit sphere that falls at a position on the plane or, for a position off the globe, at
// the nearest position on its edge.
func (o *Orthographic) At(x, y float64) sphere.Vec3 {
	if r := math.Hypot(x, y); r > 1 {
		x /= r
		y /= r
	}
	return o.east.Scale(x).Add(o.north.Scale(y)).Add(o.center.Scale(math.Sqrt(max(1-x*x-y*y, 0)))).Normalize()
}

// Turned returns the projection with the globe turned, by the shortest way round, to put the point p of the unit sphere
// where At finds a position on the plane.
func (o *Orthographic) Turned(p sphere.Vec3, x, y float64) *Orthographic {
	from := o.At(x, y)
	axis := from.Cross(p)
	sin := axis.Length()
	cos := from.Dot(p)
	switch {
	case sin >= 1e-12:
		axis = axis.Scale(1 / sin)
	case cos > 0:
		return o
	default:
		// The two are on opposite sides of the globe's edge, which a half turn about the line of sight swaps.
		axis = o.center
		sin = 0
	}
	turn := func(v sphere.Vec3) sphere.Vec3 {
		return v.Scale(cos).Add(axis.Cross(v).Scale(sin)).Add(axis.Scale(axis.Dot(v) * (1 - cos)))
	}
	// Rounding would otherwise have the directions drift apart over many turns.
	center := turn(o.center).Normalize()
	east := turn(o.east)
	east = east.Sub(center.Scale(east.Dot(center))).Normalize()
	return &Orthographic{center: center, east: east, north: center.Cross(east)}
}
