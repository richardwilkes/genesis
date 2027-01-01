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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestMapReadout(t *testing.T) {
	mesh := sphere.NewIcosphere(3)
	at := func(lat, lon float64) int32 { return mesh.Nearest(sphere.FromLatLon(lat, lon), 0) }
	count := len(mesh.Pos)
	m := &gen.Map{
		Mesh:                mesh,
		Elevation:           make([]float64, count),
		MeanTemperature:     make([]float64, count),
		AnnualPrecipitation: make([]float64, count),
		Biome:               make([]biome.Biome, count),
		Lake:                make([]int32, count),
		Continent:           make([]int32, count),
		Lakes:               []gen.Lake{{Name: "Mere", Level: 310}},
		Continents:          []gen.Continent{{ID: "c1", Name: "Terra"}},
	}
	// The northern hemisphere is land and the southern sea.
	for i, p := range mesh.Pos {
		m.MeanTemperature[i] = 12.34
		m.AnnualPrecipitation[i] = 1234.4
		m.Lake[i] = gen.None
		if p.Z > 0 {
			m.Elevation[i] = 250
			m.Biome[i] = biome.Grassland
		} else {
			m.Elevation[i] = -4000
			m.Biome[i] = biome.Ocean
			m.Continent[i] = gen.None
		}
	}
	lake := at(50, 60)
	m.Lake[lake] = 0
	m.Biome[lake] = biome.Lake
	confluence := at(50, -60)
	mouth := at(-20, -60)
	m.Rivers = []gen.River{
		{Name: "Great", Cells: []int32{confluence, mouth}, Flow: 500, Into: gen.None},
		{Name: "Small", Cells: []int32{at(70, -60), confluence}, Flow: 50},
	}
	// The place on the way from a cell of the land to one of the sea that is a fifth of the way there.
	north := at(8, 20)
	south := north
	for _, neighbor := range mesh.Neighbors(north) {
		if mesh.Pos[neighbor].Z < mesh.Pos[south].Z {
			south = neighbor
		}
	}
	offshore := mesh.Pos[north].Scale(0.8).Add(mesh.Pos[south].Scale(0.2)).Normalize()

	const climate = "  •  12.3 °C  •  Rainfall 1,234 mm/year  •  "
	r := newMapReadout(render.NewScene(m), nil)
	for _, tc := range []struct {
		name  string
		units units.System
		at    sphere.Vec3
		want  string
	}{
		{name: "land", at: sphere.Vec3{Z: 1}, want: "Elevation 250 m" + climate + "Grassland  •  Terra"},
		{
			name:  "land in US customary units",
			units: units.USCustomary,
			at:    sphere.Vec3{Z: 1},
			want:  "Elevation 820 ft  •  54.2 °F  •  Rainfall 48.60 in/year  •  Grassland  •  Terra",
		},
		{name: "sea", at: sphere.Vec3{Z: -1}, want: "Elevation -4,000 m" + climate + "Ocean"},
		{name: "lake", at: mesh.Pos[lake], want: "Elevation 310 m" + climate + "Lake  •  Mere  •  Terra"},
		{
			name: "larger river where two meet",
			at:   mesh.Pos[confluence],
			want: "Elevation 250 m" + climate + "Grassland  •  Great (river)  •  Terra",
		},
		{name: "sea at a river's mouth", at: mesh.Pos[mouth], want: "Elevation -4,000 m" + climate + "Ocean"},
		{name: "offshore within a cell of the land", at: offshore, want: "Elevation -600 m" + climate + "Ocean"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			r.units = tc.units
			c.Equal(latLonText(tc.at)+"  •  "+tc.want, r.text(tc.at, 0))
			// The land is that of the continent that the readout names.
			path, ok := r.landAt(tc.at)
			c.Equal(strings.HasSuffix(tc.want, "Terra"), ok)
			if ok {
				c.Equal(spec.Path("c1"), path)
			}
		})
	}
}

