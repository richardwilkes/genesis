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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestDraggedMapIsPicturedWhole pins that the picture wanted of a map while it is dragged has every pixel that the
// panel shows, whether that moves a flat map or turns a globe.
func TestDraggedMapIsPicturedWhole(t *testing.T) {
	c := check.New(t)
	for _, globe := range []bool{true, false} {
		v := NewMapView(&MapFrames{
			Flat:  render.Fit(render.Equirectangular{}, 2048, 1024),
			Globe: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 1024),
		}, globe, style.Biome, 0)
		v.port.resize(4000, 3000, 2)
		whole := v.shown().view
		c.Equal(4000, whole.Width)
		c.Equal(3000, whole.Height)
		v.dragging = true
		c.Equal(whole, v.shown().view, "globe %v", globe)
	}
}

// TestMapViewNamesAndOffersWhatItMarks pins that a map view names a place, and offers to add one of a kind, only where
// its view marks that kind: a village from as far in as the view goes, and of what a region's map has only its cities
// from a view of the whole continent. What it marks goes by the points of the view, whatever the display's density.
func TestMapViewNamesAndOffersWhatItMarks(t *testing.T) {
	c := check.New(t)
	s := spec.New("marks", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	at := slices.IndexFunc(continent.Regions, func(region gen.Region) bool { return len(region.Cities) != 0 })
	if at < 0 {
		t.Fatal("no region has a city")
	}
	m, err := atlas.Node(t.Context(), continent.Path.Child(continent.Regions[at].ID), nil)
	c.NoError(err)
	village := &m.Settlements[len(m.Settlements)-1]
	c.Equal(settlement.Village, village.Kind)
	city := &m.Settlements[0]
	c.Equal(settlement.City, city.Kind)
	// The view is of the continent, with the village in the middle, where zooming keeps it.
	where := m.Mesh.Pos[village.Cell]
	whole := continent.Parent.Continents[0].Radius
	v := NewMapView(&MapFrames{
		Flat:  render.Frame(where, whole, 1024),
		Globe: render.Globe(where, whole, 1024),
		Cells: sphere.Spacing(m.Mesh.Level),
	}, false, style.Biome, 0)
	v.SetMap(continent.Parent)
	v.SetBeside([]*gen.Map{continent, m}, nil)
	v.port.resize(1024, 1024, 1)
	for _, one := range []struct {
		name  string
		kinds []settlement.Kind
		zoom  float64
	}{
		{name: "the whole continent", kinds: []settlement.Kind{settlement.City}, zoom: 1},
		{name: "as far in as the view goes", kinds: settlement.Kinds, zoom: math.MaxFloat32},
	} {
		v.Zoom(one.zoom)
		r := v.described()
		_, kinds, ok := r.addable(where)
		c.True(ok, one.name)
		c.Equal(one.kinds, kinds, one.name)
		c.Equal(len(one.kinds) > 1, r.placeNear(where, v.reach()) != nil, "the village, from %s", one.name)
		c.NotNil(r.placeNear(m.Mesh.Pos[city.Cell], v.reach()), "the city, from %s", one.name)
	}

	// left returns the scale, in points, of the first view to leave villages out as the map is zoomed out on a display
	// of the given density.
	left := func(density float64) float64 {
		v.port.resize(int(1024*density), int(1024*density), density)
		v.Zoom(math.MaxFloat32)
		for v.described().least == settlement.Village {
			v.Zoom(0.9)
		}
		return v.port.view.Scale / density
	}
	c.Equal(left(1), left(2))
}

// TestPictureServesSceneWithOtherCoarseMaps pins that the picture of a scene may be shown for a scene that differs
// from it only in its coarse maps, which come faster than pictures are drawn, and not for one that has the map of
// another node.
func TestPictureServesSceneWithOtherCoarseMaps(t *testing.T) {
	c := check.New(t)
	s := spec.New("serves", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	path := continent.Path.Child(continent.Regions[len(continent.Regions)-1].ID)
	region, err := atlas.Node(t.Context(), path, nil)
	c.NoError(err)
	coarse, err := atlas.Coarse(t.Context(), path, gen.CoarseLevels(&continent.Params)[0], nil)
	c.NoError(err)
	world := continent.Parent
	picture := picturing{scene: render.NewScene(world, continent)}
	c.True(picture.serves(&picturing{scene: render.NewScene(world, continent, coarse)}))
	c.False(picture.serves(&picturing{scene: render.NewScene(world, continent, region)}))
}
