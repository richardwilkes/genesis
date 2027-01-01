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
	"math"

	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

// The sizes of a compass, in points.
const (
	// compassSize is how far across a compass is, and compassInset how far it is from the top and the right of its map.
	compassSize  = 52
	compassInset = 10
	// compassNeedle is how long each half of the needle is, and compassWaist half of how wide the needle is at its
	// middle.
	compassNeedle = 13
	compassWaist  = 5
	// compassLetter is how far from the middle of the compass the middle of the letter beyond the needle is, and
	// compassFont the size of the letter.
	compassLetter = 19
	compassFont   = 8
	// compassFace is how much of what is under a compass its face hides.
	compassFace = 0.85
	// compassSouth is how strongly the half of the needle that points south is drawn.
	compassSouth = 0.45
)

var compassNorthColor = unison.RGB(208, 48, 48)

// compass is the sign of which way north lies at the middle of a map view, at the top right of the view. A click on
// it turns a globe until north is straight up there.
type compass struct {
	unison.Panel
	view    *MapView
	north   render.North
	pressed bool
}

func newCompass(view *MapView) *compass {
	c := &compass{view: view}
	c.Self = c
	c.Hidden = true
	c.Accessibility.Role = role.Image
	c.Accessibility.Name = i18n.Text("North")
	c.DrawCallback = c.draw
	c.MouseDownCallback = c.mouseDown
	c.MouseUpCallback = c.mouseUp
	c.UpdateCursorCallback = func(_ geom.Point) *unison.Cursor {
		if c.view.Globe() {
			return unison.PointingCursor()
		}
		return unison.ArrowCursor()
	}
	c.describe()
	return c
}

// describe sets the tooltip to say what the compass does for the map as its view now shows it.
func (c *compass) describe() {
	text := i18n.Text("The way north lies at the middle of the map")
	if c.view.Globe() {
		text = i18n.Text("The way north lies at the middle of the map. Click to turn the globe until north is up.")
	}
	c.Tooltip = unison.NewTooltipWithText(text)
}

// place puts the compass at the top right of its map view.
func (c *compass) place() {
	rect := c.view.ContentRect(false)
	c.SetFrameRect(geom.NewRect(rect.Right()-compassInset-compassSize, rect.Y+compassInset, compassSize, compassSize))
}

// show has the compass show which way north lies at the middle of a view. It is hidden if the view shows no point of
// the sphere there, or is of a map that has north straight up wherever it is moved to.
func (c *compass) show(view *render.View) {
	c.Hidden = true
	if !render.NorthIsUp(view.Projection) {
		north, ok := view.NorthAt(float64(view.Width)/2, float64(view.Height)/2)
		c.north = north
		c.Hidden = !ok
	}
}

func (c *compass) mouseDown(_ geom.Point, button, _ int, _ mod.Modifiers) bool {
	// A flat map does not turn, so a press on its compass is left for the map, which it moves.
	c.pressed = button == unison.ButtonLeft && c.view.Globe()
	return c.pressed
}

func (c *compass) mouseUp(where geom.Point, _ int, _ mod.Modifiers) bool {
	if c.pressed {
		c.pressed = false
		if where.In(c.ContentRect(false)) {
			c.view.FaceNorth()
		}
	}
	return true
}

func (c *compass) draw(gc *unison.Canvas, _ geom.Rect) {
	rect := c.ContentRect(false)
	center := rect.Center()
	radius := min(rect.Width, rect.Height)/2 - 1
	face := unison.NewPaint()
	face.SetColor(unison.ThemeSurface.GetColor().SetAlphaIntensity(compassFace))
	gc.DrawCircle(center, radius, face)
	gc.DrawCircle(center, radius, unison.ThemeSurfaceEdge.Paint(gc, rect, paintstyle.Stroke))

	letter := i18n.Text("N")
	if c.north.Pole < 0 {
		letter = i18n.Text("S")
	}
	// With a pole at the middle of the map there is no way for a needle to point, so the letter takes its place.
	at := center
	if c.north.Pole == 0 {
		sin, cos := math.Sincos(c.north.Angle)
		toward := geom.NewPoint(float32(sin), float32(-cos))
		side := geom.NewPoint(float32(cos), float32(sin)).Mul(compassWaist)
		half := func(tip geom.Point, color unison.Color) {
			path := unison.NewPath()
			path.MoveTo(tip)
			path.LineTo(center.Add(side))
			path.LineTo(center.Sub(side))
			path.Close()
			paint := unison.NewPaint()
			paint.SetColor(color)
			gc.DrawPath(path, paint)
		}
		half(center.Sub(toward.Mul(compassNeedle)), unison.ThemeOnSurface.GetColor().SetAlphaIntensity(compassSouth))
		half(center.Add(toward.Mul(compassNeedle)), compassNorthColor)
		at = center.Add(toward.Mul(compassLetter))
	}
	text := unison.NewText(letter, &unison.TextDecoration{
		Font:            unison.EmphasizedSystemFont.Face().Font(compassFont),
		OnBackgroundInk: unison.ThemeOnSurface,
	})
	text.Draw(gc, geom.NewPoint(at.X-text.Width()/2, at.Y-text.Height()/2+text.Baseline()))
}
