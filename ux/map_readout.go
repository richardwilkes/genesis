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
	"slices"
	"strings"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

// readoutSeparator goes between the parts of the line that describes a point of a map.
const readoutSeparator = "  •  "

// mapReadout describes the points of a scene whose first map is the world's: of that map, of the maps shown along
// with it, and of the maps above those where they do not reach.
type mapReadout struct {
	// beside holds the maps that the scene was made from, and all those and every map above any of them.
	beside []*gen.Map
	all    []*gen.Map
	scene  *render.Scene
	find   *render.Finder
	// above finds the points of a region's map in the maps above it, which say whose land they are on, for each
	// continent's map that such a point has been looked for in.
	above map[*gen.Map]*render.Finder
	// places holds the places that a city may be found among, and least is the least kind of them that the view
	// marks, which is the least that is named or offered.
	places []render.Place
	least  settlement.Kind
	// rivers holds, for each map that a point has been found in, the index in its Rivers of the largest river that
	// runs through each cell that has one.
	rivers map[*gen.Map]map[int32]int
	// spans holds what each map adds to the longest line, for those that it has been worked out for.
	spans map[*gen.Map]*span
	// world is the map of the whole world, and near the cell of it that the last point looked for in it was in.
	world *gen.Map
	near  int32
	// units is the units that the measures of a point are given in.
	units units.System
}

// span is what a map adds to the longest line that a readout can give: the least and the most of what its cells
// hold, and the widest of the names of each kind that it has.
type span struct {
	low    float64
	high   float64
	cold   float64
	hot    float64
	wet    float64
	water  string
	place  string
	region string
}

