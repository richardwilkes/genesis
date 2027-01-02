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
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// below holds the nodes that the stages shared by every map with a parent are tested on: a continent and a region.
var below = []spec.Path{"c1", "c1/r1"}

// given returns the cells that the parent's map gives the node that a map is of.
func given(t *testing.T, m *Map) []int32 {
	t.Helper()
	if m.Path.Level() == level.Continent {
		i := slices.IndexFunc(m.Parent.Continents, func(one Continent) bool { return one.ID == m.Path.ID() })
		return m.Parent.Continents[i].Cells
	}
	i := slices.IndexFunc(m.Parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() })
	return m.Parent.Regions[i].Cells
}

func TestRefine(t *testing.T) {
	for _, path := range below {
		t.Run(string(path), func(t *testing.T) {
			c := check.New(t)
			s := smallWorld("refine")
			m := generateNodeThrough(t, s, path, "refine")
			parent := m.Parent
			mesh := m.Mesh
			c.Equal(parent.Mesh.Level+spec.DefaultContinentMeshLevel-spec.DefaultWorldMeshLevel, mesh.Level)

			// All of the node is in the map, and whole.
			for _, cell := range given(t, m) {
				if i := mesh.Carried(cell); i == sphere.NoVertex || !mesh.Complete(i) {
					t.Fatalf("cell %d of the node is not whole in its map", cell)
				}
			}

			// The parent's cells keep their heights, and the cells between them are not simply level with them.
			sameAtCarried := func(other *Map) {
				for i, source := range other.Mesh.Source {
					if other.Elevation[i] != parent.Elevation[source] {
						t.Fatalf("cell %d has a height of %v, where the parent has %v", i, other.Elevation[i],
							parent.Elevation[source])
					}
				}
			}
			sameAtCarried(m)

			checkSea(t, m)

			// Where none of the parent's cells around a cell is within the halo's last ring, the detail has faded out:
			// the height is what the parent's heights alone give, unless the cell is in a hollow by the sea that was
			// raised to sea level.
			lineage := mesh.Lineage()
			plain := newDescent(parent.Mesh, mesh, lineage).bring(whole(parent.Elevation))[0]
			ring := rings(parent.Mesh, given(t, m), patchHalo)
			faded := 0
			for i := len(mesh.Source); i < len(mesh.Pos); i++ {
				if slices.ContainsFunc(lineage.Corners[i][:], func(corner int32) bool {
					return corner != sphere.NoVertex && ring[mesh.Source[corner]] >= 0 &&
						ring[mesh.Source[corner]] < patchHalo
				}) {
					continue
				}
				faded++
				if m.Elevation[i] != plain[i] && (m.Elevation[i] != 0 || plain[i] >= 0) {
					t.Fatalf("cell %d has a height of %v at the edge, where the parent's heights give %v", i,
						m.Elevation[i], plain[i])
				}
			}
			c.True(faded > 0, "the detail has faded out at no cell")

			// Generating the node afresh changes the detail and nothing of its parent.
			s.SetNode(path, spec.Node{Reroll: 1})
			rerolled := generateNodeThrough(t, s, path, "refine")
			c.Equal(parent.Elevation, rerolled.Parent.Elevation)
			sameAtCarried(rerolled)
			c.NotEqual(m.Elevation, rerolled.Elevation)

			_, err := NewAtlas(s).Node(t.Context(), path+"99", nil)
			c.HasError(err)
		})
	}
}

// checkSea fails the test unless whatever is below sea level is joined to the sea the parent has, or to the sea beyond
// the map.
func checkSea(t *testing.T, m *Map) {
	t.Helper()
	mesh := m.Mesh
	sea := make([]bool, len(mesh.Pos))
	var pending []int32
	for i := range int32(len(mesh.Pos)) {
		if m.Elevation[i] < 0 && (int(i) < len(mesh.Source) || !mesh.Complete(i)) {
			sea[i] = true
			pending = append(pending, i)
		}
	}
	for len(pending) > 0 {
		cell := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for _, neighbor := range mesh.Neighbors(cell) {
			if !sea[neighbor] && m.Elevation[neighbor] < 0 {
				sea[neighbor] = true
				pending = append(pending, neighbor)
			}
		}
	}
	for i, height := range m.Elevation {
		if height < 0 && !sea[i] {
			t.Fatalf("cell %d is below sea level and cut off from the sea", i)
		}
	}
}

// siblings returns the cells of each of the nodes that a map divides into, and the path of each.
func siblings(m *Map) (paths []spec.Path, cells [][]int32) {
	for i := range m.Continents {
		paths = append(paths, m.Path.Child(m.Continents[i].ID))
		cells = append(cells, m.Continents[i].Cells)
	}
	for i := range m.Regions {
		paths = append(paths, m.Path.Child(m.Regions[i].ID))
		cells = append(cells, m.Regions[i].Cells)
	}
	return paths, cells
}

// sayReach is how many steps from a node's own cells the seed of a sibling can have a say in its map: across its halo,
// the rim beyond that and the neighbors of the rim, to a cell that lies beside one of the sibling's. A sibling with a
// cell nearer than that always has a say.
const sayReach = patchHalo + 3

// sayOf returns the first of the nodes of a map whose seed has a say in the map of the given one of them and the first
// whose seed has none, each of which is empty if there is none, along with how many steps each of the map's cells is
// from the given node, as rings returns it.
func sayOf(m *Map, of spec.Path) (beside, apart spec.Path, near []int8) {
	paths, cells := siblings(m)
	near = rings(m.Mesh, cells[slices.Index(paths, of)], sayReach)
	for i, path := range paths {
		if path == of {
			continue
		}
		closest := int8(sayReach + 1)
		for _, cell := range cells[i] {
			if near[cell] >= 0 {
				closest = min(closest, near[cell])
			}
		}
		switch {
		case closest < sayReach && beside == "":
			beside = path
		case closest > sayReach && apart == "":
			apart = path
		}
	}
	return beside, apart, near
}

// TestRerollReach checks that generating one node afresh changes its map and not that of a sibling that lies apart
// from it, nor that of the continent if the node is a region, and that it changes the heights of a sibling beside it
// no further than three of the parent's cells from the node.
func TestRerollReach(t *testing.T) {
	for _, rerolled := range []spec.Path{"c1", "c1/r1"} {
		t.Run(string(rerolled), func(t *testing.T) {
			c := check.New(t)
			s := smallWorld("hydrology")
			parent, err := NewAtlas(s).Node(t.Context(), rerolled.Parent(), nil)
			if err != nil {
				t.Fatal(err)
			}
			beside, apart, near := sayOf(parent, rerolled)
			if beside == "" || (apart == "" && rerolled.Level() == level.Region) {
				t.Fatalf("%s has %q beside it and %q apart from it", rerolled, beside, apart)
			}
			// The world's map has the names of its continents, which follow their seeds.
			var kept []spec.Path
			if rerolled.Level() == level.Region {
				kept = append(kept, rerolled.Parent())
			}
			if apart != "" {
				kept = append(kept, apart)
			}
			digests := func() []string {
				atlas := NewAtlas(s)
				var all []string
				for _, path := range append([]spec.Path{rerolled}, kept...) {
					m, failed := atlas.Node(t.Context(), path, nil)
					if failed != nil {
						t.Fatal(failed)
					}
					all = append(all, digest(m))
				}
				return all
			}
			before := digests()
			was := generateNodeThrough(t, s, beside, refineStage)
			s.SetNode(rerolled, spec.Node{Reroll: 1})
			after := digests()
			c.NotEqual(before[0], after[0])
			c.Equal(before[1:], after[1:], "the maps of %v", kept)

			is := generateNodeThrough(t, s, beside, refineStage)
			lineage := is.Mesh.Lineage()
			changed := 0
			for i := range is.Elevation {
				if is.Elevation[i] == was.Elevation[i] {
					continue
				}
				changed++
				if !slices.ContainsFunc(lineage.Corners[i][:], func(corner int32) bool {
					return corner != sphere.NoVertex && near[is.Mesh.Source[corner]] >= 0 && near[is.Mesh.Source[corner]] <= 3
				}) {
					t.Fatalf("cell %d of %s has another height, though it is not near %s", i, beside, rerolled)
				}
			}
			c.True(changed > 0, "%s is as it was, though it lies beside %s", beside, rerolled)
		})
	}
}

