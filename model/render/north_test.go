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
)

// TestNorthAt checks which way a view has north lie: straight up on a flat map of the world that is zoomed out and at
// the middle of any other map as it starts, toward the north pole and away from the south pole at the middle of a globe
// however it is turned, in no direction at a pole, and toward the middle meridian to either side of it on a flat map of
// a continent and on one of the world that is zoomed in.
func TestNorthAt(t *testing.T) {
	const size = 500
	// turned returns a globe that faces somewhere at a latitude, turned so that north is not straight up there.
	turned := func(lat float64) render.View {
		view := render.Globe(sphere.FromLatLon(lat, 100), math.Pi/2, size)
		if globe, ok := view.Projection.(*render.Orthographic); ok {
			view.Projection = globe.Turned(sphere.FromLatLon(lat, 160), 0.5, 0.5)
		}
		return view
	}
	// The meridian through the middle of a globe is drawn straight, so north there is toward where the north pole is
	// drawn or, with that on the far side, away from where the south pole is.
	alongMeridian := func(view *render.View) float64 {
		if x, y, ok := view.Projection.Forward(sphere.Vec3{Z: 1}); ok {
			return math.Atan2(x, y)
		}
		x, y, _ := view.Projection.Forward(sphere.Vec3{Z: -1})
		return math.Atan2(-x, -y)
	}
	north, south := turned(50), turned(-50)
	for _, tc := range []struct {
		name string
		view render.View
		px   float64
		py   float64
		want render.North
		// leans is true if north is not to be straight up.
		leans bool
		// none is true if there is to be no telling.
		none bool
		up   bool
	}{
		{name: "flat world", view: render.Fit(render.Equirectangular{}, 800, 400), px: 100, py: 50, up: true},
		{name: "flat map zoomed out", view: render.Flat(0, 0, flatScale(800, 400, 2), 800, 400), px: 100, py: 50, up: true},
		{
			name: "middle of a flat map zoomed in",
			view: render.Flat(0.3, 0.8, flatScale(size, size, 0.3), size, size),
			px:   250,
			py:   250,
		},
		{name: "middle of a flat continent", view: render.Frame(sphere.FromLatLon(45, 20), 0.5, size), px: 250, py: 250},
		{name: "middle of a globe", view: render.Globe(sphere.FromLatLon(40, 100), math.Pi/2, size), px: 250, py: 250},
		{
			name:  "globe turned with the north pole in view",
			view:  north,
			px:    250,
			py:    250,
			want:  render.North{Angle: alongMeridian(&north)},
			leans: true,
		},
		{
			name:  "globe turned with the south pole in view",
			view:  south,
			px:    250,
			py:    250,
			want:  render.North{Angle: alongMeridian(&south)},
			leans: true,
		},
		{
			name: "north pole",
			view: render.Globe(sphere.FromLatLon(90, 0), math.Pi/2, size),
			px:   250,
			py:   250,
			want: render.North{Pole: 1},
		},
		{
			name: "south pole a pixel away",
			view: render.Globe(sphere.FromLatLon(-89.8, 70), math.Pi/2, size),
			px:   250,
			py:   250,
			want: render.North{Pole: -1},
		},
		{
			// A step north from here is onto the far side.
			name: "top of a globe that faces the south",
			view: render.Globe(sphere.FromLatLon(-40, 0), math.Pi/2, size),
			px:   250,
			py:   0,
		},
		{name: "off a globe", view: render.Globe(sphere.FromLatLon(40, 100), math.Pi/2, size), px: 5, py: 5, none: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			c.Equal(tc.up, render.NorthIsUp(tc.view.Projection))
			got, ok := tc.view.NorthAt(tc.px, tc.py)
			c.Equal(!tc.none, ok)
			c.Equal(tc.want.Pole, got.Pole)
			c.True(math.Abs(got.Angle-tc.want.Angle) < 1e-6, "north is %v clockwise of up, not %v", got.Angle, tc.want.Angle)
			c.Equal(tc.leans, math.Abs(tc.want.Angle) > 0.1, "the case is not what its name says")
		})
	}

	c := check.New(t)
	for name, view := range map[string]render.View{
		"a continent":               render.Frame(sphere.FromLatLon(45, 20), 0.5, size),
		"the flat map zoomed in":    render.Flat(0.3, 0.8, flatScale(size, size, 0.3), size, size),
		"the flat map between them": render.Flat(0.3, 0.8, flatScale(size, size, 0.8), size, size),
	} {
		east, ok := view.NorthAt(450, 250)
		c.True(ok, name)
		c.True(east.Angle < -0.01, "%s: north is %v clockwise of up to the east of the middle", name, east.Angle)
		west, ok := view.NorthAt(50, 250)
		c.True(ok, name)
		c.True(math.Abs(west.Angle+east.Angle) < 1e-9, "%s: north is %v clockwise of up to the west and %v to the east",
			name, west.Angle, east.Angle)
	}
}
