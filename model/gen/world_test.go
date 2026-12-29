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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/boundary"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

// generateThrough returns the world map of the spec as it stands once the named stage has run.
func generateThrough(t *testing.T, s *spec.Spec, stage string) *Map {
	t.Helper()
	stages := pipelines[level.World]
	for i := range stages {
		if stages[i].Name == stage {
			m, err := newAtlas(s, map[level.Level][]Stage{level.World: stages[:i+1]}).Node(t.Context(), spec.WorldPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			return m
		}
	}
	t.Fatalf("no stage named %q", stage)
	return nil
}

// smallWorld returns a spec for a world coarse enough to generate quickly.
func smallWorld(seedText string) *spec.Spec {
	s := spec.New(seedText, Version)
	s.World.MeshLevel.World = new(5)
	return s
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
