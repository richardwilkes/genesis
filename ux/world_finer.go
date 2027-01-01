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
	"maps"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
)

// FinerMaps is true if the tab of a world shows the maps of the continents and the regions that its view calls for,
// and false if it shows the map of the world alone. It is a variable so that a test can keep those maps from being
// generated. Change it on the UI thread.
var FinerMaps = true

// sized is roughly how much memory the maps of the nodes that a map divides into take, in bytes.
type sized struct {
	of    *gen.Map
	sizes []int64
}

// get returns those sizes for a map, in the order of its continents or its regions, working them out if they are not
// the ones it has.
func (s *sized) get(m *gen.Map) []int64 {
	if s.of != m {
		s.of = m
		s.sizes = m.ChildSizes()
	}
	return s.sizes
}

// look works out which maps and which overviews the view of the world's tab calls for, and which of the maps that the
// world has it is to keep. Until the map of the world is up to date it calls for none and keeps what it kept.
func (d *WorldDockable) look() {
	d.calls = nil
	d.wants = nil
	if !FinerMaps {
		d.keeps = nil
		return
	}
	world := d.mapView.Map()
	if !d.current || world == nil {
		return
	}
	var continents []*gen.Map
	for _, path := range slices.Sorted(maps.Keys(d.nodes)) {
		if node := d.nodes[path]; path.Level() == level.Continent && node.m != nil {
			continents = append(continents, node.m)
		}
	}
	view := d.mapView.View()
	view.Density = d.mapView.port.density
	d.calls = render.Calls(&view, world, continents)
	d.keeps = make(map[spec.Path]bool)
	for _, path := range render.Keeps(&view, world, continents) {
		d.keeps[path] = true
	}
	d.wants = render.OverviewCalls(&view, world, continents)
}

// awaited reports whether the map of a node is from before the spec was last changed and that of the node which holds
// it has yet to be generated again, until when nothing says whether the tab is to keep the map.
func (d *WorldDockable) awaited(path spec.Path) bool {
	above := d.nodes[path.Parent()]
	return d.nodes[path].stale && above != nil && (above.stale || above.generator.current != nil)
}

// need returns roughly how much memory the map of one of the world's nodes takes once it has been generated, in bytes,
// going by the map of the node that holds it. It is 0 if that map is not there, or has no such node.
func (d *WorldDockable) need(path spec.Path) int64 {
	switch path.Level() {
	case level.Continent:
		if m := d.mapView.Map(); m != nil {
			if i := slices.IndexFunc(m.Continents, func(one gen.Continent) bool { return one.ID == path.ID() }); i >= 0 {
				return d.below.get(m)[i]
			}
		}
	case level.Region:
		if node := d.nodes[path.Parent()]; node != nil && node.m != nil {
			if i := slices.IndexFunc(node.m.Regions, func(one gen.Region) bool { return one.ID == path.ID() }); i >= 0 {
				return node.below.get(node.m)[i]
			}
		}
	default:
	}
	return 0
}

// askFiner has the world generate one more map, once its own is up to date. That is the first of those that look last
// gave the tab's view which the world has from before the spec was last changed, failing that the first such map that
// the tab is to keep, and failing that the first that look gave which has yet to be asked for, if room reports that
// there is room for what the map is taken to need. One that takes the place of another needs no room. Only one such
// map is generated at a time in a world, and the one that is wanted first is not passed over for one that there is
// room for.
func (d *WorldDockable) askFiner(room func(need int64) bool) {
	if !d.current || d.generatingNode() {
		return
	}
	for _, paths := range [][]spec.Path{d.calls, slices.Sorted(maps.Keys(d.keeps))} {
		for _, path := range paths {
			if node := d.nodes[path]; node != nil && node.stale {
				d.generateNode(path)
				return
			}
		}
	}
	for _, path := range d.calls {
		if d.nodes[path] != nil {
			continue
		}
		need := d.need(path)
		if need == 0 {
			continue
		}
		if room(need) {
			d.wantNode(path)
		}
		return
	}
}

// showFiner has the tab's view show, along with the map of the world, the maps that the world has of the nodes that
// look last had it keep, drawn by the overviews that the world has. They are given in the order of their paths, so
// that the view is not drawn again just because it has moved.
func (d *WorldDockable) showFiner() {
	var finer []*gen.Map
	for _, path := range slices.Sorted(maps.Keys(d.keeps)) {
		if m := d.nodeMap(path); m != nil {
			finer = append(finer, m)
		}
	}
	d.mapView.SetBeside(finer, d.heldOverviews())
}

// finerProgress returns how much there is of the maps that look last gave the tab's view, from 0 to 1, counting one
// that has yet to be asked for, or to be generated again, as not begun and leaving out one that could not be
// generated. ok is false if none of them is on its way.
func (d *WorldDockable) finerProgress() (fraction float64, ok bool) {
	count := 0
	queued := false
	for _, path := range d.calls {
		switch node := d.nodes[path]; {
		case node == nil || node.stale:
			queued = true
		case node.generator.current != nil:
			fraction += node.fraction
			ok = true
		case node.m != nil:
			fraction++
		default:
			continue
		}
		count++
	}
	if !ok && (!queued || !d.generatingNode()) {
		return 0, false
	}
	return fraction / float64(count), true
}

// showFinerProgress has the row under the world's map say that maps which its view calls for are on their way, while
// any is, failing that how many of the overviews that it calls for are left to cut, while one is being cut, and
// nothing otherwise. It leaves the row alone while that has the map of the world to tell of.
func (d *WorldDockable) showFinerProgress() {
	if !d.current {
		return
	}
	if fraction, ok := d.finerProgress(); ok {
		d.status.showFiner(fraction)
	} else if left := d.overviewsLeft(); left != 0 && d.cutter.current != nil {
		d.status.showOverviews(left, len(d.wants))
	} else {
		d.status.clear()
	}
}
