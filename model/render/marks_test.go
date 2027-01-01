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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestMarked pins that a view marks towns and draws roads from the scale for them in, and villages and tracks from
// theirs, that it marks all of them once it shows the cells of a region's map far enough apart, whatever its scale,
// and that it has nothing but cities and highways until it is as far in as a view that calls for the maps of regions.
func TestMarked(t *testing.T) {
	c := check.New(t)
	// The cells of the first world's continents are so large, and those of its regions so small, that only the scale
	// of a view tells. The regions of the second have cells too large to be seen from as near as either scale, and
	// the continents of the third have cells so small that a view is within both scales before it calls for a region.
	scaled := spec.Params{RadiusKM: 6371, ContinentMeshLevel: 7, RegionMeshLevel: 16}
	coarse := spec.Params{RadiusKM: spec.MaxRadiusKM, ContinentMeshLevel: 7, RegionMeshLevel: 10}
	fine := spec.Params{RadiusKM: spec.MinRadiusKM, ContinentMeshLevel: 13, RegionMeshLevel: 16}
	for _, one := range []struct {
		name   string
		params spec.Params
		// points is how many points apart the view shows two points that are a radian apart.
		points float64
		places settlement.Kind
		roads  road.Kind
	}{
		{
			name:   "further out than the scale of towns",
			params: scaled,
			points: scaled.RadiusKM / (1.01 * render.TownScale),
			places: settlement.City,
			roads:  road.Highway,
		},
		{
			name:   "within the scale of towns",
			params: scaled,
			points: scaled.RadiusKM / (0.99 * render.TownScale),
			places: settlement.Town,
			roads:  road.Road,
		},
		{
			name:   "further out than the scale of villages",
			params: scaled,
			points: scaled.RadiusKM / (1.01 * render.VillageScale),
			places: settlement.Town,
			roads:  road.Road,
		},
		{
			name:   "within the scale of villages",
			params: scaled,
			points: scaled.RadiusKM / (0.99 * render.VillageScale),
			places: settlement.Village,
			roads:  road.Track,
		},
		{
			name:   "the cells of a region too near each other",
			params: coarse,
			points: 0.99 * render.AllApart / sphere.Spacing(coarse.RegionMeshLevel),
			places: settlement.City,
			roads:  road.Highway,
		},
		{
			name:   "the cells of a region far enough apart",
			params: coarse,
			points: 1.01 * render.AllApart / sphere.Spacing(coarse.RegionMeshLevel),
			places: settlement.Village,
			roads:  road.Track,
		},
		{
			name:   "further out than a view that calls for regions",
			params: fine,
			points: 0.99 * render.RegionsApart / sphere.Spacing(fine.ContinentMeshLevel),
			places: settlement.City,
			roads:  road.Highway,
		},
		{
			name:   "as far in as a view that calls for regions",
			params: fine,
			points: 1.01 * render.RegionsApart / sphere.Spacing(fine.ContinentMeshLevel),
			places: settlement.Village,
			roads:  road.Track,
		},
	} {
		view := render.Frame(sphere.Vec3{X: 1}, 0.1, 512)
		have, ok := view.Apart(1)
		c.True(ok)
		view.Scale *= one.points / have
		places, roads := render.Marked(render.NewScene(&gen.Map{Params: one.params}), &view)
		c.Equal(one.places, places, one.name)
		c.Equal(one.roads, roads, one.name)
	}
}
