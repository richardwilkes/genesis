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
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
)

// Workspace holds the main window and its dock.
var Workspace struct {
	Window  *unison.Window
	TopDock *unison.Dock
}

// InitWorkspace initializes the Workspace singleton.
func InitWorkspace(wnd *unison.Window) {
	Workspace.Window = wnd
	Workspace.TopDock = unison.NewDock()
	wnd.SetContent(Workspace.TopDock)
	wnd.SetFrameRect(primaryDisplayUsableRect())
	wnd.ToFront()
}

func primaryDisplayUsableRect() geom.Rect {
	if d := unison.PrimaryDisplay(); d != nil {
		return d.Usable
	}
	return geom.NewRect(0, 0, 1024, 768)
}
