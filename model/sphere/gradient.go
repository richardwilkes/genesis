// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

// Tangent returns the unit vectors that point east and north along the surface of the sphere at the point p. At the
// poles, where every direction is north or south, they are the directions of longitude 90° east and 180° at the north
// pole and of 90° east and 0° at the south.
func Tangent(p Vec3) (east, north Vec3) {
	east = Vec3{Z: 1}.Cross(p)
	if east.Length() < 1e-9 {
		east = Vec3{Y: 1}
	}
	east = east.Normalize()
	return east, p.Cross(east)
}

// Gradient returns how fast a layer of values rises to the east and to the north at cell i, per radian of arc. It is
// the slope of the plane that best fits the values of the cell's neighbors.
func (m *Mesh) Gradient(values []float64, i int32) (east, north float64) {
	p := m.Pos[i]
	eastward, northward := Tangent(p)
	var ee, en, nn, ev, nv float64
	for _, neighbor := range m.Neighbors(i) {
		offset := m.Pos[neighbor].Sub(p)
		e := offset.Dot(eastward)
		n := offset.Dot(northward)
		rise := values[neighbor] - values[i]
		ee += float64(e * e)
		en += float64(e * n)
		nn += float64(n * n)
		ev += float64(e * rise)
		nv += float64(n * rise)
	}
	det := float64(ee*nn) - float64(en*en)
	if det == 0 {
		return 0, 0
	}
	return (float64(ev*nn) - float64(nv*en)) / det, (float64(nv*ee) - float64(ev*en)) / det
}

// GradientOf returns what Gradient does, for a layer whose value at each cell is what value returns for it. It is for
// a layer that is wanted at few of the mesh's cells.
func (m *Mesh) GradientOf(value func(cell int32) float64, i int32) (east, north float64) {
	p := m.Pos[i]
	eastward, northward := Tangent(p)
	own := value(i)
	var ee, en, nn, ev, nv float64
	for _, neighbor := range m.Neighbors(i) {
		offset := m.Pos[neighbor].Sub(p)
		e := offset.Dot(eastward)
		n := offset.Dot(northward)
		rise := value(neighbor) - own
		ee += float64(e * e)
		en += float64(e * n)
		nn += float64(n * n)
		ev += float64(e * rise)
		nv += float64(n * rise)
	}
	det := float64(ee*nn) - float64(en*en)
	if det == 0 {
		return 0, 0
	}
	return (float64(ev*nn) - float64(nv*en)) / det, (float64(nv*ee) - float64(ev*en)) / det
}
