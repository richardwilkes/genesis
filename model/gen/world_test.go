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
	"context"
	"maps"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/boundary"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// generateThrough returns the world map of the spec as it stands once the named stage has run.
func generateThrough(t *testing.T, s *spec.Spec, stage string) *Map {
	t.Helper()
	return generateNodeThrough(t, s, spec.WorldPath, stage)
}

// generateNodeThrough returns the map of a node of the spec's world as it stands once the named stage of the node's
// level has run. The levels above it are generated in full.
func generateNodeThrough(t *testing.T, s *spec.Spec, path spec.Path, stage string) *Map {
	t.Helper()
	m, err := atlasThrough(t, s, path.Level(), stage).Node(t.Context(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// generateWholeThrough returns what generateNodeThrough does with the seasons that the map of a region goes without,
// for a test that has the climate of such a map worked out again.
func generateWholeThrough(t *testing.T, s *spec.Spec, path spec.Path, stage string) *Map {
	t.Helper()
	a := atlasThrough(t, s, path.Level(), stage)
	m, err := a.Node(t.Context(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !shedsSeasons(path) {
		return m
	}
	seasons, err := a.Seasons(t.Context(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	whole := *m
	whole.Temperature, whole.Precipitation = seasons.Temperature, seasons.Precipitation
	return &whole
}

// atlasThrough returns an atlas for the spec's world whose maps of the given level are as they stand once the named
// stage has run. The levels above it are generated in full.
func atlasThrough(t *testing.T, s *spec.Spec, at level.Level, stage string) *Atlas {
	t.Helper()
	stages := pipelines[at]
	i := slices.IndexFunc(stages, func(one Stage) bool { return one.Name == stage })
	if i < 0 {
		t.Fatalf("no stage named %q", stage)
	}
	cut := maps.Clone(pipelines)
	cut[at] = stages[:i+1]
	return newAtlas(s, cut)
}

// smallWorld returns a spec for a world coarse enough to generate quickly.
func smallWorld(seedText string) *spec.Spec {
	s := spec.New(seedText, Version)
	s.World.MeshLevel.World = new(5)
	return s
}

// averageOver returns the area-weighted average of a value over the cells that match.
func averageOver(t *testing.T, m *Map, value func(cell int) float64, match func(cell int) bool) float64 {
	t.Helper()
	var sum, area float64
	for i, cellArea := range m.Mesh.Area {
		if match(i) {
			sum += value(i) * cellArea
			area += cellArea
		}
	}
	if area == 0 {
		t.Fatal("no cells matched")
	}
	return sum / area
}

// checkDrainage fails the test unless the map's water runs downhill to the sea or a lake without any of it going
// missing, and its lakes and rivers agree with that. No river may carry less than leastFlow. Where carried is set,
// the map's courses carry what its parent's map has and not what the map gathers, so water may go missing, though
// no cell may carry more than the one below it.
func checkDrainage(t *testing.T, m *Map, leastFlow float64, carried bool) {
	t.Helper()
	mesh := m.Mesh
	count := int32(len(mesh.Pos))
	dry := func(cell int32) bool { return m.Elevation[cell] >= 0 && m.Lake[cell] == None }
	var runoff, accounted float64
	for i := range count {
		down := m.Downhill[i]
		if m.Elevation[i] < 0 {
			if down != None || m.Flow[i] != 0 || m.Lake[i] != None {
				t.Fatalf("sea cell %d drains to %d, carries %v and is in lake %d", i, down, m.Flow[i], m.Lake[i])
			}
			continue
		}
		rain := m.AnnualPrecipitation[i]
		own := (rain - landEvaporation(rain, evaporationDemand(m, int(i)))) * mesh.Area[i] * flowPerRunoff
		runoff += own
		switch {
		case !dry(i):
			// A lake keeps what reaches it, less what it spills.
			accounted += own - m.Flow[i]
			if (down != None) != (m.Lakes[m.Lake[i]].Outlet == i) {
				t.Fatalf("lake cell %d drains to %d", i, down)
			}
		case down == None || !dry(down):
			accounted += m.Flow[i]
		case m.Flow[down] < m.Flow[i]:
			t.Fatalf("cell %d carries %v but cell %d below it only %v", i, m.Flow[i], down, m.Flow[down])
		}
		steps := int32(0)
		for at := i; m.Downhill[at] != None; steps++ {
			next := m.Downhill[at]
			if steps > count || !slices.Contains(mesh.Neighbors(at), next) || m.Elevation[next] > m.Elevation[at] {
				t.Fatalf("the water of cell %d does not run downhill at cell %d", i, at)
			}
			at = next
		}
	}
	for _, inflow := range m.Inflows {
		runoff += inflow.Flow
		if m.Lake[inflow.Cell] != None {
			accounted += inflow.Flow
		}
	}
	if !carried && math.Abs(accounted-runoff) > 1e-9*runoff {
		t.Errorf("%v runs off the land but %v reaches the sea, a lake or a dry hollow", runoff, accounted)
	}

	inLakes := 0
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		inLakes += len(lake.Cells)
		for _, cell := range lake.Cells {
			if m.Lake[cell] != int32(i) || m.Elevation[cell] != lake.Level {
				t.Fatalf("cell %d of lake %d is in lake %d at %v, not %v", cell, i, m.Lake[cell], m.Elevation[cell], lake.Level)
			}
		}
		if lake.Outlet != None && (!slices.Contains(lake.Cells, lake.Outlet) || !dry(m.Downhill[lake.Outlet])) {
			t.Fatalf("lake %d does not spill onto dry land from cell %d", i, lake.Outlet)
		}
		if lake.Outlet != None && m.Flow[m.Downhill[lake.Outlet]] < m.Flow[lake.Outlet] {
			t.Fatalf("lake %d spills %v but the cell below it carries only %v", i, m.Flow[lake.Outlet],
				m.Flow[m.Downhill[lake.Outlet]])
		}
	}
	marked := 0
	for _, lake := range m.Lake {
		if lake != None {
			marked++
		}
	}
	if marked != inLakes {
		t.Errorf("%d cells are marked as lake but the lakes hold %d", marked, inLakes)
	}

	for i := range m.Rivers {
		river := &m.Rivers[i]
		if i > 0 && river.Flow > m.Rivers[i-1].Flow {
			t.Fatalf("river %d is larger than the one before it", i)
		}
		last := len(river.Cells) - 1
		for k, cell := range river.Cells[:last] {
			if m.Downhill[cell] != river.Cells[k+1] || m.Flow[cell] < leastFlow {
				t.Fatalf("river %d does not follow the water at cell %d", i, cell)
			}
		}
		end := river.Cells[last]
		if river.Into == None {
			// On a map that is only a part of the world, a river may run off the edge, or dry up in a hollow that the
			// parent's map has no water leaving.
			sink := !mesh.Complete(end) ||
				(m.Parent != nil && int(end) < len(mesh.Source) && m.Parent.Downhill[mesh.Source[end]] == None)
			if dry(end) && !sink {
				t.Fatalf("river %d ends on dry land at cell %d", i, end)
			}
		} else if into := m.Rivers[river.Into].Cells; !slices.Contains(into, end) || (end == into[len(into)-1] && !dry(end)) {
			// Two rivers can only end in the same cell where one ends on dry land.
			t.Fatalf("river %d does not meet river %d at cell %d", i, river.Into, end)
		}
	}
}

// seaLevelWarmth is the temperature at sea level, in degrees Celsius, on the maps that tests make up.
const seaLevelWarmth = 38

// checkWarmth fails the test unless every cell of a map with the same warmth everywhere at sea level is as warm as its
// height makes it, however its hollows were filled and its courses cut.
func checkWarmth(t *testing.T, m *Map) {
	t.Helper()
	for i, height := range m.Elevation {
		want := seaLevelWarmth - lapsePerMeter*max(height, 0)
		for _, got := range []float64{m.MeanTemperature[i], m.Temperature[Winter][i], m.Temperature[Summer][i]} {
			if math.Abs(got-want) > 1e-9 {
				t.Fatalf("cell %d is at %v degrees, not the %v of its height", i, got, want)
			}
		}
	}
}

// shareOf returns the share of the map's area taken up by the cells that match.
func shareOf(m *Map, match func(cell int) bool) float64 {
	var matched, total float64
	for i, area := range m.Mesh.Area {
		total += area
		if match(i) {
			matched += area
		}
	}
	return matched / total
}

func TestTectonics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		adjust func(w *spec.World)
		plates int
		crust  float64
	}{
		{name: "defaults", adjust: func(*spec.World) {}, plates: 13, crust: 0.39},
		{name: "one plate", adjust: func(w *spec.World) { w.Plates = new(1) }, plates: 1, crust: 0.39},
		{name: "many plates", adjust: func(w *spec.World) { w.Plates = new(100) }, plates: 100, crust: 0.39},
		{name: "no ocean", adjust: func(w *spec.World) { w.OceanFraction = new(0.0) }, plates: 13, crust: 1},
		{name: "all ocean", adjust: func(w *spec.World) { w.OceanFraction = new(1.0) }, plates: 13, crust: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			s := smallWorld("tectonics")
			tc.adjust(&s.World)
			m := generateThrough(t, s, "tectonics")
			mesh := m.Mesh
			c.Equal(tc.plates, len(m.Plates))

			// No two plates grow from places less than half as far apart as an even spread would put them.
			least := 0.5 * math.Sqrt(4*math.Pi/float64(tc.plates))
			for i := range m.Plates {
				for k := range i {
					apart := mesh.Pos[m.Plates[i].Origin].Sub(mesh.Pos[m.Plates[k].Origin]).Length()
					c.True(apart >= least, "plates %d and %d start %v apart, not %v", k, i, apart, least)
				}
			}

			// Every plate is one connected piece that holds the cell it grew from.
			reached := make([]bool, len(mesh.Pos))
			for i := range m.Plates {
				origin := m.Plates[i].Origin
				c.Equal(int32(i), m.Plate[origin])
				reached[origin] = true
				for pending := []int32{origin}; len(pending) > 0; {
					cell := pending[len(pending)-1]
					pending = pending[:len(pending)-1]
					for _, neighbor := range mesh.Neighbors(cell) {
						if !reached[neighbor] && m.Plate[neighbor] == int32(i) {
							reached[neighbor] = true
							pending = append(pending, neighbor)
						}
					}
				}
			}
			for cell, ok := range reached {
				if !ok {
					t.Fatalf("cell %d is cut off from the rest of plate %d", cell, m.Plate[cell])
				}
			}

			// A cell is on a boundary exactly when it borders another plate, and the kind agrees with the motion.
			for cell := range int32(len(mesh.Pos)) {
				borders := false
				for _, neighbor := range mesh.Neighbors(cell) {
					borders = borders || m.Plate[neighbor] != m.Plate[cell]
				}
				switch m.Boundary[cell] {
				case boundary.None:
					c.False(borders, "cell %d", cell)
					c.Equal(0.0, m.Closing[cell])
				case boundary.Convergent:
					c.True(borders && m.Closing[cell] > 0, "cell %d", cell)
				case boundary.Divergent:
					c.True(borders && m.Closing[cell] < 0, "cell %d", cell)
				default:
					c.True(borders, "cell %d", cell)
				}
			}

			crust := shareOf(m, func(cell int) bool { return m.Crust[cell] > 0 })
			c.True(math.Abs(crust-tc.crust) < 0.005, "continental crust covers %v", crust)
		})
	}
}

func TestElevation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		ocean float64
	}{
		{name: "defaults", ocean: 0.7},
		{name: "mostly land", ocean: 0.2},
		{name: "mostly ocean", ocean: 0.95},
		{name: "no ocean", ocean: 0},
		{name: "all ocean", ocean: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			s := smallWorld("elevation")
			s.World.OceanFraction = new(tc.ocean)
			m := generateThrough(t, s, "elevation")
			ocean := shareOf(m, func(cell int) bool { return m.Elevation[cell] < 0 })
			c.True(math.Abs(ocean-tc.ocean) < 0.001, "the ocean covers %v", ocean)

			lowest := math.Inf(1)
			highest := math.Inf(-1)
			for _, height := range m.Elevation {
				lowest = min(lowest, height)
				highest = max(highest, height)
			}
			c.True(highest-lowest < 20000, "from %v to %v", lowest, highest)
			if tc.ocean == 0.7 {
				// Plate boundaries must have built mountains well above the continents and trenches well below the
				// ocean floor.
				c.True(highest > 4000 && highest < 9500, "the highest point is %v", highest)
				c.True(lowest < -6000 && lowest > -11000, "the lowest point is %v", lowest)
			}
		})
	}
}

