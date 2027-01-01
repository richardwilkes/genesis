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
	"testing"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestNavigatorRows(t *testing.T) {
	c := check.New(t)
	newWorld := func(path string) *WorldDockable {
		return &WorldDockable{path: path, spec: spec.New("rows", gen.Version), mapView: &MapView{}}
	}
	var describe func(rows []*navigatorRow) []string
	describe = func(rows []*navigatorRow) []string {
		var got []string
		for _, row := range rows {
			title := row.title
			if row.parent != nil {
				title += " " + row.CellDataForSort(navigatorIDColumn)
			}
			got = append(got, title)
			for _, child := range row.children {
				c.Equal(row, child.parent)
			}
			for _, line := range describe(row.children) {
				got = append(got, "  "+line)
			}
		}
		return got
	}
	ten := newWorld("/worlds/World 10.genesis")
	two := newWorld("/worlds/World 2.genesis")
	var n navigatorRows
	c.Equal([]string{"World 2", "World 10"}, describe(n.update([]*WorldDockable{ten, two})), "none generated yet")

	ten.mapView.wanted.scene = render.NewScene(&gen.Map{
		Continents: []gen.Continent{{ID: "c1", Name: "Ard"}, {ID: "c2", Name: "Bel"}},
	})
	before := n.update([]*WorldDockable{ten, two})
	c.Equal([]string{"World 2", "World 10", "  Ard c1", "  Bel c2"}, describe(before))

	// A continent whose own map has been generated holds its regions, and each of those its cities, which are not
	// shown until asked for. The cities that the spec removes follow the rest, as do the settlements that it adds,
	// whether or not a map has them yet.
	mesh := sphere.NewIcosphere(0)
	ten.nodes = map[spec.Path]*nodeMap{"c2": {m: &gen.Map{
		Mesh:    mesh,
		Regions: []gen.Region{{ID: "r1", Name: "Dun", Cities: []int32{1, 0}}, {ID: "r2", Name: "Eth"}},
		Cities:  []gen.City{{ID: "s2", Name: "Fen"}, {ID: "s1", Name: "Gar"}},
		Removed: []gen.City{{ID: "s3", Name: "Hob"}},
	}}}
	ten.spec.SetNode("c2/r1/s3", spec.Node{Removed: true})
	ten.spec.SetNode("c2/r2", spec.Node{Settlements: []spec.Placed{{ID: "p1", Name: "Ilk"}, {ID: "p2"}}})
	listed := n.update([]*WorldDockable{ten, two})
	c.Equal([]string{
		"World 2", "World 10", "  Ard c1", "  Bel c2",
		"    Dun r1", "      Gar s1", "      Fen s2", "      Hob (removed) s3",
		"    Eth r2", "      Ilk p1", "      p2 p2",
	}, describe(listed))
	bel := listed[1].children[1]
	c.True(bel.IsOpen())
	c.False(bel.children[0].IsOpen())
	c.Equal(spec.Path("c2/r1/s1"), bel.children[0].children[0].path)

	// A region whose own map is kept holds that map's settlements instead. One that the spec has just removed is still
	// there, as is one that it no longer removes, but neither one that it no longer adds nor one that another stands
	// in the way of.
	ten.nodes["c2/r1"] = &nodeMap{m: &gen.Map{
		Mesh:        mesh,
		Settlements: []gen.Settlement{{ID: "s2", Name: "Fen"}, {ID: "s9", Name: "Jot"}, {ID: "p7", Name: "Old"}},
		Dropped:     []gen.Settlement{{ID: "s10", Name: "Kip", Removed: true}, {ID: "s11", Name: "Lum"}},
	}}
	ten.spec.SetNode("c2/r1/s9", spec.Node{Removed: true})
	c.Equal([]string{"Fen s2", "Jot (removed) s9", "Hob (removed) s3", "Kip s10"},
		describe(n.update([]*WorldDockable{ten, two})[1].children[1].children[0].children))
	ten.nodes = nil
	ten.spec.Nodes = nil

	// A node that is still there keeps its row, even though its name, and its world's, have changed.
	before[1].SetOpen(false)
	ten.path = "/worlds/Again.genesis"
	ten.mapView.wanted.scene = render.NewScene(&gen.Map{Continents: []gen.Continent{{ID: "c1", Name: "Cor"}}})
	continentID := before[1].children[0].ID()
	after := n.update([]*WorldDockable{ten, two})
	c.Equal([]string{"Again", "  Cor c1", "World 2"}, describe(after))
	c.Equal(before[1].ID(), after[0].ID())
	c.False(after[0].IsOpen())
	c.Equal(continentID, after[0].children[0].ID())

	c.Equal([]string{"World 2"}, describe(n.update([]*WorldDockable{two})), "a closed world has no row")
}
