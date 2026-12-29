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
	"bytes"
	"context"
	"math"
	"path/filepath"
	"slices"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xfilepath"
	"github.com/richardwilkes/toolbox/v3/xmath"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

var (
	_ FileBackedDockable = &WorldDockable{}
	_ KeyedDockable      = &WorldDockable{}
	_ closeObserver      = &WorldDockable{}
	_ MapDockable        = &WorldDockable{}
)

// WorldDockable is the document for a world. It owns the world's spec.
type WorldDockable struct {
	unison.Panel
	spec      *spec.Spec
	editor    specEditor // What changes the spec
	mapView   *MapView
	generator generator
	atlas     *gen.Atlas // Holds the maps of the world as the spec describes it now
	status    *generationPanel
	notice    *unison.Panel // Shown while the file was saved by another version of the generator, until dismissed
	path      string        // Empty until the world has been saved
	current   bool          // True once the map shown is of the world as the spec describes it now
	// savedData is the spec as it was when created, loaded or last saved, in the form it is saved in.
	savedData []byte
}

// NewWorldDockable creates a WorldDockable for a new world with a random seed.
func NewWorldDockable() *WorldDockable {
	return newWorldDockable(spec.New(seed.RandomText(), gen.Version), "")
}

// NewWorldDockableFromFile creates a WorldDockable for the world in the file.
func NewWorldDockableFromFile(filePath string) (*WorldDockable, error) {
	s, err := spec.Load(nil, filePath)
	if err != nil {
		return nil, err
	}
	return newWorldDockable(s, filePath), nil
}

func newWorldDockable(s *spec.Spec, filePath string) *WorldDockable {
	d := &WorldDockable{
		spec: s,
		path: filePath,
	}
	d.Self = d
	d.editor = specEditor{
		spec: s,
		undo: unison.NewUndoManager(maxUndoEdits, func(err error) { errs.Log(err) }),
		changed: func() {
			UpdateTitleForDockable(d)
			d.Regenerate()
			documentsChanged()
		},
	}
	d.savedData = d.data()
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.addContent()
	installSaveHandlers(d.AsPanel(), func() *WorldDockable { return d })
	d.Regenerate()
	return d
}

// installSaveHandlers has the panel carry out the save commands on the world, which may be nil.
func installSaveHandlers(p *unison.Panel, world func() *WorldDockable) {
	p.InstallCmdHandlers(SaveItemID, func(_ any) bool {
		d := world()
		return d != nil && d.needsSave()
	}, func(_ any) { world().Save(false) })
	p.InstallCmdHandlers(SaveAsItemID, func(_ any) bool { return world() != nil }, func(_ any) { world().Save(true) })
}

// needsSave returns true if saving the world would do anything.
func (d *WorldDockable) needsSave() bool {
	// Saving a world from another version of the generator records that it is now a world of this one.
	return d.path == "" || d.Modified() || d.spec.GenVersion != gen.Version || Workspace.Inspector.pending()
}

// addContent adds the toolbar, the map and the status row. The map can take the keyboard focus, which is needed for
// commands such as Save, since they are routed through the focus.
func (d *WorldDockable) addContent() {
	global := settings.Global()
	d.mapView = NewMapView(&MapFrames{
		Flat: render.Fit(render.Equirectangular{}, 2048, 1024),
		// The globe faces where the equator crosses longitude 0, which is in the middle of the flat map.
		Globe: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 1024),
	}, global.MapGlobe, global.MapStyle, render.NewOverlays(global.MapOverlays...))
	d.mapView.OpenCallback = d.OpenNode
	d.AddChild(newMapToolbar(d.mapView))
	if d.spec.GenVersion != gen.Version {
		d.notice = d.newVersionNotice()
		d.AddChild(d.notice)
	}
	d.AddChild(d.mapView)
	d.status = newGenerationPanel(func() {
		// The maps of the world's nodes cannot be generated without the world's.
		reason := i18n.Text("Generation was canceled")
		d.generator.cancel()
		d.status.showStopped(reason)
		for _, tab := range d.nodeTabs() {
			tab.cancelGeneration(reason)
		}
	}, d.Regenerate, d.mapView)
	d.generator = generator{
		post:     unison.InvokeTask,
		progress: d.status.showProgress,
		done:     d.generated,
	}
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
}

