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

// regionLimit is the most memory, in bytes, that the maps of the regions of the open worlds may take between them
// before those whose tabs are not in front are let go: half of what the machine has.
var regionLimit = max(int64(memory.Physical()/2), minRegionLimit)

// limitRegions has the map of each region whose tab is in front of the others it is stacked with kept, generating it
// again if it had been let go. For as long as the maps of the regions of the open worlds then take more memory than
// regionLimit between them, it has those of the other regions let go, starting with the one whose tab was in front
// the longest ago. Such a tab stays open.
//
// A map that is kept for a view alone, to be shown beside another or in the tab of a world, is let go once no open tab
// has it in view, going by what each had in view when it was last in front, or by what the tab of a world was then to
// keep. Those that are left count against the limit too, and are let go before any other: first those that no tab in
// front calls for, the one that was called for the longest ago first, and then the furthest from the middle of the
// view that calls for it. A continent's goes after those of its regions. While there is room, it then has one more
// generated for each tab in front whose view calls for a map that is not there, letting go first of those that no tab
// in front calls for if the tab is a world's and that makes the room. Failing any such map, the tab of a world has
// one of the overviews that its view calls for cut, if there is room for the map of that region for as long as it
// takes. Each tab in front then shows whether any such map is on its way. Returns true if any map was let go.
func limitRegions() bool {
	if Workspace.limiting {
		return false
	}
	Workspace.limiting = true
	defer func() { Workspace.limiting = false }()
	Workspace.shown++
	var front []*NodeDockable
	var worlds []*WorldDockable
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		switch tab := dc.CurrentDockable().(type) {
		case *NodeDockable:
			if !tab.closed {
				front = append(front, tab)
				if tab.path.Level() == level.Region {
					tab.world.wantNode(tab.path)
					tab.world.nodes[tab.path].shown = Workspace.shown
				}
			}
		case *WorldDockable:
			if !tab.closed {
				worlds = append(worlds, tab)
			}
		}
		return false
	})
	for _, tab := range front {
		tab.beside = tab.inView()
		for _, path := range tab.beside {
			if node := tab.world.nodes[path]; node != nil && node.beside {
				node.shown = Workspace.shown
			}
		}
	}
	// rank holds how many maps the view of a world's tab in front calls for ahead of that of a node.
	rank := make(map[*nodeMap]int)
	for _, world := range worlds {
		world.look()
		for i, path := range world.calls {
			if node := world.nodes[path]; node != nil && node.beside {
				node.shown = Workspace.shown
				rank[node] = i
			}
		}
	}
	type kept struct {
		world *WorldDockable
		node  *nodeMap
		path  spec.Path
		// shown is when the map was last called for, or one of a node below it that is wanted for a view alone.
		shown int
	}
	var behind []kept
	var total int64
	let := false
	for _, d := range AllDockables() {
		world, ok := d.(*WorldDockable)
		if !ok {
			continue
		}
		inView := maps.Clone(world.keeps)
		if inView == nil {
			inView = make(map[spec.Path]bool)
		}
		for _, tab := range world.nodeTabs() {
			if !tab.closed {
				for _, path := range tab.beside {
					inView[path] = true
				}
			}
		}
		// Letting go of one map may let go of others, so all of that is done before any is counted.
		for _, path := range slices.Collect(maps.Keys(world.nodes)) {
			if node := world.nodes[path]; node != nil && node.beside && !inView[path] {
				world.dropNode(path)
				let = true
			}
		}
		for path, node := range world.nodes {
			total += node.size
			if node.size != 0 && (node.beside || node.shown != Workspace.shown) {
				behind = append(behind, kept{world: world, node: node, path: path, shown: node.shown})
			}
		}
		for i := range behind {
			if one := &behind[i]; one.world == world && one.node.beside {
				for path, node := range world.nodes {
					if node.beside && path.Parent() == one.path {
						one.shown = max(one.shown, node.shown)
					}
				}
			}
		}
	}
	slices.SortStableFunc(behind, func(a, b kept) int {
		switch {
		case a.node.beside == b.node.beside:
			return cmp.Or(cmp.Compare(a.shown, b.shown), cmp.Compare(rank[b.node], rank[a.node]),
				cmp.Compare(b.path.Level(), a.path.Level()), cmp.Compare(a.path, b.path))
		case a.node.beside:
			return -1
		default:
			return 1
		}
	})
	next := 0
	letGo := func() {
		one := behind[next]
		next++
		// A map that went along with another has been taken off the total already.
		if one.world.nodes[one.path] != one.node {
			return
		}
		for path, node := range one.world.nodes {
			if node.beside && path.Parent() == one.path {
				total -= node.size
			}
		}
		if one.node.beside {
			one.world.dropNode(one.path)
		} else {
			one.world.letGoRegion(one.path)
		}
		total -= one.node.size
		let = true
	}
	for next < len(behind) && total > regionLimit {
		letGo()
	}
	// room reports whether there is room for a map that takes the given number of bytes, which it then counts, having
	// let go of maps that no tab in front calls for if that is what it takes.
	room := func(need int64) bool {
		for total+need > regionLimit && next < len(behind) && behind[next].node.beside &&
			behind[next].shown != Workspace.shown {
			letGo()
		}
		if total+need > regionLimit {
			return false
		}
		total += need
		return true
	}
	for _, tab := range front {
		total = tab.askNeighbor(total)
		tab.showNeighbors()
	}
	for _, world := range worlds {
		world.askFiner(room)
		// An overview is not worth the map of another node.
		world.askOverview(func(need int64) bool { return total+need <= regionLimit })
		world.showFiner()
	}
	// What a tab waits for may depend on what a later one asked for.
	for _, tab := range front {
		tab.showNeighborProgress()
	}
	for _, world := range worlds {
		world.showFinerProgress()
	}
	return let
}
