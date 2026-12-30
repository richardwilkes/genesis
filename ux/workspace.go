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
	"strings"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/side"
)

const (
	// fileDockKeyPrefix starts the dock key of a dockable that is backed by a file. The path of the file follows it.
	fileDockKeyPrefix = "file:"

	defaultNavigatorWidth = 300
	defaultInspectorWidth = 320
	minWorkspaceFrameSize = 100
)

// Workspace holds the main window and its docks.
var Workspace struct {
	Window       *unison.Window
	TopDock      *unison.Dock
	Navigator    *Navigator
	DocumentDock *DocumentDock
	Inspector    *Inspector
	// activeContainer is the document container that last had the keyboard focus. It may no longer be in the dock.
	activeContainer *unison.DockContainer
	activeDocument  unison.Dockable // What ActiveDocument last returned to followActiveDocument
	pendingFiles    []string        // Files to open once ready is true
	shown           int             // How many times limitRegions has looked for the tabs in front
	ready           bool            // True once the layout has been restored
	limiting        bool            // True while limitRegions is at work
}

// KeyedDockable is a unison.Dockable that can be put back where it was when the workspace's layout is restored.
type KeyedDockable interface {
	unison.Dockable
	// DockKey returns the key to record the dockable under, or an empty string if it should not be restored.
	DockKey() string
}

// MapDockable is a document that shows the map of one node of a world.
type MapDockable interface {
	unison.Dockable
	// World returns the document of the world that the node is part of, which is this one if it is the world itself.
	World() *WorldDockable
	// NodePath returns the path of the node.
	NodePath() spec.Path
	// MapView returns the view of the map.
	MapView() *MapView
	// Generating returns true while the map the document is to show is being generated.
	Generating() bool
}

// closeObserver is a unison.Dockable that needs to know when it is about to be closed.
type closeObserver interface {
	unison.Dockable
	closing()
}

// InitWorkspace initializes the Workspace singleton.
func InitWorkspace(wnd *unison.Window) {
	Workspace.ready = false
	Workspace.Window = wnd
	Workspace.TopDock = unison.NewDock()
	Workspace.Navigator = NewNavigator()
	Workspace.DocumentDock = NewDocumentDock()
	Workspace.Inspector = NewInspector()
	Workspace.activeContainer = nil
	Workspace.activeDocument = nil
	Workspace.limiting = false
	openMapCache()
	wnd.RegisterForDragTypes(unison.DockDragTypes()...)
	wnd.SetContent(Workspace.TopDock)
	Workspace.TopDock.DockTo(Workspace.Navigator, nil, side.Left)
	Workspace.TopDock.DockTo(Workspace.DocumentDock, unison.Ancestor[*unison.DockContainer](Workspace.Navigator),
		side.Right)
	Workspace.TopDock.DockTo(Workspace.Inspector, unison.Ancestor[*unison.DockContainer](Workspace.DocumentDock),
		side.Right)
	Workspace.TopDock.FocusChangeInHierarchyCallback = func(from, to *unison.Panel) {
		Workspace.TopDock.DefaultFocusChangeInHierarchy(from, to)
		// The focus moves when another tab is brought to the front, which may be one whose region's map was let go.
		if limitRegions() {
			documentsChanged()
		}
		// Going back to a document from another part of the workspace selects what it shows again.
		returned := focusedDocumentContainer() != nil && (from == nil || !isWithinDocumentDock(from))
		if followActiveDocument(returned) {
			Workspace.Inspector.sync()
		}
	}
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
	layout := Workspace.TopDock.RootDockLayout().FindLayout(unison.Ancestor[*unison.DockContainer](Workspace.Inspector))
	layout.SetDividerPosition(max(layout.DividerMaximum()-defaultInspectorWidth, 0))
	xos.SafeCall(restoreDockState, func(err error) { slog.Warn("unable to restore the workspace", "error", err) })
	Workspace.ready = true
	files := Workspace.pendingFiles
	Workspace.pendingFiles = nil
	documentsChanged()
	OpenFiles(files)
}

