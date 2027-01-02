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
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// madeUpWorld returns a map of the world with the given height at each place, a climate that has the given rain, in
// millimeters a year, everywhere and is as warm as the height allows, and its water drained.
func madeUpWorld(t *testing.T, rain float64, height func(p sphere.Vec3) float64) *Map {
	t.Helper()
	mesh := sphere.NewIcosphere(4)
	count := len(mesh.Pos)
	all := func(value float64) []float64 { return slices.Repeat([]float64{value}, count) }
	m := &Map{Mesh: mesh, Elevation: all(0), MeanTemperature: all(0), AnnualPrecipitation: all(rain)}
	for season := range SeasonCount {
		m.Temperature[season] = all(0)
		m.Precipitation[season] = all(rain / SeasonCount)
	}
	for i, p := range mesh.Pos {
		m.Elevation[i] = height(p)
		m.MeanTemperature[i] = seaLevelWarmth - lapsePerMeter*max(m.Elevation[i], 0)
		for season := range SeasonCount {
			m.Temperature[season][i] = m.MeanTemperature[i]
		}
	}
	if err := hydrology(&StageCtx{Context: t.Context(), Map: m}); err != nil {
		t.Fatal(err)
	}
	return m
}

// refineMadeUp returns the context to drain a map of the given cells of a made-up world in, with no halo around them
// and no detail added to the land.
func refineMadeUp(t *testing.T, parent *Map, cells []int32, seedText string) *StageCtx {
	t.Helper()
	m := &Map{Parent: parent, Path: "c1", Mesh: parent.Mesh.Refine(cells, 0, 3)}
	// The heights are the parent's, taken straight from the corners of the parent's triangle that holds each cell.
	lineage := m.Mesh.Lineage()
	m.Elevation = make([]float64, len(m.Mesh.Pos))
	for i := range m.Elevation {
		for k, corner := range lineage.Corners[i] {
			if corner != sphere.NoVertex {
				m.Elevation[i] += lineage.Weights[i][k] * parent.Elevation[m.Mesh.Source[corner]]
			}
		}
	}
	ctx := &StageCtx{Context: t.Context(), Map: m, Parent: parent, Seed: seed.New(seedText)}
	if err := downscale(ctx); err != nil {
		t.Fatal(err)
	}
	return ctx
}