// TestSiblingsAgree checks that the maps of two regions that meet have the same heights wherever both have the detail
// in full, that each stretch of the continent's rivers near where they meet runs through the same cells in both and
// carries the same there, from what the continent's map has leaving the cell that it starts from to no more than it
// has leaving the next, and that near where they meet they fill their hollows to the same heights and have their
// rivers in the same cells. The heights may differ at a hollow by the sea, which a map
// raises to sea level if it does not find it joined to the sea, and one map may see further than the other.
func TestSiblingsAgree(t *testing.T) {
	c := check.New(t)
	s := smallWorld("hydrology")
	// One atlas makes the regions' maps as far as their heights and the other as far as their water, so that the world
	// and the continent are generated once for each atlas, not once for each map.
	refined := atlasThrough(t, s, level.Region, refineStage)
	drained := atlasThrough(t, s, level.Region, "hydrology")
	node := func(a *Atlas, path spec.Path) *Map {
		m, err := a.Node(t.Context(), path, nil)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	continent := node(drained, "c1")
	paths, cells := siblings(continent)
	owner := make([]int, len(continent.Mesh.Pos))
	for i := range owner {
		owner[i] = None
	}
	for i := range cells {
		for _, cell := range cells[i] {
			owner[cell] = i
		}
	}
	// The pairs are the first few that a river of the continent crosses from one to the other.
	var pairs [][2]int
	for r := range continent.Rivers {
		along := continent.Rivers[r].Cells
		for k := range len(along) - 1 {
			pair := [2]int{owner[along[k]], owner[along[k+1]]}
			slices.Sort(pair[:])
			if pair[0] != None && pair[0] != pair[1] && !slices.Contains(pairs, pair) && len(pairs) < 3 {
				pairs = append(pairs, pair)
			}
		}
	}
	if len(pairs) == 0 {
		t.Fatal("no river crosses from one region to another")
	}
	// full returns the cells of a region's map whose detail has not begun to fade.
	full := func(m *Map, ring []int8) []bool {
		lineage := m.Mesh.Lineage()
		whole := make([]bool, len(m.Mesh.Pos))
		for i := range whole {
			whole[i] = !slices.ContainsFunc(lineage.Corners[i][:], func(corner int32) bool {
				return corner != sphere.NoVertex && (ring[m.Mesh.Source[corner]] < 0 || ring[m.Mesh.Source[corner]] >= patchHalo)
			})
		}
		return whole
	}
	// course returns the IDs of the cells that the water of one of the continent's cells runs through to the next, and
	// what each of them before the last carries.
	course := func(m *Map, from, to int32) (ids []uint64, flows []float64) {
		end := m.Mesh.Carried(to)
		for at := m.Mesh.Carried(from); at != None && len(ids) < len(m.Mesh.Pos); at = m.Downhill[at] {
			ids = append(ids, m.Mesh.IDs[at])
			if at == end {
				return ids, flows
			}
			flows = append(flows, m.Flow[at])
		}
		return nil, nil
	}
	heights, hollows, stretches, gaining := 0, 0, 0, 0
	filled, running, raised, apart := 0, 0, 0, 0
	for _, pair := range pairs {
		var rough, wet [2]*Map
		var ring [2][]int8
		for k, i := range pair {
			rough[k] = node(refined, paths[i])
			wet[k] = node(drained, paths[i])
			ring[k] = rings(continent.Mesh, cells[i], patchHalo)
		}
		there := make(map[uint64]int, len(rough[1].Mesh.IDs))
		for i, id := range rough[1].Mesh.IDs {
			there[id] = i
		}
		whole := [2][]bool{full(rough[0], ring[0]), full(rough[1], ring[1])}
		for i, id := range rough[0].Mesh.IDs {
			if j, ok := there[id]; ok && whole[0][i] && whole[1][j] {
				heights++
				switch low, high := min(rough[0].Elevation[i], rough[1].Elevation[j]),
					max(rough[0].Elevation[i], rough[1].Elevation[j]); {
				case low == high:
				case low < 0 && high == 0:
					hollows++
				default:
					t.Fatalf("a cell is %v m high in the map of %s and %v m in that of %s", rough[0].Elevation[i],
						paths[pair[0]], rough[1].Elevation[j], paths[pair[1]])
				}
			}
		}
		near := func(cell int32) bool {
			return ring[0][cell] >= 0 && ring[0][cell] <= 1 && ring[1][cell] >= 0 && ring[1][cell] <= 1 &&
				continent.Lake[cell] == None
		}
		// Near where the two meet, nearly every cell is as high in the one map as in the other once its hollows are
		// filled, and has a river in both or in neither.
		var river [2][]bool
		for k := range wet {
			river[k] = make([]bool, len(wet[k].Mesh.Pos))
			for r := range wet[k].Rivers {
				for _, cell := range wet[k].Rivers[r].Cells {
					river[k][cell] = true
				}
			}
		}
		lineage := wet[0].Mesh.Lineage()
		for i, id := range wet[0].Mesh.IDs {
			j, ok := there[id]
			if !ok || slices.ContainsFunc(lineage.Corners[i][:], func(corner int32) bool {
				return corner != sphere.NoVertex && !near(wet[0].Mesh.Source[corner])
			}) {
				continue
			}
			filled++
			if wet[0].Elevation[i] != wet[1].Elevation[j] {
				raised++
			}
			if river[0][i] || river[1][j] {
				running++
				if river[0][i] != river[1][j] {
					apart++
				}
			}
		}
		for r := range continent.Rivers {
			along := continent.Rivers[r].Cells
			for k := range len(along) - 1 {
				if !near(along[k]) || !near(along[k+1]) {
					continue
				}
				stretches++
				one, flows := course(wet[0], along[k], along[k+1])
				if one == nil {
					t.Fatalf("the map of %s has no course from cell %d of the continent", paths[pair[0]], along[k])
				}
				other, flowsOther := course(wet[1], along[k], along[k+1])
				c.Equal(one, other, "the course from cell %d of the continent", along[k])
				c.Equal(continent.Flow[along[k]], flows[0], "what the course from cell %d of the continent starts with", along[k])
				c.Equal(flows, flowsOther, "what the course from cell %d of the continent carries", along[k])
				last := flows[len(flows)-1]
				c.True(last <= continent.Flow[along[k+1]], "the course from cell %d of the continent ends with %v", along[k], last)
				if last > flows[0] {
					gaining++
				}
			}
		}
	}
	c.True(heights > 1000, "only %d cells are in both of two maps", heights)
	c.True(1000*hollows < heights, "%d of %d cells are in a hollow by the sea in one map only", hollows, heights)
	c.True(stretches > 0, "no stretch of a river is near both of two regions")
	c.True(2*gaining > stretches, "%d of %d stretches of a river carry more where they end than where they start", gaining,
		stretches)
	c.True(filled > 1000 && running > 100, "%d cells are near where two regions meet, %d of them with a river", filled,
		running)
	c.True(2000*raised < filled, "%d of %d cells near where two regions meet are filled to another height", raised, filled)
	c.True(200*apart < running, "%d of %d cells near where two regions meet have a river in one map only", apart, running)
}

func TestDownscale(t *testing.T) {
	for _, path := range below {
		t.Run(string(path), func(t *testing.T) {
			c := check.New(t)
			m := generateWholeThrough(t, smallWorld("refine"), path, "climate")
			parent := m.Parent
			mesh := m.Mesh

			// The parent's cells keep their climate.
			for i, source := range mesh.Source {
				for season := range SeasonCount {
					if m.Temperature[season][i] != parent.Temperature[season][source] ||
						m.Precipitation[season][i] != parent.Precipitation[season][source] {
						t.Fatalf("cell %d does not have the parent's climate in season %d", i, season)
					}
				}
				if m.MeanTemperature[i] != parent.MeanTemperature[source] ||
					m.AnnualPrecipitation[i] != parent.AnnualPrecipitation[source] {
					t.Fatalf("cell %d does not have the parent's climate over the year", i)
				}
			}

			// Of two neighbors on the land, the one that stands well above the other is the colder, and more often
			// than not the wetter.
			var steps, wetter int
			for i := range int32(len(mesh.Pos)) {
				var warmth, rain float64
				for season := range SeasonCount {
					if m.Precipitation[season][i] < 0 {
						t.Fatalf("cell %d has less than no precipitation", i)
					}
					warmth += m.Temperature[season][i]
					rain += m.Precipitation[season][i]
				}
				c.True(math.Abs(warmth/SeasonCount-m.MeanTemperature[i]) < 1e-9 &&
					math.Abs(rain-m.AnnualPrecipitation[i]) < 1e-9, "the year of cell %d is not the sum of its seasons", i)
				if m.Elevation[i] < 0 {
					continue
				}
				for _, neighbor := range mesh.Neighbors(i) {
					if m.Elevation[neighbor] < 0 || m.Elevation[i]-m.Elevation[neighbor] < steep[path.Level()] {
						continue
					}
					steps++
					if m.MeanTemperature[i] >= m.MeanTemperature[neighbor] {
						t.Fatalf("cell %d stands above cell %d and is not colder", i, neighbor)
					}
					if m.AnnualPrecipitation[i] > m.AnnualPrecipitation[neighbor] {
						wetter++
					}
				}
			}
			c.True(steps > 100, "only %d steps between neighbors are steep", steps)
			c.True(float64(wetter) > 0.7*float64(steps), "the higher of two neighbors is the wetter for %d of %d", wetter,
				steps)
		})
	}
}

// steep holds the height, in meters, that one cell of a map of each level stands above its neighbor by for the step
// between them to count as steep. The cells of a finer map are closer together.
var steep = map[level.Level]float64{level.Continent: 300, level.Region: 100}

func TestPinnedHydrology(t *testing.T) {
	for _, path := range below {
		t.Run(string(path), func(t *testing.T) {
			c := check.New(t)
			m := generateWholeThrough(t, smallWorld("hydrology"), path, "hydrology")
			parent := m.Parent
			mesh := m.Mesh
			how := pinnings[path.Level()]
			// A course that the parent settles runs whatever it carries, so no flow is too small for a river here.
			checkDrainage(t, m, 0, how.carry)
			checkSea(t, m)

			// within reports whether all of the given cells of the parent are whole in the map.
			within := func(cells []int32) bool {
				for _, cell := range cells {
					if i := mesh.Carried(cell); i == sphere.NoVertex || !mesh.Complete(i) {
						return false
					}
				}
				return true
			}

			// Each of the parent's lakes is where the parent has it, at the same level, and spills if it does there:
			// as much as it does there, where the map's courses carry what the parent's map has.
			lakes, spilling := 0, 0
			for k := range parent.Lakes {
				from := &parent.Lakes[k]
				if !within(from.Cells) {
					continue
				}
				lakes++
				i := slices.IndexFunc(m.Lakes, func(lake Lake) bool { return lake.Parent == int32(k) })
				if i < 0 {
					t.Fatalf("lake %d of the parent is missing", k)
				}
				lake := &m.Lakes[i]
				c.Equal(from.Level, lake.Level)
				c.Equal(from.Outlet == None, lake.Outlet == None, "lake %d", k)
				if how.carry && lake.Outlet != None {
					spilling++
					c.Equal(parent.Flow[from.Outlet], m.Flow[lake.Outlet], "what lake %d spills", k)
				}
				c.True(len(lake.Cells) > len(from.Cells), "lake %d has %d cells", k, len(lake.Cells))
				for _, cell := range from.Cells {
					c.Equal(int32(i), m.Lake[mesh.Carried(cell)], "cell %d of lake %d", cell, k)
				}
			}
			c.True(lakes > 0, "none of the parent's lakes is on the map")
			c.True(spilling > 0 || !how.carry, "none of the parent's lakes that are on the map spills")

			// Each of the parent's rivers is one river here, which runs through the same cells of the parent at the
			// heights they have there. A river that drains a lake starts where the lake's finer shore puts its outlet.
			rivers := 0
			var carried, carriedThere float64
			for r := range parent.Rivers {
				from := &parent.Rivers[r]
				if !within(from.Cells) {
					continue
				}
				rivers++
				var found *River
				for i := range m.Rivers {
					if m.Rivers[i].Parent == int32(r) {
						if found != nil {
							t.Fatalf("river %d of the parent is two rivers", r)
						}
						found = &m.Rivers[i]
					}
				}
				if found == nil {
					t.Fatalf("river %d of the parent is missing", r)
				}
				for _, cell := range from.Cells[:len(from.Cells)-1] {
					if parent.Lake[cell] != None {
						continue
					}
					i := mesh.Carried(cell)
					if !slices.Contains(found.Cells, i) {
						t.Fatalf("river %d does not run through cell %d of the parent", r, cell)
					}
					if m.Elevation[i] != parent.Elevation[cell] {
						t.Fatalf("cell %d of river %d has a height of %v, where the parent has %v", cell, r,
							m.Elevation[i], parent.Elevation[cell])
					}
				}
				carried += found.Flow
				carriedThere += from.Flow
			}
			c.True(rivers > 0, "none of the parent's rivers is on the map")
			// Some of the water that the parent sends down a river finds its own way to the sea over the finer land,
			// so between them the rivers carry less than they do there, but not much less.
			c.True(carried > 0.5*carriedThere && carried < 1.1*carriedThere, "the rivers carry %v, where the parent has %v",
				carried, carriedThere)
			// The finer relief has rivers of its own, which the parent's map is too coarse to show.
			c.True(len(m.Rivers) > 3*rivers, "the map has %d rivers where the parent has %d", len(m.Rivers), rivers)

			// Where the map keeps the way on from one of the parent's cells, it is for the parent's map to say whether
			// a river runs there, by what it has leaving the cell, so that the maps of siblings have the same rivers.
			// A river that the parent's map does not have therefore starts at such a cell if it carries too little.
			// One that the map finds for itself may carry too little where it ends, if it has joined a way that
			// carries what the parent's map has there.
			least := how.rivers
			drained := landDrained(parent)
			enough := func(cell int32) bool {
				return parent.Flow[cell] >= max(least.flow, how.course) && drained[cell]*kmPerRadian*kmPerRadian >= least.basin
			}
			running := make([]bool, len(mesh.Pos))
			for i := range m.Rivers {
				river := &m.Rivers[i]
				for _, cell := range river.Cells {
					running[cell] = true
				}
				if head := river.Cells[0]; river.Parent == None && max(river.Flow, m.Flow[head]) < least.flow &&
					(int(head) >= len(mesh.Source) || !enough(mesh.Source[head])) {
					t.Fatalf("river %d carries only %v", i, river.Flow)
				}
			}
			kept := 0
			for i, cell := range mesh.Source {
				down := parent.Downhill[cell]
				if down == None || parent.Lake[cell] != None || !within([]int32{cell, down}) || !enough(cell) {
					continue
				}
				kept++
				if !running[i] {
					t.Fatalf("no river runs from cell %d of the parent, which has %v leaving it", cell, parent.Flow[cell])
				}
			}
			c.True(kept > 0, "the parent's map has no cell with enough water for a river")

			// The water that the parent has running onto the map from land beyond its edge runs on from there, or reaches
			// a lake that spills. It is a river at once if it carries enough and has drained enough land.
			for _, inflow := range m.Inflows {
				cell := inflow.Cell
				if on := m.Lake[cell]; on != None {
					c.True(m.Lakes[on].Parent != None && m.Lakes[on].Outlet != None,
						"water enters lake %d at cell %d", on, cell)
					continue
				}
				if m.Elevation[cell] < 0 || m.Downhill[cell] == None {
					t.Fatalf("water enters the map at cell %d, which has no way on", cell)
				}
				c.True(inflow.Flow <= parent.Flow[mesh.Source[cell]], "%v enters at cell %d, where the parent has %v",
					inflow.Flow, cell, parent.Flow[mesh.Source[cell]])
				c.True(inflow.Flow == 0 || m.Flow[cell] <= parent.Flow[mesh.Source[cell]]*(1+1e-9),
					"cell %d carries %v, where the parent has %v", cell, m.Flow[cell], parent.Flow[mesh.Source[cell]])
				c.True(m.Flow[cell] >= inflow.Flow, "cell %d carries %v of the %v that enters there", cell, m.Flow[cell],
					inflow.Flow)
				if inflow.Flow >= least.flow && inflow.Area*kmPerRadian*kmPerRadian >= least.basin {
					c.True(slices.ContainsFunc(m.Rivers, func(river River) bool { return slices.Contains(river.Cells, cell) }),
						"no river runs from where %v enters at cell %d", inflow.Flow, cell)
				}
			}
			if path.Level() == level.Region {
				c.True(len(m.Inflows) > 0, "no water enters the region")
			}
		})
	}
}

// TestLakeSpillsNoMoreThanCourseBelow checks that a lake that a region's map finds for itself spills no more than the
// course that its water runs into carries.
func TestLakeSpillsNoMoreThanCourseBelow(t *testing.T) {
	m := generateWholeThrough(t, smallWorld("partition"), "c1/r101", "hydrology")
	checkDrainage(t, m, 0, true)
	// The region has such a lake, which gathers more than that course carries: the cell below it has no more than it
	// spills, as it would if it had what runs off its own land as well.
	if !slices.ContainsFunc(m.Lakes, func(lake Lake) bool {
		return lake.Parent == None && lake.Outlet != None && m.Flow[lake.Outlet] == m.Flow[m.Downhill[lake.Outlet]]
	}) {
		t.Fatal("no lake of the region's own is held to what the course below it carries")
	}
}

func TestContinentBiomes(t *testing.T) {
	m := generateNodeThrough(t, smallWorld("hydrology"), "c1", "biomes")
	for i, kind := range m.Biome {
		water := kind == biome.Ocean || kind == biome.SeaIce
		switch {
		case m.Elevation[i] < 0:
			if !water {
				t.Fatalf("cell %d of the sea is %v", i, kind)
			}
		case (m.Lake[i] != None) != (kind == biome.Lake) || water:
			t.Fatalf("cell %d of the land, in lake %d, is %v", i, m.Lake[i], kind)
		}
	}

	// The hollows of a cell or two that the finer relief is full of are not wetland, and the wide ones still are.
	mesh := m.Mesh
	seen := make([]bool, len(mesh.Pos))
	stretches := 0
	for i := range int32(len(mesh.Pos)) {
		if seen[i] || m.Biome[i] != biome.Wetland {
			continue
		}
		seen[i] = true
		stretch := []int32{i}
		var area float64
		for at := 0; at < len(stretch); at++ {
			area += mesh.Area[stretch[at]] * kmPerRadian * kmPerRadian
			for _, neighbor := range mesh.Neighbors(stretch[at]) {
				if !seen[neighbor] && m.Biome[neighbor] == biome.Wetland {
					seen[neighbor] = true
					stretch = append(stretch, neighbor)
				}
			}
		}
		if area < wetlandArea {
			t.Fatalf("the wetland at cell %d covers only %.0f square kilometers", i, area)
		}
		stretches++
	}
	if stretches == 0 {
		t.Fatal("the continent has no wetland")
	}
}

func TestRegions(t *testing.T) {
	c := check.New(t)
	m := generateNodeThrough(t, smallWorld("hydrology"), "c1", "regions")
	world := m.Parent
	mesh := m.Mesh
	continent := &world.Continents[0]

	// The regions are in order of size, and between them hold each cell of the continent's land once.
	holders := make([]int, len(mesh.Pos))
	var total float64
	for i := range m.Regions {
		region := &m.Regions[i]
		c.Equal("r"+strconv.Itoa(i+1), region.ID)
		c.True(i == 0 || region.Area <= m.Regions[i-1].Area, "region %d is larger than the one before it", i)
		var area float64
		for _, cell := range region.Cells {
			holders[cell]++
			area += mesh.Area[cell]
			if m.Region[cell] != int32(i) {
				t.Fatalf("cell %d of region %d is marked as in %d", cell, i, m.Region[cell])
			}
		}
		c.True(math.Abs(area-region.Area) < 1e-9, "region %d has area %v, not %v", i, area, region.Area)
		c.True(slices.IsSorted(region.Cells) && len(region.Cells) != 0, "the cells of region %d", i)
		total += area
	}
	for i, held := range holders {
		if want := m.Region[i] != None; (held == 1) != want || (want && m.Elevation[i] < 0) {
			t.Fatalf("cell %d, at a height of %v, is in %d regions and marked as in %d", i, m.Elevation[i], held, m.Region[i])
		}
	}
	for _, cell := range continent.Cells {
		if m.Region[mesh.Carried(cell)] == None {
			t.Fatalf("cell %d of the continent is in no region", cell)
		}
	}
	for i, source := range mesh.Source {
		if on := world.Continent[source]; on != 0 && m.Region[i] != None {
			t.Fatalf("cell %d of the world, which is not of the continent, is in region %d", source, m.Region[i])
		}
	}
	// Land that the world's map has only sea around is of the continent that the land beside it is of.
	lineage := mesh.Lineage()
	holder := func(cell int32) int32 {
		for _, corner := range lineage.Corners[cell] {
			if corner != sphere.NoVertex && world.Continent[mesh.Source[corner]] != None {
				return world.Continent[mesh.Source[corner]]
			}
		}
		return None
	}
	for i, at := range m.Region {
		if at == None || holder(int32(i)) != None {
			continue
		}
		ours, theirs := false, false
		for _, neighbor := range mesh.Neighbors(int32(i)) {
			if on := holder(neighbor); m.Elevation[neighbor] >= 0 && on != None {
				ours = ours || on == 0
				theirs = theirs || on != 0
			}
		}
		if theirs && !ours {
			t.Fatalf("cell %d is in region %d, though the land beside it is another continent's", i, at)
		}
	}
	c.True(total > 0.85*continent.Area && total < 1.15*continent.Area, "the regions cover %v of a continent of %v", total,
		continent.Area)

	// What a region has beyond the cap of its mainland is in the cap of one of its islands. Its extent holds all of
	// its land: that is the mainland's cap if nothing lies beyond it, and otherwise smaller than that cap would have
	// to grow to.
	var apart, whole int
	for i := range m.Regions {
		region := &m.Regions[i]
		var reach float64
		for _, cell := range region.Cells {
			p := mesh.Pos[cell]
			from := region.Center.AngleTo(p)
			reach = max(reach, from)
			if from > region.Radius && !slices.ContainsFunc(region.Islands, func(one sphere.Cap) bool {
				return one.Center.AngleTo(p) <= one.Radius
			}) {
				t.Fatalf("cell %d of region %d is in the cap of neither its mainland nor an island", cell, i)
			}
			if region.Extent.Center.AngleTo(p) > region.Extent.Radius+1e-9 {
				t.Fatalf("cell %d of region %d lies outside its extent", cell, i)
			}
		}
		if reach > region.Radius {
			apart++
			c.True(region.Extent.Radius < reach, "the extent of region %d has a radius of %v, and its land reaches %v from "+
				"the middle of its mainland", i, region.Extent.Radius, reach)
		} else {
			whole++
			c.Equal(sphere.Cap{Center: region.Center, Radius: region.Radius}, region.Extent)
		}
	}
	c.True(apart > 0 && whole > 0, "%d regions have land beyond the cap of their mainland, and %d have none", apart, whole)
	wanted := continent.Area * kmPerRadian * kmPerRadian / regionArea
	c.True(float64(len(m.Regions)) > wanted/2 && float64(len(m.Regions)) < 2*wanted, "%d regions where the area calls for %v",
		len(m.Regions), wanted)

	// The borders between regions lie on higher ground than the land as a whole does.
	border := func(cell int) bool {
		return m.Region[cell] != None && slices.ContainsFunc(mesh.Neighbors(int32(cell)), func(neighbor int32) bool {
			return m.Region[neighbor] != None && m.Region[neighbor] != m.Region[cell]
		})
	}
	height := func(cell int) float64 { return m.Elevation[cell] }
	along := averageOver(t, m, height, border)
	overall := averageOver(t, m, height, func(cell int) bool { return m.Region[cell] != None })
	c.True(along > 1.2*overall, "the borders lie at %v, and the land at %v", along, overall)
}

func TestCities(t *testing.T) {
	c := check.New(t)
	m := generateNodeThrough(t, smallWorld("hydrology"), "c1", "cities")
	mesh := m.Mesh
	const squareKm = kmPerRadian * kmPerRadian

	// A region's land feeds no more people than the best land would, and each region lists its own cities, largest
	// first.
	var people, land float64
	listed := 0
	for i := range m.Regions {
		region := &m.Regions[i]
		c.True(float64(region.Population) <= cityDensity*region.Area*squareKm+1000, "region %d has %d people", i,
			region.Population)
		people += float64(region.Population)
		land += region.Area
		for k, at := range region.Cities {
			c.Equal(int32(i), m.Cities[at].Region)
			c.Equal("s"+strconv.Itoa(k+1), m.Cities[at].ID)
			c.True(k == 0 || at > region.Cities[k-1], "city %d of region %d is out of order", k, i)
		}
		listed += len(region.Cities)
	}
	c.True(people > 0)
	c.Equal(len(m.Cities), listed)
	wanted := land * squareKm / cityArea
	count := float64(len(m.Cities))
	c.True(count > wanted/2 && count-wanted < 1, "%v cities where the land calls for %v", count, wanted)

	// The cities are in order of size, each on the dry land of its region and none near another.
	byWater := func(cell int) bool {
		return m.Flow[cell] >= cityStream || slices.ContainsFunc(mesh.Neighbors(int32(cell)), func(neighbor int32) bool {
			return m.Lake[neighbor] == None && m.Elevation[neighbor] < 0
		})
	}
	var watered float64
	for i := range m.Cities {
		city := &m.Cities[i]
		if m.Region[city.Cell] != city.Region || m.Lake[city.Cell] != None {
			t.Fatalf("city %d is not on the land of region %d", i, city.Region)
		}
		c.True(city.Population > 0 && (i == 0 || city.Population <= m.Cities[i-1].Population), "city %d has %d people", i,
			city.Population)
		for k := range i {
			if km := mesh.Pos[city.Cell].AngleTo(mesh.Pos[m.Cities[k].Cell]) * kmPerRadian; km < cityNear {
				t.Fatalf("cities %d and %d are %v km apart", k, i, km)
			}
		}
		if byWater(int(city.Cell)) {
			watered++
		}
		// No city stands where the land feeds no one.
		c.True(m.MeanTemperature[city.Cell] > cityCold, "city %d is at %v degrees", i, m.MeanTemperature[city.Cell])
		c.True(m.AnnualPrecipitation[city.Cell] > cityDry || m.Flow[city.Cell] >= cityStream, "city %d gets %v mm", i,
			m.AnnualPrecipitation[city.Cell])
	}

	// Far more of the cities are on a river or the coast than of the land is.
	settled := func(cell int) bool { return m.Region[cell] != None && m.Lake[cell] == None }
	share := shareOf(m, func(cell int) bool { return settled(cell) && byWater(cell) }) / shareOf(m, settled)
	watered /= float64(len(m.Cities))
	c.True(watered > 1.5*share, "%v of the cities are by water, and %v of the land", watered, share)
}

func TestSettlements(t *testing.T) {
	c := check.New(t)
	atlas := NewAtlas(smallWorld("hydrology"))
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	at := slices.IndexFunc(continent.Regions, func(region Region) bool { return len(region.Cities) > 2 })
	if at < 0 {
		t.Fatal("no region has more than two cities")
	}
	region := &continent.Regions[at]
	m, err := atlas.Node(t.Context(), spec.Path("c1").Child(region.ID), nil)
	c.NoError(err)
	mesh := m.Mesh
	lineage := mesh.Lineage()
	// One cell of the continent's map is about this far across.
	spacing := icosahedronEdge / math.Pow(2, float64(continent.Mesh.Level)) * kmPerRadian

	// The region's cities come first, as the continent's map has them, each within a cell of where it is there.
	cities := len(region.Cities)
	c.True(len(m.Settlements) > cities+10, "the region has %d settlements", len(m.Settlements))
	moved := 0
	smallest := math.MaxInt
	inCities := 0
	for k, index := range region.Cities {
		city := &continent.Cities[index]
		one := &m.Settlements[k]
		c.Equal(Settlement{
			ID:         city.ID,
			Name:       city.Name,
			Cell:       one.Cell,
			City:       index,
			Population: city.Population,
			Kind:       settlement.City,
			Traits:     one.Traits,
		}, *one)
		km := mesh.Pos[one.Cell].AngleTo(continent.Mesh.Pos[city.Cell]) * kmPerRadian
		c.True(km < 2*spacing, "city %d is %v km from where the continent has it", k, km)
		if one.Cell != mesh.Carried(city.Cell) {
			moved++
		}
		smallest = min(smallest, city.Population)
		inCities += city.Population
	}
	c.True(moved > 0, "no city found a better site than the middle of its cell")

	// Every place is on the dry land of the region, none is near another, and what is said of its site is so.
	byWater := func(cell int) bool {
		return m.Flow[cell] >= cityStream || slices.ContainsFunc(mesh.Neighbors(int32(cell)), func(neighbor int32) bool {
			return m.Elevation[neighbor] < 0 || m.Lake[neighbor] != None || m.Flow[neighbor] >= cityStream
		})
	}
	inside := func(cell int) bool {
		if m.Elevation[cell] < 0 || m.Lake[cell] != None || !mesh.Complete(int32(cell)) {
			return false
		}
		var most float64
		nearest := None
		for k, corner := range lineage.Corners[cell] {
			if corner != sphere.NoVertex && lineage.Weights[cell][k] > most {
				most = lineage.Weights[cell][k]
				nearest = int(mesh.Source[corner])
			}
		}
		return continent.Region[nearest] == int32(at)
	}
	var watered float64
	inTowns := 0
	for i := range m.Settlements {
		one := &m.Settlements[i]
		c.Equal("s"+strconv.Itoa(i+1), one.ID)
		if !inside(int(one.Cell)) {
			t.Fatalf("settlement %d is not on the land of its region", i)
		}
		for k := range i {
			if km := mesh.Pos[one.Cell].AngleTo(mesh.Pos[m.Settlements[k].Cell]) * kmPerRadian; km < settleNear {
				t.Fatalf("settlements %d and %d are %v km apart", k, i, km)
			}
		}
		c.Equal(one.Traits != 0, byWater(int(one.Cell)), "settlement %d has traits %b", i, one.Traits)
		if one.Traits != 0 {
			watered++
		}
		if i < cities {
			continue
		}
		// The towns and villages are in order of size, and none is larger than a city.
		inTowns += one.Population
		c.Equal(None, int(one.City))
		c.True(one.Population > 0 && one.Population <= smallest, "settlement %d has %d people", i, one.Population)
		c.True(i == cities || one.Population <= m.Settlements[i-1].Population, "settlement %d is out of order", i)
		kind := settlement.Village
		if one.Population >= settleTown {
			kind = settlement.Town
		}
		c.Equal(kind, one.Kind, "settlement %d has %d people", i, one.Population)
	}
	c.True(inTowns < region.Population-inCities, "%d people live in towns and villages, of the %d outside the cities",
		inTowns, region.Population-inCities)

	// Far more of the places are by water than of the land is.
	share := shareOf(m, func(cell int) bool { return inside(cell) && byWater(cell) }) / shareOf(m, inside)
	watered /= float64(len(m.Settlements))
	c.True(watered > 1.5*share, "%v of the settlements are by water, and %v of the land", watered, share)

	// Nor does a town outgrow the smallest city when that is so small that it limits the size of the towns, whatever is
	// drawn for them.
	capped := *continent
	capped.Cities = slices.Clone(continent.Cities)
	smallest /= 2
	capped.Cities[region.Cities[len(region.Cities)-1]].Population = smallest
	for i := range 20 {
		again := *m
		again.Settlements = nil
		again.Dropped = nil
		c.NoError(settlements(&StageCtx{
			Context: t.Context(),
			Map:     &again,
			Parent:  &capped,
			Seed:    seed.New("sizes").DeriveN(uint64(i)),
			spec:    smallWorld("hydrology"),
		}))
		largest := again.Settlements[cities].Population
		c.True(float64(largest) <= settleBelow*float64(smallest)+5, "with draw %d the largest town has %d people and the "+
			"smallest city %d", i, largest, smallest)
	}
}

// TestSettlementOverrides checks that the spec can remove a city, a town and a village and add ones of its own, and
// that every other place stays as it was.
func TestSettlementOverrides(t *testing.T) {
	c := check.New(t)
	s := smallWorld("hydrology")
	// The region is the first with several cities.
	at := -1
	generate := func() (continent *Map, region *Region, m *Map) {
		atlas := NewAtlas(s)
		continent, err := atlas.Node(t.Context(), "c1", nil)
		c.NoError(err)
		if at < 0 {
			at = slices.IndexFunc(continent.Regions, func(one Region) bool { return len(one.Cities) > 2 })
		}
		region = &continent.Regions[at]
		m, err = atlas.Node(t.Context(), spec.Path("c1").Child(region.ID), nil)
		c.NoError(err)
		return continent, region, m
	}
	_, region, before := generate()
	cities := len(region.Cities)
	if len(before.Settlements) < cities+10 {
		t.Fatalf("the region has %d settlements", len(before.Settlements))
	}
	path := spec.Path("c1").Child(region.ID)

	// Remove the largest city, the largest town and a village, put a village where another village is and a city
	// where yet another is.
	gone := []string{before.Settlements[0].ID, before.Settlements[cities].ID, before.Settlements[cities+5].ID}
	for _, id := range gone {
		s.SetNode(path.Child(id), spec.Node{Removed: true})
	}
	under := &before.Settlements[cities+7]
	lat, lon := before.Mesh.Pos[under.Cell].LatLon()
	village := spec.Placed{ID: "p1", Name: "Placed", Lat: lat, Lon: lon, Population: 700}
	beside := &before.Settlements[cities+9]
	lat, lon = before.Mesh.Pos[beside.Cell].LatLon()
	city := spec.Placed{ID: "p2", Lat: lat, Lon: lon, Kind: settlement.City}
	s.SetNode(path, spec.Node{Settlements: []spec.Placed{village, city}})
	continent, region, after := generate()

	// The continent's map has the city that was added and not the one that was removed, which it keeps aside.
	c.Equal(1, len(continent.Removed))
	c.Equal(gone[0], continent.Removed[0].ID)
	c.Equal(cities, len(region.Cities))
	held := make(map[string]*City)
	for _, index := range region.Cities {
		held[continent.Cities[index].ID] = &continent.Cities[index]
	}
	c.True(held[gone[0]] == nil, "the city that was removed is on the continent's map")
	if held["p2"] == nil {
		t.Fatal("the city that was added is not on the continent's map")
	}
	c.Equal(placedPeople[settlement.City], held["p2"].Population)
	c.True(held["p2"].Name != "", "the city that was added has no name")

	// The region's map has what was added where the spec puts it, and has lost what was removed and what stood where
	// something was added.
	want := make(map[string]Settlement)
	for _, one := range before.Settlements {
		if !slices.Contains(gone, one.ID) && one.ID != under.ID && one.ID != beside.ID {
			one.City = None
			want[one.ID] = one
		}
	}
	want["p1"] = Settlement{ID: "p1", Name: "Placed", Cell: under.Cell, City: None, Population: 700, Traits: under.Traits}
	want["p2"] = Settlement{
		ID:         "p2",
		Name:       held["p2"].Name,
		Cell:       beside.Cell,
		City:       None,
		Population: placedPeople[settlement.City],
		Kind:       settlement.City,
		Traits:     beside.Traits,
	}
	got := make(map[string]Settlement)
	for i, one := range after.Settlements {
		c.Equal(i < cities, one.City != None, "settlement %d", i)
		one.City = None
		got[one.ID] = one
	}
	c.Equal(want, got)

	// The towns and villages that were left out are kept aside, those that the spec removes told from those that
	// something was put in the way of.
	dropped := make(map[string]bool)
	for i := range after.Dropped {
		dropped[after.Dropped[i].ID] = after.Dropped[i].Removed
	}
	c.Equal(map[string]bool{gone[1]: true, gone[2]: true, under.ID: false, beside.ID: false}, dropped)
}

func TestContinentNames(t *testing.T) {
	c := check.New(t)
	s := smallWorld("hydrology")
	m := generateNodeThrough(t, s, "c1", "names")
	world := m.Parent
	// names returns the names of the continent's regions, cities, lakes and rivers, in a fixed order.
	names := func(m *Map) []string {
		all := make([]string, 0, len(m.Regions)+len(m.Cities)+len(m.Lakes)+len(m.Rivers))
		for i := range m.Regions {
			all = append(all, m.Regions[i].Name)
		}
		for i := range m.Cities {
			all = append(all, m.Cities[i].Name)
		}
		for i := range m.Lakes {
			all = append(all, m.Lakes[i].Name)
		}
		for i := range m.Rivers {
			all = append(all, m.Rivers[i].Name)
		}
		return all
	}

	// The map is called what the world's map calls the continent. Everything on the continent's land has a name, and
	// none of them the continent's or another's.
	c.Equal(world.Continents[0].Name, m.Name)
	seen := map[string]bool{m.Name: true}
	fresh := func(kind string, i int, name string) {
		c.True(name != "" && !seen[name], "%s %d has the name %q, which is another's or none", kind, i, name)
		seen[name] = true
	}
	for i := range m.Regions {
		fresh("region", i, m.Regions[i].Name)
	}
	for i := range m.Cities {
		fresh("city", i, m.Cities[i].Name)
	}
	// A lake or river that the world's map has is called what it is there, and one on another continent's land has no
	// name.
	kept, nameless := 0, 0
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		switch {
		case m.Region[lake.Cells[0]] == None:
			c.Equal("", lake.Name)
			nameless++
			continue
		case lake.Parent != None:
			c.Equal(world.Lakes[lake.Parent].Name, lake.Name)
			kept++
		}
		fresh("lake", i, lake.Name)
	}
	for i := range m.Rivers {
		river := &m.Rivers[i]
		switch {
		case m.Region[river.Cells[0]] == None:
			c.Equal("", river.Name)
			nameless++
			continue
		case river.Parent != None:
			c.Equal(world.Rivers[river.Parent].Name, river.Name)
			kept++
		}
		fresh("river", i, river.Name)
	}
	c.True(kept > 0 && nameless > 0, "%d lakes and rivers are the world's and %d another continent's", kept, nameless)

	// A name given in the spec replaces the generated one, and leaves every other name as it was.
	city := &m.Cities[0]
	s.SetNode(m.Path.Child(m.Regions[1].ID), spec.Node{Name: "Westmarch"})
	s.SetNode(m.Path.Child(m.Regions[city.Region].ID).Child(city.ID), spec.Node{Name: "Highgate"})
	want := names(m)
	want[1] = "Westmarch"
	want[len(m.Regions)] = "Highgate"
	c.Equal(want, names(generateNodeThrough(t, s, "c1", "names")))
}