// newVersionNotice returns a panel that warns that the world may not be what it was when it was saved.
func (d *WorldDockable) newVersionNotice() *unison.Panel {
	dismiss := unison.NewButton()
	dismiss.SetTitle(i18n.Text("Dismiss"))
	dismiss.ClickCallback = d.dismissNotice
	_, size, _ := dismiss.Sizes(geom.Size{})
	label := newWrappingLabel(size.Height)
	label.Drawable = &unison.DrawableSVG{
		SVG:  unison.TriangleExclamationSVG,
		Size: geom.NewSize(label.Font.Baseline(), label.Font.Baseline()).Ceil(),
	}
	label.SetTitle(i18n.Text("This world was saved by a different version of the generator and may have changed"))
	return newRow(label, dismiss)
}

func (d *WorldDockable) dismissNotice() {
	if d.notice == nil {
		return
	}
	hadFocus := d.notice.HasInSelfOrDescendants(func(p *unison.Panel) bool { return p.Focused() })
	if hadFocus {
		d.mapView.RequestFocus()
	}
	d.notice.RemoveFromParent()
	d.notice = nil
	d.MarkForLayoutAndRedraw()
}

// newRow returns a panel that lays the label and the other panel out side by side.
func newRow(label *unison.Label, other unison.Paneler) *unison.Panel {
	row := unison.NewPanel()
	row.SetBorder(unison.NewEmptyBorder(unison.StdInsets()))
	row.SetLayout(&unison.FlexLayout{
		Columns:  2,
		HSpacing: unison.StdHSpacing,
	})
	row.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	row.AddChild(label)
	row.AddChild(other)
	return row
}

// newWrappingLabel returns a label that takes up whatever width there is and shows its text on as many lines as that
// calls for, broken between words. It is never less than minHeight tall.
func newWrappingLabel(minHeight float32) *unison.Label {
	label := unison.NewLabel()
	// indent is how far in the text starts, which leaves room for the label's drawable.
	indent := func() float32 {
		if label.Drawable == nil {
			return 0
		}
		return label.Drawable.LogicalSize().Width + label.Gap
	}
	lines := func(width float32) []*unison.Text {
		return unison.NewTextWrappedLines(label.String(), &label.TextDecoration, width-indent())
	}
	label.SetSizer(func(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
		count := 1
		if hint.Width > 0 {
			count = len(lines(hint.Width))
		}
		size := geom.NewSize(0, max(minHeight, float32(count)*label.Font.LineHeight())).Ceil()
		return size, size, unison.MaxSize(size)
	})
	label.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		rect := label.ContentRect(false)
		wrapped := lines(rect.Width)
		lineHeight := label.Font.LineHeight()
		rect.Y += max(xmath.Floor((rect.Height-float32(len(wrapped))*lineHeight)/2), 0)
		rect.Height = lineHeight
		drawable := label.Drawable
		for _, line := range wrapped {
			unison.DrawLabel(gc, rect, label.HAlign, label.VAlign, label.Font, line, label.OnBackgroundInk,
				label.BackgroundInk, drawable, label.Side, label.Gap, false)
			if drawable != nil {
				// Only the first line has the drawable beside it, and the rest line up with its text.
				rect.X += indent()
				rect.Width -= indent()
				drawable = nil
			}
			rect.Y += lineHeight
		}
	}
	label.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	return label
}

// Regenerate generates the world from the spec as it is now, and the nodes of it that have tabs, and shows the results
// as they are ready, abandoning any generation that is already running.
func (d *WorldDockable) Regenerate() {
	atlas := gen.NewAtlas(d.spec)
	d.atlas = atlas
	d.current = false
	d.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
		return atlas.Node(ctx, spec.WorldPath, progress)
	})
	d.status.showProgress("", 0)
	for _, tab := range d.nodeTabs() {
		tab.regenerate()
	}
}

// regenerateNode generates the map of a node's tab again. If the world's own map is neither up to date nor on its way,
// that is generated too, since the tab shows the world's map around the node's.
func (d *WorldDockable) regenerateNode(tab *NodeDockable) {
	if d.current || d.Generating() {
		tab.regenerate()
	} else {
		d.Regenerate()
	}
}

func (d *WorldDockable) generated(m *gen.Map, err error) {
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the world", err))
		d.status.showStopped(i18n.Text("The world could not be generated"))
		return
	}
	d.status.clear()
	d.current = true
	d.mapView.SetMap(m)
	for _, tab := range d.nodeTabs() {
		if tab.update() {
			UpdateTitleForDockable(tab)
		} else {
			closeDockable(tab)
		}
	}
	documentsChanged()
}

// Generating implements MapDockable.
func (d *WorldDockable) Generating() bool {
	return d.generator.current != nil
}

// Spec returns a copy of the world's spec.
func (d *WorldDockable) Spec() *spec.Spec {
	return d.spec.Clone()
}

// World implements MapDockable.
func (d *WorldDockable) World() *WorldDockable {
	return d
}

