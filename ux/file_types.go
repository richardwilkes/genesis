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
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/uti"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

// fileInfo describes a type of file the application can open.
type fileInfo struct {
	name string
	uti  *uti.DataType
	load func(filePath string) (unison.Dockable, error)
}

// FileType is a type of file that the application opens and saves.
type FileType struct {
	// Name is what a file of the type is called.
	Name string
	// UTI identifies the type to the system.
	UTI *uti.DataType
}

// knownFileTypes returns the types of file the application can open, registering them on the first call.
var knownFileTypes = sync.OnceValue(func() []*fileInfo {
	return []*fileInfo{
		{
			name: i18n.Text("Genesis World"),
			uti: uti.Register(&uti.DataType{
				UTI:        xos.AppIdentifier + spec.Extension,
				Parents:    []*uti.DataType{uti.JSON},
				MimeTypes:  []string{"application/x-genesis"},
				Extensions: []string{spec.Extension},
			}),
			load: func(filePath string) (unison.Dockable, error) { return NewWorldDockableFromFile(filePath) },
		},
	}
})

// FileTypes returns the types of file that the application opens and saves, which its packaging tells the system of.
func FileTypes() []FileType {
	known := knownFileTypes()
	types := make([]FileType, len(known))
	for i, info := range known {
		types[i] = FileType{Name: info.name, UTI: info.uti}
	}
	return types
}

func openableExtensions() []string {
	var extensions []string
	for _, info := range knownFileTypes() {
		extensions = append(extensions, info.uti.Extensions...)
	}
	return extensions
}

// loadDockable returns a new dockable for the file.
func loadDockable(filePath string) (unison.Dockable, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	for _, info := range knownFileTypes() {
		if slices.Contains(info.uti.Extensions, ext) {
			return info.load(filePath)
		}
	}
	return nil, errs.New(i18n.Text("%s does not open files of this type.", xos.AppName))
}
