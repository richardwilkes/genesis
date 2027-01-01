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
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/xmath"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// The sizes of a legend, in points.
const (
	// legendMost is the most that the line of a legend is long, and legendInset how far the legend is from the left
	// and the bottom of its map.
	legendMost  = 120
	legendInset = compassInset
	// legendPad is how far the face of a legend reaches beyond its line and its text, legendRound the radius of the
	// corners of the face, and legendTick how far the ends of the line stand above it.
	legendPad   = 5
	legendRound = 4
	legendTick  = 4
	// legendFont is the size of the text.
	legendFont = 10
)

// drawLegend draws the legend at the bottom left of the panel: a line, and over it the distance that it stands for at
// the middle of the view, which is sized in the pixels of the display. The canvas must have a point to the unit.
// Nothing is drawn where the view shows no point of the sphere at its middle.
func (v *MapView) drawLegend(gc *unison.Canvas, view *render.View) {
	legend, ok := view.Legend(v.Map().Params.RadiusKM, legendMost*v.port.density, settings.Global().Units)
	if !ok {
		return
	}
	v.legendShown = legend.Text
	length := xmath.Round(float32(legend.Length / v.port.density))
	text := unison.NewText(legend.Text, &unison.TextDecoration{
		Font:            unison.SystemFont.Face().Font(legendFont),
		OnBackgroundInk: unison.ThemeOnSurface,
	})
	size := geom.NewSize(max(length, text.Width())+2*legendPad, text.Height()+legendTick+2*legendPad).Ceil()
	rect := v.ContentRect(false)
	face := geom.NewRect(rect.X+legendInset, rect.Bottom()-legendInset-size.Height, size.Width, size.Height)
	fill := unison.NewPaint()
	fill.SetColor(unison.ThemeSurface.GetColor().SetAlphaIntensity(compassFace))
	gc.DrawRoundedRect(face, geom.NewUniformSize(legendRound), fill)
	gc.DrawRoundedRect(face, geom.NewUniformSize(legendRound), unison.ThemeSurfaceEdge.Paint(gc, face, paintstyle.Stroke))
	text.Draw(gc, geom.NewPoint(face.CenterX()-text.Width()/2, face.Y+legendPad+text.Baseline()))
	// The line is drawn through the middles of the points that it covers, so that it is sharp.
	left := xmath.Floor(face.CenterX()-length/2) + 0.5
	bottom := face.Bottom() - legendPad - 0.5
	path := unison.NewPath()
	path.MoveTo(geom.NewPoint(left, bottom-legendTick))
	path.LineTo(geom.NewPoint(left, bottom))
	path.LineTo(geom.NewPoint(left+length, bottom))
	path.LineTo(geom.NewPoint(left+length, bottom-legendTick))
	gc.DrawPath(path, unison.ThemeOnSurface.Paint(gc, face, paintstyle.Stroke))
}
