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
	"testing"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestNavigatorRows(t *testing.T) {
	c := check.New(t)
	newWorld := func(path string) *WorldDockable { return &WorldDockable{path: path, mapView: &MapView{}} }
	describe := func(roots []*navigatorRow) []string {
		var got []string
		for _, root := range roots {
			got = append(got, root.title)
			for _, child := range root.children {
				c.Equal(root, child.parent)
				got = append(got, "  "+child.title+" "+child.CellDataForSort(navigatorIDColumn))
			}
		}
		return got
	}
	ten := newWorld("/worlds/World 10.genesis")
	two := newWorld("/worlds/World 2.genesis")
	var n navigatorRows
	c.Equal([]string{"World 2", "World 10"}, describe(n.update([]*WorldDockable{ten, two})), "none generated yet")

	ten.mapView.wanted.m = &gen.Map{Continents: []gen.Continent{{ID: "c1", Name: "Ard"}, {ID: "c2", Name: "Bel"}}}
	before := n.update([]*WorldDockable{ten, two})
	c.Equal([]string{"World 2", "World 10", "  Ard c1", "  Bel c2"}, describe(before))

	// A node that is still there keeps its row, even though its name, and its world's, have changed.
	before[1].SetOpen(false)
	ten.path = "/worlds/Again.genesis"
	ten.mapView.wanted.m = &gen.Map{Continents: []gen.Continent{{ID: "c1", Name: "Cor"}}}
	continentID := before[1].children[0].ID()
	after := n.update([]*WorldDockable{ten, two})
	c.Equal([]string{"Again", "  Cor c1", "World 2"}, describe(after))
	c.Equal(before[1].ID(), after[0].ID())
	c.False(after[0].IsOpen())
	c.Equal(continentID, after[0].children[0].ID())

	c.Equal([]string{"World 2"}, describe(n.update([]*WorldDockable{two})), "a closed world has no row")
}
