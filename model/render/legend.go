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
	"strconv"

	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

// metersPerKM is how many meters there are to a kilometer.
const metersPerKM = 1000

// Legend is a length across an image and the distance that it stands for.
type Legend struct {
	// Length is how long the legend is, in pixels.
	Length float64
	// Text is the distance, with its unit.
	Text string
}

// Legend returns the longest legend of a round distance that is no more than most pixels long, for a planet of the
// given radius, in kilometers. It goes by how far apart the points of the sphere are that the image shows side by
// side at its middle. The distance is in miles if the system is the US customary one and in kilometers otherwise, or
// in feet or meters where it is less than one of those. ok is false if the image shows no point of the sphere at its
// middle.
func (v *View) Legend(radiusKM, most float64, system units.System) (legend Legend, ok bool) {
	middle, ok := v.Projection.Inverse(v.X, v.Y)
	if !ok {
		return Legend{}, false
	}
	// A step to one side may leave what the projection shows, as at the edge of a globe, where one to the other does
	// not.
	var angle float64
	sides := 0
	step := 1 / v.Scale
	for _, to := range [...]float64{step, -step} {
		if p, shown := v.Projection.Inverse(v.X+to, v.Y); shown {
			angle += p.AngleTo(middle)
			sides++
		}
	}
	far := most * radiusKM * angle // In kilometers, once it is divided by sides
	if far <= 0 {
		return Legend{}, false
	}
	far /= float64(sides)
	// How many kilometers there are to the unit.
	unit := 1.0
	if system == units.USCustomary {
		unit = units.KMPerMile
	}
	large := far >= unit
	if !large {
		unit = 1.0 / metersPerKM
		if system == units.USCustomary {
			unit = units.MetersPerFoot / metersPerKM
		}
	}
	count := roundDown(far / unit)
	text := strconv.FormatFloat(count, 'f', -1, 64)
	if count >= 1 {
		text = xstrings.CommaInt(int(count))
	}
	switch {
	case system == units.USCustomary && large:
		text = i18n.Text("%s mi", text)
	case system == units.USCustomary:
		text = i18n.Text("%s ft", text)
	case large:
		text = i18n.Text("%s km", text)
	default:
		text = i18n.Text("%s m", text)
	}
	return Legend{Length: most * count * unit / far, Text: text}, true
}

// roundDown returns the largest number that is no more than a positive one and is 1, 2 or 5 times a power of ten.
func roundDown(x float64) float64 {
	power := int(math.Floor(math.Log10(x)))
	// The logarithm may be a hair off at a power of ten.
	switch {
	case math.Pow10(power+1) <= x:
		power++
	case math.Pow10(power) > x:
		power--
	}
	lead := 1.0
	switch over := x / math.Pow10(power); {
	case over >= 5:
		lead = 5
	case over >= 2:
		lead = 2
	}
	// Dividing by a whole power of ten leaves no stray digits, as multiplying by a part of one may.
	if power < 0 {
		return lead / math.Pow10(-power)
	}
	return lead * math.Pow10(power)
}
