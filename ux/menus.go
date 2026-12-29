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
	"path/filepath"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

// Menu and menu item IDs
const (
	NewWorldItemID = unison.UserBaseID + iota
	OpenItemID
	RecentFilesMenuID
	CloseTabItemID
	SaveItemID
	SaveAsItemID
	ExportImageItemID
	UndoItemID
	RedoItemID
	// RecentFileBaseItemID is the ID of the first recent file. Those after it follow on, so it must stay last.
	RecentFileBaseItemID
)

// SetupMenuBar installs the application's menu bar for the window.
func SetupMenuBar(wnd *unison.Window) {
	unison.DefaultMenuFactory().BarForWindow(wnd, func(bar unison.Menu) {
		unison.InsertStdMenus(bar, ShowAbout, nil, nil)
		if std := bar.Item(unison.PreferencesItemID); std != nil {
			std.Menu().RemoveItem(std.Index())
		}
		setupFileMenu(bar.Menu(unison.FileMenuID))
		setupEditMenu(bar.Menu(unison.EditMenuID))
	})
}

func setupFileMenu(m unison.Menu) {
	f := m.Factory()
	m.InsertItem(0, newWorldAction().NewMenuItem(f))
	m.InsertItem(1, openAction().NewMenuItem(f))
	m.InsertMenu(2, f.NewMenu(RecentFilesMenuID, i18n.Text("Open Recent"), updateRecentFilesMenu))
	i := m.Item(unison.CloseItemID).Index()
	m.RemoveItem(i)
	m.InsertItem(i, closeAction().NewMenuItem(f))
	m.InsertSeparator(i+1, false)
	m.InsertItem(i+2, saveAction().NewMenuItem(f))
	m.InsertItem(i+3, saveAsAction().NewMenuItem(f))
	m.InsertSeparator(i+4, false)
	m.InsertItem(i+5, exportImageAction().NewMenuItem(f))
}

func setupEditMenu(m unison.Menu) {
	f := m.Factory()
	m.InsertItem(0, undoAction().NewMenuItem(f))
	m.InsertItem(1, redoAction().NewMenuItem(f))
	m.InsertSeparator(2, false)
}

func updateRecentFilesMenu(m unison.Menu) {
	m.RemoveAll()
	f := m.Factory()
	list := settings.Global().ListRecentFiles()
	if len(list) == 0 {
		m.InsertItem(-1, f.NewItem(0, i18n.Text("No recent files available"), unison.KeyBinding{},
			func(unison.MenuItem) bool { return false }, nil))
		return
	}
	counts := make(map[string]int, len(list))
	for _, one := range list {
		counts[filepath.Base(one)]++
	}
	for i, one := range list {
		title := filepath.Base(one)
		if counts[title] > 1 {
			title = one
		}
		m.InsertItem(-1, openRecentAction(i, title, one).NewMenuItem(f))
	}
}
