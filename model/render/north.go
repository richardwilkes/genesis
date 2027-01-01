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

const (
	// poleReach is how near to a position an image has to show a pole for the pole to be taken as being there, in
	// points.
	poleReach = 2
	// northStep is how far along a meridian, in radians, the direction of north is taken over.
	northStep = 1e-6
)

// North says which way north lies at a position of a map as an image shows it.
type North struct {
	// Angle is the direction in which north lies, in radians clockwise from straight up.
	Angle float64
	// Pole is 1 if the north pole is at the position and -1 if the south pole is, where north lies in no one
	// direction. It is 0 anywhere else.
	Pole int
}

// NorthIsUp reports whether north is straight up everywhere on a projection's plane.
func NorthIsUp(projection Projection) bool {
	switch projection := projection.(type) {
	case Equirectangular, *Equirectangular:
		return true
	case *Mixed:
		return projection.share == 0
	default:
		return false
	}
}

// NorthAt returns which way north lies at a position in the image. ok is false if the image shows no point of the
// sphere there.
func (v *View) NorthAt(px, py float64) (north North, ok bool) {
	x, y := v.Plane(px, py)
	p, ok := v.Projection.Inverse(x, y)
	if !ok || NorthIsUp(v.Projection) {
		return North{}, ok
	}
	// The way north along the sphere, which is as long as the sine of the angle to the nearer pole.
	toward := sphere.Vec3{Z: 1}.Sub(p.Scale(p.Z))
	away := toward.Length()
	if away*v.Scale < poleReach*v.density() {
		if p.Z < 0 {
			return North{Pole: -1}, true
		}
		return North{Pole: 1}, true
	}
	// A step north may leave what the projection shows, as at the edge of a globe, where a step south does not.
	for _, step := range [...]float64{northStep, -northStep} {
		if qx, qy, shown := v.Projection.Forward(p.Add(toward.Scale(step / away)).Normalize()); shown {
			return North{Angle: math.Atan2((qx-x)/step, (qy-y)/step)}, true
		}
	}
	return North{}, false
}
