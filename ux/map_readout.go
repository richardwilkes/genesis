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
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

// readoutSeparator goes between the parts of the line that describes a point of a map.
const readoutSeparator = "  •  "

// mapReadout describes the points of a scene: of the map that a view is of, of the maps beside it, and of the maps
// above them where those do not reach.
type mapReadout struct {
	// m is the map that the view is of, which is the first that the scene was made from, and beside holds it and the
	// maps beside it.
	m      *gen.Map
	beside []*gen.Map
	find   *render.Finder
	// above finds the points of a region's map in the maps above it, which say whose land they are on.
	above *render.Finder
	// places holds the places that a city may be found among.
	places []render.Place
	// rivers holds, for each map that a point has been found in, the index in its Rivers of the largest river that
	// runs through each cell that has one.
	rivers map[*gen.Map]map[int32]int
	// world is the map of the whole world, and near the cell of it that the last point looked for in it was in.
	world *gen.Map
	near  int32
}

func newMapReadout(scene *render.Scene) *mapReadout {
	beside := scene.Maps()
	m := beside[0]
	r := &mapReadout{
		m:      m,
		beside: beside,
		find:   render.NewFinder(scene),
		places: render.Places(scene),
		rivers: make(map[*gen.Map]map[int32]int),
	}
	if m.Parent != nil && len(m.Parent.Region) != 0 {
		r.above = render.NewFinder(render.NewScene(m.Parent))
	}
	for one := m; one != nil; one = one.Parent {
		r.world = one
	}
	return r
}

// river returns the index in a map's Rivers of the largest river that runs through one of its cells, if any does.
func (r *mapReadout) river(m *gen.Map, cell int32) (river int, ok bool) {
	rivers, found := r.rivers[m]
	if !found {
		rivers = make(map[int32]int)
		for i := range m.Rivers {
			for _, one := range m.Rivers[i].Cells {
				// The rivers are in order of size, so the first to claim a cell is the largest.
				if _, exists := rivers[one]; !exists {
					rivers[one] = i
				}
			}
		}
		r.rivers[m] = rivers
	}
	river, ok = rivers[cell]
	return river, ok
}