// TestVolcanoFineMesh checks that a volcano keeps its shape on a mesh with many cells across it, falling away gradually
// to nothing rather than ending in a cliff.
func TestVolcanoFineMesh(t *testing.T) {
	const height = 5000.0
	// One cell of a coarse mesh, divided into cells about 14 km apart.
	world := sphere.NewIcosphere(4)
	mesh := world.Refine([]int32{100}, 0, 5)
	m := &Map{Mesh: mesh, Elevation: make([]float64, len(mesh.Pos))}
	rnd := seed.New("volcano").Rand()
	raiseVolcano(m, world.Pos[100], height, &rnd)
	if peak := slices.Max(m.Elevation); peak < 0.9*height {
		t.Fatalf("the peak is %v m high", peak)
	}
	for i, high := range m.Elevation {
		for _, neighbor := range mesh.Neighbors(int32(i)) {
			if low := m.Elevation[neighbor]; high-low > 0.4*height {
				t.Fatalf("cell %d, at %v m, stands beside cell %d, at %v m", i, high, neighbor, low)
			}
		}
	}
}

func TestTemperature(t *testing.T) {
	c := check.New(t)
	s := smallWorld("temperature")
	m := generateThrough(t, s, "temperature")
	mesh := m.Mesh
	latitude := func(cell int) float64 { return math.Asin(mesh.Pos[cell].Z) * 180 / math.Pi }
	average := func(value func(cell int) float64, match func(cell int) bool) float64 {
		return averageOver(t, m, value, match)
	}
	mean := func(cell int) float64 { return m.MeanTemperature[cell] }
	swing := func(cell int) float64 { return m.Temperature[Summer][cell] - m.Temperature[Winter][cell] }
	sea := func(cell int) bool { return m.Elevation[cell] < 0 }

	// The equator is hot and the poles are freezing.
	tropics := average(mean, func(cell int) bool { return sea(cell) && math.Abs(latitude(cell)) < 10 })
	polar := average(mean, func(cell int) bool { return sea(cell) && math.Abs(latitude(cell)) > 75 })
	c.True(tropics > 24 && tropics < 31, "the tropical sea averages %v", tropics)
	c.True(polar < -5, "the polar sea averages %v", polar)

	// Summer is the warm season in the north and the cold one in the south, and the seasons swing further on land.
	northLand := average(swing, func(cell int) bool { return !sea(cell) && latitude(cell) > 35 && latitude(cell) < 65 })
	northSea := average(swing, func(cell int) bool { return sea(cell) && latitude(cell) > 35 && latitude(cell) < 65 })
	southSea := average(swing, func(cell int) bool { return sea(cell) && latitude(cell) < -35 && latitude(cell) > -65 })
	c.True(northSea > 2 && southSea < -2, "the seas swing %v in the north and %v in the south", northSea, southSea)
	c.True(northLand > 1.5*northSea, "the land swings %v and the sea %v", northLand, northSea)

	// High ground is colder than low ground at the same latitude.
	high := average(mean, func(cell int) bool { return m.Elevation[cell] > 2000 && math.Abs(latitude(cell)) < 40 })
	low := average(mean, func(cell int) bool {
		return !sea(cell) && m.Elevation[cell] < 500 && math.Abs(latitude(cell)) < 40
	})
	c.True(high < low-8, "high ground averages %v and low ground %v", high, low)

	for i := range mesh.Pos {
		total := 0.0
		for season := range m.Temperature {
			total += m.Temperature[season][i]
		}
		if math.Abs(total/SeasonCount-m.MeanTemperature[i]) > 1e-9 {
			t.Fatalf("the mean temperature of cell %d is not the average of its seasons", i)
		}
	}

	// A warmer planet is warmer everywhere by the same amount, and a planet with no tilt has no seasons.
	s.World.TempOffsetC = new(5.0)
	s.World.AxialTiltDeg = new(0.0)
	changed := generateThrough(t, s, "temperature")
	for i := range mesh.Pos {
		if changed.Temperature[Winter][i] != changed.Temperature[Summer][i] {
			t.Fatalf("cell %d has seasons without a tilt", i)
		}
	}
	s.World.AxialTiltDeg = nil
	changed = generateThrough(t, s, "temperature")
	for i := range mesh.Pos {
		if math.Abs(changed.MeanTemperature[i]-m.MeanTemperature[i]-5) > 1e-9 {
			t.Fatalf("cell %d is %v warmer", i, changed.MeanTemperature[i]-m.MeanTemperature[i])
		}
	}
}

