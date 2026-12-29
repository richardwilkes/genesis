// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"image/color"
	"math"
)

// hsl returns the opaque color with the given hue, in turns, and saturation and lightness, from 0 to 1.
func hsl(hue, saturation, lightness float64) color.RGBA {
	hue -= math.Floor(hue)
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	sector := hue * 6
	second := chroma * (1 - math.Abs(math.Mod(sector, 2)-1))
	var r, g, b float64
	switch int(sector) {
	case 0:
		r, g = chroma, second
	case 1:
		r, g = second, chroma
	case 2:
		g, b = chroma, second
	case 3:
		g, b = second, chroma
	case 4:
		r, b = second, chroma
	default:
		r, b = chroma, second
	}
	base := lightness - chroma/2
	return color.RGBA{R: channel(r + base), G: channel(g + base), B: channel(b + base), A: 255}
}

// channel returns the 8-bit value of a color channel given from 0 to 1.
func channel(v float64) uint8 {
	return uint8(min(max(v, 0), 1)*255 + 0.5)
}
