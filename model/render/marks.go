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
	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/sphere"
)

// What a picture marks goes by how far in its view is, so that it is no thicker with marks from far out than from near,
// and is the same over a region whose map is there as over one whose map is not.
const (
	// townScale is how many kilometers there are to a point, at the most, at the middle of a view that marks towns
	// and draws roads, and villageScale the same for villages and tracks. Cities and highways are always there.
	townScale    = 2.5
	villageScale = 1.25
	// allApart is how many points apart the cells of a region's map are at the middle of a view that marks all that
	// the map has, however many kilometers there are to a point. A world whose cells are large is never seen from as
	// near as villageScale.
	allApart = 4
)

// Marked returns the least kind of settlement that a picture of a scene marks in a view, and the least kind of road
// that it draws. Neither is less than a city and a highway until the view is as far in as one that calls for the maps
// of regions, which alone have the rest.
func Marked(s *Scene, view *View) (places settlement.Kind, roads road.Kind) {
	params := &s.maps[0].Params
	points, ok := view.Apart(1)
	if !ok || points*sphere.Spacing(params.ContinentMeshLevel) < regionsApart {
		return settlement.City, road.Highway
	}
	switch km := params.RadiusKM / points; {
	case km <= villageScale || points*sphere.Spacing(params.RegionMeshLevel) >= allApart:
		return settlement.Village, road.Track
	case km <= townScale:
		return settlement.Town, road.Road
	default:
		return settlement.City, road.Highway
	}
}