func TestWinds(t *testing.T) {
	for _, retrograde := range []bool{false, true} {
		c := check.New(t)
		s := smallWorld("winds")
		s.World.Retrograde = new(retrograde)
		m := generateThrough(t, s, "winds")
		mesh := m.Mesh
		// blowing returns the average wind to the east and north over the sea between two latitudes, over the year.
		blowing := func(south, north float64) (eastward, northward float64) {
			var area float64
			for i, p := range mesh.Pos {
				latitude := math.Asin(p.Z) * 180 / math.Pi
				if m.Elevation[i] >= 0 || latitude < south || latitude > north {
					continue
				}
				east, up := sphere.Tangent(p)
				for season := range m.Wind {
					wind := m.Wind[season][i]
					if math.Abs(wind.Dot(p)) > 1e-9 {
						t.Fatalf("the wind over cell %d does not follow the surface", i)
					}
					eastward += wind.Dot(east) * mesh.Area[i]
					northward += wind.Dot(up) * mesh.Area[i]
					area += mesh.Area[i]
				}
			}
			return eastward / area, northward / area
		}
		spin := 1.0
		if retrograde {
			spin = -1
		}
		// The trade winds blow against the spin and toward the equator, and the westerlies with it and toward the poles.
		for _, tc := range []struct {
			name      string
			south     float64
			north     float64
			eastward  float64
			northward float64
		}{
			{name: "northern trades", south: 8, north: 22, eastward: -1, northward: -1},
			{name: "southern trades", south: -22, north: -8, eastward: -1, northward: 1},
			{name: "northern westerlies", south: 38, north: 52, eastward: 1, northward: 1},
			{name: "southern westerlies", south: -52, north: -38, eastward: 1, northward: -1},
		} {
			eastward, northward := blowing(tc.south, tc.north)
			c.True(eastward*tc.eastward*spin > 0.3, "%s blow %v to the east", tc.name, eastward)
			c.True(northward*tc.northward > 0.1, "%s blow %v to the north", tc.name, northward)
		}
	}
}

