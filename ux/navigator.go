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
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/tid"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/behavior"
	"github.com/richardwilkes/unison/enums/mod"
)

var _ KeyedDockable = &Navigator{}

// NavigatorDockKey is the key the Navigator is recorded under in the workspace's layout.
const NavigatorDockKey = "navigator"

// Navigator is the part of the workspace that lists the open worlds and the continents of those that have been
// generated. Selecting a row brings what it is for into view on the map and draws attention to it there. Activating a
// row, by double-clicking it or with the Enter key, opens what it is for.
type Navigator struct {
	unison.Panel
	table *unison.Table[*navigatorRow]
	rows  navigatorRows
	// following is true while the selection is changed to match something else, rather than by the user.
	following bool
}

// NewNavigator creates a new Navigator.
func NewNavigator() *Navigator {
	n := &Navigator{table: unison.NewTable(&unison.SimpleTableModel[*navigatorRow]{})}
	n.Self = n
	n.table.Accessibility.Name = n.Title()
	n.table.Columns = make([]unison.ColumnInfo, navigatorColumnCount)
	for i := range n.table.Columns {
		n.table.Columns[i].ID = i
	}
	n.table.PreventUserColumnResize = true
	n.table.ShowColumnDivider = false
	n.table.DoubleClickCallback = n.openSelection
	n.table.SelectionChangedCallback = n.selectionChanged
	n.table.KeyDownCallback = func(keyCode unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if (keyCode == unison.KeyReturn || keyCode == unison.KeyNumPadEnter) && mods&mod.NonSticky == 0 {
			n.openSelection()
			return true
		}
		return n.table.DefaultKeyDown(keyCode, mods, repeat)
	}
	scroll := unison.NewScrollPanel()
	scroll.SetContent(n.table, behavior.Fill, behavior.Fill)
	scroll.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		VAlign: align.Fill,
		HGrab:  true,
		VGrab:  true,
	})
	n.SetLayout(&unison.FlexLayout{Columns: 1})
	n.AddChild(scroll)
	installSaveHandlers(n.AsPanel(), activeWorld)
	return n
}

// selectionChanged brings the rest of the workspace up to date with the selection. One that the user made also brings
// what was selected into view.
func (n *Navigator) selectionChanged() {
	Workspace.Inspector.sync()
	syncHighlights()
	if rows := n.table.SelectedRows(false); len(rows) == 1 && !n.following {
		// Showing another world takes the keyboard focus, which stays here for the keys that move the selection.
		focused := n.table.Focused()
		rows[0].world.reveal(rows[0].path)
		if focused && !n.table.Focused() {
			n.table.RequestFocus()
		}
	}
}

// sync brings the rows up to date with the open worlds.
func (n *Navigator) sync() {
	defer n.beginFollowing()()
	var worlds []*WorldDockable
	for _, d := range AllDockables() {
		if world, ok := d.(*WorldDockable); ok {
			worlds = append(worlds, world)
		}
	}
	// The rows are given to the model rather than the table, since the table would clear the selection.
	n.table.Model.SetRootRows(n.rows.update(worlds))
	n.table.SyncToModel()
	n.table.PruneSelectionOfUndisclosedNodes()
	n.table.SizeColumnsToFit(true)
}

// beginFollowing has the changes to the selection that are made before the function it returns is called count as
// made to match something else, rather than by the user.
func (n *Navigator) beginFollowing() func() {
	was := n.following
	n.following = true
	return func() { n.following = was }
}

// followDocument selects the row for what the document shows. The selection is left alone if the document is that of a
// world and something in the world is already selected.
func (n *Navigator) followDocument(d MapDockable) {
	key := navigatorKey{world: d.World(), path: d.NodePath()}
	if key.path == spec.WorldPath && n.selectedNode(key.world) != spec.WorldPath {
		return
	}
	if n.rows.rows[key] == nil {
		n.sync() // The document has only just been opened
	}
	n.selectNode(key.world, key.path)
}

// selectNode selects the row for a node of a world, if there is one, which does not count as the user selecting it.
func (n *Navigator) selectNode(world *WorldDockable, path spec.Path) {
	row := n.rows.rows[navigatorKey{world: world, path: path}]
	if row == nil {
		return
	}
	defer n.beginFollowing()()
	n.table.DiscloseRow(row, false)
	n.table.SetSelectionMap(map[tid.TID]bool{row.id: true})
	n.table.ScrollRowIntoView(n.table.RowToIndex(row))
}

// selectedNode returns the path of the node of the world that is selected, or that of the world itself unless exactly
// one is.
func (n *Navigator) selectedNode(world *WorldDockable) spec.Path {
	if rows := n.table.SelectedRows(false); len(rows) == 1 && rows[0].world == world {
		return rows[0].path
	}
	return spec.WorldPath
}

func (n *Navigator) openSelection() {
	for _, row := range n.table.SelectedRows(false) {
		row.world.OpenNode(row.path)
	}
}

// DockKey implements KeyedDockable.
func (n *Navigator) DockKey() string {
	return NavigatorDockKey
}

// TitleIcon implements unison.Dockable.
func (n *Navigator) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.CircledChevronRightSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable.
func (n *Navigator) Title() string {
	return i18n.Text("Navigator")
}

// Tooltip implements unison.Dockable.
func (n *Navigator) Tooltip() string {
	return ""
}

// Modified implements unison.Dockable.
func (n *Navigator) Modified() bool {
	return false
}
