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

	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestLegend checks the legend that a view gives: the longest round distance that fits, in kilometers or in miles by
// the system of units, and in meters or feet for less than one of those, going by how far it is across a pixel at the
// middle of the view and not up it, and none where the view shows nothing at its middle.
func TestLegend(t *testing.T) {
	const (
		radius = 6371.0
		most   = 120.0
		// worldPixel is how many kilometers a pixel of the map of the world is across at the equator, and nearPixel
		// the same for a map that is zoomed far in.
		worldPixel = radius * 2 * math.Pi / 2048
		nearPixel  = 0.005
	)
	world := render.Fit(render.Equirectangular{}, 2048, 1024)
	north := world
	north.Y = math.Pi / 3 // Where a degree of longitude is half as far across
	near := render.Frame(sphere.FromLatLon(45, 20), 0.1, 500)
	near.Scale = radius / nearPixel
	off := render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 500)
	off.X = 2
	for _, tc := range []struct {
		name   string
		view   render.View
		system units.System
		text   string
		// km is the distance that the legend is to stand for, and pixel how far across a pixel is where it is taken.
		km    float64
		pixel float64
		none  bool
	}{
		{name: "kilometers", view: world, text: "2,000 km", km: 2000, pixel: worldPixel},
		{
			name:   "miles",
			view:   world,
			system: units.USCustomary,
			text:   "1,000 mi",
			km:     1000 * units.KMPerMile,
			pixel:  worldPixel,
		},
		{name: "away from the equator", view: north, text: "1,000 km", km: 1000, pixel: worldPixel / 2},
		{name: "meters", view: near, text: "500 m", km: 0.5, pixel: nearPixel},
		{
			name:   "feet",
			view:   near,
			system: units.USCustomary,
			text:   "1,000 ft",
			km:     units.MetersPerFoot,
			pixel:  nearPixel,
		},
		{name: "nothing at the middle", view: off, none: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			legend, ok := tc.view.Legend(radius, most, tc.system)
			c.Equal(!tc.none, ok)
			if ok {
				c.Equal(tc.text, legend.Text)
				want := tc.km / tc.pixel
				c.True(math.Abs(legend.Length-want) < 1e-5*want, "%v is not %v pixels long", legend.Length, want)
			}
		})
	}
}