func TestPrecipitation(t *testing.T) {
	for _, moisture := range []float64{1, 2.5} {
		c := check.New(t)
		s := smallWorld("precipitation")
		s.World.Moisture = new(moisture)
		m := generateThrough(t, s, "precipitation")
		mesh := m.Mesh
		for i, annual := range m.AnnualPrecipitation {
			var sum float64
			for season := range m.Precipitation {
				fall := m.Precipitation[season][i]
				if !(fall >= 0) || math.IsInf(fall, 1) {
					t.Fatalf("cell %d gets %v in season %d", i, fall, season)
				}
				sum += fall
			}
			if math.Abs(sum-annual) > 1e-9*max(annual, 1) {
				t.Fatalf("cell %d gets %v over the seasons but %v over the year", i, sum, annual)
			}
		}
		latitude := func(cell int) float64 { return math.Abs(math.Asin(mesh.Pos[cell].Z)) * 180 / math.Pi }
		annual := func(cell int) float64 { return m.AnnualPrecipitation[cell] }
		sea := func(cell int) bool { return m.Elevation[cell] < 0 }

		// The moisture parameter sets how much falls on the world as a whole.
		world := averageOver(t, m, annual, func(int) bool { return true })
		c.True(math.Abs(world/(1000*moisture)-1) < 1e-9, "the world gets %v", world)

		// It rains most where the trade winds meet, less under the sinking air of the subtropics and least at the poles.
		tropics := averageOver(t, m, annual, func(cell int) bool { return sea(cell) && latitude(cell) < 8 })
		subtropics := averageOver(t, m, annual, func(cell int) bool {
			return sea(cell) && latitude(cell) > 20 && latitude(cell) < 32
		})
		polar := averageOver(t, m, annual, func(cell int) bool { return latitude(cell) > 75 })
		c.True(tropics > 1.5*subtropics, "the tropical sea gets %v and the subtropical sea %v", tropics, subtropics)
		c.True(polar < 0.25*subtropics, "the poles get %v and the subtropical sea %v", polar, subtropics)

		// Air that the wind drives up a slope drops more than air that sinks down one.
		surface := make([]float64, len(mesh.Pos))
		for i, height := range m.Elevation {
			surface[i] = max(height, 0)
		}
		for season := range m.Precipitation {
			climb := func(cell int) float64 {
				east, north := sphere.Tangent(mesh.Pos[cell])
				slopeEast, slopeNorth := mesh.Gradient(surface, int32(cell))
				return m.Wind[season][cell].Dot(east)*slopeEast + m.Wind[season][cell].Dot(north)*slopeNorth
			}
			fall := func(cell int) float64 { return m.Precipitation[season][cell] }
			windward := averageOver(t, m, fall, func(cell int) bool { return climb(cell) > 20000 })
			leeward := averageOver(t, m, fall, func(cell int) bool { return climb(cell) < -20000 })
			c.True(windward > 3*leeward, "in season %d rising air drops %v and sinking air %v", season, windward, leeward)
		}
	}
}

