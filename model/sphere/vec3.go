// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

import "math"

const (
	degreesPerRadian = 180 / math.Pi
	radiansPerDegree = math.Pi / 180
)

// Vec3 is a point or direction in 3D. On the unit sphere, +Z is the north pole, +X is latitude 0, longitude 0 and +Y is
// latitude 0, longitude 90° east.
type Vec3 struct {
	X float64
	Y float64
	Z float64
}

// FromLatLon returns the point on the unit sphere at a latitude and longitude given in degrees, north and east being
// positive.
func FromLatLon(lat, lon float64) Vec3 {
	sinLat, cosLat := math.Sincos(lat * radiansPerDegree)
	sinLon, cosLon := math.Sincos(lon * radiansPerDegree)
	return Vec3{X: cosLat * cosLon, Y: cosLat * sinLon, Z: sinLat}
}

// LatLon returns the latitude and longitude, in degrees, of the direction v points in. The longitude is in
// (-180, 180], and is 0 at the poles.
func (v Vec3) LatLon() (lat, lon float64) {
	lat = math.Atan2(v.Z, math.Hypot(v.X, v.Y)) * degreesPerRadian
	if v.X == 0 && v.Y == 0 {
		return lat, 0
	}
	lon = math.Atan2(v.Y, v.X) * degreesPerRadian
	if lon == -180 {
		lon = 180
	}
	return lat, lon
}

// Add returns v + o.
func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z}
}

// Sub returns v - o.
func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z}
}

// Scale returns v with each component multiplied by f.
func (v Vec3) Scale(f float64) Vec3 {
	return Vec3{X: float64(v.X * f), Y: float64(v.Y * f), Z: float64(v.Z * f)}
}

// Dot returns the dot product of v and o.
func (v Vec3) Dot(o Vec3) float64 {
	return float64(v.X*o.X) + float64(v.Y*o.Y) + float64(v.Z*o.Z)
}

// Cross returns the cross product of v and o.
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: float64(v.Y*o.Z) - float64(v.Z*o.Y),
		Y: float64(v.Z*o.X) - float64(v.X*o.Z),
		Z: float64(v.X*o.Y) - float64(v.Y*o.X),
	}
}

// Length returns the length of v.
func (v Vec3) Length() float64 {
	return math.Sqrt(v.Dot(v))
}

// Normalize returns the unit vector that points the way v does. v must not have a length of zero.
func (v Vec3) Normalize() Vec3 {
	length := v.Length()
	return Vec3{X: v.X / length, Y: v.Y / length, Z: v.Z / length}
}

// AngleTo returns the angle between the directions of v and o, in radians. For two points on a sphere, this times the
// sphere's radius is the great-circle distance between them.
func (v Vec3) AngleTo(o Vec3) float64 {
	return math.Atan2(v.Cross(o).Length(), v.Dot(o))
}
