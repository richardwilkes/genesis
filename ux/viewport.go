// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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
	"slices"

	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// finestApart is how many points apart, at the most, a view shows the finest cells that its map has to show, which
	// is as far in as it can be zoomed.
	finestApart = 8
	// revealMargin is how much wider than a part of the map the view is made when it is made smaller to show it, and
	// revealPoints how many points around the part's edge stand for it.
	revealMargin = 1.08
	revealPoints = 16
	// revealSteps is the most times the flat map of a world is made smaller to show a part of it, which it may have
	// to be more than once, since it is drawn another way as it shows more.
	revealSteps = 32
	// revealSlack is how much less than revealMargin of room ends that.
	revealSlack = 1e-3
	// putSteps is the most steps taken toward the middle that has the flat map of a world show a point where it is
	// wanted, putNudge how far the middle is moved to find how the point moves with it, in radians, and putStride the
	// longest of the steps.
	putSteps  = 24
	putNudge  = 1e-6
	putStride = 0.5
	// putNear is how near to where it is wanted the point has to be shown for the steps to end, in radians, and
	// putShort how short a step ends them.
	putNear  = 1e-11
	putShort = 1e-13
	// putGain is the least part of how far off the point is that a step has to bring it nearer by. A step that gains
	// less is one along which the point only turns about where it is wanted.
	putGain = 1e-9
	// putStretch is how far a point is taken at a time to where it is wanted, as a part of the shorter side of the
	// panel, and putStretches the most times that is done.
	putStretch   = 0.125
	putStretches = 64
)

// viewport works out which part of a map's projection a panel shows as it is dragged, zoomed and resized. Dragging
// turns a globe, which always stays in the middle of the panel, and moves any other map. The flat map of a world is
// drawn about the middle of what is shown of it, so moving it changes its projection, as turning a globe does.
// Positions within the panel are in device pixels.
type viewport struct {
	// view is what the panel shows.
	view render.View
	// frame is the part of the projection to show when zoomed to fit.
	frame render.View
	// turning is the globe as it was when it was grabbed, or nil if what was grabbed was not a globe.
	turning *render.Orthographic
	// grabbed is the point of the sphere that was grabbed, if it was a globe, or if held is true, which it is for the
	// flat map of a world that was grabbed where it shows a point.
	grabbed sphere.Vec3
	held    bool
	// grabX and grabY are the position on the projection's plane that was grabbed.
	grabX float64
	grabY float64
	// density is the number of device pixels to a point.
	density float64
	// cells is the angle, in radians, between the middles of the finest cells that the map has to show.
	cells float64
	// fitted is true while the panel shows the frame, which it then goes on doing when resized.
	fitted bool
}

// newViewport returns a viewport that shows a frame of a map whose finest cells are the given angle apart, in radians.
func newViewport(frame *render.View, cells float64) viewport {
	return viewport{
		view:    render.View{Projection: frame.Projection, Width: 1, Height: 1},
		frame:   *frame,
		density: 1,
		cells:   cells,
		fitted:  true,
	}
}

// setCells sets the angle, in radians, between the middles of the finest cells that the map has to show.
func (v *viewport) setCells(cells float64) {
	if v.cells != cells {
		v.cells = cells
		v.constrain()
	}
}

// most returns the largest scale that the view may have, which is the one at which the middle of the panel shows the
// finest cells of the map finestApart points apart. A map is true to scale there, but for the flat map of a world
// that is zoomed far out.
func (v *viewport) most() float64 {
	return finestApart * v.density / v.cells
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
	v.show(v.fitView())
	v.fitted = true
}

func (v *viewport) fitView() render.View {
	view := v.frame
	view.Scale *= min(float64(v.view.Width)/float64(v.frame.Width), float64(v.view.Height)/float64(v.frame.Height))
	view.Width = v.view.Width
	view.Height = v.view.Height
	constrain(&view, v.most())
	return view
}

// show has the panel show a view. It keeps the projection that it has if the view's is the same as that one, so that
// a view which shows what the last one did is equal to it.
func (v *viewport) show(view render.View) {
	if sameProjection(view.Projection, v.view.Projection) {
		view.Projection = v.view.Projection
	}
	v.view = view
}

