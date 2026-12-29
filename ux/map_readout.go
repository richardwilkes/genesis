// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
	"slices"
	"strings"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

// readoutSeparator goes between the parts of the line that describes a point of a map.
const readoutSeparator = "  •  "

// mapReadout describes the points of a map.
type mapReadout struct {
	m *gen.Map
	// rivers holds the index in the map's Rivers of the largest river that runs through each cell that has one.
	rivers map[int32]int
	// near is the cell the last point was in, which is where the search for the next one starts.
	near int32
}

func newMapReadout(m *gen.Map) *mapReadout {
	r := &mapReadout{m: m, rivers: make(map[int32]int)}
	for i := range m.Rivers {
		for _, cell := range m.Rivers[i].Cells {
			// The rivers are in order of size, so the first to claim a cell is the largest.
			if _, exists := r.rivers[cell]; !exists {
				r.rivers[cell] = i
			}
		}
	}
	return r
}

// text returns a line that says where the point of the unit sphere is and what is there. It puts the coasts where
// render.Raster does, which is between cells rather than along their edges.
func (r *mapReadout) text(p sphere.Vec3) string {
	where := latLonText(p)
	cells, weights, ok := r.m.Mesh.Locate(p, r.near)
	if !ok {
		return where
	}
	r.near = cells[0]
	value := func(layer []float64) float64 {
		return weights[0]*layer[cells[0]] + weights[1]*layer[cells[1]] + weights[2]*layer[cells[2]]
	}
	height := value(r.m.Elevation)
	sea := height < 0

	// Of the cells around the point, find the one with the most say in it among those of a lake, and among those that
	// are on the same side of the coast and not of a lake.
	lakeCell := -1
	cell := -1
	var lakeWeight float64
	for i, one := range cells {
		switch {
		case r.m.Lake[one] != gen.None:
			lakeWeight += weights[i]
			if lakeCell < 0 || weights[i] > weights[lakeCell] {
				lakeCell = i
			}
		case (r.m.Elevation[one] < 0) == sea && (cell < 0 || weights[i] > weights[cell]):
			cell = i
		}
	}
	kind := biome.Wetland // What the shore of a lake is drawn as where the lake has all of the cells around the point
	var names []string
	land := cells[0]
	switch {
	case !sea && lakeWeight > 0.5:
		land = cells[lakeCell]
		lake := &r.m.Lakes[r.m.Lake[land]]
		height = lake.Level
		kind = biome.Lake
		names = append(names, lake.Name)
	case cell >= 0:
		land = cells[cell]
		kind = r.m.Biome[land]
		if river, exists := r.rivers[land]; exists && !sea {
			names = append(names, riverText(r.m.Rivers[river].Name))
		}
	}
	if continent := r.m.Continent[land]; continent != gen.None && !sea {
		names = append(names, r.m.Continents[continent].Name)
	}
	return strings.Join(append([]string{
		where,
		elevationText(height),
		temperatureText(value(r.m.MeanTemperature)),
		rainfallText(value(r.m.AnnualPrecipitation)),
		kind.String(),
	}, names...), readoutSeparator)
}

