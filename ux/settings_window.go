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
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

var settingsWnd *unison.Window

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
	addLabel := func(title string) {
		label := unison.NewLabel()
		label.SetTitle(title)
		label.SetLayoutData(&unison.FlexLayoutData{HAlign: align.End, VAlign: align.Middle})
		content.AddChild(label)
	}
	title := i18n.Text("Units")
	addLabel(title)
	content.AddChild(newUnitsPopup(title))
	title = i18n.Text("Map cache (GB)")
	addLabel(title)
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

// newUnitsPopup returns the popup menu for the units that measures are shown in.
func newUnitsPopup(title string) *unison.PopupMenu[units.System] {
	popup := unison.NewPopupMenu[units.System]()
	popup.AddItem(units.Systems...)
	popup.Select(settings.Global().Units)
	popup.Tooltip = unison.NewTooltipWithText(
		i18n.Text("What distances, heights, rainfall and temperatures are shown in. A world is the same in either."),
	)
	popup.Accessibility.Name = title
	popup.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
	popup.ChoiceMadeCallback = func(p *unison.PopupMenu[units.System], index int, item units.System) {
		p.SelectIndex(index)
		if global := settings.Global(); item != global.Units {
			global.Units = item
			saveSettings()
			unitsChanged()
		}
	}
	return popup
}

// unitsChanged brings the workspace up to date with the units that the settings now have.
func unitsChanged() {
	Workspace.Inspector.remake()
	for _, one := range AllDockables() {
		if d, ok := one.(MapDockable); ok {
			d.MapView().updateHover()
			d.MapView().MarkForRedraw() // For its legend
		}
	}
}
