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

// newViewAction returns the action that opens another view of the active world.
func newViewAction() *unison.Action {
	return &unison.Action{
		ID:              NewViewItemID,
		Title:           i18n.Text("New View"),
		KeyBinding:      unison.KeyBinding{KeyCode: unison.KeyN, Modifiers: mod.Shift | mod.OSMenuCommand()},
		EnabledCallback: func(_ *unison.Action, _ any) bool { return activeWorld() != nil },
		ExecuteCallback: func(_ *unison.Action, _ any) {
			if world := activeWorld(); world != nil {
				world.NewView()
			}
		},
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
			_, ok := ActiveDocument().(unison.TabCloser)
			return ok
		},
		ExecuteCallback: func(_ *unison.Action, _ any) {
			if wnd := unison.ActiveWindow(); wnd != Workspace.Window {
				wnd.AttemptClose()
			} else if tc, ok := ActiveDocument().(unison.TabCloser); ok && tc.MayAttemptClose() {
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

func exportImageAction() *unison.Action {
	return &unison.Action{
		ID:              ExportImageItemID,
		Title:           i18n.Text("Export Image…"),
		EnabledCallback: func(_ *unison.Action, _ any) bool { return exportSource() != nil },
		ExecuteCallback: func(_ *unison.Action, _ any) { exportImage() },
	}
}

// undoAction returns the action that undoes the last edit to the active world or, while something typed into the
// inspector has yet to become an edit, discards that.
func undoAction() *unison.Action {
	return &unison.Action{
		ID:         UndoItemID,
		Title:      unison.CannotUndoTitle(),
		KeyBinding: unison.KeyBinding{KeyCode: unison.KeyZ, Modifiers: mod.OSMenuCommand()},
		EnabledCallback: func(action *unison.Action, _ any) bool {
			mgr := activeUndoManager()
			switch {
			case mgr == nil:
				action.Title = unison.CannotUndoTitle()
				return false
			case Workspace.Inspector.pending():
				action.Title = i18n.Text("Undo Typing")
				return true
			default:
				action.Title = mgr.UndoTitle()
				return mgr.CanUndo()
			}
		},
		ExecuteCallback: func(_ *unison.Action, _ any) {
			if mgr := activeUndoManager(); mgr != nil && !Workspace.Inspector.revert() {
				mgr.Undo()
			}
		},
	}
}

// redoAction returns the action that redoes the edit to the active world that was last undone.
func redoAction() *unison.Action {
	return &unison.Action{
		ID:         RedoItemID,
		Title:      unison.CannotRedoTitle(),
		KeyBinding: unison.KeyBinding{KeyCode: unison.KeyY, Modifiers: mod.OSMenuCommand()},
		EnabledCallback: func(action *unison.Action, _ any) bool {
			mgr := activeUndoManager()
			if mgr == nil || Workspace.Inspector.pending() {
				action.Title = unison.CannotRedoTitle()
				return false
			}
			action.Title = mgr.RedoTitle()
			return mgr.CanRedo()
		},
		ExecuteCallback: func(_ *unison.Action, _ any) {
			if mgr := activeUndoManager(); mgr != nil && !Workspace.Inspector.pending() {
				mgr.Redo()
			}
		},
	}
}

// activeUndoManager returns the undo manager of the active world, wherever in the workspace the keyboard focus is, or
// nil if there is no such world or the workspace isn't the active window.
func activeUndoManager() *unison.UndoManager {
	if unison.ActiveWindow() == Workspace.Window {
		if world := activeWorld(); world != nil {
			return world.editor.undo
		}
	}
	return nil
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
