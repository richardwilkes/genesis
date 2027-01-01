// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package settings

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

const (
	// FileType is the kind of data a settings file's header declares.
	FileType = "settings"
	// WorldsLastDirKey is the last-used directory key for world files.
	WorldsLastDirKey = "worlds"
	// ImagesLastDirKey is the last-used directory key for exported images.
	ImagesLastDirKey = "images"

	// DefaultMapCacheGB is how many gigabytes of disk the generated maps that are kept may take unless set otherwise.
	DefaultMapCacheGB = 32
	// MaxMapCacheGB is the most that MapCacheGB may be.
	MaxMapCacheGB = 1000000

	maxRecentFiles = 20
	damagedSuffix  = ".bad"
)

// Path is the file Global loads the settings from. Set it before the first call to Global.
var Path string

// Global returns the application's settings, loading them from Path on the first call. Only use the result on the UI
// thread.
var Global = sync.OnceValue(func() *Settings { return Load(Path) })

// Settings holds the application's settings.
type Settings struct {
	jio.Header
	// RecentFiles holds the most recently used files, latest first. Use AddRecentFile to add to it.
	RecentFiles []string `json:"recent_files,omitempty"`
	// LastDirs holds the last directory used for each kind of file. Use LastDir and SetLastDir to access it.
	LastDirs map[string]string `json:"last_dirs,omitempty"`
	// WorkspaceFrame is where the workspace window was when it was last closed.
	WorkspaceFrame *geom.Rect `json:"workspace_frame,omitzero"`
	// TopDockState is the layout of the navigator, the document dock and the inspector.
	TopDockState *unison.DockState `json:"top_dock_state,omitzero"`
	// DocDockState is the layout of the documents within the document dock.
	DocDockState *unison.DockState `json:"doc_dock_state,omitzero"`
	// FocusedDockKey is the key of the dockable that had the keyboard focus.
	FocusedDockKey string `json:"focused_dock_key,omitzero"`
	// MapOverlays holds the overlays a new view of a map starts with, which may be none.
	MapOverlays []overlay.Overlay `json:"map_overlays"`
	// MapStyle is the style a new view of a map starts with.
	MapStyle style.Style `json:"map_style"`
	// MapGlobe is true if a new view of a map starts out as a globe.
	MapGlobe bool `json:"map_globe,omitempty"`
	// MapLegend is true if a new view of a map starts out with a legend of distance.
	MapLegend bool `json:"map_legend,omitempty"`
	// MapCacheGB is how many gigabytes of disk the generated maps that are kept may take. None are kept if it is 0.
	MapCacheGB int `json:"map_cache_gb"`
	// Units is the units that measures are shown in.
	Units units.System `json:"units"`
}

// DefaultPath returns the path of the settings file within the user's application data directory.
func DefaultPath() string {
	return filepath.Join(xos.AppDataDir(true), xos.AppCmdName+"_prefs.json")
}

// New returns the settings used when there is no usable settings file.
func New() *Settings {
	return &Settings{
		Header:      jio.NewHeader(FileType),
		MapOverlays: []overlay.Overlay{overlay.Rivers, overlay.Coastline, overlay.Regions, overlay.Roads, overlay.Cities},
		MapStyle:    style.DefaultStyle,
		MapCacheGB:  DefaultMapCacheGB,
	}
}

// MapCacheLimit returns how many bytes of disk the generated maps that are kept may take.
func (s *Settings) MapCacheLimit() int64 {
	return int64(min(max(s.MapCacheGB, 0), MaxMapCacheGB)) << 30
}

// Load returns the settings in the file at path, or the defaults if it cannot be loaded. A file that exists but cannot
// be loaded is logged and renamed with a ".bad" suffix, since the next save would otherwise overwrite it.
func Load(path string) *Settings {
	s := New() // A setting that is not in the file, such as one that is newer than it, keeps its default
	if err := jio.LoadFromFile(nil, path, FileType, s); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			errs.Log(errs.NewWithCause("unable to load the settings; using the defaults", err), "path", path)
			setAside(path)
		}
		return New()
	}
	return s
}

func setAside(path string) {
	damaged := path + damagedSuffix
	if err := os.Rename(path, damaged); err != nil {
		errs.Log(errs.NewWithCause("unable to preserve the damaged settings file", err), "path", path)
		return
	}
	slog.Warn("preserved the damaged settings file", "path", damaged)
}

// Save writes the settings to the file at path.
func (s *Settings) Save(path string) error {
	s.Header = jio.NewHeader(FileType)
	return jio.SaveToFile(path, s)
}

// LastDir returns the last directory used for the given key, or the user's home directory if there is none.
func (s *Settings) LastDir(key string) string {
	if dir, ok := s.LastDirs[key]; ok {
		return dir
	}
	return xos.HomeDir()
}

// SetLastDir sets the last directory used for the given key. An empty directory is ignored.
func (s *Settings) SetLastDir(key, dir string) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	if s.LastDirs == nil {
		s.LastDirs = make(map[string]string)
	}
	s.LastDirs[key] = dir
}

// ListRecentFiles returns the recently used files that are currently readable, latest first.
func (s *Settings) ListRecentFiles() []string {
	return slices.DeleteFunc(slices.Clone(s.RecentFiles), func(p string) bool { return !xos.FileIsReadable(p) })
}

// AddRecentFile puts the file at the front of the recently used files.
func (s *Settings) AddRecentFile(path string) {
	full, err := filepath.Abs(path)
	if err != nil {
		errs.Log(err, "path", path)
		return
	}
	list := slices.DeleteFunc(slices.Clone(s.RecentFiles), func(p string) bool { return p == full })
	list = slices.Insert(list, 0, full)
	s.RecentFiles = list[:min(len(list), maxRecentFiles)]
}