func TestLatLonText(t *testing.T) {
	c := check.New(t)
	c.Equal("12.5° N, 45.3° E", latLonText(sphere.FromLatLon(12.5, 45.3)))
	c.Equal("12.5° S, 45.3° W", latLonText(sphere.FromLatLon(-12.5, -45.3)))
}

// unevenWidth stands in for the width of a text when drawn. No two digits are of the same width, and nor are all of the
// letters, as is so of many fonts.
func unevenWidth(text string) float32 {
	var width float32
	for _, c := range text {
		switch {
		case c >= '0' && c <= '9':
			width += 0.96 + 0.01*float32(c-'0')
		case strings.ContainsRune("il ", c):
			width += 0.5
		case strings.ContainsRune("mwW", c):
			width += 1.5
		default:
			width++
		}
	}
	return width
}

// TestLongestReadoutNeedsTheMostLines pins that no point of a map is described by a line that needs more lines than
// the one the row below the map is sized for, however wide the row is, and that the same goes for a map that is shown
// along with another.
func TestLongestReadoutNeedsTheMostLines(t *testing.T) {
	c := check.New(t)
	s := spec.New("longest line", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	continent, err := gen.NewAtlas(s).Node(t.Context(), "c1", nil)
	c.NoError(err)
	world := continent.Parent
	c.True(len(world.Rivers) > 1 && len(world.Lakes) > 0 && len(world.Continents) > 1 && len(continent.Regions) > 1 &&
		len(continent.Cities) > 1, "the world lacks what there is to name")
	for _, maps := range [][]*gen.Map{{world}, {world, continent}} {
		m := maps[len(maps)-1]
		r := newMapReadout(render.NewScene(maps[0], maps[1:]...), nil)
		longest := r.longest(unevenWidth)
		most := strings.Split(longest, readoutSeparator)
		var limits []float32
		var room []int
		for limit := float32(10); limit < 1.2*unevenWidth(longest); limit += 2.5 {
			limits = append(limits, limit)
			room = append(room, len(wrapParts(longest, limit, unevenWidth)))
		}
		// A continent's map has too many cells to try them all, so it is the cities, which have the most to say, and a
		// share of the rest.
		points := make([]sphere.Vec3, 0, len(m.Cities)+len(m.Mesh.Pos))
		for i := range m.Cities {
			points = append(points, m.Mesh.Pos[m.Cities[i].Cell])
		}
		for i := 0; i < len(m.Mesh.Pos); i += 1 + len(m.Mesh.Pos)/3000 {
			points = append(points, m.Mesh.Pos[i])
		}
		for _, p := range points {
			text := r.text(p, 0.01)
			// Each part other than the names, which there are not always the same number of, has a counterpart.
			for i, part := range strings.Split(text, readoutSeparator)[:5] {
				if unevenWidth(part) > unevenWidth(most[i]) {
					t.Fatalf("%q is wider than %q", part, most[i])
				}
			}
			for i, limit := range limits {
				if len(wrapParts(text, limit, unevenWidth)) > room[i] {
					t.Fatalf("at a width of %v, %q needs more than the %d lines of %q", limit, text, room[i], longest)
				}
			}
		}
	}
}

// TestMapReadoutOfContinent pins what the line that describes a point of a continent's map names beyond what one of
// the world's does, and that it gives a cell the biome that the overview of its region has for it.
func TestMapReadoutOfContinent(t *testing.T) {
	c := check.New(t)
	s := spec.New("readout", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	m, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	world := m.Parent
	mesh := m.Mesh
	r := newMapReadout(render.NewScene(world, m), nil)
	parts := func(p sphere.Vec3, reach float64) []string {
		return strings.Split(r.text(p, reach), readoutSeparator)[5:]
	}

	// A city is named from as far away as asked for, along with its region and the continent.
	city := &m.Cities[0]
	region := m.Regions[city.Region].Name
	at := mesh.Pos[city.Cell]
	near := mesh.Pos[mesh.Neighbors(city.Cell)[0]]
	for _, neighbor := range mesh.Neighbors(city.Cell) {
		if m.Region[neighbor] == city.Region && m.Lake[neighbor] == gen.None {
			near = mesh.Pos[neighbor]
		}
	}
	cityText := placeText(&render.Place{Name: city.Name, People: city.Population, Kind: settlement.City})
	named := []string{cityText, region, m.Name}
	c.Equal(named, parts(at, 0)[len(parts(at, 0))-3:])
	c.Equal(named, parts(near, 1.01*near.AngleTo(at))[len(parts(near, 1.01*near.AngleTo(at)))-3:])
	c.False(slices.Contains(parts(near, 0.99*near.AngleTo(at)), cityText))

	// The land is that of the region that the readout names, and the sea is no land.
	path, ok := r.landAt(at)
	c.True(ok)
	c.Equal(m.Path.Child(m.Regions[city.Region].ID), path)
	_, ok = r.landAt(mesh.Pos[slices.Index(m.Elevation, slices.Min(m.Elevation))])
	c.False(ok)

	// What the map shows of another continent is named as the world's map has it.
	foreign := 0
	for i := range m.Rivers {
		river := &m.Rivers[i]
		if river.Name != "" || river.Parent == gen.None {
			continue
		}
		foreign++
		source := river.Cells[0]
		other := world.Continents[world.Continent[world.Rivers[river.Parent].Cells[0]]].Name
		c.NotEqual(m.Name, other)
		c.Equal([]string{riverText(world.Rivers[river.Parent].Name), other}, parts(mesh.Pos[source], 0))
	}
	c.True(foreign > 0, "the map shows no river of another continent that the world's map has")

	// A cell that the map of its region has another biome for is described by that one, given the region's overview.
	var o *gen.Overview
	for i := range m.Regions {
		o, err = atlas.Overview(t.Context(), m.Path.Child(m.Regions[i].ID), nil)
		c.NoError(err)
		if len(o.Biomes) != 0 {
			break
		}
	}
	if len(o.Biomes) == 0 {
		t.Fatal("the map of every region has the biomes of the continent's")
	}
	cover := o.Biomes[0]
	covered := func(r *mapReadout) string {
		return strings.Split(r.text(mesh.Pos[cover.Cell], 0), readoutSeparator)[4]
	}
	c.Equal(m.Biome[cover.Cell].String(), covered(r))
	c.Equal(cover.Biome.String(), covered(newMapReadout(render.NewSceneOver([]*gen.Overview{o}, world, m), nil)))
}

// TestMapReadoutHolder pins which node is taken to hold all of the land that a view shows: the region if it is all one
// region's, the continent if it is that of more than one of its regions, and the world if it is that of more than one
// continent or there is none.
func TestMapReadoutHolder(t *testing.T) {
	c := check.New(t)
	s := spec.New("readout", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), "c1", nil)
	c.NoError(err)
	world := m.Parent
	mesh := m.Mesh
	r := newMapReadout(render.NewScene(world, m), nil)
	// regions returns how many regions have the cells within two steps of a cell, or 0 if any of those is not the land
	// of a region.
	regions := func(cell int32) int {
		found := map[int32]bool{}
		for _, near := range mesh.Neighbors(cell) {
			for _, one := range append(mesh.Neighbors(near), near) {
				if m.Region[one] == gen.None || m.Elevation[one] < 0 {
					return 0
				}
				found[m.Region[one]] = true
			}
		}
		return len(found)
	}
	inner, edge := gen.None, gen.None
	for cell := range mesh.Pos {
		switch count := regions(int32(cell)); {
		case count == 1 && inner == gen.None:
			inner = cell
		case count > 1 && edge == gen.None && slices.ContainsFunc(mesh.Neighbors(int32(cell)), func(near int32) bool {
			return m.Region[near] != m.Region[cell]
		}):
			edge = cell
		}
	}
	if inner == gen.None || edge == gen.None {
		t.Fatal("the continent has no cell well within a region, or none beside another region")
	}
	// view returns a view of the land around a point, which is as many cells of the continent's map across as given.
	view := func(p sphere.Vec3, cells float64) *render.View {
		const size = 240
		lat, lon := p.LatLon()
		shown := render.Flat(lon*math.Pi/180, lat*math.Pi/180, size/(cells*sphere.Spacing(mesh.Level)), size, size)
		return &shown
	}
	c.Equal(m.Path.Child(m.Regions[m.Region[inner]].ID), r.holder(view(mesh.Pos[inner], 0.5)))
	c.Equal(m.Path, r.holder(view(mesh.Pos[edge], 2)))
	c.Equal(spec.WorldPath, r.holder(view(world.Mesh.Pos[slices.Index(world.Elevation, slices.Min(world.Elevation))], 0.5)))
	c.True(len(world.Continents) > 1)
	whole := render.Flat(0, 0, 512/(2*math.Pi), 512, 256)
	c.Equal(spec.WorldPath, r.holder(&whole))
}

// TestMapReadoutOfRegion pins that the line that describes a point of a region's map names the town or village there,
// and the region and the continent that its continent's map has the point in, and that a town or a village may be
// added only to a region whose map is shown. What is drawn from the map of another continent is named as that map has
// it, and a river across a coarse map of the region as the continent's map has it.
func TestMapReadoutOfRegion(t *testing.T) {
	c := check.New(t)
	s := spec.New("readout", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	// The region is the first that has the land of another beside it.
	own := gen.None
	for cell, region := range continent.Region {
		if region != gen.None && slices.ContainsFunc(continent.Mesh.Neighbors(int32(cell)), func(other int32) bool {
			return continent.Region[other] != gen.None && continent.Region[other] != region
		}) && (own == gen.None || int(region) < own) {
			own = int(region)
		}
	}
	if own == gen.None {
		t.Fatal("no region has the land of another beside it")
	}
	m, err := atlas.Node(t.Context(), continent.Path.Child(continent.Regions[own].ID), nil)
	c.NoError(err)
	c.True(m.Parent == continent)
	mesh := m.Mesh
	world := continent.Parent
	r := newMapReadout(render.NewScene(world, continent, m), nil)
	// names returns the last parts of the line for a point, which are the names.
	names := func(p sphere.Vec3, count int) []string {
		parts := strings.Split(r.text(p, 0), readoutSeparator)
		return parts[max(len(parts)-count, 5):]
	}
	village := &m.Settlements[len(m.Settlements)-1]
	c.Equal(settlement.Village, village.Kind)
	c.Equal([]string{
		placeText(&render.Place{Name: village.Name, People: village.Population, Kind: settlement.Village}),
		continent.Regions[own].Name,
		continent.Name,
	}, names(mesh.Pos[village.Cell], 3))

	// The land around the region is named as that of the regions it is part of.
	var beyond int
	for cell, region := range continent.Region {
		at := mesh.Carried(int32(cell))
		if region == gen.None || int(region) == own || at == sphere.NoVertex || !mesh.Complete(at) ||
			m.Elevation[at] < 0 || m.Lake[at] != gen.None {
			continue
		}
		beyond++
		c.Equal([]string{continent.Regions[region].Name, continent.Name}, names(mesh.Pos[at], 2))
		// The scene has no map that would show a town or a village there.
		path, kinds, ok := r.addable(mesh.Pos[at])
		c.True(ok)
		c.Equal(continent.Path.Child(continent.Regions[region].ID), path)
		c.Equal([]settlement.Kind{settlement.City}, kinds)
	}
	c.True(beyond > 0, "the map shows no land of another region")

	// A village of another region whose map is in the scene is named, as is the region, and any kind of settlement may
	// be added there.
	other := slices.IndexFunc(continent.Regions, func(region gen.Region) bool {
		return region.ID != continent.Regions[own].ID && len(region.Cities) != 0
	})
	if other < 0 {
		t.Fatal("no other region has a city")
	}
	beside, err := atlas.Node(t.Context(), continent.Path.Child(continent.Regions[other].ID), nil)
	c.NoError(err)
	second, err := atlas.Node(t.Context(), "c2", nil)
	c.NoError(err)
	r = newMapReadout(render.NewScene(world, beside, second), nil)
	village = &beside.Settlements[len(beside.Settlements)-1]
	c.Equal(settlement.Village, village.Kind)
	c.Equal([]string{
		placeText(&render.Place{Name: village.Name, People: village.Population, Kind: settlement.Village}),
		continent.Regions[other].Name,
		continent.Name,
	}, names(beside.Mesh.Pos[village.Cell], 3))
	path, kinds, ok := r.addable(beside.Mesh.Pos[village.Cell])
	c.True(ok)
	c.Equal(beside.Path, path)
	c.Equal(settlement.Kinds, kinds)

	// What is drawn from the map of another continent is named as that map has it, and only a city may be added there.
	city := &second.Cities[0]
	c.Equal([]string{
		placeText(&render.Place{Name: city.Name, People: city.Population, Kind: settlement.City}),
		second.Regions[city.Region].Name,
		second.Name,
	}, names(second.Mesh.Pos[city.Cell], 3))
	path, kinds, ok = r.addable(second.Mesh.Pos[city.Cell])
	c.True(ok)
	c.Equal(second.Path.Child(second.Regions[city.Region].ID), path)
	c.Equal([]settlement.Kind{settlement.City}, kinds)

	// A coarse map of the region has neither its rivers nor its places: a river is named as the continent's map has it,
	// and only a city may be added.
	levels := gen.CoarseLevels(&continent.Params)
	coarse, err := atlas.Coarse(t.Context(), m.Path, levels[len(levels)-1], nil)
	c.NoError(err)
	r = newMapReadout(render.NewScene(world, continent, coarse), nil)
	// The rivers are in order of size, so the first to have such a cell is the largest that runs through it.
	var name string
	var where sphere.Vec3
	for i := range continent.Rivers {
		river := &continent.Rivers[i]
		at := slices.IndexFunc(river.Cells, func(cell int32) bool {
			carried := coarse.Mesh.Carried(cell)
			return int(continent.Region[cell]) == own && carried != sphere.NoVertex && coarse.Elevation[carried] >= 0 &&
				coarse.Lake[carried] == gen.None
		})
		if name = riverName(continent, river); name != "" && at >= 0 {
			where = continent.Mesh.Pos[river.Cells[at]]
			break
		}
	}
	if name == "" {
		t.Fatal("no river that has a name runs through the land of the region")
	}
	c.True(slices.Contains(names(where, 4), riverText(name)), "%q is not named where the coarse map is drawn", name)
	path, kinds, ok = r.addable(where)
	c.True(ok)
	c.Equal(m.Path, path)
	c.Equal([]settlement.Kind{settlement.City}, kinds)
}

func TestWrapParts(t *testing.T) {
	width := func(text string) float32 { return float32(len(text)) }
	const sep = readoutSeparator
	for _, tc := range []struct {
		name  string
		line  string
		limit float32
		want  []string
	}{
		{name: "nothing", limit: 10, want: []string{""}},
		{name: "all of it fits", line: "ab" + sep + "cd", limit: float32(len("ab" + sep + "cd")), want: []string{"ab" + sep + "cd"}},
		{name: "one too wide", line: "ab" + sep + "cd", limit: float32(len("ab"+sep+"cd")) - 1, want: []string{"ab", "cd"}},
		{
			name:  "breaks only where it has to",
			line:  "ab" + sep + "cd" + sep + "efghijklmno" + sep + "p",
			limit: float32(len("efghijklmno" + sep + "p")),
			want:  []string{"ab" + sep + "cd", "efghijklmno" + sep + "p"},
		},
		{
			name:  "a part wider than the limit",
			line:  "ab" + sep + "cdefghijklmno" + sep + "p",
			limit: 9,
			want:  []string{"ab", "cdefghijklmno", "p"},
		},
		{name: "words are kept together", line: "ab cd ef", limit: 3, want: []string{"ab cd ef"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check.New(t).Equal(tc.want, wrapParts(tc.line, tc.limit, width))
		})
	}
}