func TestRoads(t *testing.T) {
	atlas := NewAtlas(smallWorld("roads"))
	continent, err := atlas.Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(continent.Regions, func(region Region) bool { return len(region.Cities) > 2 })
	region, err := atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[at].ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	cities := make([]int32, len(continent.Cities))
	for i := range continent.Cities {
		cities[i] = continent.Cities[i].Cell
	}
	settled := make([]int32, len(region.Settlements))
	for i := range region.Settlements {
		settled[i] = region.Settlements[i].Cell
	}
	for _, tc := range []struct {
		name string
		m    *Map
		// places holds the cell of each of the places that the map's roads join, the largest first.
		places []int32
	}{
		{name: "a continent's highways", m: continent, places: cities},
		{name: "a region's roads", m: region, places: settled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			m := tc.m
			mesh := m.Mesh
			km := func(a, b int32) float64 { return mesh.Pos[a].AngleTo(mesh.Pos[b]) * kmPerRadian }

			// A road runs over dry land from the one place to the other, a cell at a time, and is as long as it says.
			// A stretch of a highway that a region's map has from its continent's may end elsewhere.
			ends := make(map[int32]bool)
			for _, cell := range tc.places {
				ends[cell] = true
			}
			uses := make(map[int32]int)
			joined := make([][]int32, len(tc.places))
			busiest := road.Track
			own := 0
			for i := range m.Roads {
				one := &m.Roads[i]
				last := len(one.Cells) - 1
				if (one.From == None || one.To == None) && one.Parent == None {
					t.Fatalf("road %d has an end at no place", i)
				}
				if (one.From != None && one.Cells[0] != tc.places[one.From]) ||
					(one.To != None && one.Cells[last] != tc.places[one.To]) || (one.From == one.To && one.From != None) {
					t.Fatalf("road %d does not run from place %d to place %d", i, one.From, one.To)
				}
				var along float64
				for k, cell := range one.Cells {
					// Only a stretch of a highway may cross water, where the finer land puts it in the way.
					if one.Parent == None && (m.Elevation[cell] < 0 || m.Lake[cell] != None) {
						t.Fatalf("road %d is under water at cell %d", i, cell)
					}
					if !ends[cell] {
						uses[cell]++
					}
					if k == 0 {
						continue
					}
					before := one.Cells[k-1]
					if !slices.Contains(mesh.Neighbors(before), cell) {
						t.Fatalf("road %d jumps from cell %d to cell %d", i, before, cell)
					}
					along += km(before, cell)
				}
				c.True(math.Abs(along-one.Length) < 1e-6 && along >= km(one.Cells[0], one.Cells[last])-1e-6,
					"road %d is %v km long and says %v", i, along, one.Length)
				if one.From != None && one.To != None {
					joined[one.From] = append(joined[one.From], one.To)
					joined[one.To] = append(joined[one.To], one.From)
				}
				if one.Parent != None || m == continent {
					c.Equal(road.Highway, one.Kind, "road %d", i)
				}
				if one.Parent != None {
					continue
				}
				own++
				limit := roadStray*km(one.Cells[0], one.Cells[last]) + roadMargin
				c.True(one.Length <= limit, "road %d is %v km long, where %v is allowed", i, one.Length, limit)
				busiest = max(busiest, one.Kind)
			}
			c.True(own > 0, "the map has no roads of its own")

			// All but the odd place of those on the same land as the largest can be reached from it by road.
			ashore := make([]bool, len(mesh.Pos))
			ashore[tc.places[0]] = true
			pending := []int32{tc.places[0]}
			for len(pending) > 0 {
				cell := pending[len(pending)-1]
				pending = pending[:len(pending)-1]
				for _, next := range mesh.Neighbors(cell) {
					if !ashore[next] && m.Elevation[next] >= 0 && m.Lake[next] == None {
						ashore[next] = true
						pending = append(pending, next)
					}
				}
			}
			near := 0
			for _, cell := range tc.places {
				if ashore[cell] {
					near++
				}
			}
			reached := make([]bool, len(tc.places))
			reached[0] = true
			pending = append(pending, 0)
			count := 0
			for len(pending) > 0 {
				place := pending[len(pending)-1]
				pending = pending[:len(pending)-1]
				count++
				for _, next := range joined[place] {
					if !reached[next] {
						reached[next] = true
						pending = append(pending, next)
					}
				}
			}
			c.True(near > 2 && float64(count) > 0.9*float64(near),
				"%d of the %d places on the same land as the largest can be reached from it by road", count, near)

			// The roads of its own that the largest place is on are the busiest there are, and not every road is a
			// track.
			c.True(busiest > road.Track, "every road is a track")
			c.True(slices.ContainsFunc(m.Roads, func(one Road) bool {
				return one.Parent == None && one.Kind == busiest && (one.From == 0 || one.To == 0)
			}), "no road of the largest place is a %v", busiest)

			// Roads share the way where they can.
			shared := 0
			for _, roads := range uses {
				if roads > 1 {
					shared++
				}
			}
			c.True(float64(shared) > 0.1*float64(len(uses)), "%d of the %d cells with a road have more than one", shared,
				len(uses))
		})
	}
}

