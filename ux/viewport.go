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
	"github.com/richardwilkes/genesis/model/sphere"
)

// maxZoom is how much larger than when all of it fits a map can be shown.
const maxZoom = 64

// viewport works out which part of a map's projection a panel shows as it is dragged, zoomed and resized. Dragging
// turns a globe, which always stays in the middle of the panel, and moves any other map. Positions within the panel are
// in device pixels.
type viewport struct {
	// view is what the panel shows.
	view render.View
	// frame is the part of the projection to show when zoomed to fit.
	frame render.View
	// turning is the globe as it was when it was grabbed, or nil if what was grabbed was not a globe.
	turning *render.Orthographic
	// grabbed is the point of the sphere that was grabbed, if it was a globe.
	grabbed sphere.Vec3
	// grabX and grabY are the position on the projection's plane that was grabbed.
	grabX float64
	grabY float64
	// density is the number of device pixels to a point.
	density float64
	// fitted is true while the panel shows the frame, which it then goes on doing when resized.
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
// on panning allow. A globe stays in the middle of the panel instead.
func (v *viewport) zoom(factor, px, py float64) {
	x, y := v.view.Plane(px, py)
	v.view.Scale *= factor
	constrain(&v.view)
	if isGlobe(v.view.Projection) {
		v.constrain()
		return
	}
	v.hold(x, y, px, py)
}

// grab notes what is shown at a position in the panel, for drag to move.
func (v *viewport) grab(px, py float64) {
	v.grabX, v.grabY = v.view.Plane(px, py)
	v.turning = nil
	if globe, ok := v.view.Projection.(*render.Orthographic); ok {
		v.turning = globe
		v.grabbed = globe.At(v.grabX, v.grabY)
	}
}

// drag puts what was grabbed at a position in the panel, or as near to it as can be, by turning a globe or moving any
// other map. Where a globe ends up depends only on the position, not on the way there.
func (v *viewport) drag(px, py float64) {
	if !isGlobe(v.view.Projection) {
		v.hold(v.grabX, v.grabY, px, py)
		return
	}
	if v.turning != nil {
		x, y := v.view.Plane(px, py)
		v.view.Projection = v.turning.Turned(v.grabbed, x, y)
		v.constrain()
	}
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
		math.Abs(v.view.Y-fit.Y) < 1e-9 && v.view.Projection == fit.Projection
}

func isGlobe(projection render.Projection) bool {
	_, ok := projection.(*render.Orthographic)
	return ok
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
