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
	"slices"

	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/sphere"
)

// highways joins each of a continent's cities to those around it by a highway, as roads joins a region's settlements:
// two cities are joined if no third lies between them, each highway takes the cheapest way over the land, and the
// busiest are laid first, so that the lesser ones join them. No highway crosses the sea.
func highways(ctx *StageCtx) error {
	m := ctx.Map
	count := len(m.Cities)
	if count < 2 {
		return nil
	}
	at := make([]int32, count)
	people := make([]int, count)
	for i := range m.Cities {
		at[i] = m.Cities[i].Cell
		people[i] = m.Cities[i].Population
	}
	links := roadLinks(m.Mesh, at, people)
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.2)
	wanted := make([]int32, len(links))
	for i := range wanted {
		wanted[i] = int32(i)
	}
	// The searches that follow want nothing of what the tier's stages have worked out, and take much memory.
	ctx.letGo()
	found, err := newRoadRouter(m, roadGoing(m, ctx.Seed)).join(ctx, at, links, wanted, func(share float64) {
		ctx.Progress(0.2 + 0.8*share)
	})
	if err != nil {
		return err
	}
	for i, one := range links {
		if found[i].cells != nil {
			m.Roads = append(m.Roads, Road{
				Cells:  found[i].cells,
				From:   int32(one.a),
				To:     int32(one.b),
				Length: found[i].length,
				Kind:   road.Highway,
				Parent: None,
			})
		}
	}
	return nil
}

// holdHighways lays the stretches of the continent's highways that cross a region's map, which become the first of
// the map's roads. A stretch finds its own way over the region's finer land, but only among the cells that are nearer
// to a cell of the continent's that the highway runs through, or to one beside it, than to any other. It passes
// through the very cell that the continent's map has it in on either side of the region's border, at every cell
// outside the region and where it leaves the map, so that it meets what the map of any other region makes of it
// wherever that map takes the highway up, and it ends at the region's own city where the highway does. Where the finer
// land has water in its way and no way around that is short enough for a road, it crosses the water.
func holdHighways(ctx *StageCtx, router *roadRouter) {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	if len(parent.Roads) == 0 {
		return
	}
	// seat holds the settlement that each of the continent's cities is on this map, or None.
	seat := make([]int32, len(parent.Cities))
	for i := range seat {
		seat[i] = None
	}
	for i := range m.Settlements {
		if city := m.Settlements[i].City; city != None {
			seat[city] = int32(i)
		}
	}
	own := int32(slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() }))
	// beside holds, for each of the continent's cells, the number of the last stretch whose way it was on or beside.
	lineage := mesh.Lineage()
	beside := make([]int32, len(parent.Mesh.Pos))
	var stretch int32
	within := func(cell int32) bool { return beside[homeCell(mesh, lineage, int(cell))] == stretch }

	var at []int32
	var whole []bool
	var pins []int
	for p := range parent.Roads {
		highway := &parent.Roads[p]
		cells := highway.Cells
		last := len(cells) - 1
		if last < 1 {
			continue
		}
		// at holds the cell of this map that the highway can be held to at each of the continent's cells it runs
		// through, or None, and whole whether the map shows all of that cell of the continent's.
		at = at[:0]
		whole = whole[:0]
		for _, cell := range cells {
			held := mesh.Carried(cell)
			whole = append(whole, held != sphere.NoVertex && mesh.Complete(held))
			if held == sphere.NoVertex || m.Elevation[held] < 0 || m.Lake[held] != None {
				held = None
			}
			at = append(at, held)
		}
		ends := [2]int32{seat[highway.From], seat[highway.To]}
		if ends[0] != None {
			at[0] = m.Settlements[ends[0]].Cell
		}
		if ends[1] != None {
			at[last] = m.Settlements[ends[1]].Cell
		}

		// The map shows a step of the highway if it has both of its cells and the whole of one of them.
		shown := func(k int) bool {
			return (whole[k] || whole[k+1]) && mesh.Carried(cells[k]) != sphere.NoVertex &&
				mesh.Carried(cells[k+1]) != sphere.NoVertex
		}
		for start := 0; start < last; start++ {
			if !shown(start) {
				continue
			}
			end := start + 1
			for end < last && shown(end) {
				end++
			}
			// The stretch is held at the first and the last of its cells that it can be, at each one outside the map's
			// own region, and at those of the region that are next to one outside it.
			first, final := -1, -1
			for k := start; k <= end; k++ {
				if at[k] != None {
					if first < 0 {
						first = k
					}
					final = k
				}
			}
			pins = pins[:0]
			beyond := func(k int) bool { return parent.Region[cells[k]] != own }
			for k := first; k >= 0 && k <= final; k++ {
				if at[k] != None && (k == first || k == final || beyond(k) || (k > start && beyond(k-1)) ||
					(k < end && beyond(k+1))) {
					pins = append(pins, k)
				}
			}
			var one Road
			lay := func() {
				if len(one.Cells) > 1 {
					one.Kind = road.Highway
					one.Parent = int32(p)
					m.Roads = append(m.Roads, one)
				}
				one = Road{From: None, To: None}
			}
			lay()
			for i := 1; i < len(pins); i++ {
				from, to := pins[i-1], pins[i]
				stretch++
				for _, cell := range cells[from : to+1] {
					beside[cell] = stretch
					for _, neighbor := range parent.Mesh.Neighbors(cell) {
						beside[neighbor] = stretch
					}
				}
				way, length := router.along(at[from], at[to], within)
				if way == nil {
					// The finer land has water in the way, so the stretch may go further afield.
					way, length = router.route(at[from], at[to])
				}
				if way == nil {
					// No way around is short enough, so the stretch crosses the water.
					way, length = router.across(at[from], at[to], within)
				}
				if way == nil {
					lay()
					continue
				}
				if len(one.Cells) == 0 {
					one.Cells = append(one.Cells, way[0])
					if from == 0 {
						one.From = ends[0]
					}
				}
				one.Cells = append(one.Cells, way[1:]...)
				one.Length += length
				if to == last {
					one.To = ends[1]
				}
			}
			lay()
			start = end - 1
		}
	}
}

// homeCell returns the cell of the parent's map that a cell of a map is nearest to.
func homeCell(mesh *sphere.Mesh, lineage *sphere.Lineage, cell int) int32 {
	var most float64
	nearest := int32(None)
	for k, corner := range lineage.Corners[cell] {
		if corner != sphere.NoVertex && lineage.Weights[cell][k] > most {
			most = lineage.Weights[cell][k]
			nearest = mesh.Source[corner]
		}
	}
	return nearest
}