// TestHighwaysHeld checks that the map of a region has its continent's highways where the continent's map has them,
// at a border of the region and everywhere outside it, so that the maps of two regions agree on where a highway is
// wherever the one takes it up from the other, and that a highway ends at the region's own city.
func TestHighwaysHeld(t *testing.T) {
	c := check.New(t)
	atlas := NewAtlas(smallWorld("hydrology"))
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	// The highway is the first that runs from a city of one region straight into the region of the city at its other
	// end, and the two cells are those on either side of the border that it crosses.
	at := int32(None)
	var crossing [2]int32
	for i := range continent.Roads {
		one := &continent.Roads[i]
		k := slices.IndexFunc(one.Cells, func(cell int32) bool {
			return continent.Region[cell] != continent.Cities[one.From].Region
		})
		if k > 0 && continent.Region[one.Cells[k]] == continent.Cities[one.To].Region {
			at = int32(i)
			crossing = [2]int32{one.Cells[k-1], one.Cells[k]}
			break
		}
	}
	if at == None {
		t.Fatal("no highway runs from a city of one region straight into the region of another")
	}
	for k, cell := range crossing {
		region := &continent.Regions[continent.Region[cell]]
		m, nodeErr := atlas.Node(t.Context(), spec.Path("c1").Child(region.ID), nil)
		c.NoError(nodeErr)
		mesh := m.Mesh
		lineage := mesh.Lineage()

		// The stretch of the highway that crosses the border runs through both of the cells there.
		c.True(slices.ContainsFunc(m.Roads, func(one Road) bool {
			return one.Parent == at && slices.Contains(one.Cells, mesh.Carried(crossing[0])) &&
				slices.Contains(one.Cells, mesh.Carried(crossing[1]))
		}), "the map of %s does not have highway %d where it crosses the border", region.ID, at)

		// Outside the region, a stretch runs through each of the highway's cells that the map has the whole of.
		beyond := 0
		for i := range continent.Roads {
			for _, cell := range continent.Roads[i].Cells {
				held := mesh.Carried(cell)
				if continent.Region[cell] == continent.Region[crossing[k]] || held == sphere.NoVertex ||
					!mesh.Complete(held) || m.Elevation[held] < 0 || m.Lake[held] != None {
					continue
				}
				beyond++
				if !slices.ContainsFunc(m.Roads, func(one Road) bool {
					return one.Parent == int32(i) && slices.Contains(one.Cells, held)
				}) {
					t.Fatalf("the map of %s does not have highway %d at cell %d, which is outside it", region.ID, i, cell)
				}
			}
		}
		c.True(beyond > 0, "the map of %s has no highway outside the region", region.ID)

		ended := false
		for i := range m.Roads {
			one := &m.Roads[i]
			if one.Parent == None {
				continue
			}
			// A stretch keeps to the cells that are nearest to those the highway runs through on the continent's map,
			// or to the ones beside those.
			from := &continent.Roads[one.Parent]
			for _, cell := range one.Cells {
				home := homeCell(mesh, lineage, int(cell))
				if !slices.Contains(from.Cells, home) && !slices.ContainsFunc(continent.Mesh.Neighbors(home),
					func(beside int32) bool { return slices.Contains(from.Cells, beside) }) {
					t.Fatalf("stretch %d of highway %d strays from it at cell %d", i, one.Parent, cell)
				}
			}
			// It ends at the settlement that the city at the end of the highway is on this map.
			last := len(one.Cells) - 1
			for _, end := range []struct{ place, city, cell int32 }{
				{place: one.From, city: from.From, cell: one.Cells[0]},
				{place: one.To, city: from.To, cell: one.Cells[last]},
			} {
				if end.place != None {
					c.Equal(end.city, m.Settlements[end.place].City, "stretch %d", i)
					c.Equal(m.Settlements[end.place].Cell, end.cell, "stretch %d", i)
					ended = ended || one.Parent == at
				}
			}
		}
		c.True(ended, "highway %d does not end at a city of %s", at, region.ID)
	}
}