// zoom enlarges the map by the factor, keeping what is at the position in the panel where it is, as far as the limits
// on panning allow. A globe stays in the middle of the panel instead.
func (v *viewport) zoom(factor, px, py float64) {
	x, y := v.view.Plane(px, py)
	p, shown := v.view.Projection.Inverse(x, y)
	v.view.Scale *= factor
	v.constrain()
	switch {
	case isGlobe(v.view.Projection):
	case !follows(v.view.Projection):
		v.hold(x, y, px, py)
	case shown:
		v.put(p, px, py)
	}
}

// grab notes what is shown at a position in the panel, for drag to move.
func (v *viewport) grab(px, py float64) {
	v.grabX, v.grabY = v.view.Plane(px, py)
	v.turning = nil
	v.held = false
	if globe, ok := v.view.Projection.(*render.Orthographic); ok {
		v.turning = globe
		v.grabbed = globe.At(v.grabX, v.grabY)
	} else if follows(v.view.Projection) {
		v.grabbed, v.held = v.view.Projection.Inverse(v.grabX, v.grabY)
	}
}

// drag puts what was grabbed at a position in the panel, or as near to it as can be, by turning a globe or moving any
// other map. Where a globe ends up depends only on the position, not on the way there.
func (v *viewport) drag(px, py float64) {
	switch {
	case v.turning != nil && isGlobe(v.view.Projection):
		x, y := v.view.Plane(px, py)
		v.view.Projection = v.turning.Turned(v.grabbed, x, y)
		v.constrain()
	case isGlobe(v.view.Projection):
	case !follows(v.view.Projection):
		v.hold(v.grabX, v.grabY, px, py)
	case v.held:
		v.put(v.grabbed, px, py)
	}
}

// put moves the flat map of a world to show the point p of the unit sphere at a position in the panel, or as near to
// it as the limits on moving the map allow.
func (v *viewport) put(p sphere.Vec3, px, py float64) {
	mixed, ok := v.view.Projection.(*render.Mixed)
	if !ok {
		return
	}
	if mixed.Share() == 0 {
		// The equirectangular moves as one with its middle.
		lon, lat := mixed.About()
		x, y, _ := mixed.Forward(p)
		wantX, wantY := v.view.Plane(px, py)
		v.show(render.Flat(lon+x-wantX, lat+y-wantY, v.view.Scale, v.view.Width, v.view.Height))
		v.constrain()
		return
	}
	// A point is held at the edge of the panel when it is dragged out of it, past which the map may show nothing.
	px = min(max(px, 0), float64(v.view.Width))
	py = min(max(py, 0), float64(v.view.Height))
	// The steps that find the middle can end short of one that is far off, so a point that is shown is taken a long
	// way a stretch at a time.
	stretches := 1
	fromX, fromY := px, py
	if x, y, shown := mixed.Forward(p); shown {
		fromX, fromY = v.view.Pixel(x, y)
		stretch := putStretch * float64(min(v.view.Width, v.view.Height))
		stretches = min(max(int(math.Ceil(math.Hypot(px-fromX, py-fromY)/stretch)), 1), putStretches)
	}
	for i := 1; i <= stretches; i++ {
		along := float64(i) / float64(stretches)
		v.putNear(p, fromX+(px-fromX)*along, fromY+(py-fromY)*along)
	}
	v.constrain()
}

