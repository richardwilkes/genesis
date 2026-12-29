// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"math"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestTurningGlobeIsPicturedWithFewerPixels pins that the picture wanted of a globe while it is dragged is small enough
// to draw quickly and covers what the panel shows, and that a flat map, whose picture is only moved, is wanted whole.
func TestTurningGlobeIsPicturedWithFewerPixels(t *testing.T) {
	c := check.New(t)
	v := NewMapView(&MapFrames{
		Flat:  render.Fit(render.Equirectangular{}, 2048, 1024),
		Globe: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 1024),
	}, true, style.Biome, 0)
	v.port.resize(4000, 3000, 2)
	whole := v.shown().view
	c.Equal(4000, whole.Width)
	c.Equal(3000, whole.Height)

	v.dragging = true
	small := v.shown().view
	c.True(small.Width*small.Height <= turningPixels, "%d by %d", small.Width, small.Height)
	c.True(small.Width*small.Height > turningPixels/4, "%d by %d is smaller than it need be", small.Width, small.Height)
	// Its corners are within one of its pixels of the panel's.
	for _, corner := range [][2]float64{{0, 0}, {1, 1}} {
		x, y := whole.Plane(corner[0]*float64(whole.Width), corner[1]*float64(whole.Height))
		smallX, smallY := small.Plane(corner[0]*float64(small.Width), corner[1]*float64(small.Height))
		c.True(math.Hypot(smallX-x, smallY-y) < 1.5/small.Scale, "%v, %v is not %v, %v", smallX, smallY, x, y)
	}

	v.SetGlobe(false)
	v.port.resize(4000, 3000, 2)
	c.Equal(4000, v.shown().view.Width)
}