// TestHighwaysCrossWater checks that a region's stretch of a highway crosses water of the finer land that cuts the way
// from one of the continent's cells to the next, where there is the least of it to cross.
func TestHighwaysCrossWater(t *testing.T) {
	c := check.New(t)
	world := sphere.NewIcosphere(5)
	// The highway runs from one cell of the continent's to the one beside it, both of them outside the region.
	const from = 100
	to := world.Neighbors(from)[0]
	continent := &Map{
		Mesh:    world,
		Region:  slices.Repeat([]int32{None}, len(world.Pos)),
		Regions: []Region{{ID: "r1"}},
		Cities:  make([]City, 2),
		Roads:   []Road{{Cells: []int32{from, to}, From: 0, To: 1, Kind: road.Highway, Parent: None}},
	}
	m := levelLand(world.Refine([]int32{from, to}, 1, 3))
	m.Path = "c1/r1"
	mesh := m.Mesh
	// A channel cuts the land in two halfway between the cells. It is one or two cells wide, but for three or four
	// where the straight way crosses it.
	ahead := world.Pos[to].Sub(world.Pos[from])
	width := ahead.Length() / 8
	ahead = ahead.Normalize()
	middle := world.Pos[from].Add(world.Pos[to]).Normalize()
	aside := middle.Cross(ahead)
	for i, p := range mesh.Pos {
		off := p.Sub(middle)
		reach := 0.75
		if math.Abs(off.Dot(aside)) < 2.5*width {
			reach = 1.75
		}
		if math.Abs(off.Dot(ahead)) < reach*width {
			m.Elevation[i] = -100
		}
	}
	holdHighways(&StageCtx{Context: t.Context(), Map: m, Parent: continent}, levelRouter(m))
	if len(m.Roads) != 1 {
		t.Fatalf("the map has %d stretches of the highway", len(m.Roads))
	}
	cells := m.Roads[0].Cells
	c.Equal(mesh.Carried(from), cells[0])
	c.Equal(mesh.Carried(to), cells[len(cells)-1])
	wet := 0
	for _, cell := range cells {
		if m.Elevation[cell] < 0 {
			wet++
		}
	}
	c.True(wet == 1 || wet == 2, "the stretch has %d cells under water", wet)
}

