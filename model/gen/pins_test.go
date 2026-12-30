// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// madeUpWorld returns a map of the world with the given height at each place, a climate that is wet everywhere and as
// warm as the height allows, and its water drained.
func madeUpWorld(t *testing.T, height func(p sphere.Vec3) float64) *Map {
	t.Helper()
	mesh := sphere.NewIcosphere(4)
	count := len(mesh.Pos)
	all := func(value float64) []float64 { return slices.Repeat([]float64{value}, count) }
	m := &Map{Mesh: mesh, Elevation: all(0), MeanTemperature: all(0), AnnualPrecipitation: all(2000)}
	for season := range SeasonCount {
		m.Temperature[season] = all(0)
		m.Precipitation[season] = all(2000.0 / SeasonCount)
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
	down := newDescent(parent.Mesh, m.Mesh)
	m.Elevation = make([]float64, len(m.Mesh.Pos))
	for i := range m.Elevation {
		m.Elevation[i] = down.weigh(parent.Elevation, i)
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			world := madeUpWorld(t, tc.height)
			cells, at := tc.pick(t, world)
			ctx := refineMadeUp(t, world, cells, "edge")
			c.NoError(drainPinned(ctx))
			m := ctx.Map
			checkDrainage(t, m, 0)
			checkWarmth(t, m)
			cell := m.Mesh.Carried(at)
			if on := m.Lake[cell]; on != None {
				cell = m.Lakes[on].Outlet
			}
			share := m.Flow[cell] / world.Flow[at]
			c.True(share > 0.9 && share < 1.2, "the map has %v times the water the world has there", share)
		})
	}
}

// TestLakesShareNoCells checks that a lake that spills straight into the one beside it takes none of that one's cells.
func TestLakesShareNoCells(t *testing.T) {
	world := madeUpWorld(t, func(p sphere.Vec3) float64 { return 1000 + 100*p.Z })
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
	for k, lake := range pin(ctx, pinnings[level.Continent].course).lakes {
		for _, cell := range lake.cells {
			if other, held := holder[cell]; held {
				t.Fatalf("cell %d is in lakes %d and %d", cell, other, k)
			}
			holder[cell] = k
		}
	}
}
