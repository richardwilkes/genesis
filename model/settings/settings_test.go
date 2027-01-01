// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package settings_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

func TestSaveThenLoad(t *testing.T) {
	c := check.New(t)
	path := filepath.Join(t.TempDir(), "sub", "prefs.json")
	frame := geom.NewRect(10, 20, 800, 600)
	s := settings.New()
	s.AddRecentFile(path)
	s.SetLastDir(settings.WorldsLastDirKey, "/worlds")
	s.WorkspaceFrame = &frame
	s.TopDockState = &unison.DockState{
		Type:       unison.LayoutType,
		Divider:    330,
		Horizontal: true,
		Children: []*unison.DockState{{
			Type:         unison.ContainerType,
			CurrentIndex: 1,
			Children:     []*unison.DockState{{Type: unison.DockableType, Key: "navigator"}},
		}},
	}
	s.DocDockState = &unison.DockState{Type: unison.LayoutType, Divider: -1}
	s.FocusedDockKey = "navigator"
	s.MapOverlays = []overlay.Overlay{overlay.Graticule}
	s.MapStyle = style.Plates
	s.MapGlobe = true
	s.MapLegend = true
	s.MapCacheGB = 0
	s.Units = units.USCustomary
	c.NoError(s.Save(path))
	c.Equal(s, settings.Load(path))
}

// TestMapOverlaysOfNoneIsNotTheDefault verifies that having turned every overlay off is told apart from a file that
// says nothing about overlays, which gets the default ones.
func TestMapOverlaysOfNoneIsNotTheDefault(t *testing.T) {
	c := check.New(t)
	path := filepath.Join(t.TempDir(), "prefs.json")
	s := settings.New()
	s.MapOverlays = nil
	c.NoError(s.Save(path))
	c.Equal(0, len(settings.Load(path).MapOverlays))

	c.NoError(os.WriteFile(path, []byte(`{"file_type": "settings", "version": 1}`), 0o600))
	c.Equal(settings.New(), settings.Load(path))
}

// TestLoadTakesAFileWithASettingThatIsGone verifies that a file which was saved when there was a setting that there no
// longer is loads, and is not set aside as damaged.
func TestLoadTakesAFileWithASettingThatIsGone(t *testing.T) {
	c := check.New(t)
	path := filepath.Join(t.TempDir(), "prefs.json")
	data := `{"file_type": "settings", "version": 1, "map_globe": true, "map_neighbors": false}`
	c.NoError(os.WriteFile(path, []byte(data), 0o600))
	want := settings.New()
	want.MapGlobe = true
	c.Equal(want, settings.Load(path))
}

// TestLoadFallsBackToDefaults verifies that a file that cannot be loaded yields the defaults and is kept under another
// name, so that the next save does not destroy it.
func TestLoadFallsBackToDefaults(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
	}{
		{name: "missing"},
		{name: "corrupt", data: `{"file_type": "settings", "version": 1, "recent`},
		{name: "wrong member type", data: `{"file_type": "settings", "version": 1, "recent_files": 3}`},
		{name: "wrong file type", data: `{"file_type": "world", "version": 1}`},
		{name: "newer version", data: `{"file_type": "settings", "version": 1000}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			path := filepath.Join(t.TempDir(), "prefs.json")
			if tc.data != "" {
				c.NoError(os.WriteFile(path, []byte(tc.data), 0o600))
			}
			c.Equal(settings.New(), settings.Load(path))
			if tc.data != "" {
				kept, err := os.ReadFile(path + ".bad")
				c.NoError(err)
				c.Equal(tc.data, string(kept))
			}
		})
	}
}

func TestRecentFiles(t *testing.T) {
	c := check.New(t)
	dir := t.TempDir()
	s := settings.New()
	var want []string
	for i := range 25 {
		path := filepath.Join(dir, fmt.Sprintf("%d.genesis", i))
		c.NoError(os.WriteFile(path, nil, 0o600))
		s.AddRecentFile(path)
		want = slices.Insert(want, 0, path)
	}
	want = want[:20]
	c.Equal(want, s.ListRecentFiles(), "latest first, with the oldest dropped")

	reused := want[5]
	s.AddRecentFile(reused)
	want = slices.Insert(slices.Delete(want, 5, 6), 0, reused)
	c.Equal(want, s.ListRecentFiles(), "adding a listed file moves it to the front")

	c.NoError(os.Remove(want[3]))
	c.Equal(slices.Delete(want, 3, 4), s.ListRecentFiles(), "a file that is gone is not listed")
}

func TestLastDir(t *testing.T) {
	c := check.New(t)
	s := settings.New()
	c.Equal(xos.HomeDir(), s.LastDir(settings.WorldsLastDirKey))
	s.SetLastDir(settings.WorldsLastDirKey, "/worlds")
	s.SetLastDir(settings.WorldsLastDirKey, "")
	c.Equal("/worlds", s.LastDir(settings.WorldsLastDirKey))
}
