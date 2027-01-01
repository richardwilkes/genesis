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

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/gen"
)

// biomeColors holds the color of each biome. The open sea is not in it, since it is colored by its depth.
var biomeColors = map[biome.Biome]color.RGBA{
	biome.SeaIce:                 {R: 226, G: 236, B: 246, A: 255},
	biome.Lake:                   lakeColor,
	biome.Ice:                    {R: 244, G: 247, B: 252, A: 255},
	biome.Tundra:                 {R: 178, G: 188, B: 160, A: 255},
	biome.Alpine:                 {R: 152, G: 148, B: 140, A: 255},
	biome.Taiga:                  {R: 70, G: 112, B: 88, A: 255},
	biome.TemperateForest:        {R: 78, G: 138, B: 74, A: 255},
	biome.TemperateRainforest:    {R: 40, G: 110, B: 84, A: 255},
	biome.Grassland:              {R: 170, G: 192, B: 106, A: 255},
	biome.Shrubland:              {R: 180, G: 170, B: 108, A: 255},
	biome.ColdDesert:             {R: 200, G: 188, B: 154, A: 255},
	biome.Desert:                 {R: 228, G: 206, B: 148, A: 255},
	biome.Savanna:                {R: 198, G: 188, B: 94, A: 255},
	biome.TropicalSeasonalForest: {R: 98, G: 154, B: 62, A: 255},
	biome.TropicalRainforest:     {R: 26, G: 114, B: 50, A: 255},
	biome.Wetland:                {R: 90, G: 142, B: 124, A: 255},
}

// biomeShader colors the land by its biome, shaded by its relief, and the sea by its depth, with the ice that covers
// it. Between cells of different biomes the colors blend, so that the map does not show the shape of the cells. A
// cell has the biome that the overviews have for it, if over is not nil.
func biomeShader(m *gen.Map, over *far) shader {
	light := hillshade(m)
	lakes := lakeCover(m)
	kinds := m.Biome
	if over != nil {
		kinds = over.biomes()
	}
	return func(s *sample) color.RGBA {
		height := s.value(m.Elevation)
		sea := height < 0
		if !sea && s.value(lakes) > 0.5 {
			return lakeColor
		}
		// Only the cells on the same side of the coast as the point have a say in its color.
		var r, g, b, total float64
		for i, cell := range s.cells {
			kind := kinds[cell]
			if (m.Elevation[cell] < 0) != sea || kind == biome.Lake {
				continue
			}
			c := biomeColors[kind]
			if kind == biome.Ocean {
				c = ramp(seaStops, height)
			}
			weight := s.weights[i]
			r += weight * float64(c.R)
			g += weight * float64(c.G)
			b += weight * float64(c.B)
			total += weight
		}
		if total <= 0 {
			// The point is on the shore between lake and sea, with no cell of other land around it.
			return lit(biomeColors[biome.Wetland], s.value(light))
		}
		c := color.RGBA{R: uint8(r/total + 0.5), G: uint8(g/total + 0.5), B: uint8(b/total + 0.5), A: 255}
		if sea {
			return lit(c, 1+0.35*(s.value(light)-1))
		}
		return lit(c, s.value(light))
	}
}