// putNear does what put does for the flat map of a world that has left the equirectangular, which is drawn about its
// middle. The middle that shows the point at the position is found by steps: each goes by how the point shown there
// moves with the middle, and is halved while it does not bring that point nearer to p.
func (v *viewport) putNear(p sphere.Vec3, px, py float64) {
	// try returns the view about a middle, where that is once it is within the limits, and how far from p the point
	// is that the view shows at the position.
	try := func(lon, lat float64) (view render.View, gotLon, gotLat float64, q sphere.Vec3, miss float64) {
		view = render.Flat(lon, lat, v.view.Scale, v.view.Width, v.view.Height)
		if mixed, ok := view.Projection.(*render.Mixed); ok {
			gotLon, gotLat = mixed.About()
		}
		miss = math.Inf(1)
		if at, ok := view.Projection.Inverse(view.Plane(px, py)); ok {
			q = at
			off := p.Sub(q)
			miss = off.Dot(off)
		}
		return view, gotLon, gotLat, q, miss
	}
	// slope returns how the point shown at the position moves with the middle along one of its two directions, going
	// by a nudge either way, and which of the two ways the limits leave the middle any room to move.
	slope := func(lon, lat, alongLon, alongLat float64, q sphere.Vec3) (by sphere.Vec3, forth, back bool) {
		for i, nudge := range [...]float64{putNudge, -putNudge} {
			_, gotLon, gotLat, at, miss := try(lon+alongLon*nudge, lat+alongLat*nudge)
			went := alongLon*math.Remainder(gotLon-lon, 2*math.Pi) + alongLat*(gotLat-lat)
			if math.IsInf(miss, 1) || math.Abs(went) < putShort {
				continue
			}
			if !forth {
				by = at.Sub(q).Scale(1 / went)
			}
			forth, back = forth || i == 0, back || i == 1
		}
		return by, forth, back
	}
	mixed, ok := v.view.Projection.(*render.Mixed)
	if !ok {
		return
	}
	lon, lat := mixed.About()
	best, lon, lat, q, miss := try(lon, lat)
	var stepLon, stepLat float64
	for range putSteps {
		if stepLon != 0 || stepLat != 0 {
			view, gotLon, gotLat, at, got := try(lon+stepLon, lat+stepLat)
			if got >= miss*(1-putGain) {
				stepLon /= 2
				stepLat /= 2
				if math.Hypot(stepLon, stepLat) < putShort {
					break
				}
				continue
			}
			best, lon, lat, q, miss = view, gotLon, gotLat, at, got
		}
		if miss < putNear*putNear {
			break
		}
		byLon, lonForth, lonBack := slope(lon, lat, 1, 0, q)
		byLat, latForth, latBack := slope(lon, lat, 0, 1, q)
		off := p.Sub(q)
		for {
			stepLon, stepLat = putStep(byLon, byLat, off)
			// A middle that the limits hold back the way a step would take it is left where it is along that
			// direction, and the step is the one that does best along the other.
			heldLon := stepLon > 0 && !lonForth || stepLon < 0 && !lonBack
			heldLat := stepLat > 0 && !latForth || stepLat < 0 && !latBack
			if !heldLon && !heldLat {
				break
			}
			if heldLon {
				byLon = sphere.Vec3{}
			}
			if heldLat {
				byLat = sphere.Vec3{}
			}
		}
		long := math.Hypot(stepLon, stepLat)
		if long < putShort {
			break
		}
		if long > putStride {
			stepLon *= putStride / long
			stepLat *= putStride / long
		}
	}
	if !math.IsInf(miss, 1) {
		v.show(best)
	}
}

// upright turns a globe about the point of it that faces the viewer until north is straight up there. It returns true
// if that turned the globe, which it does not if a pole faces the viewer.
func (v *viewport) upright() bool {
	globe, ok := v.view.Projection.(*render.Orthographic)
	if !ok {
		return false
	}
	north, ok := v.view.NorthAt(float64(v.view.Width)/2, float64(v.view.Height)/2)
	if !ok || north.Pole != 0 || math.Abs(north.Angle) < 1e-9 {
		return false
	}
	v.view.Projection = render.NewOrthographic(globe.At(0, 0))
	v.constrain()
	return true
}

// hold pans the map to put the position (x, y) of the projection's plane at a position in the panel, or as near to it
// as the limits on panning allow.
func (v *viewport) hold(x, y, px, py float64) {
	atX, atY := v.view.Plane(px, py)
	v.view.X += x - atX
	v.view.Y += y - atY
	v.constrain()
}

// reveal brings the part of the sphere within an angle, in radians, of a point of it into the panel, unless all of it
// is there already. A globe is turned to face the point, and any other map is moved to put the point in the middle, as
// far as the limits on panning allow. The map is made smaller if the part would not otherwise fit, and never larger.
// It returns true if what the panel shows has changed.
func (v *viewport) reveal(center sphere.Vec3, radius float64) bool {
	points := around(center, radius)
	if !slices.ContainsFunc(points, func(p sphere.Vec3) bool { return !v.shows(p) }) {
		return false
	}
	return v.bring(points, radius, false)
}

