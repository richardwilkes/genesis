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
	"runtime"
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

// atOnce is how many maps the open worlds generate at once between them, counting those that an overview is cut
// from: as many as half of the cores, past which the stages that share their own work out wait for one another.
var atOnce = max(runtime.GOMAXPROCS(0)/2, 1)

// whileGenerated returns how much memory the map of a node of the given level is taken to hold while it is generated,
// given what it is taken to need once it has been: half as much again for a continent's, and two and a quarter times
// as much for a region's, which has its seasons until its land is made and not after.
func whileGenerated(of level.Level, need int64) int64 {
	if of == level.Region {
		return need * 9 / 4
	}
	return need + need/2
}

// limitRegions has each view of a world whose tab is in front of the others it is stacked with work out which maps it
// calls for and which it is to keep. An overview that is being cut for no view in front is stopped. A map that no view
// of its world is to keep is let go, going by what each was to keep when it was last in front, unless that is yet to be
// known of the map, and so is a coarse map that none is to keep or that the world has the region's own map in place of.
// For as long as the maps that are left then take more memory than regionLimit between them, more are let go: first
// those that overviews are being cut from, which stops the cutting, then those that no view in front calls for, the one
// that was called for the longest ago first, and then the furthest from the middle of the view that calls for it. The
// maps of regions go before the coarse maps, so that a view which has no room for all that it calls for still has the
// land of each region finer than its continent's map has it, and a continent's goes after all that is below it. A map
// that is on its way counts for what whileGenerated takes it to hold, and is let go as one that is there. While there
// is room, and fewer than atOnce are on their way, it then has more generated for each view in front that calls for
// maps which are not there, letting go first of those that no view in front calls for if that makes the room, and has
// the coarse maps read that the view calls for and that are at hand. The places that are left then go to the coarse
// maps that are not at hand and the overviews that the views call for, which are cut while there is room for the map of
// each such region for as long as it takes. None is begun while a map that a view calls for waits for the room that
// those which are being cut take. Each view in front then shows whether any such map is on its way, and its tab is
// called by what it shows. Returns true if any map was let go.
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
	// kept is a map that a world has or is having generated: that of a node, or a coarse map if coarse is not nil.
	type kept struct {
		world  *WorldDockable
		node   *nodeMap
		coarse *coarseMap
		path   spec.Path
		// size is what the map counts for, in bytes.
		size int64
		// shown is when the map was last called for, or one of a node below it.
		shown int
		// order is 0 for the map of a region, 1 for a coarse map and 2 for the map of a continent, and rank how many
		// maps of its kind a view in front calls for ahead of it.
		order int
		rank  int
	}
	// cut is the map of a region that a world is having generated for an overview to be cut from.
	type cut struct {
		world *WorldDockable
		one   *cutting
		path  spec.Path
		size  int64
	}
	var held []kept
	var cuts []cut
	var total int64
	running := 0
	let := false
	for _, d := range AllDockables() {
		world, ok := d.(*WorldDockable)
		if !ok {
			continue
		}
		if world.generator.current != nil {
			running++
		}
		for path := range world.cuts {
			wanted := func(view *worldView) bool { return view.world == world && view.wantsCut(path) }
			if !slices.ContainsFunc(front, wanted) {
				world.stopCut(path)
			}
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
		// The map that an overview is cut from is the region's own, if that is wanted too.
		for _, path := range slices.Sorted(maps.Keys(world.cuts)) {
			if world.nodes[path] == nil {
				running++
				size := whileGenerated(path.Level(), world.need(path))
				total += size
				cuts = append(cuts, cut{world: world, one: world.cuts[path], path: path, size: size})
			}
		}
		for path, node := range world.nodes {
			if node.generator.current != nil {
				running++
			}
			size := world.holding(path)
			total += size
			if size == 0 {
				continue
			}
			one := kept{world: world, node: node, path: path, size: size, shown: node.shown, rank: rank[node]}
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
			held = append(held, kept{
				world:  world,
				coarse: one,
				path:   path,
				size:   one.size,
				shown:  one.shown,
				order:  1,
				rank:   coarseRank[one],
			})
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
				total -= one.size
				let = true
			}
			return
		}
		if one.world.nodes[one.path] != one.node {
			return
		}
		for path, node := range one.world.nodes {
			if path.Parent() == one.path {
				total -= one.world.holding(path)
				if node.generator.current != nil {
					running--
				}
			}
		}
		for path, below := range one.world.coarse {
			if path.Parent() == one.path {
				total -= below.size
			}
		}
		for path := range one.world.cuts {
			if path.Parent() == one.path && one.world.nodes[path] == nil {
				total -= whileGenerated(path.Level(), one.world.need(path))
				running--
			}
		}
		// The map of a region that an overview is being cut from stays on its way for that.
		if one.world.cuts[one.path] == nil {
			total -= one.size
			if one.node.generator.current != nil {
				running--
			}
		}
		one.world.dropNode(one.path)
		let = true
	}
	// An overview is not worth the map of a node, so the maps that overviews are being cut from go first.
	for _, one := range cuts {
		if total <= regionLimit {
			break
		}
		one.world.stopCut(one.path)
		total -= one.size
		running--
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
	waits := false
	for _, view := range front {
		view.ask(func(need int64) bool {
			ok := room(need)
			waits = waits || !ok
			return ok
		}, &running)
		view.askCoarse(room)
	}
	// An overview is not worth the map of another node, and waits for those that the views call for: for the place
	// of one, and for the room that the overviews which are being cut take until they are done.
	cutRoom := func(need int64) bool {
		if total+need > regionLimit {
			return false
		}
		total += need
		return true
	}
	if waits {
		waits = slices.ContainsFunc(AllDockables(), func(d unison.Dockable) bool {
			world, ok := d.(*WorldDockable)
			return ok && len(world.cuts) != 0
		})
	}
	for _, view := range front {
		if !waits {
			view.askCut(cutRoom, &running)
		}
		view.show()
	}
	// What a view waits for may depend on what a later one asked for.
	for _, view := range front {
		view.showProgress()
		view.retitle()
	}
	return let
}