func TestHydrology(t *testing.T) {
	m := generateThrough(t, smallWorld("hydrology"), "hydrology")
	checkDrainage(t, m, riverFlow, false)
	if len(m.Rivers) == 0 {
		t.Error("the world has no rivers")
	}
}

func TestLakes(t *testing.T) {
	// The land is a cone that rises from a southern sea to the north pole, with a deep crater at its top that only the
	// rain that falls into it reaches.
	mesh := sphere.NewIcosphere(4)
	inCrater := func(cell int32) bool { return mesh.Pos[cell].Z > 0.95 }
	crater := 0
	for i := range mesh.Pos {
		if inCrater(int32(i)) {
			crater++
		}
	}
	for _, tc := range []struct {
		name   string
		rain   float64
		lake   int
		outlet bool
	}{
		{name: "wet", rain: 2000, lake: crater, outlet: true},
		{name: "dry", rain: 300, lake: 1},
		{name: "desert", rain: 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			m := &Map{
				Mesh:                mesh,
				Elevation:           make([]float64, len(mesh.Pos)),
				MeanTemperature:     make([]float64, len(mesh.Pos)),
				AnnualPrecipitation: make([]float64, len(mesh.Pos)),
			}
			for season := range m.Temperature {
				m.Temperature[season] = make([]float64, len(mesh.Pos))
			}
			for i, p := range mesh.Pos {
				switch {
				case p.Z < -0.5:
					m.Elevation[i] = -1000
				case inCrater(int32(i)):
					m.Elevation[i] = 500 + 20000*(1-p.Z)
				default:
					m.Elevation[i] = 200 + 2000*(p.Z+0.5)
				}
				m.AnnualPrecipitation[i] = tc.rain
				m.MeanTemperature[i] = seaLevelWarmth - lapsePerMeter*max(m.Elevation[i], 0)
				for season := range m.Temperature {
					m.Temperature[season][i] = m.MeanTemperature[i]
				}
			}
			c.NoError(hydrology(&StageCtx{Context: t.Context(), Map: m}))
			checkDrainage(t, m, riverFlow, false)
			checkWarmth(t, m)
			if tc.lake == 0 {
				c.Equal(0, len(m.Lakes))
				return
			}
			c.Equal(1, len(m.Lakes))
			lake := &m.Lakes[0]
			c.Equal(tc.lake, len(lake.Cells))
			c.True(inCrater(lake.Cells[0]), "the lake is outside the crater")
			c.Equal(tc.outlet, lake.Outlet != None)
			if tc.outlet {
				// The lake fills the crater to its rim, and the river that drains it starts at the outlet.
				c.True(lake.Level > 3000, "the lake stands at %v", lake.Level)
				c.True(slices.ContainsFunc(m.Rivers, func(river River) bool { return river.Cells[0] == lake.Outlet }),
					"no river drains the lake")
			}
		})
	}
}

