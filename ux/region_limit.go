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
	"cmp"
	"maps"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/memory"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/unison"
)

// minRegionLimit is the least that regionLimit can be, in bytes.
const minRegionLimit = 2 << 30

// regionLimit is the most memory, in bytes, that the maps of the continents and the regions of the open worlds may
// take between them, the coarse maps of regions among them, before those that no view in front calls for are let go:
// half of what the machine has.
var regionLimit = max(int64(memory.Physical()/2), minRegionLimit)

// limitRegions has each view of a world whose tab is in front of the others it is stacked with work out which maps it
// calls for and which it is to keep. A map that no view of its world is to keep is let go, going by what each was to
// keep when it was last in front, unless that is yet to be known of the map, and so is a coarse map that none is to
// keep or that the world has the region's own map in place of. For as long as the maps that are left then take more
// memory than regionLimit between them, more are let go: first those that no view in front calls for, the one that was
// called for the longest ago first, and then the furthest from the middle of the view that calls for it. The maps of
// regions go before the coarse maps, so that a view which has no room for all that it calls for still has the land of
// each region finer than its continent's map has it, and a continent's goes after all that is below it. While there is
// room, it then has one more generated for each view in front that calls for a map which is not there, letting go
// first of those that no view in front calls for if that makes the room, and has the coarse maps read that the view
// calls for and that are at hand. Failing any such map, the view has a coarse map that is not at hand or one of the
// overviews that it calls for cut, if there is room for the map of that region for as long as it takes. Each view in
// front then shows whether any such map is on its way, and its tab is called by what it shows. Returns true if any
// map was let go.
func limitRegions() bool {
	if Workspace.limiting {
		return false
	}
	Workspace.limiting = true
	defer func() { Workspace.limiting = false }()
	Workspace.shown++
	var front []*worldView
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		var view *worldView
		switch tab := dc.CurrentDockable().(type) {
		case *WorldDockable:
			view = &tab.worldView
		case *ViewDockable:
			view = &tab.worldView
		default:
			return false
		}
		if !view.closed {
			front = append(front, view)
		}
		return false
	})
	// rank holds how many maps a view in front calls for ahead of that of a node, going by the view that has the
	// fewest, and coarseRank the same for a coarse map among the coarse maps.
	rank := make(map[*nodeMap]int)
	coarseRank := make(map[*coarseMap]int)
	for _, view := range front {
		view.look()
		for i, path := range view.calls {
			if node := view.world.nodes[path]; node != nil {
				node.shown = Workspace.shown
				if ahead, ok := rank[node]; !ok || i < ahead {
					rank[node] = i
				}
			}
		}
		for i, call := range view.coarse {
			if one := view.world.coarse[call.Path]; one != nil {
				one.shown = Workspace.shown
				if ahead, ok := coarseRank[one]; !ok || i < ahead {
					coarseRank[one] = i
				}
			}
		}
	}
	// kept is a map that a world has: that of a node, or a coarse map if coarse is not nil.
	type kept struct {
		world  *WorldDockable
		node   *nodeMap
		coarse *coarseMap
		path   spec.Path
		// shown is when the map was last called for, or one of a node below it.
		shown int
		// order is 0 for the map of a region, 1 for a coarse map and 2 for the map of a continent, and rank how many
		// maps of its kind a view in front calls for ahead of it.
		order int
		rank  int
	}
	var held []kept
	var total int64
	let := false
	for _, d := range AllDockables() {
		world, ok := d.(*WorldDockable)
		if !ok {
			continue
		}
		// Letting go of one map may let go of others, so all of that is done before any is counted.
		for _, path := range slices.Collect(maps.Keys(world.nodes)) {
			if world.nodes[path] != nil && !world.kept(path) && !world.awaited(path) {
				world.dropNode(path)
				let = true
			}
		}
		for _, path := range slices.Collect(maps.Keys(world.coarse)) {
			if !world.keptCoarse(path) {
				world.dropCoarse(path)
				let = true
			}
		}
		for path, node := range world.nodes {
			total += node.size
			if node.size == 0 {
				continue
			}
			one := kept{world: world, node: node, path: path, shown: node.shown, rank: rank[node]}
			if path.Level() == level.Continent {
				one.order = 2
			}
			for other, below := range world.nodes {
				if other.Parent() == path {
					one.shown = max(one.shown, below.shown)
				}
			}
			for other, below := range world.coarse {
				if other.Parent() == path {
					one.shown = max(one.shown, below.shown)
				}
			}
			held = append(held, one)
		}
		for path, one := range world.coarse {
			total += one.size
			held = append(held, kept{world: world, coarse: one, path: path, shown: one.shown, order: 1, rank: coarseRank[one]})
		}
	}
	slices.SortStableFunc(held, func(a, b kept) int {
		return cmp.Or(cmp.Compare(a.shown, b.shown), cmp.Compare(a.order, b.order), cmp.Compare(b.rank, a.rank),
			cmp.Compare(a.path, b.path))
	})
	next := 0
	letGo := func() {
		one := held[next]
		next++
		// A map that went along with another has been taken off the total already.
		if one.coarse != nil {
			if one.world.coarse[one.path] == one.coarse {
				one.world.dropCoarse(one.path)
				total -= one.coarse.size
				let = true
			}
			return
		}
		if one.world.nodes[one.path] != one.node {
			return
		}
		for path, node := range one.world.nodes {
			if path.Parent() == one.path {
				total -= node.size
			}
		}
		for path, below := range one.world.coarse {
			if path.Parent() == one.path {
				total -= below.size
			}
		}
		one.world.dropNode(one.path)
		total -= one.node.size
		let = true
	}
	for next < len(held) && total > regionLimit {
		letGo()
	}
	// room reports whether there is room for a map that takes the given number of bytes, which it then counts, having
	// let go of maps that no view in front calls for if that is what it takes.
	room := func(need int64) bool {
		for total+need > regionLimit && next < len(held) && held[next].shown != Workspace.shown {
			letGo()
		}
		if total+need > regionLimit {
			return false
		}
		total += need
		return true
	}
	for _, view := range front {
		view.ask(room)
		view.askCoarse(room)
		// An overview is not worth the map of another node.
		view.askCut(func(need int64) bool { return total+need <= regionLimit })
		view.show()
	}
	// What a view waits for may depend on what a later one asked for.
	for _, view := range front {
		view.showProgress()
		view.retitle()
	}
	return let
}
