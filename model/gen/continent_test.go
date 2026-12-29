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
	"testing"

	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestRefine(t *testing.T) {
	c := check.New(t)
	s := smallWorld("refine")
	m := generateNodeThrough(t, s, "c1", "refine")
	world := m.Parent
	mesh := m.Mesh
	c.Equal(world.Mesh.Level+spec.DefaultContinentMeshLevel-spec.DefaultWorldMeshLevel, mesh.Level)
	c.Equal(world.Continents[0].Name, m.Name)

	// All of the continent is in the map, and whole.
	for _, cell := range world.Continents[0].Cells {
		if i := mesh.Carried(cell); i == sphere.NoVertex || !mesh.Complete(i) {
			t.Fatalf("cell %d of the continent is not whole in its map", cell)
		}
	}

	// The world's cells keep their heights, and the cells between them are not simply level with them.
	sameAtCarried := func(other *Map) {
		for i, source := range other.Mesh.Source {
			if other.Elevation[i] != world.Elevation[source] {
				t.Fatalf("cell %d has a height of %v, where the world has %v", i, other.Elevation[i], world.Elevation[source])
			}
		}
	}
	sameAtCarried(m)

	// Whatever is below sea level is joined to the sea the world has, or to the sea beyond the map.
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

	// Generating the continent afresh changes the detail and nothing of the world.
	s.SetNode("c1", spec.Node{Reroll: 1})
	rerolled := generateNodeThrough(t, s, "c1", "refine")
	c.Equal(world.Elevation, rerolled.Parent.Elevation)
	sameAtCarried(rerolled)
	c.NotEqual(m.Elevation, rerolled.Elevation)

	_, err := NewAtlas(s).Node(t.Context(), "c99", nil)
	c.HasError(err)
}

// TestRerollLeavesSiblings checks that generating one continent afresh changes that continent's map and no other's.
func TestRerollLeavesSiblings(t *testing.T) {
	c := check.New(t)
	s := smallWorld("refine")
	digests := func() (first, second string) {
		atlas := NewAtlas(s)
		var maps [2]*Map
		for i, path := range []spec.Path{"c1", "c2"} {
			var err error
			if maps[i], err = atlas.Node(t.Context(), path, nil); err != nil {
				t.Fatal(err)
			}
		}
		return digest(maps[0]), digest(maps[1])
	}
	first, second := digests()
	s.SetNode("c1", spec.Node{Reroll: 1})
	rerolledFirst, rerolledSecond := digests()
	c.NotEqual(first, rerolledFirst)
	c.Equal(second, rerolledSecond)
}