// text returns a line that says where the point of the unit sphere is and what is there, which includes a city, town
// or village that is within reach of it, in radians. It puts the coasts where render.Raster does, which is between
// cells rather than along their edges.
func (r *mapReadout) text(p sphere.Vec3, reach float64) string {
	where := latLonText(p)
	m, cells, weights, ok := r.find.Find(p)
	if !ok {
		return where
	}
	value := func(layer []float64) float64 {
		return weights[0]*layer[cells[0]] + weights[1]*layer[cells[1]] + weights[2]*layer[cells[2]]
	}
	height := value(m.Elevation)
	sea := height < 0

	// Of the cells around the point, find the one with the most say in it among those of a lake, and among those that
	// are on the same side of the coast and not of a lake.
	lakeCell := -1
	cell := -1
	var lakeWeight float64
	for i, one := range cells {
		switch {
		case m.Lake[one] != gen.None:
			lakeWeight += weights[i]
			if lakeCell < 0 || weights[i] > weights[lakeCell] {
				lakeCell = i
			}
		case (m.Elevation[one] < 0) == sea && (cell < 0 || weights[i] > weights[cell]):
			cell = i
		}
	}
	kind := biome.Wetland // What the shore of a lake is drawn as where the lake has all of the cells around the point
	var names []string
	land := cells[0]
	switch {
	case !sea && lakeWeight > 0.5:
		land = cells[lakeCell]
		lake := &m.Lakes[m.Lake[land]]
		height = lake.Level
		kind = biome.Lake
		if name := lakeName(m, lake); name != "" {
			names = append(names, name)
		}
	case cell >= 0:
		land = cells[cell]
		kind = m.Biome[land]
		if river, exists := r.river(m, land); exists && !sea {
			if name := riverName(m, &m.Rivers[river]); name != "" {
				names = append(names, riverText(name))
			}
		}
	}
	if !sea {
		if place := r.placeNear(p, reach); place != nil {
			names = append(names, placeText(place))
		}
		whose := m
		if r.above != nil && slices.Contains(r.beside, m) {
			whose, land = r.owner(p, m, land)
		}
		if len(whose.Region) != 0 && whose.Region[land] != gen.None {
			names = append(names, whose.Regions[whose.Region[land]].Name)
		}
		if name := r.continentName(whose, land, p); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(append([]string{
		where,
		elevationText(height),
		temperatureText(value(m.MeanTemperature)),
		rainfallText(value(m.AnnualPrecipitation)),
		kind.String(),
	}, names...), readoutSeparator)
}

// placeNear returns the nearest of the map's places that are within reach of the point, in radians, or nil.
func (r *mapReadout) placeNear(p sphere.Vec3, reach float64) *render.Place {
	var nearest *render.Place
	for i := range r.places {
		if angle := p.AngleTo(r.places[i].At); angle <= reach {
			reach = angle
			nearest = &r.places[i]
		}
	}
	return nearest
}

// owner returns the map above a region's that holds the point, and the cell of it with the most say in the point
// among those that are part of a region or a continent, which the region's own map does not tell apart. It returns
// the map and the cell it is given if no map above holds the point.
func (r *mapReadout) owner(p sphere.Vec3, m *gen.Map, cell int32) (whose *gen.Map, land int32) {
	above, cells, weights, ok := r.above.Find(p)
	if !ok {
		return m, cell
	}
	owned := above.Region
	if len(owned) == 0 {
		owned = above.Continent
	}
	return above, heaviest(owned, cells, weights)
}

// heaviest returns the cell with the most say in a point among those of the three around it that are part of
// something, given what each cell of the map is part of, or the first of the three if none is.
func heaviest(owned []int32, cells [3]int32, weights [3]float64) int32 {
	best := cells[0]
	var most float64
	for i, cell := range cells {
		if len(owned) != 0 && owned[cell] != gen.None && weights[i] >= most {
			most = weights[i]
			best = cell
		}
	}
	return best
}

// continentName returns the name of the continent that a cell of the land of one of the maps is part of, given a
// point that the cell is one of those around.
func (r *mapReadout) continentName(m *gen.Map, cell int32, p sphere.Vec3) string {
	switch {
	case m.Continent != nil:
		if continent := m.Continent[cell]; continent != gen.None {
			return m.Continents[continent].Name
		}
		return ""
	case len(m.Region) != 0 && m.Region[cell] != gen.None:
		return m.Name
	case r.world.Continent == nil:
		return ""
	}
	// A continent's map does not say which other continent the rest of its land is part of, but the world's does.
	cells, weights, ok := r.world.Mesh.Locate(p, r.near)
	if !ok {
		return ""
	}
	r.near = cells[0]
	if continent := r.worldContinent(cells, weights); continent != nil {
		return continent.Name
	}
	return ""
}

// worldContinent returns the continent that the one with the most say in a point is part of, among the cells of the
// world's map around the point that are of the land, or nil if none is.
func (r *mapReadout) worldContinent(cells [3]int32, weights [3]float64) *gen.Continent {
	var most float64
	continent := int32(gen.None)
	for i, cell := range cells {
		if r.world.Continent[cell] != gen.None && weights[i] >= most {
			most = weights[i]
			continent = r.world.Continent[cell]
		}
	}
	if continent == gen.None {
		return nil
	}
	return &r.world.Continents[continent]
}

// lakeName returns the name of a lake of a map. A continent's map leaves a lake on another continent's land without
// one, in which case it is the name the world's map has for it, if any.
func lakeName(m *gen.Map, lake *gen.Lake) string {
	if lake.Name == "" && lake.Parent != gen.None && m.Parent != nil {
		return lakeName(m.Parent, &m.Parent.Lakes[lake.Parent])
	}
	return lake.Name
}

// riverName returns the name of a river of a map, as lakeName does that of a lake.
func riverName(m *gen.Map, river *gen.River) string {
	if river.Name == "" && river.Parent != gen.None && m.Parent != nil {
		return riverName(m.Parent, &m.Parent.Rivers[river.Parent])
	}
	return river.Name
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
	low, high := math.Inf(1), math.Inf(-1)
	cold, hot := math.Inf(1), math.Inf(-1)
	var wet float64
	var waters []string
	for m := r.m; m != nil; m = m.Parent {
		low = min(low, slices.Min(m.Elevation))
		high = max(high, slices.Max(m.Elevation))
		cold = min(cold, slices.Min(m.MeanTemperature))
		hot = max(hot, slices.Max(m.MeanTemperature))
		wet = max(wet, slices.Max(m.AnnualPrecipitation))
		for i := range m.Lakes {
			high = max(high, m.Lakes[i].Level)
			waters = append(waters, lakeName(m, &m.Lakes[i]))
		}
		for i := range m.Rivers {
			waters = append(waters, riverText(riverName(m, &m.Rivers[i])))
		}
	}
	kinds := make([]string, len(biome.Biomes))
	for i, kind := range biome.Biomes {
		kinds[i] = kind.String()
	}
	places := make([]string, len(r.places))
	for i := range r.places {
		places[i] = number(placeText(&r.places[i]))
	}
	regions := make([]string, len(r.m.Regions))
	for i := range r.m.Regions {
		regions[i] = r.m.Regions[i].Name
	}
	continents := make([]string, len(r.world.Continents))
	for i := range r.world.Continents {
		continents[i] = r.world.Continents[i].Name
	}
	parts := []string{
		widest(number(degreesText(10, 100)), number(degreesText(10, -100)), number(degreesText(-10, 100)),
			number(degreesText(-10, -100))),
		widest(number(elevationText(low)), number(elevationText(high))),
		widest(number(temperatureText(cold)), number(temperatureText(hot))),
		number(rainfallText(wet)),
		widest(kinds...),
	}
	for _, name := range []string{widest(waters...), widest(places...), widest(regions...), widest(continents...)} {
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

// childAt returns the path of the node that the point of the unit sphere is in, among those that the node the map is
// of is made up of: the continents of a world and the regions of a continent. ok is false if it is in none.
func (r *mapReadout) childAt(p sphere.Vec3) (path spec.Path, ok bool) {
	switch {
	case r.m == r.world:
		if continent := r.continentAt(p); continent != nil {
			return r.m.Path.Child(continent.ID), true
		}
	case len(r.m.Region) != 0:
		return r.regionAt(p)
	}
	return "", false
}

// regionAt returns the path of the region whose land the point of the unit sphere is on, which the map of the
// region's continent says. ok is false if it is on none, or if the map is the world's.
func (r *mapReadout) regionAt(p sphere.Vec3) (path spec.Path, ok bool) {
	m, cells, weights, found := r.find.Find(p)
	if !found {
		return "", false
	}
	var height float64
	for i, cell := range cells {
		height += weights[i] * m.Elevation[cell]
	}
	if height < 0 {
		return "", false
	}
	if r.above != nil && slices.Contains(r.beside, m) {
		if m, cells, weights, found = r.above.Find(p); !found {
			return "", false
		}
	}
	if len(m.Region) == 0 {
		return "", false
	}
	region := m.Region[heaviest(m.Region, cells, weights)]
	if region == gen.None {
		return "", false
	}
	return m.Path.Child(m.Regions[region].ID), true
}

// addable returns the path of the region whose land the point of the unit sphere is on, as regionAt does, and the
// kinds of settlement that the scene shows there, which are those that may be added from it: every kind if the scene
// has the region's map, and otherwise only a city.
func (r *mapReadout) addable(p sphere.Vec3) (region spec.Path, kinds []settlement.Kind, ok bool) {
	if region, ok = r.regionAt(p); !ok {
		return "", nil, false
	}
	if slices.ContainsFunc(r.beside, func(m *gen.Map) bool { return m.Path == region }) {
		return region, settlement.Kinds, true
	}
	return region, []settlement.Kind{settlement.City}, true
}

// continentAt returns the continent that the point of the unit sphere is on, or nil if it is in the sea or the map is
// not the world's.
func (r *mapReadout) continentAt(p sphere.Vec3) *gen.Continent {
	if r.m != r.world || r.m.Continent == nil {
		return nil
	}
	cells, weights, ok := r.m.Mesh.Locate(p, r.near)
	if !ok {
		return nil
	}
	r.near = cells[0]
	var height float64
	for i, cell := range cells {
		height += weights[i] * r.m.Elevation[cell]
	}
	if height < 0 {
		return nil
	}
	return r.worldContinent(cells, weights)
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

func placeText(place *render.Place) string {
	people := xstrings.CommaInt(place.People)
	switch place.Kind {
	case settlement.Village:
		return i18n.Text("%s (village of %s)", place.Name, people)
	case settlement.Town:
		return i18n.Text("%s (town of %s)", place.Name, people)
	default:
		return i18n.Text("%s (city of %s)", place.Name, people)
	}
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
