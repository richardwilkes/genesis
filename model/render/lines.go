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
	"github.com/richardwilkes/toolbox/v3/geom"
)

const (
	// capRun is how many steps of a line share a cap.
	capRun = 32
	// sightStep is how far apart, in pixels, the points around an image are that its sight goes by.
	sightStep = 16
)

// thinner leaves out of a line that runs straight from each of its points to the next the points that it can do
// without: those that it still passes within slack of when it runs straight from the point before them to the one
// after.
type thinner struct {
	// slack is how far, in pixels, the line may pass from a point that is left out of it.
	slack float32
	// from is the last point that the line was drawn to and, if held is true, end is the point that it has got to
	// since and far the square of how far apart the two are. Once bounded is true, a line that runs straight on from
	// the one passes within slack of every point left out since it if it runs between low and high.
	from    geom.Point
	end     geom.Point
	low     geom.Point
	high    geom.Point
	far     float32
	held    bool
	bounded bool
}

// start has the line start again at a point.
func (t *thinner) start(at geom.Point) {
	t.from = at
	t.held = false
}

// next carries the line on to a point, and returns the point that it is to be drawn to first, if there is one.
func (t *thinner) next(to geom.Point) (through geom.Point, ok bool) {
	dx, dy := to.X-t.from.X, to.Y-t.from.Y
	far := dx*dx + dy*dy
	// The line cannot run straight on to a point that is nearer than the one it has got to, or that lies to the side
	// of the ways that are left to it.
	if t.held && (far < t.far || t.bounded && (t.low.X*dy-t.low.Y*dx < 0 || dx*t.high.Y-dy*t.high.X < 0)) {
		through, ok = t.end, true
		t.from = t.end
		t.held = false
		dx, dy = to.X-t.from.X, to.Y-t.from.Y
		far = dx*dx + dy*dy
	}
	if !t.held {
		t.held = true
		t.bounded = false
	}
	t.end = to
	t.far = far
	if far <= t.slack*t.slack {
		return through, ok
	}
	// A line passes within slack of the point if it leaves the way to it by no more than the angle whose sine is
	// slack over how far off the point is.
	sine := t.slack / float32(math.Sqrt(float64(far)))
	cosine := float32(math.Sqrt(float64(1 - sine*sine)))
	low := geom.Point{X: dx*cosine + dy*sine, Y: dy*cosine - dx*sine}
	high := geom.Point{X: dx*cosine - dy*sine, Y: dy*cosine + dx*sine}
	if !t.bounded || t.low.X*low.Y-t.low.Y*low.X > 0 {
		t.low = low
	}
	if !t.bounded || high.X*t.high.Y-high.Y*t.high.X > 0 {
		t.high = high
	}
	t.bounded = true
	return through, ok
}

// rest returns the point that the line has got to but has yet to be drawn to, if there is one, for when the line ends
// there. It is to start again before it is carried on.
func (t *thinner) rest() (to geom.Point, ok bool) {
	if !t.held {
		return to, false
	}
	t.held = false
	return t.end, true
}

// capOf returns a cap that holds the points of a line from one index to another, which is all of the sphere if there
// are none or they lie all around it.
func capOf(first, last int, at func(i int) sphere.Vec3) sphere.Cap {
	var sum sphere.Vec3
	for i := first; i <= last; i++ {
		sum = sum.Add(at(i))
	}
	if sum.Length() < 1e-9 {
		return sphere.Cap{Center: sphere.Vec3{Z: 1}, Radius: math.Pi}
	}
	found := sphere.Cap{Center: sum.Normalize()}
	for i := first; i <= last; i++ {
		found.Radius = max(found.Radius, found.Center.AngleTo(at(i)))
	}
	return found
}

// capsOf returns a cap for each run of capRun steps along a line through count points, which holds the points that
// what is drawn for those steps lies between: the points of the run and the two before it.
func capsOf(count int, at func(i int) sphere.Vec3) []sphere.Cap {
	if count < 2 {
		return nil
	}
	last := count - 1
	caps := make([]sphere.Cap, last/capRun+1)
	for i := range caps {
		caps[i] = capOf(max(i*capRun-2, 0), min((i+1)*capRun, last), at)
	}
	return caps
}

// misses reports whether a line between points of the cap c is sure to stay out of another cap. Only a cap of less
// than half of the sphere holds all that lies between its points, so a greater one is not said to miss anything.
func misses(c, other *sphere.Cap) bool {
	reach := c.Radius + other.Radius
	return c.Radius < math.Pi/2 && reach < math.Pi && c.Center.Dot(other.Center) < math.Cos(reach)
}

// sight returns a cap that holds every point of the sphere that is shown in the image or within reach pixels of it,
// which is all of the sphere for an image that reaches the edge of what the projection shows.
func (s *spotter) sight(reach float32) sphere.Cap {
	if !s.sighted || s.seenReach != reach {
		s.seen, s.seenReach, s.sighted = s.look(reach), reach, true
	}
	return s.seen
}

// used returns the position nearest to one on the plane that the view's projection has a point for, if it is one that
// uses only a part of the plane that has a point everywhere.
func (s *spotter) used(x, y float64) (nearX, nearY float64) {
	if s.mixed == nil {
		return x, y
	}
	return min(max(x, -mixedHalfWidth), mixedHalfWidth), min(max(y, -mixedHalfHeight), mixedHalfHeight)
}

// look works out what sight returns. It goes by points around the edge of what the cap is to hold, the farthest of
// which from the middle of the image is where the cap ends, and allows twice as much as any two of them are apart for
// what lies between them.
func (s *spotter) look(reach float32) sphere.Cap {
	v := s.view
	all := sphere.Cap{Center: sphere.Vec3{Z: 1}, Radius: math.Pi}
	center, ok := v.Projection.Inverse(s.used(v.Plane(float64(v.Width)/2, float64(v.Height)/2)))
	if !ok {
		return all
	}
	left, top := -float64(reach), -float64(reach)
	right, bottom := float64(v.Width)+float64(reach), float64(v.Height)+float64(reach)
	corners := [...][2]float64{{left, top}, {right, top}, {right, bottom}, {left, bottom}, {left, top}}
	var radius, gap float64
	var before sphere.Vec3
	for i, from := range corners[:4] {
		to := corners[i+1]
		steps := int(math.Ceil(max(math.Abs(to[0]-from[0]), math.Abs(to[1]-from[1])) / sightStep))
		for k := range steps + 1 {
			along := float64(k) / float64(max(steps, 1))
			p, shown := v.Projection.Inverse(s.used(v.Plane(from[0]+(to[0]-from[0])*along, from[1]+(to[1]-from[1])*along)))
			if !shown {
				return all
			}
			radius = max(radius, center.AngleTo(p))
			if i != 0 || k != 0 {
				gap = max(gap, before.AngleTo(p))
			}
			before = p
		}
	}
	radius += 2 * gap
	if radius >= math.Pi {
		return all
	}
	return sphere.Cap{Center: center, Radius: radius}
}
