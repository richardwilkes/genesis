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
	"github.com/richardwilkes/unison/enums/align"
)

var (
	_ unison.Dockable  = &unavailableDockable{}
	_ unison.TabCloser = &unavailableDockable{}
)

// unavailableDockable takes the place of a document that could not be reopened when the workspace was restored.
type unavailableDockable struct {
	unison.Panel
}

func newUnavailableDockable(msg string) *unavailableDockable {
	d := &unavailableDockable{}
	d.Self = d
	d.SetLayout(&unison.FlexLayout{
		Columns: 1,
		HAlign:  align.Middle,
		VAlign:  align.Middle,
	})
	d.AddChild(unison.NewMessagePanel(i18n.Text("Unable to reopen"), msg))
	return d
}

func (d *unavailableDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.CircledExclamationSVG,
		Size: suggestedSize,
	}
}

func (d *unavailableDockable) Title() string {
	return i18n.Text("Unavailable")
}

func (d *unavailableDockable) Tooltip() string {
	return ""
}

func (d *unavailableDockable) Modified() bool {
	return false
}

func (d *unavailableDockable) MayAttemptClose() bool {
	return true
}

func (d *unavailableDockable) AttemptClose() bool {
	closeDockable(d)
	return true
}
