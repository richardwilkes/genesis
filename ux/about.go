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
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/updater"
)

const aboutTextWidth = 400

var aboutWnd *unison.Window

// ShowAbout shows the about window.
func ShowAbout(_ unison.MenuItem) {
	if aboutWnd != nil {
		aboutWnd.ToFront()
		return
	}
	frame := windowPlacementFrame()
	wnd, err := unison.NewWindow(i18n.Text("About %s", xos.AppName), unison.NotResizableWindowOption())
	if err != nil {
		errs.Log(errs.NewWithCause("unable to create the about window", err))
		return
	}
	aboutWnd = wnd
	wnd.WillCloseCallback = func() { aboutWnd = nil }
	SetupMenuBar(wnd)
	content := wnd.Content()
	content.SetLayout(&unison.FlexLayout{
		Columns: 1,
		HAlign:  align.Middle,
		VAlign:  align.Middle,
	})
	content.SetBorder(unison.NewEmptyBorder(geom.NewUniformInsets(16)))
	md := unison.NewMarkdown(false)
	md.SetContent(aboutText(), aboutTextWidth)
	content.AddChild(md)
	wnd.Pack()
	placeWindowOver(wnd, frame)
}

func aboutText() string {
	version := i18n.Text("Version **%s**", xos.AppVersion)
	if updater.IsDevVersion(xos.AppVersion) {
		version = i18n.Text("_**Development Version**_")
	}
	if xos.BuildNumber != "" {
		version += "<br>" + i18n.Text("Build **%s**", xos.BuildNumber)
	}
	return strings.Join([]string{"# " + xos.AppName, "> " + version, AppDescription(), xos.Copyright()}, "\n\n")
}
