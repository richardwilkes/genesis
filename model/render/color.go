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

// stop is a color at a point along a ramp.
type stop struct {
	at    float64
	color color.RGBA
}

// ramp returns the color at v along a series of stops given in rising order, blending between the two stops around it.
// Values beyond either end take the color of that end.
func ramp(stops []stop, v float64) color.RGBA {
	if v <= stops[0].at {
		return stops[0].color
	}
	for i := 1; i < len(stops); i++ {
		if v > stops[i].at {
			continue
		}
		from := stops[i-1]
		to := stops[i]
		share := (v - from.at) / (to.at - from.at)
		blend := func(a, b uint8) uint8 {
			return uint8(float64(a) + (float64(b)-float64(a))*share + 0.5)
		}
		return color.RGBA{
			R: blend(from.color.R, to.color.R),
			G: blend(from.color.G, to.color.G),
			B: blend(from.color.B, to.color.B),
			A: 255,
		}
	}
	return stops[len(stops)-1].color
}

// lit returns the color scaled in brightness by light, where 1 leaves it unchanged.
func lit(c color.RGBA, light float64) color.RGBA {
	scale := func(v uint8) uint8 {
		return uint8(min(float64(v)*light, 255) + 0.5)
	}
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: c.A}
}