// NodePath implements MapDockable.
func (d *WorldDockable) NodePath() spec.Path {
	return spec.WorldPath
}

// MapView implements MapDockable.
func (d *WorldDockable) MapView() *MapView {
	return d.mapView
}

// OpenNode brings the tab for the node of the world to the front, first opening it beside the world's if need be. It
// does nothing if the world's map has no such node.
func (d *WorldDockable) OpenNode(path spec.Path) {
	if path == spec.WorldPath {
		ActivateDockable(d)
		return
	}
	for _, tab := range d.nodeTabs() {
		if tab.path == path {
			ActivateDockable(tab)
			return
		}
	}
	dc := unison.Ancestor[*unison.DockContainer](d)
	tab := newNodeDockable(d, path)
	if dc == nil || tab == nil {
		return
	}
	// The tab goes after those of the world's nodes that already follow it.
	dockables := dc.Dockables()
	index := slices.Index(dockables, unison.Dockable(d)) + 1
	for index < len(dockables) {
		if other, ok := dockables[index].(*NodeDockable); !ok || other.world != d {
			break
		}
		index++
	}
	dc.Stack(tab, index)
	documentsChanged()
	ActivateDockable(tab)
}

// nodeTabs returns the open tabs for the nodes of the world, other than the world itself.
func (d *WorldDockable) nodeTabs() []*NodeDockable {
	var tabs []*NodeDockable
	for _, one := range AllDockables() {
		if tab, ok := one.(*NodeDockable); ok && tab.world == d {
			tabs = append(tabs, tab)
		}
	}
	return tabs
}

// closing implements closeObserver.
func (d *WorldDockable) closing() {
	d.generator.cancel()
	for _, tab := range d.nodeTabs() {
		closeDockable(tab)
	}
}

// DockKey implements KeyedDockable.
func (d *WorldDockable) DockKey() string {
	if d.path == "" {
		return ""
	}
	return fileDockKeyPrefix + d.path
}

// TitleIcon implements unison.Dockable.
func (d *WorldDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.DocumentSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable. A world that has never been saved goes by its seed.
func (d *WorldDockable) Title() string {
	if d.path != "" {
		return xfilepath.BaseName(d.path)
	}
	if d.spec.Seed != "" {
		return d.spec.Seed
	}
	return i18n.Text("Untitled")
}

// Tooltip implements unison.Dockable.
func (d *WorldDockable) Tooltip() string {
	return d.path
}

// Modified implements unison.Dockable.
func (d *WorldDockable) Modified() bool {
	return !bytes.Equal(d.savedData, d.data())
}

func (d *WorldDockable) data() []byte {
	data, err := jio.Marshal(d.spec)
	if err != nil {
		errs.Log(err)
	}
	return data
}

// MayAttemptClose implements unison.TabCloser.
func (d *WorldDockable) MayAttemptClose() bool {
	return true
}

// AttemptClose implements unison.TabCloser.
func (d *WorldDockable) AttemptClose() bool {
	Workspace.Inspector.commit()
	if !attemptSaveIfModified(d) {
		return false
	}
	closeDockable(d)
	return true
}

// BackingFilePath implements FileBackedDockable.
func (d *WorldDockable) BackingFilePath() string {
	return d.path
}

// Save implements FileBackedDockable.
func (d *WorldDockable) Save(saveAs bool) bool {
	Workspace.Inspector.commit()
	filePath := d.path
	if saveAs || filePath == "" {
		var initialDir string
		if filePath != "" {
			initialDir = filepath.Dir(filePath)
		}
		var ok bool
		if filePath, ok = chooseFileToSave(initialDir, xfilepath.SanitizeName(d.Title())+spec.Extension, spec.Extension,
			settings.WorldsLastDirKey); !ok {
			return false
		}
		if other := LocateFileBackedDockable(filePath); other != nil && other != FileBackedDockable(d) {
			unison.ErrorDialogWithMessage(i18n.Text("Unable to save\n%s", filePath),
				i18n.Text("That file is open in another tab."))
			return false
		}
	}
	previousVersion := d.spec.GenVersion
	d.spec.GenVersion = gen.Version
	if err := d.spec.Save(filePath); err != nil {
		d.spec.GenVersion = previousVersion
		unison.ErrorDialogWithError(i18n.Text("Unable to save\n%s", filePath), err)
		return false
	}
	d.path = filePath
	d.savedData = d.data()
	d.dismissNotice()
	settings.Global().AddRecentFile(filePath)
	saveSettings()
	UpdateTitleForDockable(d)
	documentsChanged()
	return true
}
