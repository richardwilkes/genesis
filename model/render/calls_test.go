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
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestCalls checks which maps a view calls for and which it keeps: a continent's while it shows any of the continent,
// a region's only once it shows the cells of the continent's map far enough apart, in points and not in pixels, and
// only while it shows any of the region, the continents first and of each kind the nearest to its middle first. It
// keeps every continent's, and a region's until it shows those cells half as far apart or the region is out of it by
// half of its width. The overviews that it calls for are those of every region of each continent that it shows any of
// and is given the map of, the nearest to its middle first, whether it shows the region or not. The coarse map that it
// calls for of a region that it shows any of is a level coarser for each halving of how far apart it shows those cells,
// from the level below the region's own, which it calls for along with the region's map too, and it keeps one that it
// would call for from twice as far in, of a region that it keeps the map of.
func TestCalls(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	node := func(path spec.Path) *gen.Map {
		m, err := atlas.Node(t.Context(), path, nil)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	world := node(spec.WorldPath)
	if len(world.Continents) < 2 {
		t.Fatalf("the world has %d continents", len(world.Continents))
	}
	every := make([]spec.Path, len(world.Continents))
	for i := range world.Continents {
		every[i] = spec.Path(world.Continents[i].ID)
	}
	continent := node("c1")
	// The region is the smallest with no islands. It is then where its cap is and nowhere else, and a view of a few
	// times its width is of a part of the sphere that is all but flat.
	var region *gen.Region
	for i := range continent.Regions {
		if one := &continent.Regions[i]; len(one.Islands) == 0 && (region == nil || one.Radius < region.Radius) {
			region = one
		}
	}
	if region == nil {
		t.Fatal("every region of the continent has islands")
	}
	own := spec.Path("c1").Child(region.ID)
	spacing := sphere.Spacing(continent.Mesh.Level)
	// view returns a square view about a point that shows the cells of the continent's map the given number of points
	// apart, on a display of the given number of pixels to a point, and is the given number of radians wide.
	view := func(about sphere.Vec3, apart, density, wide float64) *render.View {
		scale := apart * density / spacing
		size := int(wide * scale)
		return &render.View{Projection: render.NewLambert(about), Scale: scale, Width: size, Height: size, Density: density}
	}
	// beside returns a point that the region's cap ends the given part of a view's width short of the edge of, when the
	// view is about that point and the given number of radians wide. The region is outside such a view if the part is
	// negative.
	beside := func(within, wide float64) sphere.Vec3 {
		p, ok := render.NewLambert(region.Center).Inverse(region.Radius+(0.5-within)*wide, 0)
		c.True(ok)
		return p
	}
	regions := func(paths []spec.Path) []spec.Path {
		return slices.DeleteFunc(slices.Clone(paths), func(path spec.Path) bool { return path.Level() != level.Region })
	}
	sorted := func(paths []spec.Path) []spec.Path {
		paths = slices.Clone(paths)
		slices.Sort(paths)
		return paths
	}
	wide := 3 * region.Radius
	given := []*gen.Map{continent}
	// coarse returns how many levels coarser than the region's own map the coarse map of it among the given is, or 0 if
	// there is none.
	params := s.Params()
	c.Equal(2, len(gen.CoarseLevels(&params)))
	coarse := func(calls []render.CoarseCall) int {
		if at := slices.IndexFunc(calls, func(one render.CoarseCall) bool { return one.Path == own }); at >= 0 {
			return params.RegionMeshLevel - calls[at].Level
		}
		return 0
	}

	whole := render.Flat(0, 0, 256/render.FlatWide, 512, 256)
	c.Equal(every, sorted(render.Calls(&whole, world, given)), "the whole world calls for other than every continent")

	near := view(region.Center, render.RegionsApart*1.05, 1, wide)
	calls := render.Calls(near, world, given)
	c.Equal(spec.Path("c1"), calls[0], "the continent at the middle of the view is not the first called for")
	c.True(len(calls) < len(every)+len(continent.Regions), "a view of one region calls for everything")
	first := slices.IndexFunc(calls, func(path spec.Path) bool { return path.Level() == level.Region })
	c.True(first > 0)
	c.Equal(len(calls)-first, len(regions(calls)), "a continent is called for after a region")
	c.Equal(own, calls[first], "the region at the middle of the view is not the first region called for")
	c.Equal(0, len(regions(render.Calls(near, world, nil))), "a region is called for without its continent's map")

	for _, one := range []struct {
		name  string
		view  *render.View
		calls bool
		keeps bool
		// coarse and held are how many levels coarser than the region's own map the coarse map is that the view calls
		// for and that it keeps, or 0 for none.
		coarse  int
		held    int
		regions bool
	}{
		{
			name: "too far out to call", view: view(region.Center, render.RegionsApart*0.95, 1, wide),
			keeps: true, coarse: 1, held: 1,
		},
		{
			name: "too far out to call, in points", view: view(region.Center, render.RegionsApart*0.95, 2, wide),
			keeps: true, coarse: 1, held: 1,
		},
		{
			name: "far enough in, in points", view: view(region.Center, render.RegionsApart*1.05, 2, wide),
			calls: true, keeps: true, coarse: 1, held: 1,
		},
		{name: "too far out to keep", view: view(region.Center, render.RegionsApart*0.45, 1, wide), coarse: 2, held: 1},
		{
			name: "far enough in to keep", view: view(region.Center, render.RegionsApart*0.55, 1, wide),
			keeps: true, coarse: 1, held: 1,
		},
		{name: "too far out for a coarse map", view: view(region.Center, render.RegionsApart*0.23, 1, wide), held: 2},
		{
			name: "far enough in for a coarse map", view: view(region.Center, render.RegionsApart*0.27, 1, wide),
			coarse: 2, held: 1,
		},
		{name: "too far out to keep a coarse map", view: view(region.Center, render.RegionsApart*0.11, 1, wide)},
		{name: "far enough in to keep a coarse map", view: view(region.Center, render.RegionsApart*0.14, 1, wide), held: 2},
		{
			name:  "just in the view",
			view:  view(beside(0.1, wide), render.RegionsApart*1.05, 1, wide),
			calls: true, keeps: true, coarse: 1, held: 1, regions: true,
		},
		{
			name:  "out of the view by less than half of its width",
			view:  view(beside(-0.3, wide), render.RegionsApart*1.05, 1, wide),
			keeps: true, held: 1, regions: true,
		},
		{
			name:    "out of the view by more than half of its width",
			view:    view(beside(-0.7, wide), render.RegionsApart*1.05, 1, wide),
			regions: true,
		},
	} {
		calls = render.Calls(one.view, world, given)
		keeps := render.Keeps(one.view, world, given)
		c.Equal(one.calls, slices.Contains(calls, own), "%s: called for", one.name)
		c.Equal(one.keeps, slices.Contains(keeps, own), "%s: kept", one.name)
		coarseCalls := render.CoarseCalls(one.view, world, given)
		c.Equal(one.coarse, coarse(coarseCalls), "%s: coarse map called for", one.name)
		c.Equal(one.held, coarse(render.CoarseKeeps(one.view, world, given)), "%s: coarse map kept", one.name)
		if !one.regions {
			// Only what is in view may then differ.
			c.Equal(one.calls, len(regions(calls)) != 0, "%s: any region called for", one.name)
			c.Equal(one.keeps, len(regions(keeps)) != 0, "%s: any region kept", one.name)
			if one.coarse != 0 {
				c.Equal(own, coarseCalls[0].Path, "%s: the first coarse map called for", one.name)
			}
		}
		for _, path := range calls {
			c.True(slices.Contains(keeps, path), "%s: %s is called for and not kept", one.name, path)
		}
		c.Equal(len(every), len(keeps)-len(regions(keeps)), "%s: continents kept", one.name)
	}
	c.Equal(0, len(render.CoarseCalls(near, world, nil)), "a coarse map is called for without the map of its continent")

	// The continent that is the furthest from a view of little more than the region is not in it.
	var far spec.Path
	var most float64
	for i := range world.Continents {
		one := &world.Continents[i]
		least := region.Center.AngleTo(one.Center) - one.Radius
		for _, island := range one.Islands {
			least = min(least, region.Center.AngleTo(island.Center)-island.Radius)
		}
		if far == "" || least > most {
			far, most = spec.Path(one.ID), least
		}
	}
	c.True(most > 2*wide, "every continent is near the region")
	c.False(slices.Contains(calls, far), "a continent that is out of view is called for")

	overviews := render.OverviewCalls(near, world, []*gen.Map{continent, node(far)})
	c.Equal(len(continent.Regions), len(overviews), "the overviews called for are not those of the regions of the continent in view")
	c.Equal(own, overviews[0], "the overview of the region at the middle of the view is not the first called for")
	last := 0.0
	for _, path := range overviews {
		at := slices.IndexFunc(continent.Regions, func(one gen.Region) bool { return path == spec.Path("c1").Child(one.ID) })
		if at < 0 {
			t.Fatalf("the overview of %s is called for", path)
		}
		one := &continent.Regions[at]
		away := max(region.Center.AngleTo(one.Center)-one.Radius, 0)
		for _, island := range one.Islands {
			away = min(away, max(region.Center.AngleTo(island.Center)-island.Radius, 0))
		}
		c.True(away >= last, "the overview of %s is called for after one that is further away", path)
		last = away
	}
	c.Equal(0, len(render.OverviewCalls(near, world, nil)), "an overview is called for without the map of its continent")
}
