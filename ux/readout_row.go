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
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/xmath"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

var _ unison.Layout = &readoutRow{}

// readoutRow is the row below a map view. It shows the line that describes what is under the mouse, with another panel
// to the right of it. A row that is too narrow for the line shows it on as many lines as that takes, broken between its
// parts. The row is as tall as the longest line the map can give needs when the other panel is empty, so that its
// height does not change as the mouse moves.
type readoutRow struct {
	unison.Panel
	label     *unison.Label
	other     unison.Paneler
	source    *mapReadout // What longest is of, in the units of shownIn
	longest   string
	minHeight float32
	shownIn   units.System
}

// newReadoutRow returns a readoutRow for the map view that is never less than minHeight tall.
func newReadoutRow(view *MapView, other unison.Paneler, minHeight float32) *readoutRow {
	r := &readoutRow{
		label:     unison.NewLabel(),
		other:     other,
		minHeight: minHeight,
	}
	r.Self = r
	r.SetBorder(unison.NewEmptyBorder(unison.StdInsets()))
	r.SetLayout(r)
	r.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	r.label.DrawCallback = r.drawLabel
	r.AddChild(r.label)
	r.AddChild(other)
	view.HoverCallback = func(text string) {
		if shownIn := settings.Global().Units; r.source != view.readout || r.shownIn != shownIn {
			r.source = view.readout
			r.shownIn = shownIn
			r.longest = ""
			if r.source != nil {
				r.longest = view.described().longest(r.textWidth)
			}
			r.MarkForLayoutRecursivelyUpward()
		}
		r.label.SetTitle(text)
		r.label.MarkForRedraw()
	}
	view.updateHover() // The view may already have a map
	return r
}

func (r *readoutRow) textWidth(text string) float32 {
	return unison.NewText(text, &r.label.TextDecoration).Width()
}

// LayoutSizes implements unison.Layout.
func (r *readoutRow) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	var insets geom.Size
	if border := r.Border(); border != nil {
		insets = border.Insets().Size()
	}
	_, size, _ := r.other.AsPanel().Sizes(geom.Size{})
	lines := 1
	if hint.Width > 0 {
		lines = len(wrapParts(r.longest, hint.Width-insets.Width, r.textWidth))
	}
	size.Height = max(size.Height, r.minHeight, float32(lines)*r.label.Font.LineHeight())
	size = size.Add(insets).Ceil()
	return size, size, unison.MaxSize(size)
}

// PerformLayout implements unison.Layout.
func (r *readoutRow) PerformLayout(_ *unison.Panel) {
	rect := r.ContentRect(false)
	_, size, _ := r.other.AsPanel().Sizes(geom.Size{})
	size = size.Min(rect.Size)
	r.other.AsPanel().SetFrameRect(geom.NewRect(rect.Right()-size.Width,
		rect.Y+xmath.Floor((rect.Height-size.Height)/2), size.Width, size.Height))
	if size.Width > 0 {
		rect.Width = max(rect.Width-size.Width-unison.StdHSpacing, 0)
	}
	r.label.SetFrameRect(rect)
}

// drawLabel draws the label's text on as many lines as its width calls for. While the other panel has something to
// show, that may be more than there is room for, in which case the last of them are left out.
func (r *readoutRow) drawLabel(gc *unison.Canvas, _ geom.Rect) {
	label := r.label
	rect := label.ContentRect(false)
	lines := wrapParts(label.String(), rect.Width, r.textWidth)
	lineHeight := label.Font.LineHeight()
	// The first line goes where that of the longest line would, so that it stays put as the mouse moves.
	count := max(len(lines), len(wrapParts(r.longest, rect.Width, r.textWidth)))
	rect.Y += max(xmath.Floor((rect.Height-float32(count)*lineHeight)/2), 0)
	rect.Height = lineHeight
	for _, line := range lines {
		unison.DrawLabel(gc, rect, label.HAlign, label.VAlign, label.Font, unison.NewText(line, &label.TextDecoration),
			label.OnBackgroundInk, label.BackgroundInk, nil, label.Side, label.Gap, false)
		rect.Y += lineHeight
	}
}
