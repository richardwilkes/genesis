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
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
)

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

// awaited reports whether the map of a node is from before the spec was last changed and that of the node which holds
// it has yet to be generated again, until when nothing says whether a view is to keep the map.
func (d *WorldDockable) awaited(path spec.Path) bool {
	above := d.nodes[path.Parent()]
	return d.nodes[path].stale && above != nil && (above.stale || above.generator.current != nil)
}

// holding returns how much memory the map of a node that the world has asked for counts for, in bytes: what the atlas
// held for it when it was generated, or until it has been, what whileGenerated takes it to hold while it is on its
// way.
func (d *WorldDockable) holding(path spec.Path) int64 {
	node := d.nodes[path]
	if node.size == 0 && node.generator.current != nil {
		return whileGenerated(path.Level(), d.need(path))
	}
	return node.size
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

// showFiner has each of the world's views show the maps that it is to, as the world now has them.
func (d *WorldDockable) showFiner() {
	d.eachView((*worldView).show)
}

// showFinerProgress has the row under the map of each of the world's views say what the view waits for.
func (d *WorldDockable) showFinerProgress() {
	d.eachView((*worldView).showProgress)
}
