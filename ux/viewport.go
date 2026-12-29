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

	"github.com/richardwilkes/genesis/model/render"
)

// maxZoom is how much larger than when all of it fits a map can be shown.
const maxZoom = 64

// viewport works out which part of a map's projection a panel shows as it is panned, zoomed and resized. Positions
// within the panel are in device pixels.
type viewport struct {
	// view is what the panel shows.
	view render.View
	// frame is the part of the projection to show when zoomed to fit.
	frame render.View
	// density is the number of device pixels to a point.
	density float64
	// fitted is true while the panel is zoomed to fit, which it then stays when resized.
	fitted bool
}

func newViewport(frame *render.View) viewport {
	return viewport{
		view:    render.View{Projection: frame.Projection, Width: 1, Height: 1},
		frame:   *frame,
		density: 1,
		fitted:  true,
	}
}

// resize sets the size of the panel in device pixels and the number of those there are to a point. Unless zoomed to
// fit, the map keeps its size in points and what is at the middle of the panel stays there.
func (v *viewport) resize(width, height int, density float64) {
	v.view.Width = max(width, 1)
	v.view.Height = max(height, 1)
	v.view.Scale *= density / v.density
	v.density = density
	if v.fitted {
		v.fit()
	} else {
		v.constrain()
	}
}

// setFrame replaces the frame, and with it the projection, and shows it.
func (v *viewport) setFrame(frame *render.View) {
	v.frame = *frame
	v.view.Projection = frame.Projection
	v.fit()
}

// fit zooms and pans to show the frame.
func (v *viewport) fit() {
	v.view = v.fitView()
	v.fitted = true
}

func (v *viewport) fitView() render.View {
	view := v.frame
	view.Scale *= min(float64(v.view.Width)/float64(v.frame.Width), float64(v.view.Height)/float64(v.frame.Height))
	view.Width = v.view.Width
	view.Height = v.view.Height
	constrain(&view)
	return view
}

// zoom enlarges the map by the factor, keeping what is at the position in the panel where it is, as far as the limits
// on panning allow.
func (v *viewport) zoom(factor, px, py float64) {
	x, y := v.view.Plane(px, py)
	v.view.Scale *= factor
	constrain(&v.view)
	v.hold(x, y, px, py)
}

// hold pans the map to put the position (x, y) of the projection's plane at a position in the panel, or as near to it
// as the limits on panning allow.
func (v *viewport) hold(x, y, px, py float64) {
	atX, atY := v.view.Plane(px, py)
	v.view.X += x - atX
	v.view.Y += y - atY
	v.constrain()
}

func (v *viewport) constrain() {
	constrain(&v.view)
	// Rounding can leave a map zoomed all the way out a hair away from fitting.
	fit := v.fitView()
	v.fitted = math.Abs(v.view.Scale/fit.Scale-1) < 1e-9 && math.Abs(v.view.X-fit.X) < 1e-9 &&
		math.Abs(v.view.Y-fit.Y) < 1e-9
}

// constrain brings the view's scale and position within the limits: no smaller than when all of the projected sphere
// fits, no more than maxZoom times that, and no space beyond the edges of the map in a direction it is large enough to
// fill.
func constrain(view *render.View) {
	halfWidth, halfHeight := view.Projection.Extent()
	least := min(float64(view.Width)/(2*halfWidth), float64(view.Height)/(2*halfHeight))
	view.Scale = min(max(view.Scale, least), least*maxZoom)
	roomX := max(halfWidth-float64(view.Width)/(2*view.Scale), 0)
	roomY := max(halfHeight-float64(view.Height)/(2*view.Scale), 0)
	view.X = min(max(view.X, -roomX), roomX)
	view.Y = min(max(view.Y, -roomY), roomY)
}