// newMapReadout returns what describes the points of a scene, the first of whose maps must be the world's. It takes
// over what the readout of the scene that the view showed before worked out for the maps that this one has too, if
// there was one.
func newMapReadout(scene *render.Scene, before *mapReadout) *mapReadout {
	beside := scene.Maps()
	r := &mapReadout{
		beside: beside,
		scene:  scene,
		find:   render.NewFinder(scene),
		above:  make(map[*gen.Map]*render.Finder),
		places: render.Places(scene),
		rivers: make(map[*gen.Map]map[int32]int),
		spans:  make(map[*gen.Map]*span),
		world:  beside[0],
	}
	for _, one := range beside {
		for ; one != nil && !slices.Contains(r.all, one); one = one.Parent {
			r.all = append(r.all, one)
		}
	}
	if before != nil {
		for _, one := range r.all {
			if rivers, ok := before.rivers[one]; ok {
				r.rivers[one] = rivers
			}
			if kept, ok := before.spans[one]; ok {
				r.spans[one] = kept
			}
		}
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
		kind = r.scene.Biome(m, land)
		// A coarse map has none of its region's rivers, and those of its continent's map are drawn across it.
		from, at := m, land
		if m.Coarse() {
			from, at = r.owner(p, m, land)
		}
		if river, exists := r.river(from, at); exists && !sea {
			if name := riverName(from, &from.Rivers[river]); name != "" {
				names = append(names, riverText(name))
			}
		}
	}
	if !sea {
		if place := r.placeNear(p, reach); place != nil {
			names = append(names, placeText(place))
		}
		whose, owned := r.owner(p, m, land)
		if len(whose.Region) != 0 && whose.Region[owned] != gen.None {
			names = append(names, whose.Regions[whose.Region[owned]].Name)
		}
		if name := r.continentName(whose, owned, p); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(append([]string{
		where,
		elevationText(r.units, height),
		temperatureText(r.units, value(m.MeanTemperature)),
		rainfallText(r.units, value(m.AnnualPrecipitation)),
		kind.String(),
	}, names...), readoutSeparator)
}

// placeNear returns the nearest of the map's places that the view marks and that are within reach of the point, in
// radians, or nil.
func (r *mapReadout) placeNear(p sphere.Vec3, reach float64) *render.Place {
	var nearest *render.Place
	for i := range r.places {
		if r.places[i].Kind < r.least {
			continue
		}
		if angle := p.AngleTo(r.places[i].At); angle <= reach {
			reach = angle
			nearest = &r.places[i]
		}
	}
	return nearest
}

// owner returns the map that says whose land a point is on, given the map that the point is drawn from and a cell of
// that map. For a region's map, which does not tell regions or continents apart, that is the map above it that holds
// the point, along with the cell of it with the most say in the point among those that are part of a region or a
// continent. It returns the map and the cell it is given if the map is not a region's, or no map above holds the
// point.
func (r *mapReadout) owner(p sphere.Vec3, m *gen.Map, cell int32) (whose *gen.Map, land int32) {
	if m.Parent == nil || len(m.Parent.Region) == 0 {
		return m, cell
	}
	find := r.above[m.Parent]
	if find == nil {
		find = render.NewFinder(render.NewScene(m.Parent))
		r.above[m.Parent] = find
	}
	above, cells, weights, ok := find.Find(p)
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
// as that part gets. What each map adds to it is worked out once, so width must go on giving the same widths.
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
	// spanOf returns what a map adds to the line. Its places are its cities and its settlements, which are no fewer
	// than those of it that the scene shows.
	spanOf := func(m *gen.Map) *span {
		if one, ok := r.spans[m]; ok {
			return one
		}
		one := &span{
			low:  slices.Min(m.Elevation),
			high: slices.Max(m.Elevation),
			cold: slices.Min(m.MeanTemperature),
			hot:  slices.Max(m.MeanTemperature),
			wet:  slices.Max(m.AnnualPrecipitation),
		}
		names := make([]string, 0, len(m.Lakes)+len(m.Rivers))
		for i := range m.Lakes {
			one.high = max(one.high, m.Lakes[i].Level)
			names = append(names, lakeName(m, &m.Lakes[i]))
		}
		for i := range m.Rivers {
			names = append(names, riverText(riverName(m, &m.Rivers[i])))
		}
		one.water = widest(names...)
		names = names[:0]
		for i := range m.Cities {
			city := &m.Cities[i]
			names = append(names, number(placeText(&render.Place{
				Name:   city.Name,
				People: city.Population,
				Kind:   settlement.City,
			})))
		}
		for i := range m.Settlements {
			place := &m.Settlements[i]
			names = append(names, number(placeText(&render.Place{
				Name:   place.Name,
				People: place.Population,
				Kind:   place.Kind,
			})))
		}
		one.place = widest(names...)
		names = names[:0]
		for i := range m.Regions {
			names = append(names, m.Regions[i].Name)
		}
		one.region = widest(names...)
		r.spans[m] = one
		return one
	}
	whole := span{low: math.Inf(1), high: math.Inf(-1), cold: math.Inf(1), hot: math.Inf(-1)}
	for _, m := range r.all {
		one := spanOf(m)
		whole.low = min(whole.low, one.low)
		whole.high = max(whole.high, one.high)
		whole.cold = min(whole.cold, one.cold)
		whole.hot = max(whole.hot, one.hot)
		whole.wet = max(whole.wet, one.wet)
		whole.water = widest(whole.water, one.water)
		whole.place = widest(whole.place, one.place)
		whole.region = widest(whole.region, one.region)
	}
	kinds := make([]string, len(biome.Biomes))
	for i, kind := range biome.Biomes {
		kinds[i] = kind.String()
	}
	continents := make([]string, len(r.world.Continents))
	for i := range r.world.Continents {
		continents[i] = r.world.Continents[i].Name
	}
	parts := []string{
		widest(number(degreesText(10, 100)), number(degreesText(10, -100)), number(degreesText(-10, 100)),
			number(degreesText(-10, -100))),
		widest(number(elevationText(r.units, whole.low)), number(elevationText(r.units, whole.high))),
		widest(number(temperatureText(r.units, whole.cold)), number(temperatureText(r.units, whole.hot))),
		number(rainfallText(r.units, whole.wet)),
		widest(kinds...),
	}
	for _, name := range []string{whole.water, whole.place, whole.region, widest(continents...)} {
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

const (
	// holderSamples is how many points across and down a view are looked at for the land that it shows.
	holderSamples = 12
	// scaleSlack is how much smaller than another a scale may be and still be taken to be as large, as a share of it.
	scaleSlack = 1e-6
)

// landAt returns the path of the node whose land the point of the unit sphere is on: the region, if the maps say
// which, and otherwise the continent. ok is false if it is on none.
func (r *mapReadout) landAt(p sphere.Vec3) (path spec.Path, ok bool) {
	if path, ok = r.regionAt(p); ok {
		return path, true
	}
	if continent := r.continentAt(p); continent != nil {
		return r.world.Path.Child(continent.ID), true
	}
	return "", false
}

// nodeAt returns the path of the node that a double-click on the point of the unit sphere opens in a view: the
// continent whose land the point is on or, if the view already shows that continent as large as fits or larger, the
// region, if the maps say which. ok is false if the point is on no land.
func (r *mapReadout) nodeAt(p sphere.Vec3, port *viewport) (path spec.Path, ok bool) {
	continent := r.continentAt(p)
	if continent == nil {
		return "", false
	}
	fitted := *port
	fitted.frameOn(continent.Extent.Center, continent.Extent.Radius)
	if port.view.Scale >= fitted.view.Scale*(1-scaleSlack) {
		if path, ok = r.regionAt(p); ok {
			return path, true
		}
	}
	return r.world.Path.Child(continent.ID), true
}

// holder returns the path of the smallest node that has all of the land that a view shows, going by the points of a
// grid across the view: a region, a continent, or the world if it shows the land of more than one continent or none.
func (r *mapReadout) holder(view *render.View) spec.Path {
	var held spec.Path
	found := false
	for i := range holderSamples {
		for k := range holderSamples {
			p, ok := view.Projection.Inverse(view.Plane((float64(i)+0.5)*float64(view.Width)/holderSamples,
				(float64(k)+0.5)*float64(view.Height)/holderSamples))
			if !ok {
				continue
			}
			path, ok := r.landAt(p)
			if !ok {
				continue
			}
			if !found {
				held, found = path, true
				continue
			}
			for held != path && !strings.HasPrefix(string(path), string(held)+"/") {
				if held = held.Parent(); held == spec.WorldPath {
					return held
				}
			}
		}
	}
	return held
}

// regionAt returns the path of the region whose land the point of the unit sphere is on, which the map of the
// region's continent says. ok is false if it is on none, or if the point is drawn from the world's map.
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
	whose, land := r.owner(p, m, heaviest(m.Region, cells, weights))
	if len(whose.Region) == 0 || whose.Region[land] == gen.None {
		return "", false
	}
	return whose.Path.Child(whose.Regions[whose.Region[land]].ID), true
}

// addable returns the path of the region whose land the point of the unit sphere is on, as regionAt does, and the
// kinds of settlement that the view marks there, which are those that may be added from it: every kind that it marks
// if the scene has the region's own map, and otherwise only a city.
func (r *mapReadout) addable(p sphere.Vec3) (region spec.Path, kinds []settlement.Kind, ok bool) {
	if region, ok = r.regionAt(p); !ok {
		return "", nil, false
	}
	if slices.ContainsFunc(r.beside, func(m *gen.Map) bool { return m.Path == region && !m.Coarse() }) {
		for _, kind := range settlement.Kinds {
			if kind >= r.least {
				kinds = append(kinds, kind)
			}
		}
		return region, kinds, true
	}
	return region, []settlement.Kind{settlement.City}, true
}

// continentAt returns the continent that the point of the unit sphere is on, or nil if it is in the sea or the
// world's map does not tell continents apart.
func (r *mapReadout) continentAt(p sphere.Vec3) *gen.Continent {
	if r.world.Continent == nil {
		return nil
	}
	cells, weights, ok := r.world.Mesh.Locate(p, r.near)
	if !ok {
		return nil
	}
	r.near = cells[0]
	var height float64
	for i, cell := range cells {
		height += weights[i] * r.world.Elevation[cell]
	}
	if height < 0 {
		return nil
	}
	return r.worldContinent(cells, weights)
}

// elevationText returns a height, in meters, as it is shown in the units of a system.
func elevationText(system units.System, height float64) string {
	if system == units.USCustomary {
		return i18n.Text("Elevation %s ft", wholeText(height/units.MetersPerFoot))
	}
	return i18n.Text("Elevation %s m", wholeText(height))
}

// temperatureText returns a temperature, in degrees Celsius, as it is shown in the units of a system.
func temperatureText(system units.System, temperature float64) string {
	if system == units.USCustomary {
		return i18n.Text("%.1f °F", temperature*units.FahrenheitPerCelsius+units.FreezingFahrenheit)
	}
	return i18n.Text("%.1f °C", temperature)
}

// rainfallText returns the rain of a year, in millimeters, as it is shown in the units of a system.
func rainfallText(system units.System, rainfall float64) string {
	if system == units.USCustomary {
		return i18n.Text("Rainfall %.2f in/year", rainfall/units.MMPerInch)
	}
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