// levelLand returns a map of the mesh that is level grassland all over.
func levelLand(mesh *sphere.Mesh) *Map {
	count := len(mesh.Pos)
	m := &Map{
		Mesh:      mesh,
		Elevation: make([]float64, count),
		Flow:      make([]float64, count),
		Lake:      make([]int32, count),
		Biome:     make([]biome.Biome, count),
	}
	for i := range count {
		m.Lake[i] = None
		m.Biome[i] = biome.Grassland
	}
	return m
}

// TestSmoothCarried checks that a layer which only the cells carried over have anything of is smoothed at those cells
// as it is when the whole of the parent's map is, to the last bit.
func TestSmoothCarried(t *testing.T) {
	c := check.New(t)
	parent := sphere.NewIcosphere(5)
	mesh := parent.Refine([]int32{40, 41, 900}, 1, 1)
	rnd := seed.New("smooth").Rand()
	values := make([]float64, len(mesh.Source))
	all := make([]float64, len(parent.Pos))
	for i, source := range mesh.Source {
		values[i] = rnd.Float64()
		all[source] = values[i]
	}
	for passes := range 5 {
		want := smooth(parent, slices.Clone(all), passes)
		got := smoothCarried(parent, mesh, values, passes)
		for i, source := range mesh.Source {
			if got[i] != want[source] {
				t.Fatalf("after %d passes cell %d has %v, and %v with the whole map smoothed", passes, i, got[i], want[source])
			}
		}
		c.Equal(len(values), len(got))
	}
}

