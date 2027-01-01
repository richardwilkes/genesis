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
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

var _ KeyedDockable = &DocumentDock{}

// DocumentsDockKey is the key the DocumentDock is recorded under in the workspace's layout.
const DocumentsDockKey = "documents"

// DocumentDock is the part of the workspace that holds the open documents.
type DocumentDock struct {
	*unison.Dock
}

// NewDocumentDock creates a new, empty, DocumentDock.
func NewDocumentDock() *DocumentDock {
	d := &DocumentDock{Dock: unison.NewDock()}
	d.Self = d
	return d
}

// DockKey implements KeyedDockable.
func (d *DocumentDock) DockKey() string {
	return DocumentsDockKey
}

// TitleIcon implements unison.Dockable.
func (d *DocumentDock) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.DocumentSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable.
func (d *DocumentDock) Title() string {
	return i18n.Text("Documents")
}

// Tooltip implements unison.Dockable.
func (d *DocumentDock) Tooltip() string {
	return ""
}

// Modified implements unison.Dockable.
func (d *DocumentDock) Modified() bool {
	return false
}