// frameOn shows the part of the sphere within an angle, in radians, of a point of it as large as the panel has room
// for, with a little to spare, as far as the map may be zoomed in. A globe is turned to face the point, and any other
// map is moved to put the point in the middle, as far as the limits on panning allow. It returns true if what the
// panel shows has changed.
func (v *viewport) frameOn(center sphere.Vec3, radius float64) bool {
	return v.bring(around(center, radius), radius, true)
}

// around returns a point of the sphere and, after it, revealPoints points at an angle from it, in radians, which stand
// for the part of the sphere within that angle of it. There are none of those if the angle is 0.
func around(center sphere.Vec3, radius float64) []sphere.Vec3 {
	points := make([]sphere.Vec3, 1, 1+revealPoints)
	points[0] = center
	if radius > 0 {
		east, north := sphere.Tangent(center)
		middle := center.Scale(math.Cos(radius))
		for i := range revealPoints {
			angle := 2 * math.Pi * float64(i) / revealPoints
			toward := east.Scale(math.Cos(angle)).Add(north.Scale(math.Sin(angle)))
			points = append(points, middle.Add(toward.Scale(math.Sin(radius))))
		}
	}
	return points
}

// bring puts the first of what around returned for a part of the sphere in the middle of the panel, and makes the map
// small enough to show the rest of them with room to spare. If larger is true, the map is first made as large as that
// allows. It returns true if what the panel shows has changed.
func (v *viewport) bring(points []sphere.Vec3, radius float64, larger bool) bool {
	before := v.view
	center := points[0]
	if follows(v.view.Projection) {
		if larger {
			v.view.Scale = v.most()
		}
		v.frameFlat(points)
		return v.view != before
	}
	fit := math.Inf(1)
	if globe, turns := v.view.Projection.(*render.Orthographic); turns {
		v.view.Projection = globe.Turned(center, 0, 0)
		if reach := math.Sin(min(radius, math.Pi/2)); reach > 0 {
			fit = float64(min(v.view.Width, v.view.Height)) / (2 * reach)
		}
	} else {
		x, y, ok := v.view.Projection.Forward(center)
		if !ok {
			return false
		}
		v.view.X, v.view.Y = x, y
		for _, p := range points[1:] {
			if px, py, shown := v.view.Projection.Forward(p); shown {
				fit = min(fit, float64(v.view.Width)/(2*math.Abs(px-x)), float64(v.view.Height)/(2*math.Abs(py-y)))
			}
		}
	}
	if fit /= revealMargin; larger {
		v.view.Scale = fit
	} else {
		v.view.Scale = min(v.view.Scale, fit)
	}
	v.constrain()
	return v.view != before
}

// putStep returns the step of the middle that would show a point off further along, were the point shown to go on
// moving with the middle as byLon and byLat have it. A direction that it does not move with is left out of the step.
func putStep(byLon, byLat, off sphere.Vec3) (stepLon, stepLat float64) {
	lonLon, lonLat, latLat := byLon.Dot(byLon), byLon.Dot(byLat), byLat.Dot(byLat)
	switch det := lonLon*latLat - lonLat*lonLat; {
	case det > 1e-12*lonLon*latLat:
		stepLon = (latLat*byLon.Dot(off) - lonLat*byLat.Dot(off)) / det
		stepLat = (lonLon*byLat.Dot(off) - lonLat*byLon.Dot(off)) / det
	case lonLon >= latLat && lonLon > 0:
		stepLon = byLon.Dot(off) / lonLon
	case latLat > 0:
		stepLat = byLat.Dot(off) / latLat
	}
	return stepLon, stepLat
}

