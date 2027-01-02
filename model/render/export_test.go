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
	"slices"
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
)

// This file gives the tests in package render_test access to what only they have a use for.

// CapRun is how many steps of a line share a cap.
const CapRun = capRun

// FlatWide and FlatHigh are how much of the world a view of the flat map shows, in radians, when the map starts to
// leave the equirectangular, and FlatTo the share of them at which it has become Lambert's.
const (
	FlatWide = flatWide
	FlatHigh = flatHigh
	FlatTo   = flatTo
)

// Thin returns the points that a thinner with the given slack draws a line through the given ones to.
func Thin(points []geom.Point, slack float32) []geom.Point {
	t := thinner{slack: slack}
	t.start(points[0])
	drawn := []geom.Point{points[0]}
	for _, p := range points[1:] {
		if through, ok := t.next(p); ok {
			drawn = append(drawn, through)
		}
	}
	if to, ok := t.rest(); ok {
		drawn = append(drawn, to)
	}
	return drawn
}

// ForwardNear returns where a projection between the equirectangular and Lambert's has the point p of the unit sphere
// fall, found from the given position on the plane as a spotter finds it from the last spot, to within the given
// number of radians.
func ForwardNear(m *Mixed, p sphere.Vec3, fromX, fromY, within float64) (x, y float64, ok bool) {
	from, ok := m.land(m.share, fromX, fromY)
	if !ok {
		return 0, 0, false
	}
	to, ok := m.forwardNear(p, &from, within)
	return to.x, to.y, ok
}

// Charted returns where the chart of a projection between the equirectangular and Lambert's has the point p of the
// unit sphere fall, and whether it shows it. known is false if the chart may be further from where the point falls
// than within, in radians.
func Charted(m *Mixed, p sphere.Vec3, within float64) (x, y float64, shown, known bool) {
	return m.charted(p, float32(within))
}

// CapsOf returns the cap of each run of the steps of a line through the given points.
func CapsOf(points []sphere.Vec3) []sphere.Cap {
	return capsOf(len(points), func(i int) sphere.Vec3 { return points[i] })
}

// SceneFromFar returns the scene that the render run mode draws a view of a map from when it is asked to draw as the
// tab of a world does.
var SceneFromFar = sceneFromFar

// Sight returns a cap that holds what a view shows and what is within reach pixels of that.
func Sight(view *View, reach float32) sphere.Cap {
	spots := newSpotter(view)
	return spots.sight(reach)
}

// Apart starts each of the given jobs on a goroutine of its own, and returns a function that waits for what they
// return.
func Apart(jobs []func() int) func() []int {
	return apart(jobs)
}

// Joined returns one path for each index that any of the given parts has a path at.
var Joined = joined

// Taken returns which of the given rectangles are taken in turn as claims on an image of the given size, by squares of
// the given side.
func Taken(width, height int, step float32, boxes ...geom.Rect) []bool {
	c := newClaims(width, height, step)
	taken := make([]bool, len(boxes))
	for i, box := range boxes {
		taken[i] = c.take(box)
	}
	return taken
}

// Spaced returns which of the given circles, each the place of its middle and then its radius, are added in turn to
// those that keep a space between them on an image of the given size, with claims by squares of the given side.
func Spaced(width, height int, step, space float32, circles [][3]float32) []bool {
	s := spaced{taken: newClaims(width, height, step), space: space}
	added := make([]bool, len(circles))
	for i, one := range circles {
		added[i] = s.add(geom.NewPoint(one[0], one[1]), one[2])
	}
	return added
}

// TraceBorders returns the lines along which the regions of a continent's map meet.
var TraceBorders = traceBorders

// RoadLines returns the lines that a map's roads are drawn along.
var RoadLines = roadLines

// Kept returns the parts of a stretch of a highway on one of a scene's maps that are drawn from that map.
func Kept(s *Scene, m *gen.Map, stretch *gen.Road) [][]sphere.Vec3 {
	return s.kept(slices.Index(s.maps, m), stretch, slices.Sorted(slices.Values(m.Parent.Roads[stretch.Parent].Cells)))
}

// ShowsTriangle returns a function that reports whether one of the triangles of one of a scene's maps is drawn from
// that map.
func ShowsTriangle(s *Scene, m *gen.Map) func(tri int32) bool {
	return s.showsTriangle(slices.Index(s.maps, m))
}

// Hillshade returns how brightly each cell of a map is lit.
var Hillshade = hillshade

// StageTimes returns how long each stage took, given the progress reported at the end of each second.
func StageTimes(reports [][2]string) map[string]time.Duration {
	var now time.Time
	timer := stageTimer{started: now}
	for _, report := range reports {
		now = now.Add(time.Second)
		timer.note(spec.Path(report[0]), report[1], now)
	}
	times := make(map[string]time.Duration, len(timer.stages))
	for _, one := range timer.stages {
		times[one.stage] = one.took
	}
	return times
}

// RegionsApart is how many points apart a view shows the cells of a continent's map when it calls for the maps of the
// continent's regions.
const RegionsApart = regionsApart

// TownScale and VillageScale are the most kilometers to a point that a view may have and still mark towns and draw
// roads, and mark villages and draw tracks. AllApart is how many points apart a view shows the cells of a region's map
// when it marks all of them whatever its scale.
const (
	TownScale    = townScale
	VillageScale = villageScale
	AllApart     = allApart
)

// Ink draws a path with a paint that strokes it as the overlays draw their lines: from what is worked out of the path
// beforehand, which for a line that the canvas fills the outline of is that outline.
func Ink(canvas *unison.Canvas, view *View, path *unison.Path, paint *unison.Paint) {
	ink(canvas, inkable(view, path, paint), paint)
}
