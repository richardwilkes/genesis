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
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// MapCacheDir is the directory that the maps which are generated are kept in, so that they need not be generated
// again. None are kept if it is empty. Set it before the workspace is initialized.
var MapCacheDir string

// mapCache keeps the maps that are generated on disk. It is nil if none are kept.
var mapCache *gen.Cache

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