// frameFlat moves the flat map of a world to put the first of the given points of the unit sphere in the middle of the
// panel, as far as the limits on moving the map allow, and makes the map smaller until the panel shows them all with
// room to spare, if it does not as it is.
func (v *viewport) frameFlat(points []sphere.Vec3) {
	lat, lon := points[0].LatLon()
	lat *= math.Pi / 180
	lon *= math.Pi / 180
	halfWidth, halfHeight := float64(v.view.Width)/2, float64(v.view.Height)/2
	scale := v.view.Scale
	for range revealSteps {
		view := render.Flat(lon, lat, scale, v.view.Width, v.view.Height)
		// How many times too wide or too high for the panel the points are spread, at the least.
		spread := 0.0
		for _, p := range points {
			over := math.Inf(1)
			if x, y, ok := view.Projection.Forward(p); ok {
				px, py := view.Pixel(x, y)
				over = max(math.Abs(px-halfWidth)/halfWidth, math.Abs(py-halfHeight)/halfHeight)
			}
			spread = max(spread, over)
		}
		v.show(view)
		v.constrain()
		if spread*revealMargin <= 1+revealSlack || v.view.Scale > scale {
			// They are all in the panel with room to spare, or the map is as small as it gets, which shows all of it.
			break
		}
		// A point that the map cannot show as it is drawn now is one that it may once it is smaller.
		scale /= min(spread, 2) * revealMargin
	}
}

// shows reports whether a point of the sphere is within the panel.
func (v *viewport) shows(p sphere.Vec3) bool {
	x, y, ok := v.view.Projection.Forward(p)
	if !ok {
		return false
	}
	px, py := v.view.Pixel(x, y)
	return px >= 0 && py >= 0 && px <= float64(v.view.Width) && py <= float64(v.view.Height)
}

func (v *viewport) constrain() {
	view := v.view
	constrain(&view, v.most())
	v.show(view)
	// Rounding can leave a map zoomed all the way out a hair away from fitting.
	fit := v.fitView()
	v.fitted = math.Abs(v.view.Scale/fit.Scale-1) < 1e-9 && math.Abs(v.view.X-fit.X) < 1e-9 &&
		math.Abs(v.view.Y-fit.Y) < 1e-9 && sameProjection(v.view.Projection, fit.Projection)
}

func isGlobe(projection render.Projection) bool {
	_, ok := projection.(*render.Orthographic)
	return ok
}

// follows reports whether a projection is that of the flat map of a world, which is drawn about the middle of what is
// shown of it.
func follows(projection render.Projection) bool {
	_, ok := projection.(*render.Mixed)
	return ok
}

// sameProjection reports whether two projections put every point of the sphere in the same place.
func sameProjection(a, b render.Projection) bool {
	if a == b {
		return true
	}
	one, ok := a.(*render.Mixed)
	other, also := b.(*render.Mixed)
	if !ok || !also {
		return false
	}
	lon, lat := one.About()
	otherLon, otherLat := other.About()
	return lon == otherLon && lat == otherLat && one.Share() == other.Share()
}

// constrain brings the view's scale and position within the limits: no smaller than when all of the projected sphere
// fits, no larger than most unless that is smaller still, and no space beyond the edges of the map in a direction it
// is large enough to fill. The flat map of a world is drawn as its scale has it, and can be moved as far as that
// allows.
func constrain(view *render.View, most float64) {
	if mixed, ok := view.Projection.(*render.Mixed); ok {
		halfWidth, halfHeight := render.Equirectangular{}.Extent()
		least := min(float64(view.Width)/(2*halfWidth), float64(view.Height)/(2*halfHeight))
		lon, lat := mixed.About()
		density := view.Density
		*view = render.Flat(lon, lat, min(max(view.Scale, least), max(most, least)), view.Width, view.Height)
		view.Density = density
		return
	}
	halfWidth, halfHeight := view.Projection.Extent()
	least := min(float64(view.Width)/(2*halfWidth), float64(view.Height)/(2*halfHeight))
	view.Scale = min(max(view.Scale, least), max(most, least))
	roomX := max(halfWidth-float64(view.Width)/(2*view.Scale), 0)
	roomY := max(halfHeight-float64(view.Height)/(2*view.Scale), 0)
	view.X = min(max(view.X, -roomX), roomX)
	view.Y = min(max(view.Y, -roomY), roomY)
}
