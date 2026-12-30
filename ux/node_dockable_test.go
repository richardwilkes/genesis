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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestNodeDockableFollowsItsWorld verifies what the tab for a continent does when its world is generated again.
func TestNodeDockableFollowsItsWorld(t *testing.T) {
	c := check.New(t)
	world := &WorldDockable{mapView: &MapView{}}
	generate := func(continents ...gen.Continent) {
		world.mapView.wanted.scene = render.NewScene(&gen.Map{Continents: continents})
	}
	first := gen.Continent{ID: "c1", Name: "Ard", Center: sphere.FromLatLon(10, 20), Radius: 0.5}
	second := gen.Continent{ID: "c2", Name: "Bel", Center: sphere.FromLatLon(-30, 60), Radius: 0.3}
	generate(first, second)
	d := &NodeDockable{
		world:   world,
		path:    "c2",
		mapView: NewMapView(&MapFrames{Flat: render.Fit(render.Equirectangular{}, 2, 1)}, false, style.Biome, 0),
	}
	center := func() sphere.Vec3 {
		view := d.mapView.View()
		p, ok := view.Projection.Inverse(view.Plane(0.5, 0.5))
		c.True(ok)
		return p
	}
	c.True(d.update())
	c.Equal("Bel", d.Title())
	c.True(center().Sub(second.Center).Length() < 1e-9)

	// One that has not moved stays as the user left it.
	d.mapView.Zoom(2)
	zoomed := d.mapView.View()
	second.Name = "Cor"
	generate(first, second)
	c.True(d.update())
	c.Equal("Cor", d.Title())
	c.Equal(world.mapView.Map(), d.mapView.Map())
	c.Equal(zoomed, d.mapView.View())

	second.Center = sphere.FromLatLon(50, -60)
	generate(first, second)
	c.True(d.update())
	c.True(center().Sub(second.Center).Length() < 1e-9)

	generate(first)
	c.False(d.update())
}
