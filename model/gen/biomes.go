// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"github.com/richardwilkes/genesis/model/enums/biome"
)

const (
	// seaIceTemperature is the average temperature over the year, in degrees Celsius, below which the sea stays frozen.
	seaIceTemperature = -9
	// iceSummer is the temperature, in degrees Celsius, that the warmest season must reach for the land to be free of
	// ice.
	iceSummer = 0.5
	// wetlandDryness is how dry, as the water the air would take over the rain that falls, level ground can be and
	// still be waterlogged.
	wetlandDryness = 1.4
	// wetlandArea is the least area, in square kilometers, that a stretch of waterlogged ground covers to count as
	// wetland. A map of fine cells has a great many hollows of a cell or two, which would otherwise speckle it.
	wetlandArea = 1000
)

// warmthZones holds the warmth, as growingWarmth gives it, below which land is in each of the zones that biomeTable
// has a row for. Warmer land is in the last.
var warmthZones = [...]float64{3, 7.5, 16, 22}

// drynessBands holds how dry, as the water the air would take over the rain that falls, land can be and still be in
// each of the bands that biomeTable has a column for. Drier land is in the last.
var drynessBands = [...]float64{0.4, 0.9, 1.4, 2.5, 5}

// biomeTable holds the biome of land in each zone of warmth, from subpolar through boreal, temperate and subtropical to
// tropical, and in each band of dryness, from drenched to parched.
var biomeTable = [len(warmthZones) + 1][len(drynessBands) + 1]biome.Biome{
	{biome.Tundra, biome.Tundra, biome.Tundra, biome.Tundra, biome.Tundra, biome.Tundra},
	{biome.Taiga, biome.Taiga, biome.Taiga, biome.Grassland, biome.ColdDesert, biome.ColdDesert},
	{
		biome.TemperateRainforest, biome.TemperateForest, biome.TemperateForest, biome.Grassland, biome.Shrubland,
		biome.ColdDesert,
	},
	{
		biome.TemperateRainforest, biome.TemperateForest, biome.TemperateForest, biome.Grassland, biome.Shrubland,
		biome.Desert,
	},
	{
		biome.TropicalRainforest, biome.TropicalRainforest, biome.TropicalSeasonalForest, biome.Savanna,
		biome.Shrubland, biome.Desert,
	},
}

// biomes works out what grows on each cell from how warm and how wet it is. Land that never thaws is under ice, land
// that is cold only because it is high is alpine, and a wide enough stretch of level ground that is wet enough is
// wetland.
func biomes(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	count := len(mesh.Pos)
	m.Biome = make([]biome.Biome, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			m.Biome[i] = biomeOf(m, i, true)
		}
	})
	// A stretch of wetland that is too small is whatever it would be on a slope.
	seen := make([]bool, count)
	var stretch []int32
	for i := range int32(count) {
		if seen[i] || m.Biome[i] != biome.Wetland {
			continue
		}
		seen[i] = true
		stretch = append(stretch[:0], i)
		var area float64
		for at := 0; at < len(stretch); at++ {
			area += mesh.Area[stretch[at]]
			for _, neighbor := range mesh.Neighbors(stretch[at]) {
				if !seen[neighbor] && m.Biome[neighbor] == biome.Wetland {
					seen[neighbor] = true
					stretch = append(stretch, neighbor)
				}
			}
		}
		if area*kmPerRadian*kmPerRadian < wetlandArea {
			for _, cell := range stretch {
				m.Biome[cell] = biomeOf(m, int(cell), false)
			}
		}
	}
	return nil
}

// biomeOf returns the biome of a cell, which is wetland only if soaks says that level ground may be.
func biomeOf(m *Map, cell int, soaks bool) biome.Biome {
	height := m.Elevation[cell]
	if height < 0 {
		if m.MeanTemperature[cell] < seaIceTemperature {
			return biome.SeaIce
		}
		return biome.Ocean
	}
	if m.Lake[cell] != None {
		return biome.Lake
	}
	warmest := m.Temperature[0][cell]
	for season := 1; season < SeasonCount; season++ {
		warmest = max(warmest, m.Temperature[season][cell])
	}
	if warmest < iceSummer {
		return biome.Ice
	}
	zone := band(warmthZones[:], growingWarmth(m, cell, 0))
	if zone == 0 && band(warmthZones[:], growingWarmth(m, cell, lapsePerMeter*height)) > 0 {
		// It would not be this cold at sea level.
		return biome.Alpine
	}
	dryness := len(drynessBands)
	if rain := m.AnnualPrecipitation[cell]; rain > 0 {
		ratio := evaporationDemand(m, cell) / rain
		down := m.Downhill[cell]
		if soaks && zone > 0 && ratio < wetlandDryness && down != None && m.Elevation[down] == height {
			return biome.Wetland
		}
		dryness = band(drynessBands[:], ratio)
	}
	return biomeTable[zone][dryness]
}

// band returns the index of the first of the limits, which are in rising order, that the value is below, or their
// number if it is below none of them.
func band(limits []float64, value float64) int {
	for i, limit := range limits {
		if value < limit {
			return i
		}
	}
	return len(limits)
}

// growingWarmth returns how warm a cell is for things that grow: its temperature averaged over the seasons, in degrees
// Celsius, counting a season below freezing as at freezing and one hotter than plants can use as no hotter than that.
// Each season's temperature is first raised by the given amount.
func growingWarmth(m *Map, cell int, raised float64) float64 {
	var warmth float64
	for season := range m.Temperature {
		warmth += min(max(m.Temperature[season][cell]+raised, 0), hottest)
	}
	return warmth / SeasonCount
}