// TestStreamsMeet checks that the streams of an even slope gather as they go down it, rather than each running to the
// sea beside the next.
func TestStreamsMeet(t *testing.T) {
	// The land is a cone that rises evenly from a southern sea to the north pole.
	m := madeUpWorld(t, 2000, func(p sphere.Vec3) float64 {
		if p.Z < -0.5 {
			return -1000
		}
		return 200 + 2000*(p.Z+0.5)
	})
	checkDrainage(t, m, riverFlow, false)
	// A stream is a cell that drains as much land as four cells have.
	drained := landDrained(m)
	least := 4 * 4 * math.Pi / float64(len(drained))
	stream := func(cell int32) bool { return m.Elevation[cell] >= 0 && drained[cell] >= least }
	streams, apart := 0, 0
	for i := range int32(len(drained)) {
		if !stream(i) {
			continue
		}
		streams++
		for _, beside := range m.Mesh.Neighbors(i) {
			if beside > i && stream(beside) && m.Downhill[i] != beside && m.Downhill[beside] != i &&
				m.Downhill[i] != m.Downhill[beside] {
				apart++
			}
		}
	}
	if 2*apart > streams {
		t.Errorf("%d pairs of the slope's %d stream cells lie side by side without meeting", apart, streams)
	}
}

// TestRiversRunSomewhere checks that a cell no water leaves ends the river that runs into it, but is not a river by
// itself when only lesser streams do.
func TestRiversRunSomewhere(t *testing.T) {
	c := check.New(t)
	// Two streams too small to be rivers meet in cell 2, and a river runs from cell 3 to cell 4.
	m := &Map{
		Elevation: []float64{20, 20, 10, 20, 10},
		Lake:      []int32{None, None, None, None, None},
		Downhill:  []int32{2, 2, None, 4, None},
		Flow:      []float64{3, 3, 6, 7, 8},
	}
	rivers := traceRivers(m, func(cell int32) bool { return m.Flow[cell] > 5 }, nil)
	c.Equal([]River{{Cells: []int32{3, 4}, Flow: 8, Into: None, Parent: None}}, rivers)
}

func TestBiomes(t *testing.T) {
	type place struct {
		name string
		// height is the elevation, in meters, and rain the precipitation over the year, in millimeters.
		height float64
		rain   float64
		// winter and summer are the temperatures of the coldest and warmest seasons, with the other two halfway between.
		winter float64
		summer float64
		lake   bool
		// level says the ground does not slope down to the next cell.
		level bool
		want  biome.Biome
	}
	places := []place{
		{name: "warm sea", height: -200, rain: 1000, winter: 18, summer: 24, want: biome.Ocean},
		{name: "frozen sea", height: -200, rain: 200, winter: -30, summer: -2, want: biome.SeaIce},
		{name: "lake", height: 300, rain: 800, winter: 2, summer: 20, lake: true, want: biome.Lake},
		{name: "ice cap", height: 2000, rain: 300, winter: -40, summer: -5, want: biome.Ice},
		{name: "arctic plain", height: 100, rain: 300, winter: -30, summer: 6, want: biome.Tundra},
		{name: "high plateau", height: 4500, rain: 600, winter: -12, summer: 6, want: biome.Alpine},
		{name: "northern forest", height: 200, rain: 500, winter: -20, summer: 16, want: biome.Taiga},
		{name: "mild and damp", height: 200, rain: 800, winter: 3, summer: 19, want: biome.TemperateForest},
		{name: "mild and drenched", height: 200, rain: 3000, winter: 4, summer: 16, want: biome.TemperateRainforest},
		{name: "steppe", height: 500, rain: 350, winter: -5, summer: 22, want: biome.Grassland},
		{name: "scrub", height: 300, rain: 300, winter: 10, summer: 26, want: biome.Shrubland},
		{name: "cold and parched", height: 1200, rain: 60, winter: -8, summer: 22, want: biome.ColdDesert},
		{name: "hot and parched", height: 300, rain: 40, winter: 14, summer: 34, want: biome.Desert},
		{name: "hot with a dry season", height: 300, rain: 800, winter: 22, summer: 29, want: biome.Savanna},
		{name: "hot and damp", height: 300, rain: 1500, winter: 23, summer: 28, want: biome.TropicalSeasonalForest},
		{name: "hot and drenched", height: 100, rain: 2600, winter: 25, summer: 27, want: biome.TropicalRainforest},
		{name: "level and damp", height: 50, rain: 800, winter: 3, summer: 19, level: true, want: biome.Wetland},
		{name: "level and parched", height: 300, rain: 40, winter: 14, summer: 34, level: true, want: biome.Desert},
		{name: "level and arctic", height: 100, rain: 300, winter: -30, summer: 6, level: true, want: biome.Tundra},
	}
	mesh := sphere.NewIcosphere(1)
	count := len(mesh.Pos)
	if count < 2*len(places) {
		t.Fatalf("the mesh has %d cells for %d places", count, len(places))
	}
	m := &Map{
		Mesh:                mesh,
		Elevation:           make([]float64, count),
		MeanTemperature:     make([]float64, count),
		AnnualPrecipitation: make([]float64, count),
		Downhill:            make([]int32, count),
		Lake:                make([]int32, count),
	}
	for season := range m.Temperature {
		m.Temperature[season] = make([]float64, count)
	}
	// The cells left over are sea, apart from those that the water of the level places runs to.
	for i := range count {
		m.Elevation[i] = -1000
		m.Downhill[i] = None
		m.Lake[i] = None
	}
	for i := range places {
		p := &places[i]
		m.Elevation[i] = p.height
		m.AnnualPrecipitation[i] = p.rain
		m.Temperature[Winter][i] = p.winter
		m.Temperature[Summer][i] = p.summer
		m.Temperature[Spring][i] = (p.winter + p.summer) / 2
		m.Temperature[Autumn][i] = (p.winter + p.summer) / 2
		m.MeanTemperature[i] = (p.winter + p.summer) / 2
		if p.lake {
			m.Lake[i] = 0
		}
		if p.level {
			down := count - 1 - i
			m.Downhill[i] = int32(down)
			m.Elevation[down] = p.height
		}
	}
	if err := biomes(&StageCtx{Context: t.Context(), Map: m}); err != nil {
		t.Fatal(err)
	}
	for i := range places {
		if m.Biome[i] != places[i].want {
			t.Errorf("%s is %v, not %v", places[i].name, m.Biome[i], places[i].want)
		}
	}
}

