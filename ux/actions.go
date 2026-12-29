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
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

func newWorldAction() *unison.Action {
	return &unison.Action{
		ID:              NewWorldItemID,
		Title:           i18n.Text("New World"),
		KeyBinding:      unison.KeyBinding{KeyCode: unison.KeyN, Modifiers: mod.OSMenuCommand()},
		ExecuteCallback: func(_ *unison.Action, _ any) { DisplayNewDockable(NewWorldDockable()) },
	}
}

func openAction() *unison.Action {
	return &unison.Action{
		ID:              OpenItemID,
		Title:           i18n.Text("Open…"),
		KeyBinding:      unison.KeyBinding{KeyCode: unison.KeyO, Modifiers: mod.OSMenuCommand()},
		ExecuteCallback: func(_ *unison.Action, _ any) { OpenFiles(chooseFilesToOpen(settings.WorldsLastDirKey)) },
	}
}

func openRecentAction(index int, title, filePath string) *unison.Action {
	return &unison.Action{
		ID:              RecentFileBaseItemID + index,
		Title:           title,
		ExecuteCallback: func(_ *unison.Action, _ any) { OpenFile(filePath) },
	}
}

// closeAction returns the action that closes the active document or, when the active window isn't the workspace, that
// window.
func closeAction() *unison.Action {
	return &unison.Action{
		ID:         CloseTabItemID,
		Title:      i18n.Text("Close"),
		KeyBinding: unison.KeyBinding{KeyCode: unison.KeyW, Modifiers: mod.OSMenuCommand()},
		EnabledCallback: func(_ *unison.Action, _ any) bool {
			wnd := unison.ActiveWindow()
			if wnd == nil {
				return false
			}
			if wnd != Workspace.Window {
				return true
			}
			_, ok := ActiveDockable().(unison.TabCloser)
			return ok
		},
		ExecuteCallback: func(_ *unison.Action, _ any) {
			if wnd := unison.ActiveWindow(); wnd != Workspace.Window {
				wnd.AttemptClose()
			} else if tc, ok := ActiveDockable().(unison.TabCloser); ok && tc.MayAttemptClose() {
				tc.AttemptClose()
			}
		},
	}
}

func saveAction() *unison.Action {
	return newFocusAction(SaveItemID, i18n.Text("Save"),
		unison.KeyBinding{KeyCode: unison.KeyS, Modifiers: mod.OSMenuCommand()})
}

func saveAsAction() *unison.Action {
	return newFocusAction(SaveAsItemID, i18n.Text("Save As…"),
		unison.KeyBinding{KeyCode: unison.KeyS, Modifiers: mod.Shift | mod.OSMenuCommand()})
}

// newFocusAction returns an action that is carried out by the command handlers of the panel with the keyboard focus or
// of one of its ancestors.
func newFocusAction(id int, title string, binding unison.KeyBinding) *unison.Action {
	return &unison.Action{
		ID:              id,
		Title:           title,
		KeyBinding:      binding,
		EnabledCallback: unison.RouteActionToFocusEnabledFunc,
		ExecuteCallback: unison.RouteActionToFocusExecuteFunc,
	}
}