// documentsChanged brings the rest of the workspace up to date after a document has been opened or closed, or its
// title, spec or map has changed.
func documentsChanged() {
	limitRegions()
	Workspace.Navigator.sync()
	followActiveDocument(false)
	Workspace.Inspector.sync()
	syncHighlights()
}

// followActiveDocument has the navigator select what the active document shows if another document has become the
// active one or force is true, in which case it returns true.
func followActiveDocument(force bool) bool {
	if dc := focusedDocumentContainer(); dc != nil {
		Workspace.activeContainer = dc
	}
	d := ActiveDocument()
	if d == Workspace.activeDocument && !force {
		return false
	}
	Workspace.activeDocument = d
	if md, ok := d.(MapDockable); ok {
		Workspace.Navigator.followDocument(md)
	}
	return true
}

// restoreDockState puts the docks back the way they were when the workspace was last closed, reopening the files that
// were open, and returns the focus to the document that had it.
func restoreDockState() {
	global := settings.Global()
	// A layout that lacks any of the parts, such as one from before there was an inspector, would leave no way to get
	// it back.
	keys := dockStateKeys(global.TopDockState)
	if slices.Contains(keys, NavigatorDockKey) && slices.Contains(keys, DocumentsDockKey) &&
		slices.Contains(keys, InspectorDockKey) {
		global.TopDockState.Apply(Workspace.TopDock, func(key string) unison.Dockable {
			switch key {
			case NavigatorDockKey:
				return Workspace.Navigator
			case DocumentsDockKey:
				return Workspace.DocumentDock
			case InspectorDockKey:
				return Workspace.Inspector
			default:
				return nil
			}
		})
	}
	documents := make(map[string]unison.Dockable)
	for _, key := range dockStateKeys(global.DocDockState) {
		documents[key] = reopenDocument(key)
	}
	if len(documents) == 0 {
		return
	}
	global.DocDockState.Apply(Workspace.DocumentDock.Dock, func(key string) unison.Dockable { return documents[key] })
	d, ok := documents[global.FocusedDockKey]
	if !ok {
		d = ActiveDockable()
	}
	if d != nil {
		ActivateDockable(d)
	}
}

