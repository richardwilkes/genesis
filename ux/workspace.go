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
	"log/slog"
	"slices"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/side"
)

const (
	defaultNavigatorWidth = 300
	minWorkspaceFrameSize = 100
)

// Workspace holds the main window and its docks.
var Workspace struct {
	Window       *unison.Window
	TopDock      *unison.Dock
	Navigator    *Navigator
	DocumentDock *DocumentDock
}

// KeyedDockable is a unison.Dockable that can be put back where it was when the workspace's layout is restored.
type KeyedDockable interface {
	unison.Dockable
	// DockKey returns the key to record the dockable under, or an empty string if it should not be restored.
	DockKey() string
}

// InitWorkspace initializes the Workspace singleton.
func InitWorkspace(wnd *unison.Window) {
	Workspace.Window = wnd
	Workspace.TopDock = unison.NewDock()
	Workspace.Navigator = NewNavigator()
	Workspace.DocumentDock = NewDocumentDock()
	wnd.RegisterForDragTypes(unison.DockDragTypes()...)
	wnd.SetContent(Workspace.TopDock)
	Workspace.TopDock.DockTo(Workspace.Navigator, nil, side.Left)
	Workspace.TopDock.DockTo(Workspace.DocumentDock, unison.Ancestor[*unison.DockContainer](Workspace.Navigator),
		side.Right)
	wnd.AllowCloseCallback = isWorkspaceAllowedToClose
	wnd.WillCloseCallback = workspaceWillClose
	// Some platforms don't resize a window immediately, and the layout can only be restored at the final size.
	wnd.ResizedCallback = finishInit
	frame := primaryDisplayUsableRect()
	if saved := settings.Global().WorkspaceFrame; saved != nil {
		frame = *saved
		frame.Width = max(frame.Width, minWorkspaceFrameSize)
		frame.Height = max(frame.Height, minWorkspaceFrameSize)
		if d := unison.BestDisplayForRect(frame); d != nil {
			frame = d.FitRectOnto(frame)
		}
	}
	wnd.SetFrameRect(frame)
	wnd.ToFront()
}

func finishInit() {
	Workspace.Window.ResizedCallback = nil
	Workspace.TopDock.RootDockLayout().SetDividerPosition(defaultNavigatorWidth)
	xos.SafeCall(restoreDockState, func(err error) { slog.Warn("unable to restore the workspace", "error", err) })
}

// restoreDockState puts the docks back the way they were when the workspace was last closed.
func restoreDockState() {
	global := settings.Global()
	// A layout that lacks either part would leave no way to get it back.
	keys := dockStateKeys(global.TopDockState)
	if slices.Contains(keys, NavigatorDockKey) && slices.Contains(keys, DocumentsDockKey) {
		global.TopDockState.Apply(Workspace.TopDock, func(key string) unison.Dockable {
			switch key {
			case NavigatorDockKey:
				return Workspace.Navigator
			case DocumentsDockKey:
				return Workspace.DocumentDock
			default:
				return nil
			}
		})
	}
}

// dockStateKeys returns the keys of the dockables the dock state records, in layout order.
func dockStateKeys(state *unison.DockState) []string {
	if state == nil {
		return nil
	}
	var keys []string
	if state.Type == unison.DockableType && state.Key != "" {
		keys = append(keys, state.Key)
	}
	for _, child := range state.Children {
		keys = append(keys, dockStateKeys(child)...)
	}
	return keys
}

func dockKeyFor(d unison.Dockable) string {
	if kd, ok := d.(KeyedDockable); ok {
		return kd.DockKey()
	}
	return ""
}

func isWorkspaceAllowedToClose() bool {
	settings.Global().TopDockState = unison.NewDockState(Workspace.TopDock, dockKeyFor)
	return true
}

func workspaceWillClose() {
	if aboutWnd != nil {
		aboutWnd.Dispose()
	}
	frame := Workspace.Window.FrameRect()
	settings.Global().WorkspaceFrame = &frame
	saveSettings()
}

func saveSettings() {
	if err := settings.Global().Save(settings.Path); err != nil {
		errs.Log(errs.NewWithCause("unable to save the settings", err), "path", settings.Path)
	}
}
