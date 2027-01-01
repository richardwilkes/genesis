// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"cmp"
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// regionsApart is how many points apart, at the least, a view shows the cells of a continent's map at its middle
	// when it calls for the maps of the continent's regions.
	regionsApart = 3
	// heldApart is the part of regionsApart at which a view lets go of the map of a region that it has, and heldBeyond
	// the part of its width that such a map may be out of the view by.
	heldApart  = 0.5
	heldBeyond = 0.5
)

// Apart returns how many points apart the view shows two points of the sphere that are near its middle and the given
// angle from each other, in radians, in the direction in which that is the fewest. ok is false if the view shows
// nothing at its middle.
func (v *View) Apart(angle float64) (points float64, ok bool) {
	middle, ok := v.Projection.Inverse(v.X, v.Y)
	if !ok {
		return 0, false
	}
	// A pixel covers the most of the sphere in the direction in which points are the fewest pixels apart.
	var covered float64
	step := 1 / v.Scale
	for _, to := range [...][2]float64{{step, 0}, {-step, 0}, {0, step}, {0, -step}} {
		if p, shown := v.Projection.Inverse(v.X+to[0], v.Y+to[1]); shown {
			covered = max(covered, p.Sub(middle).Length())
		}
	}
	if covered == 0 {
		return 0, false
	}
	return angle / covered / v.density(), true
}

// Calls returns the paths of the nodes whose maps the view calls for, given the map of a world and the maps there are
// of its continents, in the order in which they are wanted: each continent that the view shows any of, the nearest to
// the middle of the view first, and then each region of the continents whose maps were given that the view shows any
// of, the nearest first, if it shows the cells of that continent's map far enough apart. A node is where its mainland
// and its islands are, taking each for the cap that holds it.
func Calls(view *View, world *gen.Map, continents []*gen.Map) []spec.Path {
	return called(view, world, continents, regionsApart, false)
}

// Keeps returns the paths of the nodes whose maps a view that has them is to keep, given what Calls is. They are more
// than it calls for, so that a view that is moved or zoomed a little way and back does not have a map made again:
// every continent, and each region that is no further out of the view than half of the view's width, while the view
// shows the cells of its continent's map half as far apart as it calls for the region's map at.
func Keeps(view *View, world *gen.Map, continents []*gen.Map) []spec.Path {
	wider := *view
	beyond := int(math.Ceil(2 * heldBeyond * float64(view.Width)))
	wider.Width += beyond
	wider.Height += beyond
	return called(&wider, world, continents, regionsApart*heldApart, true)
}

// OverviewCalls returns the paths of the regions whose overviews the view calls for, given the map of a world and the
// maps there are of its continents, in the order in which they are wanted: every region of each of those continents
// that the view shows any of, the nearest to the middle of the view first, whether the view shows it or not.
func OverviewCalls(view *View, world *gen.Map, continents []*gen.Map) []spec.Path {
	middle, ok := view.Projection.Inverse(view.X, view.Y)
	if !ok {
		return nil
	}
	shown := called(view, world, nil, regionsApart, false)
	var regions []nearness
	for _, m := range continents {
		if m.Parent != world || !slices.Contains(shown, m.Path) {
			continue
		}
		for i := range m.Regions {
			r := &m.Regions[i]
			one := newNearness(m.Path.Child(r.ID))
			one.take(middle, &sphere.Cap{Center: r.Center, Radius: r.Radius})
			for k := range r.Islands {
				one.take(middle, &r.Islands[k])
			}
			regions = append(regions, one)
		}
	}
	return inOrder(nil, regions)
}

// nearness is a node and how far from the middle of a view the nearest part of it that counts is: how far the middle is
// outside that part, and then how far from the middle of it. A node is where its mainland and its islands are, taking
// each for the cap that holds it.
type nearness struct {
	path   spec.Path
	away   float64
	middle float64
}

func newNearness(path spec.Path) nearness {
	return nearness{path: path, away: math.Inf(1), middle: math.Inf(1)}
}

// take has the node be as far from the middle of a view as a part of its node is, if that is nearer.
func (s *nearness) take(middle sphere.Vec3, part *sphere.Cap) {
	from := middle.AngleTo(part.Center)
	if away := max(from-part.Radius, 0); away < s.away || away == s.away && from < s.middle {
		s.away, s.middle = away, from
	}
}

// inOrder adds the paths of the nodes to a list, the nearest first.
func inOrder(paths []spec.Path, nodes []nearness) []spec.Path {
	slices.SortStableFunc(nodes, func(a, b nearness) int {
		return cmp.Or(cmp.Compare(a.away, b.away), cmp.Compare(a.middle, b.middle), cmp.Compare(a.path, b.path))
	})
	for i := range nodes {
		paths = append(paths, nodes[i].path)
	}
	return paths
}

// called returns what Calls does for a view that calls for the maps of regions once it shows the cells of their
// continent's map the given number of points apart. If every is true, every continent is called for.
func called(view *View, world *gen.Map, continents []*gen.Map, apart float64, every bool) []spec.Path {
	middle, ok := view.Projection.Inverse(view.X, view.Y)
	if !ok {
		return nil
	}
	spots := newSpotter(view)
	sight := spots.sight(0)
	// A node is as far away as its nearest part that the view shows.
	place := func(path spec.Path, center sphere.Vec3, radius float64, islands []sphere.Cap) (one nearness, shown bool) {
		one = newNearness(path)
		part := func(c sphere.Cap) {
			if misses(&c, &sight) || !view.Shows(c.Center, c.Radius) {
				return
			}
			one.take(middle, &c)
			shown = true
		}
		part(sphere.Cap{Center: center, Radius: radius})
		for i := range islands {
			part(islands[i])
		}
		return one, shown
	}
	var wanted []nearness
	for i := range world.Continents {
		c := &world.Continents[i]
		if one, shown := place(world.Path.Child(c.ID), c.Center, c.Radius, c.Islands); shown || every {
			wanted = append(wanted, one)
		}
	}
	paths := inOrder(nil, wanted)
	var regions []nearness
	for _, m := range continents {
		if m.Parent != world {
			continue
		}
		if points, shown := view.Apart(sphere.Spacing(m.Mesh.Level)); !shown || points < apart {
			continue
		}
		for i := range m.Regions {
			r := &m.Regions[i]
			if one, shown := place(m.Path.Child(r.ID), r.Center, r.Radius, r.Islands); shown {
				regions = append(regions, one)
			}
		}
	}
	return inOrder(paths, regions)
}
