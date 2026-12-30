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
// the longest ago. Such a tab stays open. Returns true if any map was let go.
func limitRegions() bool {
	if Workspace.limiting {
		return false
	}
	Workspace.limiting = true
	defer func() { Workspace.limiting = false }()
	Workspace.shown++
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		if tab, ok := dc.CurrentDockable().(*NodeDockable); ok && tab.path.Level() == level.Region && !tab.closed {
			tab.world.wantNode(tab.path)
			tab.world.nodes[tab.path].shown = Workspace.shown
		}
		return false
	})
	type region struct {
		world *WorldDockable
		node  *nodeMap
		path  spec.Path
	}
	var behind []region
	var total int64
	for _, d := range AllDockables() {
		if world, ok := d.(*WorldDockable); ok {
			for path, node := range world.nodes {
				total += node.size
				if node.size != 0 && node.shown != Workspace.shown {
					behind = append(behind, region{world: world, node: node, path: path})
				}
			}
		}
	}
	slices.SortStableFunc(behind, func(a, b region) int {
		return cmp.Or(cmp.Compare(a.node.shown, b.node.shown), cmp.Compare(a.path, b.path))
	})
	let := false
	for _, one := range behind {
		if total <= regionLimit {
			break
		}
		one.world.letGoRegion(one.path)
		total -= one.node.size
		let = true
	}
	return let
}
