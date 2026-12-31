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
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestNodeDockableFollowsItsWorld verifies what the tab for a continent does when its world is generated again.
func TestNodeDockableFollowsItsWorld(t *testing.T) {
	c := check.New(t)
	world := &WorldDockable{spec: spec.New("world", gen.Version), mapView: &MapView{}}
	generate := func(continents ...gen.Continent) {
		world.mapView.wanted.scene = render.NewScene(&gen.Map{Continents: continents})
	}
	first := gen.Continent{ID: "c1", Name: "Ard", Extent: sphere.Cap{Center: sphere.FromLatLon(10, 20), Radius: 0.5}}
	second := gen.Continent{ID: "c2", Name: "Bel", Extent: sphere.Cap{Center: sphere.FromLatLon(-30, 60), Radius: 0.3}}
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
	c.True(center().Sub(second.Extent.Center).Length() < 1e-9)

	// One that has not moved stays as the user left it.
	d.mapView.Zoom(2)
	zoomed := d.mapView.View()
	second.Name = "Cor"
	generate(first, second)
	c.True(d.update())
	c.Equal("Cor", d.Title())
	c.Equal(world.mapView.Map(), d.mapView.Map())
	c.Equal(zoomed, d.mapView.View())

	second.Extent.Center = sphere.FromLatLon(50, -60)
	generate(first, second)
	c.True(d.update())
	c.True(center().Sub(second.Extent.Center).Length() < 1e-9)

	generate(first)
	c.False(d.update())
}

// TestNeighborsInView verifies which of the nodes beside a tab's own its view has room to show the map of.
func TestNeighborsInView(t *testing.T) {
	here := sphere.FromLatLon(0, 0)
	there := sphere.FromLatLon(0, 40)
	island := sphere.Cap{Center: sphere.FromLatLon(0, 20), Radius: 0.01}
	continent := &gen.Map{Regions: []gen.Region{
		{ID: "r1", Center: here, Radius: 0.1},
		{ID: "r2", Center: there, Radius: 0.1, Islands: []sphere.Cap{island}},
	}}
	d := &NodeDockable{
		path:    "c1/r1",
		mapView: NewMapView(&MapFrames{Flat: render.Frame(here, 0.1, 1024)}, false, style.Biome, 0),
	}
	d.mapView.SetMap(&gen.Map{Path: d.path, Parent: continent})
	d.mapView.SetNeighbors(true)
	d.mapView.port.resize(800, 800, 1)
	for _, tc := range []struct {
		name string
		// center and radius are the part of the sphere that the view is framed on.
		center sphere.Vec3
		radius float64
		want   []spec.Path
	}{
		{name: "its own node alone", center: here, radius: 0.1},
		{name: "the mainland of the node beside it", center: there, radius: 0.1, want: []spec.Path{"c1/r2"}},
		{name: "an island of the node beside it", center: island.Center, radius: 0.02, want: []spec.Path{"c1/r2"}},
		{name: "an island too small to make anything of", center: island.Center, radius: 0.19},
		{name: "the sea beside an island", center: sphere.FromLatLon(3, 20), radius: 0.02},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d.mapView.SetFrames(&MapFrames{Flat: render.Frame(tc.center, tc.radius, 1024)})
			got := d.inView()
			check.New(t).True(slices.Equal(tc.want, got), "the view has room for %v", got)
		})
	}
}