// rings returns how many steps each cell of the mesh is from the nearest of the given cells, for those within limit
// steps, and -1 for the rest.
func rings(mesh *sphere.Mesh, cells []int32, limit int) []int8 {
	ring := make([]int8, len(mesh.Pos))
	for i := range ring {
		ring[i] = -1
	}
	frontier := make([]int32, 0, len(cells))
	for _, cell := range cells {
		if ring[cell] < 0 {
			ring[cell] = 0
			frontier = append(frontier, cell)
		}
	}
	for step := 1; step <= limit; step++ {
		var next []int32
		for _, cell := range frontier {
			for _, neighbor := range mesh.Neighbors(cell) {
				if ring[neighbor] < 0 {
					ring[neighbor] = int8(step)
					next = append(next, neighbor)
				}
			}
		}
		frontier = next
	}
	return ring
}

// levelRouter returns a router for the roads across a map as it stands, with no roads yet, to which the going is the
// same everywhere.
func levelRouter(m *Map) *roadRouter {
	return newRoadRouter(m, slices.Repeat([]float64{1}, len(m.Mesh.Pos)))
}

// TestRoadsGoAround checks that a road goes around a hill that stands in its way rather than over it.
func TestRoadsGoAround(t *testing.T) {
	c := check.New(t)
	m := levelLand(sphere.NewIcosphere(5))
	route := func() []int32 {
		// The road runs from one cell to another eight steps away.
		const from = 100
		cells, _ := levelRouter(m).route(from, int32(slices.Index(rings(m.Mesh, []int32{from}, 8), 8)))
		return cells
	}
	flat := route()
	c.Equal(9, len(flat))
	hill := flat[3:6]
	for _, cell := range hill {
		m.Elevation[cell] = 100000
	}
	around := route()
	c.True(len(around) > len(flat), "the road has %d cells with a hill in its way and %d without", len(around), len(flat))
	for _, cell := range hill {
		c.False(slices.Contains(around, cell), "the road goes over the hill at cell %d", cell)
	}
}

// TestRoadsKeepToLimit checks that where following the roads there are would make a road longer than one may be, it is
// built the shorter way instead.
func TestRoadsKeepToLimit(t *testing.T) {
	c := check.New(t)
	m := levelLand(sphere.NewIcosphere(5))
	router := levelRouter(m)
	mesh := m.Mesh
	const from = 100
	to := int32(slices.Index(rings(mesh, []int32{from}, 8), 8))
	ahead := mesh.Pos[to].Sub(mesh.Pos[from])
	aside := mesh.Pos[from].Cross(ahead)
	near := func(along, across float64) int32 {
		return mesh.Nearest(mesh.Pos[from].Add(ahead.Scale(along)).Add(aside.Scale(across)).Normalize(), from)
	}
	// Three roads wind from the one place to the other, first far to one side and then far to the other.
	stops := []int32{from, near(0.25, 0.4), near(0.75, -0.4), to}
	var winding float64
	for i, stop := range stops[1:] {
		_, length := router.route(stops[i], stop)
		winding += length
	}
	limit := roadStray*mesh.Pos[from].AngleTo(mesh.Pos[to])*kmPerRadian + roadMargin
	c.True(winding > limit, "the winding way is only %v km long", winding)
	cells, length := router.route(from, to)
	c.True(len(cells) != 0, "no road is built")
	c.True(length <= limit, "the road is %v km long, where %v is allowed", length, limit)
}