// TestHighestFirst checks that the cells whose values are the same come in rising order, a zero of either sign among
// them, whichever digits of their values differ.
func TestHighestFirst(t *testing.T) {
	c := check.New(t)
	rnd := seed.New("order").Rand()
	values := []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1), 0, -1e-300, 1e-300, math.Copysign(0, -1)}
	for len(values) < 5000 {
		// A few values many times over, and as many that differ only in their last digits.
		values = append(values, float64(rnd.Intn(40)-20)/8, 1e6+float64(rnd.Intn(1000))*1e-9, -rnd.Float64())
	}
	want := make([]int32, len(values))
	for i := range want {
		want[i] = int32(i)
	}
	slices.SortStableFunc(want, func(a, b int32) int {
		switch {
		case values[a] > values[b]:
			return -1
		case values[a] < values[b]:
			return 1
		default:
			return 0
		}
	})
	c.Equal(want, highestFirst(values))
	c.Equal([]int32{}, highestFirst(nil))
}

func TestPartition(t *testing.T) {
	c := check.New(t)
	// Every cell of the land is in one continent, and no cell of the sea is in any.
	inOne := func(m *Map) {
		holders := make([]int, len(m.Mesh.Pos))
		for i := range m.Continents {
			continent := &m.Continents[i]
			c.Equal("c"+strconv.Itoa(i+1), continent.ID)
			var area float64
			for _, cell := range continent.Cells {
				holders[cell]++
				area += m.Mesh.Area[cell]
				if m.Continent[cell] != int32(i) {
					t.Fatalf("cell %d of continent %d is marked as in %d", cell, i, m.Continent[cell])
				}
			}
			c.True(math.Abs(area-continent.Area) < 1e-9, "continent %d has area %v, not %v", i, area, continent.Area)
		}
		for i, height := range m.Elevation {
			want := 1
			if height < 0 {
				want = 0
				c.Equal(int32(None), m.Continent[i])
			}
			if holders[i] != want {
				t.Fatalf("cell %d is in %d continents", i, holders[i])
			}
		}
	}
	inOne(generateThrough(t, smallWorld("partition"), "partition"))

	// A large land around the north pole, a smaller one around the south pole, and an island off each.
	mesh := sphere.NewIcosphere(4)
	m := &Map{Mesh: mesh, Elevation: make([]float64, len(mesh.Pos))}
	northern := mesh.Nearest(sphere.FromLatLon(40, 0), 0)
	southern := mesh.Nearest(sphere.FromLatLon(-45, 90), 0)
	for i, p := range mesh.Pos {
		m.Elevation[i] = -1000
		if p.Z > 0.8 || p.Z < -0.9 || int32(i) == northern || int32(i) == southern {
			m.Elevation[i] = 100
		}
	}
	c.NoError(partition(&StageCtx{Context: t.Context(), Map: m}))
	inOne(m)
	c.Equal(2, len(m.Continents))
	c.Equal(int32(0), m.Continent[mesh.Nearest(sphere.Vec3{Z: 1}, 0)])
	c.Equal(int32(1), m.Continent[mesh.Nearest(sphere.Vec3{Z: -1}, 0)])
	c.Equal(int32(0), m.Continent[northern])
	c.Equal(int32(1), m.Continent[southern])

	// A continent's center and radius take in its mainland and not its islands.
	north := &m.Continents[0]
	c.True(north.Center.AngleTo(sphere.Vec3{Z: 1}) < 1e-6, "the northern continent is centered on %v", north.Center)
	reach := math.Acos(0.8)
	c.True(north.Radius > reach-0.05 && north.Radius <= reach, "the northern continent has a radius of %v", north.Radius)

	// Each island has a cap of its own, and the continent's extent holds them and the mainland in little more room
	// than they need.
	if len(north.Islands) != 1 {
		t.Fatalf("the northern continent has %d islands", len(north.Islands))
	}
	island := north.Islands[0]
	c.True(island.Center.AngleTo(mesh.Pos[northern]) < 1e-9, "the island is centered on %v", island.Center)
	c.True(math.Abs(island.Radius-math.Sqrt(mesh.Area[northern]/math.Pi)) < 1e-9, "the island has a radius of %v",
		island.Radius)
	for _, cell := range north.Cells {
		if north.Extent.Center.AngleTo(mesh.Pos[cell]) > north.Extent.Radius+1e-9 {
			t.Fatalf("cell %d of the northern continent lies outside its extent", cell)
		}
	}
	across := north.Radius + north.Center.AngleTo(mesh.Pos[northern])
	c.True(north.Extent.Radius < 1.01*across/2, "the northern continent's extent has a radius of %v to hold what is %v across",
		north.Extent.Radius, across)
}

