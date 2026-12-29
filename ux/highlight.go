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

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// highlighting is what a world's maps draw attention to, along with what it was worked out from.
type highlighting struct {
	path spec.Path
	// from is the map that says where the node at path is, if it is a continent or a region.
	from  *gen.Map
	shown *render.Highlight
}

// syncHighlights has the maps of every open world draw attention to what is selected in the navigator.
func syncHighlights() {
	for _, d := range AllDockables() {
		if world, ok := d.(*WorldDockable); ok {
			world.syncHighlight()
		}
	}
}

// syncHighlight has the world's maps draw attention to the node of the world that is selected in the navigator: a
// continent or a region by the line around it, and a settlement by a ring. The tab that is for the node does not,
// since all that it shows is that node.
func (d *WorldDockable) syncHighlight() {
	path := Workspace.Navigator.selectedNode(d)
	d.highlight = d.highlightOf(path)
	d.mapView.SetHighlight(d.highlight.shown)
	for _, tab := range d.nodeTabs() {
		if tab.path == path {
			tab.mapView.SetHighlight(nil)
		} else {
			tab.mapView.SetHighlight(d.highlight.shown)
		}
	}
}

// highlightOf returns what draws attention to the node at path, which is nothing if the maps generated so far do not
// have the node, or if it is the world. What it returned last is returned again if it still holds.
func (d *WorldDockable) highlightOf(path spec.Path) highlighting {
	now := highlighting{path: path}
	var part []int32
	switch path.Level() {
	case level.Continent:
		if now.from = d.mapView.Map(); now.from != nil {
			part = now.from.Continent
		}
	case level.Region:
		if now.from = d.nodeMap(path.Parent()); now.from != nil {
			part = now.from.Region
		}
	case level.Settlement:
		one, ok := d.settlement(path)
		if !ok {
			return now
		}
		if was := d.highlight.shown; d.highlight.path == path && was != nil && slices.Equal(was.Spots, []sphere.Vec3{one.at}) {
			return d.highlight
		}
		now.shown = &render.Highlight{Spots: []sphere.Vec3{one.at}}
		return now
	default:
		return now
	}
	if now.from == nil {
		return now
	}
	if d.highlight.path == path && d.highlight.from == now.from {
		return d.highlight
	}
	at := slices.IndexFunc(now.from.Regions, func(one gen.Region) bool { return one.ID == path.ID() })
	if path.Level() == level.Continent {
		at = slices.IndexFunc(now.from.Continents, func(one gen.Continent) bool { return one.ID == path.ID() })
	}
	if at >= 0 && len(part) != 0 {
		now.shown = &render.Highlight{
			Lines: render.Outline(now.from, func(cell int32) bool { return part[cell] == int32(at) }),
		}
	}
	return now
}

// reveal brings the node at path into view in the active document, if that shows the world or part of it, and in the
// world's own tab otherwise, which it brings to the front.
func (d *WorldDockable) reveal(path spec.Path) {
	shown, ok := ActiveDocument().(MapDockable)
	if !ok || shown.World() != d {
		ActivateDockable(d)
		shown = d
	}
	if place, found := d.place(path); found {
		shown.MapView().Reveal(place.center, place.radius)
	}
}