// TestRoadsWander checks that a road across a plain does not keep to the straight line between its ends, even where
// that is a line of the mesh, and is still no longer than a road may be.
func TestRoadsWander(t *testing.T) {
	c := check.New(t)
	// The plain is as finely divided as a region is, and the road runs for 95 cells along a line of its mesh.
	world := sphere.NewIcosphere(5)
	m := levelLand(world.Refine([]int32{100}, 1, 7))
	router := levelRouter(m)
	mesh := m.Mesh
	from := mesh.Carried(100)
	before, to := from, mesh.Neighbors(from)[0]
	for range 94 {
		around := mesh.Neighbors(to)
		before, to = to, around[(slices.Index(around, before)+3)%len(around)]
	}
	apart := mesh.Pos[from].AngleTo(mesh.Pos[to]) * kmPerRadian
	// straight returns the length of the longest stretch of the road that keeps to one line, and the length of the
	// road, in kilometers.
	straight := func() (longest, length float64) {
		cells, length := router.route(from, to)
		var run float64
		var heading sphere.Vec3
		for i, cell := range cells[1:] {
			step := mesh.Pos[cell].Sub(mesh.Pos[cells[i]])
			if step.Dot(heading) < 0.9*step.Length()*heading.Length() {
				run = 0
			}
			run += step.Length() * kmPerRadian
			heading = step
			longest = max(longest, run)
		}
		return longest, length
	}
	longest, length := straight()
	c.True(longest > 0.99*apart && length < 1.01*apart, "where the going is the same everywhere, the road is %v km long",
		length)

	router = newRoadRouter(m, roadGoing(m, seed.New("wander")))
	longest, length = straight()
	c.True(longest < apart/2, "the road runs straight for %v of the %v km between its ends", longest, apart)
	limit := roadStray*apart + roadMargin
	c.True(length <= limit, "the road is %v km long, where %v is allowed", length, limit)
}

// TestRoadRooms checks that the rooms of two roads reach each other whenever a cell that the search for the one may
// change is one that the search for the other may change or read, which is what keeps the two from being sought at the
// same time.
func TestRoadRooms(t *testing.T) {
	mesh := sphere.NewIcosphere(5)
	gap := roadGap * sphere.Spacing(mesh.Level)
	// The roads run for ten steps along one line of the mesh, each starting a step further along it than the last.
	const length = 10
	line := []int32{100, mesh.Neighbors(100)[0]}
	for len(line) < 4*length {
		last := len(line) - 1
		around := mesh.Neighbors(line[last])
		line = append(line, around[(slices.Index(around, line[last-1])+3)%len(around)])
	}
	// changes returns whether a search for a road between two cells may change each cell, which it may if a road of
	// the length allowed could run through the cell.
	changes := func(a, b int32) []bool {
		most := roadMost(mesh.Pos[a], mesh.Pos[b]) / kmPerRadian
		may := make([]bool, len(mesh.Pos))
		for i, p := range mesh.Pos {
			may[i] = p.Sub(mesh.Pos[a]).Length()+p.Sub(mesh.Pos[b]).Length() <= most
		}
		return may
	}
	first := changes(line[0], line[length])
	room := roomFor(mesh.Pos[line[0]], mesh.Pos[line[length]])
	together, apart := 0, 0
	for start := range len(line) - length {
		a, b := line[start], line[start+length]
		second := changes(a, b)
		// A search reads the cells beside those that it may change.
		meet := false
		for i := range mesh.Pos {
			if !first[i] {
				continue
			}
			meet = meet || second[i]
			for _, beside := range mesh.Neighbors(int32(i)) {
				meet = meet || second[beside]
			}
		}
		reaches := room.reaches(roomFor(mesh.Pos[a], mesh.Pos[b]), gap)
		if meet && !reaches {
			t.Errorf("the room of a road %d steps along does not reach one that its search has cells in common with", start)
		}
		if reaches {
			together++
		} else {
			apart++
		}
	}
	if together == 0 || apart == 0 {
		t.Errorf("%d rooms reach the first and %d do not", together, apart)
	}
	// Two roads whose searches may each change one cell alone have to do with each other if those cells are neighbors.
	for i, p := range mesh.Pos {
		for _, beside := range mesh.Neighbors(int32(i)) {
			if q := mesh.Pos[beside]; !roomFor(p, p).reaches(roomFor(q, q), gap) {
				t.Fatalf("the rooms of roads from cells %d and %d, which are neighbors, do not reach each other", i, beside)
			}
		}
	}
}

func TestRegionNames(t *testing.T) {
	c := check.New(t)
	s := smallWorld("hydrology")
	// The region is the first with several cities.
	at := -1
	generate := func() *Map {
		atlas := NewAtlas(s)
		continent, err := atlas.Node(t.Context(), "c1", nil)
		c.NoError(err)
		if at < 0 {
			at = slices.IndexFunc(continent.Regions, func(one Region) bool { return len(one.Cities) > 2 })
		}
		m, err := atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[at].ID), nil)
		c.NoError(err)
		return m
	}
	m := generate()
	continent := m.Parent
	// names returns the names of the region's settlements, lakes and rivers, in a fixed order.
	names := func(m *Map) []string {
		all := make([]string, 0, len(m.Settlements)+len(m.Lakes)+len(m.Rivers))
		for i := range m.Settlements {
			all = append(all, m.Settlements[i].Name)
		}
		for i := range m.Lakes {
			all = append(all, m.Lakes[i].Name)
		}
		for i := range m.Rivers {
			all = append(all, m.Rivers[i].Name)
		}
		return all
	}

	// The map is called what the continent's map calls the region, and a city what it is called there. A town or a
	// village has a name that nothing on that map has, and that no other place in the region has.
	c.Equal(continent.Regions[at].Name, m.Name)
	seen := map[string]bool{continent.Name: true}
	for i := range continent.Regions {
		seen[continent.Regions[i].Name] = true
	}
	for i := range continent.Cities {
		seen[continent.Cities[i].Name] = true
	}
	there := make(map[string]bool)
	for i := range continent.Lakes {
		there[continent.Lakes[i].Name] = true
	}
	for i := range continent.Rivers {
		there[continent.Rivers[i].Name] = true
	}
	fresh := func(kind string, i int, name string) {
		c.True(name != "" && !seen[name] && !there[name], "%s %d has the name %q, which is another's or none", kind, i, name)
		seen[name] = true
	}
	for i := range m.Settlements {
		if one := &m.Settlements[i]; one.City != None {
			c.Equal(continent.Cities[one.City].Name, one.Name)
		} else {
			fresh("settlement", i, one.Name)
		}
	}
	// A lake or a river that the continent's map has is called what it is there. Of the rest, one that starts on the
	// region's land has a name of its own, and one that starts elsewhere has none.
	home := regionHome(m, int32(at), m.Mesh.Lineage())
	kept, own, nameless := 0, 0, 0
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		switch {
		case lake.Parent != None:
			c.Equal(continent.Lakes[lake.Parent].Name, lake.Name)
			kept++
		case home[lake.Cells[0]] == None:
			c.Equal("", lake.Name)
			nameless++
		default:
			fresh("lake", i, lake.Name)
			own++
		}
	}
	named := make(map[int32]bool)
	for i := range m.Rivers {
		river := &m.Rivers[i]
		switch {
		case river.Parent != None && !named[river.Parent]:
			named[river.Parent] = true
			c.Equal(continent.Rivers[river.Parent].Name, river.Name)
			kept++
		case home[river.Cells[0]] == None:
			c.Equal("", river.Name)
			nameless++
		default:
			fresh("river", i, river.Name)
			own++
		}
	}
	c.True(kept > 0 && own > 0 && nameless > 0, "%d lakes and rivers are the continent's, %d the region's and %d another's",
		kept, own, nameless)

	// A name given in the spec replaces the generated one, and leaves every other name as it was. A place that the
	// spec adds has the name it is given there, or one of its own.
	renamed := len(m.Settlements) - 3
	s.SetNode(m.Path.Child(m.Settlements[renamed].ID), spec.Node{Name: "Highgate"})
	want := names(m)
	want[renamed] = "Highgate"
	c.Equal(want, names(generate()))

	lat, lon := m.Mesh.Pos[m.Settlements[renamed].Cell].LatLon()
	s.SetNode(m.Path, spec.Node{Settlements: []spec.Placed{
		{ID: "p1", Name: "Lowgate", Lat: lat, Lon: lon, Population: 20},
		{ID: "p2", Lat: lat + 0.5, Lon: lon, Population: 10},
	}})
	added := generate().Settlements
	count := len(added)
	c.Equal("Lowgate", added[count-2].Name)
	c.True(added[count-1].ID == "p2" && added[count-1].Name != "" && !seen[added[count-1].Name],
		"the place that was added is called %q", added[count-1].Name)
}