// TestWaterFromBeyondEdge checks that a map that shows only a part of what drains through one of its parent's cells
// has as much water there as the parent does, no more and no less.
func TestWaterFromBeyondEdge(t *testing.T) {
	cone := func(p sphere.Vec3) float64 {
		if p.Z < -0.5 {
			return -1000
		}
		return 200 + 2000*(p.Z+0.5)
	}
	ring := func(p sphere.Vec3) float64 {
		if p.Z > 0.8 && p.Z < 0.87 {
			return 500
		}
		return cone(p)
	}
	// lakeCells returns the cells for which show is true, given how far each lies from the pole toward the outlet of
	// the world's lake and to the side of that, and the outlet.
	lakeCells := func(t *testing.T, world *Map, show func(ahead, aside float64) bool) (cells []int32, at int32) {
		t.Helper()
		if len(world.Lakes) != 1 || world.Lakes[0].Outlet == None {
			t.Fatal("the world does not have one lake that spills")
		}
		at = world.Lakes[0].Outlet
		out := world.Mesh.Pos[at]
		out = out.Scale(1 / math.Hypot(out.X, out.Y))
		for i, p := range world.Mesh.Pos {
			if p.Z > 0.7 && show(p.X*out.X+p.Y*out.Y, p.X*out.Y-p.Y*out.X) {
				cells = append(cells, int32(i))
			}
		}
		return cells, at
	}
	for _, tc := range []struct {
		name   string
		height func(p sphere.Vec3) float64
		// rain is how much falls everywhere, in millimeters a year, if not 2,000.
		rain float64
		// most is the largest share of the parent's water that the map may have, if not 1.2.
		most float64
		// course is the least flow, in cubic meters a second, that a course is kept for, if not that of a continent.
		course float64
		// again is true to go on to compare a map of only that cell, made from the map, with the map.
		again bool
		// pick returns the cells of the world to map, and the one of them to compare the water of.
		pick func(t *testing.T, world *Map) (cells []int32, at int32)
	}{
		{
			name: "a lake that the edge cuts",
			height: func(p sphere.Vec3) float64 {
				if p.Z > 0.95 {
					return 500
				}
				return cone(p)
			},
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				return lakeCells(t, world, func(ahead, _ float64) bool { return ahead > 0.1 })
			},
		},
		{
			// The lake is a ring, of which the map shows the part with the outlet and the part across from it.
			name: "a lake that the edge cuts in two",
			height: func(p sphere.Vec3) float64 {
				if p.Z > 0.87 && p.Z < 0.97 {
					return 500
				}
				return cone(p)
			},
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				return lakeCells(t, world, func(_, aside float64) bool { return math.Abs(aside) < 0.15 })
			},
		},
		{
			// The map shows the whole of the cells above and below one that the largest river runs through.
			name:   "a river that touches the edge",
			height: cone,
			pick: func(_ *testing.T, world *Map) (cells []int32, at int32) {
				river := world.Rivers[0].Cells
				k := len(river) - 4
				return []int32{river[k-1], river[k+1]}, river[k]
			},
		},
		{
			// The map shows the whole of a cell that drains into the one the course starts at, and has too little water
			// for a course of its own.
			name:   "a stream too small for a course that joins one at the edge",
			height: cone,
			rain:   450,
			most:   1.001,
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				course := pinnings[level.Continent].course
				for i, at := range world.Downhill {
					if at != None && world.Flow[i] > course/3 && world.Flow[i] < course && world.Flow[at] >= course {
						return []int32{int32(i), world.Downhill[at]}, at
					}
				}
				t.Fatal("the world has no such stream")
				return nil, None
			},
		},
		{
			// The map shows the whole of only the cell where the stream and the course meet.
			name:   "a stream too small for a course that joins one within the map",
			height: cone,
			course: 100000,
			again:  true,
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				world.Rivers = nil
				for i, at := range world.Downhill {
					if at != None && world.Flow[i] < 100000 && world.Flow[at] > 200000 && world.Flow[i] > world.Flow[at]/4 {
						return []int32{at}, at
					}
				}
				t.Fatal("the world has no such stream")
				return nil, None
			},
		},
		{
			// The map shows the whole of only the last cell before the sea.
			name:   "a stream too small for a course that crosses the map to the sea",
			height: cone,
			most:   1.001,
			course: math.Inf(1),
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				world.Rivers = nil
				at = None
				for i, down := range world.Downhill {
					if down != None && world.Elevation[down] < 0 && (at == None || world.Flow[i] > world.Flow[at]) {
						at = int32(i)
					}
				}
				return []int32{at}, at
			},
		},
		{
			// The lake is a ring around an island. The water of the middle of the island, which lies beyond the edge,
			// crosses whole cells on its way to the lake.
			name:   "streams too small for a course that cross the map to a lake that the edge cuts",
			height: ring,
			course: math.Inf(1),
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				world.Rivers = nil
				return lakeCells(t, world, func(ahead, aside float64) bool {
					return ahead > -0.4 && math.Hypot(ahead, aside) > 0.3
				})
			},
		},
		{
			// The lake is a ring around an island, which lies beyond the edge.
			name:   "streams too small for a course that run into a lake that lies whole on the map",
			height: ring,
			course: math.Inf(1),
			pick: func(t *testing.T, world *Map) (cells []int32, at int32) {
				t.Helper()
				world.Rivers = nil
				_, at = lakeCells(t, world, func(_, _ float64) bool { return true })
				return world.Lakes[0].Cells, at
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			world := madeUpWorld(t, cmp.Or(tc.rain, 2000), tc.height)
			cells, at := tc.pick(t, world)
			ctx := refineMadeUp(t, world, cells, "edge")
			how := pinnings[level.Continent]
			how.course = cmp.Or(tc.course, how.course)
			for {
				c.NoError(drain(ctx, pin(ctx, how), how.rivers))
				m := ctx.Map
				checkDrainage(t, m, 0, false)
				checkWarmth(t, m)
				cell := m.Mesh.Carried(at)
				if on := m.Lake[cell]; on != None {
					cell = m.Lakes[on].Outlet
				}
				share := m.Flow[cell] / m.Parent.Flow[at]
				c.True(share > 0.9 && share < cmp.Or(tc.most, 1.2), "the map has %v times the water its parent has there", share)
				if !tc.again || m.Parent != world {
					break
				}
				at = cell
				ctx = refineMadeUp(t, m, []int32{at}, "again")
			}
		})
	}
}

// TestEdgeDrainsWhatNothingElseDoes checks that a map whose land has nothing to drain to but its edge has all of it
// drain there, though only the land beside the edge may drain off it.
func TestEdgeDrainsWhatNothingElseDoes(t *testing.T) {
	// The land slopes down to a sea that is far from what the map shows.
	world := madeUpWorld(t, 2000, func(p sphere.Vec3) float64 {
		if p.Z < -0.5 {
			return -1000
		}
		return 200 + 2000*(p.Z+0.5)
	})
	world.Rivers = nil
	var cells []int32
	for i, steps := range rings(world.Mesh, []int32{world.Mesh.Nearest(sphere.FromLatLon(20, 0), 0)}, 3) {
		if steps >= 0 {
			cells = append(cells, int32(i))
		}
	}
	ctx := refineMadeUp(t, world, cells, "edge")
	how := pinning{rivers: pinnings[level.Region].rivers, course: math.Inf(1), edge: true}
	if err := drain(ctx, pin(ctx, how), how.rivers); err != nil {
		t.Fatal(err)
	}
	checkDrainage(t, ctx.Map, 0, false)
}

