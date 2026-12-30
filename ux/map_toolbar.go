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
	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/check"
)

// zoomStep is the factor a click on one of the zoom buttons zooms by.
const zoomStep = 1.5

// newMapToolbar returns a toolbar that controls the style, overlays and zoom of the map view, whether it shows a globe
// and, if neighbors is true, whether it shows the maps of the nodes beside the one that it is of. All but the zoom
// become what the next map view starts with.
func newMapToolbar(view *MapView, neighbors bool) *unison.Panel {
	toolbar := unison.NewPanel()
	toolbar.SetBorder(unison.NewCompoundBorder(unison.NewLineBorder(unison.ThemeSurfaceEdge, geom.Size{},
		geom.Insets{Bottom: 1}, false), unison.NewEmptyBorder(unison.StdInsets())))

	popup := unison.NewPopupMenu[style.Style]()
	popup.AddItem(style.Styles...)
	popup.Select(view.Style())
	popup.Tooltip = unison.NewTooltipWithText(i18n.Text("What the colors of the map show"))
	popup.Accessibility.Name = i18n.Text("Style")
	popup.ChoiceMadeCallback = func(p *unison.PopupMenu[style.Style], index int, item style.Style) {
		p.SelectIndex(index)
		view.SetStyle(item)
		settings.Global().MapStyle = item
		saveSettings()
	}
	toolbar.AddChild(popup)

	globe := unison.NewCheckBox()
	globe.SetTitle(i18n.Text("Globe"))
	globe.Tooltip = unison.NewTooltipWithText(i18n.Text("Show the map on a globe, which dragging turns"))
	globe.State = check.FromBool(view.Globe())
	globe.ClickCallback = func() {
		view.SetGlobe(globe.State == check.On)
		settings.Global().MapGlobe = view.Globe()
		saveSettings()
	}
	toolbar.AddChild(globe)

	if neighbors {
		box := unison.NewCheckBox()
		box.SetTitle(i18n.Text("Neighbors"))
		box.Tooltip = unison.NewTooltipWithText(i18n.Text("Show the maps of those beside this one that are in view"))
		box.State = check.FromBool(view.Neighbors())
		box.ClickCallback = func() {
			view.SetNeighbors(box.State == check.On)
			settings.Global().MapNeighbors = view.Neighbors()
			saveSettings()
		}
		toolbar.AddChild(box)
	}

	for _, kind := range overlay.Overlays {
		box := unison.NewCheckBox()
		box.SetTitle(kind.String())
		box.State = check.FromBool(view.Overlays().Has(kind))
		box.ClickCallback = func() {
			view.SetOverlays(view.Overlays().With(kind, box.State == check.On))
			var shown []overlay.Overlay
			for _, one := range overlay.Overlays {
				if view.Overlays().Has(one) {
					shown = append(shown, one)
				}
			}
			settings.Global().MapOverlays = shown
			saveSettings()
		}
		toolbar.AddChild(box)
	}

	addButton := func(title, name, tip string, click func()) {
		button := unison.NewButton()
		button.SetTitle(title)
		button.Tooltip = unison.NewTooltipWithText(tip)
		button.Accessibility.Name = name
		button.ClickCallback = click
		toolbar.AddChild(button)
	}
	zoomOut := i18n.Text("Zoom Out")
	addButton("−", zoomOut, zoomOut, func() { view.Zoom(1 / zoomStep) })
	zoomIn := i18n.Text("Zoom In")
	addButton("+", zoomIn, zoomIn, func() { view.Zoom(zoomStep) })
	addButton(i18n.Text("Fit"), i18n.Text("Zoom to Fit"),
		i18n.Text("Zoom to fit, which also turns a globe back to how it started"), view.ZoomToFit)

	for _, child := range toolbar.Children() {
		child.SetLayoutData(align.Middle)
	}
	toolbar.SetLayout(&unison.FlowLayout{
		HSpacing: 2 * unison.StdHSpacing,
		VSpacing: unison.StdVSpacing,
	})
	toolbar.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	return toolbar
}
