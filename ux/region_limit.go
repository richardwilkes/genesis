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
// A map that is kept only to be shown beside another is let go once no open tab has it in view, going by what each
// had in view when it was last in front. Those that are left count against the limit too, and are let go before any
// other: first those that no tab in front has in view, the one that was in view the longest ago first. While there is
// room, it then has one more generated for each tab in front that has a node in view beside its own without a map.
// Each tab in front then shows whether any such map is on its way. Returns true if any map was let go.
func limitRegions() bool {
	if Workspace.limiting {
		return false
	}
	Workspace.limiting = true
	defer func() { Workspace.limiting = false }()
	Workspace.shown++
	var front []*NodeDockable
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		if tab, ok := dc.CurrentDockable().(*NodeDockable); ok && !tab.closed {
			front = append(front, tab)
			if tab.path.Level() == level.Region {
				tab.world.wantNode(tab.path)
				tab.world.nodes[tab.path].shown = Workspace.shown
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
	type kept struct {
		world *WorldDockable
		node  *nodeMap
		path  spec.Path
	}
	var behind []kept
	var total int64
	let := false
	for _, d := range AllDockables() {
		world, ok := d.(*WorldDockable)
		if !ok {
			continue
		}
		inView := make(map[spec.Path]bool)
		for _, tab := range world.nodeTabs() {
			if !tab.closed {
				for _, path := range tab.beside {
					inView[path] = true
				}
			}
		}
		for path, node := range world.nodes {
			if node.beside && !inView[path] {
				world.dropNode(path)
				let = true
				continue
			}
			total += node.size
			if node.size != 0 && (node.beside || node.shown != Workspace.shown) {
				behind = append(behind, kept{world: world, node: node, path: path})
			}
		}
	}
	slices.SortStableFunc(behind, func(a, b kept) int {
		switch {
		case a.node.beside == b.node.beside:
			return cmp.Or(cmp.Compare(a.node.shown, b.node.shown), cmp.Compare(a.path, b.path))
		case a.node.beside:
			return -1
		default:
			return 1
		}
	})
	for _, one := range behind {
		if total <= regionLimit {
			break
		}
		if one.node.beside {
			one.world.dropNode(one.path)
		} else {
			one.world.letGoRegion(one.path)
		}
		total -= one.node.size
		let = true
	}
	for _, tab := range front {
		total = tab.askNeighbor(total)
		tab.showNeighbors()
	}
	// What a tab waits for may depend on what a later one asked for.
	for _, tab := range front {
		tab.showNeighborProgress()
	}
	return let
}
