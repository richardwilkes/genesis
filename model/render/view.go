// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"math"

	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// leastRadius is the least angle, in radians, that a view is framed for, which keeps the scale finite for a place
	// that has no size. It is smaller than any cell of a map.
	leastRadius = 1e-6
	// showsPoints is how many points around the edge of a part of the sphere Shows looks for in the image.
	showsPoints = 16
)

// View says which part of a projection's plane an image shows.
type View struct {
	// Projection maps the sphere onto the plane.
	Projection Projection
	// X and Y are the position on the plane shown at the center of the image.
	X float64
	Y float64
	// Scale is the number of pixels a distance of 1 on the plane covers.
	Scale float64
	// Width and Height are the size of the image, in pixels.
	Width  int
	Height int
	// Density is the number of pixels to a point on the display the image is for, which sizes what has no size on the
	// map, such as the letters of a name. None is taken to be 1.
	Density float64
}

func (v *View) density() float64 {
	if v.Density <= 0 {
		return 1
	}
	return v.Density
}

// Fit returns the view that shows all of the projected sphere in an image no larger than the given size. The image
// takes the shape of the projection's extent, so one of its sides may be shorter than asked for.
func Fit(projection Projection, width, height int) View {
	halfWidth, halfHeight := projection.Extent()
	scale := min(float64(width)/(2*halfWidth), float64(height)/(2*halfHeight))
	return View{
		Projection: projection,
		Scale:      scale,
		Width:      max(int(2*halfWidth*scale+0.5), 1),
		Height:     max(int(2*halfHeight*scale+0.5), 1),
	}
}

// Frame returns the view that shows the part of the sphere within an angle, in radians, of a point of it, in a square
// image of the given size. The map is centered on the point and true in area.
func Frame(center sphere.Vec3, radius float64, size int) View {
	// A point at an angle from the center of the projection lies twice the sine of half that angle from the middle of
	// the plane.
	reach := 2 * math.Sin(min(max(radius, leastRadius), math.Pi)/2)
	return View{
		Projection: NewLambert(center),
		Scale:      float64(size) / (2 * reach),
		Width:      size,
		Height:     size,
	}
}

// Globe returns the view of the sphere as a globe that is turned to face a point of it, in a square image of the given
// size. The image shows what is within an angle, in radians, of the point, or the whole globe if that is less.
func Globe(center sphere.Vec3, radius float64, size int) View {
	return View{
		Projection: NewOrthographic(center),
		Scale:      float64(size) / (2 * math.Sin(min(max(radius, leastRadius), math.Pi/2))),
		Width:      size,
		Height:     size,
	}
}

// Plane returns the position on the plane shown at a position in the image. Pixel (0, 0) covers the image positions
// from (0, 0) to (1, 1), so its center is at (0.5, 0.5).
func (v *View) Plane(px, py float64) (x, y float64) {
	return v.X + (px-float64(v.Width)/2)/v.Scale, v.Y - (py-float64(v.Height)/2)/v.Scale
}

// Pixel returns the position in the image that shows a position on the plane.
func (v *View) Pixel(x, y float64) (px, py float64) {
	return (x-v.X)*v.Scale + float64(v.Width)/2, (v.Y-y)*v.Scale + float64(v.Height)/2
}

// Shows reports whether the image shows any of the part of the sphere within an angle, in radians, of a point of it.
// It goes by points around the edge of that part, and by the middle and the corners of the image, so it can miss a
// part that reaches into the image only between two of those.
func (v *View) Shows(center sphere.Vec3, radius float64) bool {
	within := func(p sphere.Vec3) bool {
		x, y, ok := v.Projection.Forward(p)
		if !ok {
			return false
		}
		px, py := v.Pixel(x, y)
		return px >= 0 && py >= 0 && px <= float64(v.Width) && py <= float64(v.Height)
	}
	east, north := sphere.Tangent(center)
	middle := center.Scale(math.Cos(radius))
	for i := range showsPoints {
		angle := 2 * math.Pi * float64(i) / showsPoints
		toward := east.Scale(math.Cos(angle)).Add(north.Scale(math.Sin(angle)))
		if within(middle.Add(toward.Scale(math.Sin(radius)))) {
			return true
		}
	}
	// The part may be larger than what the image shows of the sphere.
	for _, at := range [...][2]float64{{0.5, 0.5}, {0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		p, ok := v.Projection.Inverse(v.Plane(at[0]*float64(v.Width), at[1]*float64(v.Height)))
		if ok && p.AngleTo(center) <= radius {
			return true
		}
	}
	return false
}
