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
	"path/filepath"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xfilepath"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

var (
	_ FileBackedDockable = &WorldDockable{}
	_ KeyedDockable      = &WorldDockable{}
)

// WorldDockable is the document for a world. It owns the world's spec.
type WorldDockable struct {
	unison.Panel
	spec    *spec.Spec
	mapView *MapView
	path    string // Empty until the world has been saved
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
	d.savedData = d.data()
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.addContent()
	d.InstallCmdHandlers(SaveItemID, func(_ any) bool { return d.path == "" || d.Modified() },
		func(_ any) { d.Save(false) })
	d.InstallCmdHandlers(SaveAsItemID, unison.AlwaysEnabled, func(_ any) { d.Save(true) })
	d.generate()
	return d
}

// addContent adds the map and the status line below it. The map can take the keyboard focus, which is needed for commands
// such as Save, since they are routed through the focus.
func (d *WorldDockable) addContent() {
	frame := render.Fit(render.Equirectangular{}, 2048, 1024)
	d.mapView = NewMapView(&frame, style.DefaultStyle, render.NewOverlays(overlay.Rivers, overlay.Coastline))
	d.mapView.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		VAlign: align.Fill,
		HGrab:  true,
		VGrab:  true,
	})
	d.AddChild(d.mapView)
	status := newStatusLine()
	d.mapView.HoverCallback = func(text string) {
		status.SetTitle(text)
		status.MarkForRedraw()
	}
	d.AddChild(status)
}

// newStatusLine returns a label that takes up one line and whatever width there is no matter what its text is, so that
// the text can change without disturbing the layout.
func newStatusLine() *unison.Label {
	status := unison.NewLabel()
	status.SetBorder(unison.NewEmptyBorder(unison.StdInsets()))
	status.SetSizer(func(_ geom.Size) (minSize, prefSize, maxSize geom.Size) {
		size := geom.NewSize(0, status.Font.LineHeight()).Add(status.Border().Insets().Size()).Ceil()
		return size, size, unison.MaxSize(size)
	})
	status.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	return status
}

// generate generates the world and shows it.
func (d *WorldDockable) generate() {
	m, err := gen.NewAtlas(d.spec).Node(context.Background(), spec.WorldPath, nil)
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the world", err))
	}
	d.mapView.SetMap(m)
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
	if err := d.spec.Save(filePath); err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to save\n%s", filePath), err)
		return false
	}
	d.path = filePath
	d.savedData = d.data()
	settings.Global().AddRecentFile(filePath)
	saveSettings()
	UpdateTitleForDockable(d)
	return true
}