// longest returns a line that wrapParts breaks into at least as many lines as any that text returns, whatever the
// limit, given how wide a text is when drawn. It has every part such a line may have, in the same order, each as wide
// as that part gets.
func (r *mapReadout) longest(width func(text string) float32) string {
	widest := func(texts ...string) string {
		var best string
		most := float32(-1)
		for _, text := range texts {
			if w := width(text); w > most {
				best = text
				most = w
			}
		}
		return best
	}
	// A number between two others may be drawn wider than both, so every digit is taken to be the widest of them.
	digit := rune(widest("0", "1", "2", "3", "4", "5", "6", "7", "8", "9")[0])
	number := func(text string) string {
		return strings.Map(func(c rune) rune {
			if c >= '0' && c <= '9' {
				return digit
			}
			return c
		}, text)
	}
	low := slices.Min(r.m.Elevation)
	high := slices.Max(r.m.Elevation)
	kinds := make([]string, len(biome.Biomes))
	for i, kind := range biome.Biomes {
		kinds[i] = kind.String()
	}
	waters := make([]string, 0, len(r.m.Lakes)+len(r.m.Rivers))
	for i := range r.m.Lakes {
		high = max(high, r.m.Lakes[i].Level)
		waters = append(waters, r.m.Lakes[i].Name)
	}
	for i := range r.m.Rivers {
		waters = append(waters, riverText(r.m.Rivers[i].Name))
	}
	continents := make([]string, len(r.m.Continents))
	for i := range r.m.Continents {
		continents[i] = r.m.Continents[i].Name
	}
	parts := []string{
		widest(number(degreesText(10, 100)), number(degreesText(10, -100)), number(degreesText(-10, 100)),
			number(degreesText(-10, -100))),
		widest(number(elevationText(low)), number(elevationText(high))),
		widest(number(temperatureText(slices.Min(r.m.MeanTemperature))),
			number(temperatureText(slices.Max(r.m.MeanTemperature)))),
		number(rainfallText(slices.Max(r.m.AnnualPrecipitation))),
		widest(kinds...),
	}
	for _, name := range []string{widest(waters...), widest(continents...)} {
		if name != "" {
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, readoutSeparator)
}

// wrapParts returns the lines that the parts of a line go on when no line is to be wider than limit, given how wide a
// text is when drawn. A part that is wider than that has a line to itself.
func wrapParts(line string, limit float32, width func(text string) float32) []string {
	var lines []string
	var current string
	for i, part := range strings.Split(line, readoutSeparator) {
		joined := current + readoutSeparator + part
		switch {
		case i == 0:
			current = part
		case width(joined) <= limit:
			current = joined
		default:
			lines = append(lines, current)
			current = part
		}
	}
	return append(lines, current)
}

// continentAt returns the continent that the point of the unit sphere is on, or nil if it is in the sea.
func (r *mapReadout) continentAt(p sphere.Vec3) *gen.Continent {
	cells, weights, ok := r.m.Mesh.Locate(p, r.near)
	if !ok {
		return nil
	}
	r.near = cells[0]
	var height, most float64
	continent := int32(gen.None)
	for i, cell := range cells {
		height += weights[i] * r.m.Elevation[cell]
		if r.m.Continent[cell] != gen.None && weights[i] >= most {
			most = weights[i]
			continent = r.m.Continent[cell]
		}
	}
	if height < 0 || continent == gen.None {
		return nil
	}
	return &r.m.Continents[continent]
}

func elevationText(height float64) string {
	return i18n.Text("Elevation %s m", wholeText(height))
}

func temperatureText(temperature float64) string {
	return i18n.Text("%.1f °C", temperature)
}

func rainfallText(rainfall float64) string {
	return i18n.Text("Rainfall %s mm/year", wholeText(rainfall))
}

func riverText(name string) string {
	return i18n.Text("%s (river)", name)
}

func wholeText(value float64) string {
	return xstrings.CommaInt(int(math.Round(value)))
}

func latLonText(p sphere.Vec3) string {
	return degreesText(p.LatLon())
}

func degreesText(lat, lon float64) string {
	var latText, lonText string
	if lat < 0 {
		latText = i18n.Text("%.1f° S", -lat)
	} else {
		latText = i18n.Text("%.1f° N", lat)
	}
	if lon < 0 {
		lonText = i18n.Text("%.1f° W", -lon)
	} else {
		lonText = i18n.Text("%.1f° E", lon)
	}
	return latText + ", " + lonText
}

// findContinent returns the continent of the world's map that the path addresses, or nil if there is none.
func findContinent(m *gen.Map, path spec.Path) *gen.Continent {
	if m != nil && path.Level() == level.Continent {
		for i := range m.Continents {
			if m.Continents[i].ID == path.ID() {
				return &m.Continents[i]
			}
		}
	}
	return nil
}
