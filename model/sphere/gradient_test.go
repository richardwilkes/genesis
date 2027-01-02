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

func TestGradient(t *testing.T) {
	c := check.New(t)
	m := sphere.NewIcosphere(5)
	// A layer that rises steadily along one direction through the sphere has, at each cell, the slope of that direction
	// along the surface there.
	along := sphere.Vec3{X: 0.3, Y: -0.5, Z: 0.8}
	values := make([]float64, len(m.Pos))
	for i, p := range m.Pos {
		values[i] = 1000 * p.Dot(along)
	}
	for i := range int32(len(m.Pos)) {
		eastward, northward := sphere.Tangent(m.Pos[i])
		c.True(near(1, eastward.Length()) && near(1, northward.Length()) && near(0, eastward.Dot(northward)))
		c.True(near(0, eastward.Dot(m.Pos[i])) && near(0, northward.Dot(m.Pos[i])) && near(0, eastward.Z))
		c.True(northward.Z >= 0 || m.Pos[i].Z == 1)
		east, north := m.Gradient(values, i)
		c.True(math.Abs(east-1000*along.Dot(eastward)) < 8, "cell %d rises %v to the east", i, east)
		c.True(math.Abs(north-1000*along.Dot(northward)) < 8, "cell %d rises %v to the north", i, north)
		// A layer that is given as a function has the same slope, to the last bit.
		alsoEast, alsoNorth := m.GradientOf(func(cell int32) float64 { return values[cell] }, i)
		c.True(east == alsoEast && north == alsoNorth, "cell %d", i)
	}
}
