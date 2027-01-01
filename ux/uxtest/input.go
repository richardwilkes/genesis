// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package uxtest

import (
	"path/filepath"
	"testing"

	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// ChooseMenuItem opens the menu of the window's menu bar that holds the item with the given ID and clicks the item, as
// a user would. The item does nothing if it is disabled, in which case the menu is left open.
func ChooseMenuItem(t testing.TB, screen *unison.HeadlessScreen, wnd *unison.Window, id int) {
	t.Helper()
	var title *unison.Panel
	var index int
	screen.Do(func() {
		bar := unison.DefaultMenuFactory().BarForWindowNoCreate(wnd)
		root, ok := wnd.Content().Parent().Self.(interface{ MenuBar() *unison.Panel })
		if bar == nil || !ok {
			return
		}
		if item := bar.Item(id); item != nil {
			index = item.Index()
			for i, panel := range menuItemPanels(root.MenuBar()) {
				if menu := bar.ItemAtIndex(i).SubMenu(); menu != nil && menu.ID() == item.Menu().ID() {
					title = panel
				}
			}
		}
	})
	if title == nil {
		t.Fatalf("no menu in the menu bar has an item with the ID %d", id)
	}
	screen.Click(screen.PanelCenter(title))
	clickOpenMenuItem(t, screen, wnd, index)
}

// ChoosePopupItem clicks the popup menu and then the item at the index in the menu that opens.
func ChoosePopupItem(t testing.TB, screen *unison.HeadlessScreen, popup unison.Paneler, index int) {
	t.Helper()
	var wnd *unison.Window
	screen.Do(func() { wnd = popup.AsPanel().Window() })
	screen.Click(screen.PanelCenter(popup))
	clickOpenMenuItem(t, screen, wnd, index)
}

// ChooseContextItem right-clicks the point of the screen and then clicks the item at the index in the contextual menu
// that opens for the window.
func ChooseContextItem(t testing.TB, screen *unison.HeadlessScreen, wnd *unison.Window, pt geom.Point, index int) {
	t.Helper()
	screen.ClickWith(pt, unison.ButtonRight, mod.None)
	clickOpenMenuItem(t, screen, wnd, index)
}

func clickOpenMenuItem(t testing.TB, screen *unison.HeadlessScreen, wnd *unison.Window, index int) {
	t.Helper()
	menus := screen.MenuWindows(wnd)
	if len(menus) != 1 {
		t.Fatalf("expected 1 open menu, have %d", len(menus))
	}
	var item *unison.Panel
	screen.Do(func() {
		if panels := menuItemPanels(menus[0].Content()); index < len(panels) {
			item = panels[index]
		}
	})
	if item == nil {
		t.Fatalf("the open menu has no item %d", index)
	}
	screen.Click(screen.PanelCenter(item))
}

// menuItemPanels returns the panels of the items of a menu, or of the menu bar, separators included. Unison puts them
// within a scroll panel.
func menuItemPanels(menu *unison.Panel) []*unison.Panel {
	if scrolls := PanelsOfType[*unison.ScrollPanel](menu); len(scrolls) != 0 && scrolls[0].Content() != nil {
		return scrolls[0].Content().AsPanel().Children()
	}
	return nil
}

// Dialog returns the modal dialog that is up, or nil if there is none.
func Dialog(screen *unison.HeadlessScreen) *unison.Dialog {
	var dialog *unison.Dialog
	screen.Do(func() {
		if wnd := unison.ActiveWindow(); wnd != nil {
			dialog, _ = wnd.ClientData()[unison.DialogClientDataKey].(*unison.Dialog) //nolint:errcheck // nil is fine
		}
	})
	return dialog
}

// AnswerDialog clicks the button of the modal dialog that is up that gives the response, such as
// unison.ModalResponseOK.
func AnswerDialog(t testing.TB, screen *unison.HeadlessScreen, response int) {
	t.Helper()
	dialog := Dialog(screen)
	if dialog == nil {
		t.Fatal("no dialog is up")
	}
	screen.Click(screen.PanelCenter(dialog.Button(response)))
}

// AnswerSaveDialog enters the name of a file in the save dialog that is up and accepts it. The name may hold the path
// to a directory from the one the dialog shows. Returns the name that the dialog offered.
func AnswerSaveDialog(t testing.TB, screen *unison.HeadlessScreen, name string) (offered string) {
	t.Helper()
	dialog := Dialog(screen)
	if dialog == nil {
		t.Fatal("no dialog is up")
	}
	var fields []*unison.Field
	screen.Do(func() {
		if fields = PanelsOfType[*unison.Field](dialog.Window().Content()); len(fields) == 1 {
			offered = fields[0].Text()
		}
	})
	if len(fields) != 1 {
		t.Fatalf("the dialog has %d fields, not the 1 of a save dialog", len(fields))
	}
	EnterText(screen, fields[0], filepath.FromSlash(name))
	return offered
}

// EnterText clicks the field, replaces its text and presses the Enter key.
func EnterText(screen *unison.HeadlessScreen, field unison.Paneler, text string) {
	screen.Click(screen.PanelCenter(field))
	screen.KeyPress(unison.KeyA, mod.OSMenuCommand())
	screen.Type(text)
	screen.KeyPress(unison.KeyReturn, mod.None)
}