// TestLandDrainedAboveDryOutlet checks that the land above a lake that a finer map finds to spill nothing, though its
// parent's map has it spill, does not count as draining through the cells below the lake's outlet.
func TestLandDrainedAboveDryOutlet(t *testing.T) {
	world := madeUpWorld(t, 2000, func(p sphere.Vec3) float64 {
		switch {
		case p.Z > 0.95:
			return 500
		case p.Z < -0.5:
			return -1000
		default:
			return 200 + 2000*(p.Z+0.5)
		}
	})
	if len(world.Lakes) != 1 || world.Lakes[0].Outlet == None {
		t.Fatal("the world does not have one lake that spills")
	}
	ctx := refineMadeUp(t, world, world.Lakes[0].Cells, "dry")
	m := ctx.Map
	for i := range m.AnnualPrecipitation {
		m.AnnualPrecipitation[i] = 100
	}
	if err := drainPinned(ctx); err != nil {
		t.Fatal(err)
	}
	outlet := m.Lakes[0].Outlet
	if outlet == None || m.Flow[outlet] != 0 {
		t.Fatal("the lake has no outlet that carries nothing")
	}
	below := m.Downhill[outlet]
	drained := landDrained(m)
	want := m.Mesh.Area[below]
	for _, neighbor := range m.Mesh.Neighbors(below) {
		if m.Downhill[neighbor] == below && neighbor != outlet {
			want += drained[neighbor]
		}
	}
	if math.Abs(drained[below]-want) > 1e-9*want {
		t.Errorf("%v steradians drain through the cell below the outlet, not %v", drained[below], want)
	}
}

// TestLakesShareNoCells checks that a lake that spills straight into the one beside it takes none of that one's cells.
func TestLakesShareNoCells(t *testing.T) {
	world := madeUpWorld(t, 2000, func(p sphere.Vec3) float64 { return 1000 + 100*p.Z })
	mesh := world.Mesh
	// Between them the two lakes cover every corner of the triangles on either side of the course.
	upper := int32(1000)
	around := mesh.Neighbors(upper)
	lower := around[1]
	for i := range world.Lake {
		world.Lake[i] = None
		world.Downhill[i] = None
		world.Flow[i] = 0
	}
	world.Rivers = nil
	world.Lakes = []Lake{
		{Cells: []int32{upper, around[0]}, Level: 1000, Outlet: upper, Parent: None},
		{Cells: []int32{lower, around[2]}, Level: 900, Outlet: None, Parent: None},
	}
	world.Downhill[upper] = lower
	world.Flow[upper] = 1000
	// With this seed, the course from the upper lake to the lower crosses their shores more than once.
	ctx := refineMadeUp(t, world, []int32{upper, lower}, "shore2720")
	holder := make(map[int32]int)
	for k, lake := range pin(ctx, pinnings[level.Continent]).lakes {
		for _, cell := range lake.cells {
			if other, held := holder[cell]; held {
				t.Fatalf("cell %d is in lakes %d and %d", cell, other, k)
			}
			holder[cell] = k
		}
	}
}

// TestCourseWaves checks that a course is in a later wave than any before it that it has an end in common with or that
// leaves the same lake, since the courses of a wave are sought at once.
func TestCourseWaves(t *testing.T) {
	type ends struct{ a, b, lake int32 }
	for _, one := range []struct {
		name    string
		courses []ends
		want    []int32
	}{
		{name: "nothing in common", courses: []ends{{0, 1, None}, {2, 3, None}}, want: []int32{0, 0}},
		{name: "one runs on from the other", courses: []ends{{0, 1, None}, {1, 2, None}}, want: []int32{0, 1}},
		{name: "two run to one cell", courses: []ends{{0, 1, None}, {2, 1, None}, {3, 4, None}}, want: []int32{0, 1, 0}},
		{name: "two leave one lake", courses: []ends{{0, 1, 0}, {2, 3, 0}, {4, 5, 1}}, want: []int32{0, 1, 0}},
		{
			name:    "after the later of two",
			courses: []ends{{0, 1, None}, {1, 2, None}, {3, 0, None}, {3, 2, None}},
			want:    []int32{0, 1, 1, 2},
		},
	} {
		t.Run(one.name, func(t *testing.T) {
			waves := newCourseWaves(6, 2)
			got := make([]int32, len(one.courses))
			for i, c := range one.courses {
				got[i] = waves.add(c.a, c.b, c.lake)
			}
			check.New(t).Equal(one.want, got)
		})
	}
}
