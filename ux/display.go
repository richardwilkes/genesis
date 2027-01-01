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
	"github.com/richardwilkes/unison"
)

func primaryDisplayUsableRect() geom.Rect {
	if d := unison.PrimaryDisplay(); d != nil {
		return d.Usable
	}
	return geom.NewRect(0, 0, 1024, 768)
}

// windowPlacementFrame returns the frame a new window should be placed over: that of the active window, or failing
// that, of the frontmost one, or failing that, the usable area of the primary display.
func windowPlacementFrame() geom.Rect {
	if active := unison.ActiveWindow(); active != nil {
		return active.FrameRect()
	}
	if frontmost := unison.FrontmostWindow(); frontmost != nil {
		return frontmost.FrameRect()
	}
	return primaryDisplayUsableRect()
}

// placeWindowOver centers the window horizontally over the frame, a third of the way down it, and brings it to the
// front.
func placeWindowOver(wnd *unison.Window, frame geom.Rect) {
	r := wnd.FrameRect()
	r.X = frame.X + (frame.Width-r.Width)/2
	r.Y = frame.Y + (frame.Height-r.Height)/3
	r = r.Align()
	if d := unison.BestDisplayForRect(r); d != nil {
		r = d.FitRectOnto(r)
	}
	wnd.SetFrameRect(r)
	wnd.ToFront()
}