func TestNames(t *testing.T) {
	c := check.New(t)
	s := smallWorld("hydrology")
	m := generateThrough(t, s, "names")
	c.True(m.Name != "", "the world has no name")
	c.True(len(m.Continents) > 1, "the world has %d continents", len(m.Continents))
	c.True(len(m.Rivers) > 0 && len(m.Lakes) > 0, "the world has %d rivers and %d lakes", len(m.Rivers), len(m.Lakes))
	// names returns the names of a continent and of the lakes and rivers on it, in a fixed order.
	names := func(m *Map, continent int32) []string {
		all := []string{m.Continents[continent].Name}
		for i := range m.Lakes {
			if m.Continent[m.Lakes[i].Cells[0]] == continent {
				all = append(all, m.Lakes[i].Name)
			}
		}
		for i := range m.Rivers {
			if m.Continent[m.Rivers[i].Cells[0]] == continent {
				all = append(all, m.Rivers[i].Name)
			}
		}
		return all
	}
	// Nothing goes unnamed, and no name is used twice on one continent.
	for i := range m.Continents {
		seen := make(map[string]bool)
		for _, name := range names(m, int32(i)) {
			c.True(name != "" && !seen[name], "continent %d has the name %q twice or not at all", i, name)
			seen[name] = true
		}
	}

	// A name given in the spec replaces the generated one, and leaves every other name as it was.
	s.SetNode("c1", spec.Node{Name: "Ardenmark"})
	renamed := generateThrough(t, s, "names")
	c.Equal("Ardenmark", renamed.Continents[0].Name)
	c.Equal(names(m, 0)[1:], names(renamed, 0)[1:])
	c.Equal(names(m, 1), names(renamed, 1))

	// Generating a continent afresh renames it and everything on it, and nothing on any other continent.
	s.SetNode("c1", spec.Node{Reroll: 1})
	rerolled := generateThrough(t, s, "names")
	c.NotEqual(m.Continents[0].Name, rerolled.Continents[0].Name)
	c.NotEqual(names(m, 0), names(rerolled, 0))
	c.Equal(names(m, 1), names(rerolled, 1))
	c.Equal(m.Name, rerolled.Name)
}

// cancelAfter is a context that is canceled once it has been asked this many times whether it is.
type cancelAfter struct {
	context.Context
	asked int
	after int
}

func (c *cancelAfter) Err() error {
	c.asked++
	if c.asked > c.after {
		return context.Canceled
	}
	return nil
}

// TestCancellationDuringLongWork checks that the stages with the longest loops can be canceled in the middle of one,
// not only once it is done.
func TestCancellationDuringLongWork(t *testing.T) {
	for _, tc := range []struct {
		stage string
		path  spec.Path
		// done is the progress that the stage reports once the loop is done.
		done float64
	}{
		{stage: "precipitation", path: spec.WorldPath, done: 1.0 / SeasonCount},
		{stage: "regions", path: "c1", done: seatsDone},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			c := check.New(t)
			var err error
			var progress float64
			cut := maps.Clone(pipelines)
			stages := slices.Clone(pipelines[tc.path.Level()])
			i := slices.IndexFunc(stages, func(one Stage) bool { return one.Name == tc.stage })
			run := stages[i].Run
			stages[i].Run = func(ctx *StageCtx) error {
				canceled := *ctx
				canceled.Context = &cancelAfter{Context: ctx.Context, after: 3}
				canceled.report = func(fraction float64) { progress = fraction }
				err = run(&canceled)
				return nil
			}
			cut[tc.path.Level()] = stages[:i+1]
			_, nodeErr := newAtlas(smallWorld("hydrology"), cut).Node(t.Context(), tc.path, nil)
			c.NoError(nodeErr)
			c.True(isCancellation(err), "the stage returned %v", err)
			c.True(progress < tc.done, "the stage went on until %v of it was done", progress)
		})
	}
}
