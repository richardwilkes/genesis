// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render_test

import (
	"math"
	"testing"

	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/geom"
)

// TestThinnerKeepsLineWithinSlack pins that a line drawn through the points that a thinner keeps starts and ends where
// the line it was given does and passes within the slack of every point of that line, and that it keeps no more points
// than it has to of a line that is straight or bends gently.
func TestThinnerKeepsLineWithinSlack(t *testing.T) {
	c := check.New(t)
	const slack = 0.125
	// run returns the points of the straight lines from each of the given points to the next, no further apart than
	// the given step.
	run := func(step float64, corners ...geom.Point) []geom.Point {
		points := []geom.Point{corners[0]}
		for i := 1; i < len(corners); i++ {
			from, to := corners[i-1], corners[i]
			steps := int(math.Ceil(math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)) / step))
			for k := 1; k <= steps; k++ {
				along := float32(k) / float32(steps)
				points = append(points, geom.NewPoint(from.X+(to.X-from.X)*along, from.Y+(to.Y-from.Y)*along))
			}
		}
		return points
	}
	wave := make([]geom.Point, 400)
	for i := range wave {
		x := 0.3 * float64(i)
		wave[i] = geom.NewPoint(float32(x), float32(20*math.Sin(x/40)))
	}
	for _, tc := range []struct {
		name   string
		points []geom.Point
		most   int
	}{
		{name: "a gentle wave", points: wave, most: len(wave) / 10},
		{name: "a corner", points: run(0.5, geom.NewPoint(0, 0), geom.NewPoint(50, 0), geom.NewPoint(50, 50)), most: 3},
		{name: "back on itself", points: run(1, geom.NewPoint(0, 0), geom.NewPoint(10, 0), geom.NewPoint(5, 0)), most: 3},
		{
			name:   "a step shorter than the slack before a corner",
			points: []geom.Point{geom.NewPoint(0, 0), geom.NewPoint(0.05, 0), geom.NewPoint(20, 0), geom.NewPoint(20, 20)},
			most:   3,
		},
	} {
		drawn := render.Thin(tc.points, slack)
		c.Equal(tc.points[0], drawn[0], "%s: where the line starts", tc.name)
		c.Equal(tc.points[len(tc.points)-1], drawn[len(drawn)-1], "%s: where the line ends", tc.name)
		c.True(len(drawn) <= tc.most, "%s: drawn through %d points of %d", tc.name, len(drawn), len(tc.points))
		for i, p := range tc.points {
			nearest := math.Inf(1)
			for k := 1; k < len(drawn); k++ {
				from, to := drawn[k-1], drawn[k]
				dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
				px, py := float64(p.X-from.X), float64(p.Y-from.Y)
				along := 0.0
				if length := dx*dx + dy*dy; length > 0 {
					along = min(max((px*dx+py*dy)/length, 0), 1)
				}
				nearest = min(nearest, math.Hypot(px-along*dx, py-along*dy))
			}
			if nearest > slack+1e-3 {
				t.Fatalf("%s: the line passes %g from point %d", tc.name, nearest, i)
			}
		}
	}
}

// TestCapsHoldTheirRuns pins that the cap of each run of the steps of a line holds the points of the run and the two
// before it.
func TestCapsHoldTheirRuns(t *testing.T) {
	c := check.New(t)
	points := make([]sphere.Vec3, 3*render.CapRun+5)
	for i := range points {
		points[i] = sphere.FromLatLon(10+0.02*float64(i), 20+0.01*float64(i)+0.05*math.Sin(float64(i)))
	}
	last := len(points) - 1
	caps := render.CapsOf(points)
	c.Equal(last/render.CapRun+1, len(caps))
	for i, one := range caps {
		for k := max(i*render.CapRun-2, 0); k <= min((i+1)*render.CapRun, last); k++ {
			c.True(one.Center.AngleTo(points[k]) <= one.Radius+1e-12, "the cap of run %d holds point %d", i, k)
		}
	}
}

// TestSightHoldsWhatIsShown pins that the sight of a view holds every point of the sphere that is shown in the image
// or within reach of it, and is all of the sphere only for a view that shows it all.
func TestSightHoldsWhatIsShown(t *testing.T) {
	c := check.New(t)
	const reach = 100
	// Toward the edge of a Lambert map, a distance on the plane is a greater one on the sphere.
	region := render.Frame(sphere.FromLatLon(30, 40), 0.3, 512)
	region.Y -= 1.5
	world := render.Fit(render.Equirectangular{}, 512, 256)
	part := world
	part.Scale *= 8
	part.X, part.Y = 1, 0.5
	globe := render.Globe(sphere.FromLatLon(-20, 100), math.Pi/2, 512)
	globe.Scale *= 4
	globe.X, globe.Y = 0.3, 0.2
	// The flat map has nothing to show this far beyond the image when it has only just left the equirectangular.
	flat := render.Flat(1, 0.5, flatScale(512, 256, 0.97), 512, 256)
	for _, tc := range []struct {
		view *render.View
		name string
		all  bool
	}{
		{name: "a region off the middle of its map", view: &region},
		{name: "part of the world", view: &part},
		{name: "part of a globe", view: &globe},
		{name: "part of the flat map", view: &flat},
		{name: "the world", view: &world, all: true},
	} {
		sight := render.Sight(tc.view, reach)
		c.Equal(tc.all, sight.Radius >= math.Pi, "%s: whether the sight is all of the sphere", tc.name)
		const steps = 24
		for row := range steps + 1 {
			for column := range steps + 1 {
				px := -reach + float64(column)*(float64(tc.view.Width)+2*reach)/steps
				py := -reach + float64(row)*(float64(tc.view.Height)+2*reach)/steps
				p, ok := tc.view.Projection.Inverse(tc.view.Plane(px, py))
				if ok && sight.Center.AngleTo(p) > sight.Radius {
					t.Fatalf("%s: the sight does not hold what is at %g, %g", tc.name, px, py)
				}
			}
		}
	}
}
