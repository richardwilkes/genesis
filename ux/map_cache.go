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
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

// MapCacheDir is the directory that the maps which are generated are kept in, so that they need not be generated
// again. None are kept if it is empty. Set it before the workspace is initialized.
var MapCacheDir string

// mapCache keeps the maps that are generated on disk. It is nil if none are kept.
var mapCache *gen.Cache

var settingsWnd *unison.Window

// DefaultMapCacheDir returns the directory for generated maps within the user's cache directory, or an empty string
// if there is no such directory.
func DefaultMapCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, xos.AppIdentifier, "maps")
}

// openMapCache has the maps that are generated from here on kept in MapCacheDir.
func openMapCache() {
	mapCache = nil
	if MapCacheDir != "" {
		mapCache = gen.OpenCache(MapCacheDir, settings.Global().MapCacheLimit())
	}
}

// ShowSettings shows the settings window.
func ShowSettings(_ unison.MenuItem) {
	if settingsWnd != nil {
		settingsWnd.ToFront()
		return
	}
	frame := windowPlacementFrame()
	wnd, err := unison.NewWindow(i18n.Text("Settings"), unison.NotResizableWindowOption())
	if err != nil {
		errs.Log(errs.NewWithCause("unable to create the settings window", err))
		return
	}
	settingsWnd = wnd
	SetupMenuBar(wnd)
	content := wnd.Content()
	content.SetLayout(&unison.FlexLayout{
		Columns:  2,
		HSpacing: unison.StdHSpacing,
		VSpacing: unison.StdVSpacing,
	})
	content.SetBorder(unison.NewEmptyBorder(geom.NewUniformInsets(16)))
	title := i18n.Text("Map cache (GB)")
	label := unison.NewLabel()
	label.SetTitle(title)
	label.SetLayoutData(&unison.FlexLayoutData{HAlign: align.End, VAlign: align.Middle})
	content.AddChild(label)
	field := newMapCacheField(title)
	content.AddChild(field)
	// What has been typed is applied when the window is closed, as it is when the field loses the keyboard focus.
	wnd.WillCloseCallback = func() {
		field.commit()
		settingsWnd = nil
	}
	note := unison.NewLabel()
	note.SetTitle(i18n.Text("The room on disk for maps that have been generated. 0 keeps none."))
	note.SetLayoutData(&unison.FlexLayoutData{HSpan: 2})
	content.AddChild(note)
	wnd.Pack()
	placeWindowOver(wnd, frame)
}

// newMapCacheField returns the field for how much room on disk the maps that are generated may take, in gigabytes.
func newMapCacheField(title string) *inspectorField {
	parse := func(text string) (gigabytes int, ok bool) {
		gigabytes, err := strconv.Atoi(strings.TrimSpace(text))
		return gigabytes, err == nil && gigabytes >= 0 && gigabytes <= settings.MaxMapCacheGB
	}
	var field *inspectorField
	field = newInspectorField(title,
		i18n.Text("How many gigabytes of disk generated maps may take, so that they need not be generated again"),
		func(text string) string {
			if _, ok := parse(text); !ok {
				return i18n.Text("Must be a whole number from 0 to %d", settings.MaxMapCacheGB)
			}
			return ""
		}, func(text string) {
			global := settings.Global()
			if gigabytes, ok := parse(text); ok && gigabytes != global.MapCacheGB {
				global.MapCacheGB = gigabytes
				saveSettings()
				if mapCache != nil {
					mapCache.SetLimit(global.MapCacheLimit())
				}
			}
			field.show(strconv.Itoa(global.MapCacheGB), true)
		})
	field.show(strconv.Itoa(settings.Global().MapCacheGB), true)
	return field
}
