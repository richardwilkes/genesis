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
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
)

// inspectorField is a text field whose text is only applied once the Enter key is pressed or the field loses the
// keyboard focus.
type inspectorField struct {
	*unison.Field
	// apply is called with the text to apply, which may not be valid. It is expected to have show called with the
	// outcome.
	apply func(text string)
	shown string // The text of the field when there is nothing to apply
}

// newInspectorField creates an inspectorField. problem, which may be nil, returns what is wrong with a text, or an
// empty string if nothing is.
func newInspectorField(title, tip string, problem func(text string) string, apply func(text string)) *inspectorField {
	f := &inspectorField{
		Field: unison.NewField(),
		apply: apply,
	}
	f.Accessibility.Name = title
	f.Tooltip = unison.NewTooltipWithText(tip)
	f.SetMinimumTextWidthUsing("00000000")
	f.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		VAlign: align.Middle,
		HGrab:  true,
	})
	if problem != nil {
		f.ValidateCallback = func() bool {
			text := problem(f.Text())
			if text == "" {
				f.Tooltip = unison.NewTooltipWithText(tip)
				return true
			}
			f.Tooltip = unison.NewTooltipWithText(text)
			return false
		}
	}
	lostFocus := f.LostFocusCallback
	f.LostFocusCallback = func() {
		f.commit()
		lostFocus()
	}
	f.KeyDownCallback = func(keyCode unison.KeyCode, mods mod.Modifiers, repeat bool) bool {
		if keyCode == unison.KeyReturn || keyCode == unison.KeyNumPadEnter {
			f.commit()
			f.SelectAll()
			return true
		}
		return f.DefaultKeyDown(keyCode, mods, repeat)
	}
	return f
}

// pending returns true if there is something to apply.
func (f *inspectorField) pending() bool {
	return f.Text() != f.shown
}

// commit applies the text if there is something to apply.
func (f *inspectorField) commit() {
	if f.pending() {
		text := f.Text()
		f.revert()
		f.apply(text)
	}
}

// revert puts the text back to what it was before there was something to apply.
func (f *inspectorField) revert() {
	f.SetText(f.shown)
	f.shown = f.Text() // The field drops what it cannot show, such as a line feed
}

// show sets the text to what there is now. Text that has yet to be applied is left in place, unless force is true.
func (f *inspectorField) show(text string, force bool) {
	pending := f.pending() && !force
	f.shown = text
	if !pending {
		f.revert()
	}
}