// reopenDocument returns a new dockable for the document recorded under the key or, if it cannot be opened, one that
// says so.
func reopenDocument(key string) unison.Dockable {
	filePath, ok := strings.CutPrefix(key, fileDockKeyPrefix)
	if !ok {
		return newUnavailableDockable(key)
	}
	d, err := loadDockable(filePath)
	if err != nil {
		errs.Log(errs.NewWithCause("unable to reopen file", err), "path", filePath)
		return newUnavailableDockable(filePath)
	}
	return d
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

// isWorkspaceAllowedToClose gives the user the chance to save each document with unsaved changes. Nothing is closed
// until all of them have been dealt with, so canceling leaves the workspace as it was.
func isWorkspaceAllowedToClose() bool {
	Workspace.Inspector.commit()
	all := AllDockables()
	for _, d := range all {
		if tc, ok := d.(unison.TabCloser); ok && !tc.MayAttemptClose() {
			return false
		}
		if fbd, ok := d.(FileBackedDockable); ok && !attemptSaveIfModified(fbd) {
			return false
		}
	}
	// The tabs for the nodes of a world are not restored, so the world stands in for them.
	active := ActiveDocument()
	if world := activeWorld(); world != nil {
		active = world
	}
	// Close what won't be restored before recording the layout, so that it holds no empty areas.
	for _, d := range all {
		if dockKeyFor(d) == "" {
			closeDockable(d)
		}
	}
	global := settings.Global()
	global.TopDockState = unison.NewDockState(Workspace.TopDock, dockKeyFor)
	global.DocDockState = unison.NewDockState(Workspace.DocumentDock.Dock, dockKeyFor)
	global.FocusedDockKey = dockKeyFor(active)
	for _, d := range AllDockables() {
		closeDockable(d)
	}
	return true
}

func workspaceWillClose() {
	if aboutWnd != nil {
		aboutWnd.Dispose()
	}
	if settingsWnd != nil {
		settingsWnd.Dispose()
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

// AllDockables returns the dockables in the document dock.
func AllDockables() []unison.Dockable {
	var all []unison.Dockable
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		all = append(all, dc.Dockables()...)
		return false
	})
	return all
}

// ActiveDockable returns the current dockable of the document container that has the keyboard focus or, if nothing in
// the workspace has it, of the first one. Returns nil if the focus is elsewhere or no documents are open.
func ActiveDockable() unison.Dockable {
	if Workspace.Window.CurrentFocus() != nil {
		if dc := focusedDocumentContainer(); dc != nil {
			return dc.CurrentDockable()
		}
		return nil
	}
	if dc := firstDocumentContainer(); dc != nil {
		return dc.CurrentDockable()
	}
	return nil
}

// ActiveDocument returns the current dockable of the document container that has the keyboard focus or, while the focus
// is elsewhere, of the one that last had it. Returns nil if no documents are open.
func ActiveDocument() unison.Dockable {
	if dc := activeDocumentContainer(); dc != nil {
		return dc.CurrentDockable()
	}
	return nil
}

// activeWorld returns the world that the active document shows some part of, or nil if there is none.
func activeWorld() *WorldDockable {
	if d, ok := ActiveDocument().(MapDockable); ok {
		return d.World()
	}
	return nil
}

func activeDocumentContainer() *unison.DockContainer {
	if dc := focusedDocumentContainer(); dc != nil {
		return dc
	}
	// A container that is removed from its dock has its Dock cleared.
	if dc := Workspace.activeContainer; dc != nil && dc.Dock == Workspace.DocumentDock.Dock {
		return dc
	}
	return firstDocumentContainer()
}

func focusedDocumentContainer() *unison.DockContainer {
	dc := unison.AncestorOrSelf[*unison.DockContainer](Workspace.Window.CurrentFocus())
	if dc != nil && dc.Dock == Workspace.DocumentDock.Dock {
		return dc
	}
	return nil
}

func isWithinDocumentDock(p *unison.Panel) bool {
	return unison.AncestorOrSelf[*DocumentDock](p) != nil
}

func firstDocumentContainer() *unison.DockContainer {
	var first *unison.DockContainer
	Workspace.DocumentDock.RootDockLayout().ForEachDockContainer(func(dc *unison.DockContainer) bool {
		first = dc
		return true
	})
	return first
}

// DisplayNewDockable adds the dockable to the document dock, beside the active document if there is one, and activates
// it.
func DisplayNewDockable(d unison.Dockable) {
	if dc := activeDocumentContainer(); dc != nil {
		dc.Stack(d, -1)
	} else {
		Workspace.DocumentDock.DockTo(d, nil, side.Right)
	}
	documentsChanged()
	ActivateDockable(d)
}

// ActivateDockable brings the dockable to the front and gives it the keyboard focus.
func ActivateDockable(d unison.Dockable) {
	// Each dock the dockable is within may have another container maximized or, in the case of the document dock, be
	// behind another tab itself.
	var current unison.Paneler = d
	for dc := unison.Ancestor[*unison.DockContainer](d); dc != nil; dc = unison.Ancestor[*unison.DockContainer](dc) {
		if dc.Dock.MaximizedContainer != nil && dc.Dock.MaximizedContainer != dc {
			dc.Dock.Restore()
		}
		if one := unison.AncestorOrSelf[unison.Dockable](current); one != nil {
			dc.SetCurrentDockable(one)
		}
		current = dc
	}
	Workspace.Window.ToFront()
}

// UpdateTitleForDockable updates the tab of the dockable after a change to its title or to whether it is modified.
func UpdateTitleForDockable(d unison.Dockable) {
	if dc := unison.Ancestor[*unison.DockContainer](d); dc != nil {
		dc.UpdateTitle(d)
	}
}

// closeDockable closes the dockable without asking about unsaved changes.
func closeDockable(d unison.Dockable) {
	if co, ok := d.(closeObserver); ok {
		co.closing()
	}
	if dc := unison.Ancestor[*unison.DockContainer](d); dc != nil {
		dc.Close(d)
	}
	documentsChanged()
}
