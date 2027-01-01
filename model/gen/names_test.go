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
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/spec"
)

// TestSpecLeavesOtherNames checks that what the spec names, adds or changes leaves every other name as it was, even
// where a river would be given the name that is generated for the place if that were free.
func TestSpecLeavesOtherNames(t *testing.T) {
	// The name that is generated for each of the two places added to the region is the same one. It is short, which
	// makes a rival quick to find, as are that of the renamed region and the next one for the village s14.
	const (
		region  = spec.Path("c1/r4")
		added   = region + "/p1"
		twin    = region + "/p128"
		renamed = spec.Path("c1/r57")
	)
	continent := generateWithID(t, "c1", nil, None, 0)
	language := continent.Parent.Continents[0].Language
	if world := continent.Parent.Seed; addedName(world, language, added) != addedName(world, language, twin) {
		t.Fatalf("the names generated for %s and %s differ", added, twin)
	}
	at := slices.IndexFunc(continent.Regions, func(one Region) bool { return one.ID == region.ID() })
	lat, lon := continent.Mesh.Pos[continent.Regions[at].Cells[5]].LatLon()
	add := func(kind settlement.Kind, name string, populations ...int) map[spec.Path]spec.Node {
		places := make([]spec.Placed, len(populations))
		for i, population := range populations {
			id := []spec.Path{added, twin}[i].ID()
			places[i] = spec.Placed{ID: id, Lat: lat, Lon: lon, Kind: kind, Population: population}
		}
		places[0].Name = name
		return map[spec.Path]spec.Node{region: {Settlements: places}}
	}
	// alone returns what add does, but for the first of the places.
	alone := func(kind settlement.Kind, populations ...int) map[spec.Path]spec.Node {
		return map[spec.Path]spec.Node{region: {Settlements: add(kind, "", populations...)[region].Settlements[1:]}}
	}
	named := func(path spec.Path) map[spec.Path]spec.Node { return map[spec.Path]spec.Node{path: {Name: "Highgate"}} }
	for _, one := range []struct {
		name   string
		path   spec.Path
		before map[spec.Path]spec.Node
		after  map[spec.Path]spec.Node
		// changed is the only thing whose name may differ, if anything's may.
		changed spec.Path
		// rival is true to have one of the map's rivers offered the name that is generated for what changed.
		rival bool
		// own is true to have the spec give what changed the name that is generated for it, and to have one of the
		// map's rivers offered the name that would come next.
		own bool
		// as is what has the name, before the change, that the spec gives what changed, if it is not in after.
		as string
	}{
		{name: "naming a continent, on the world's map", after: named("c1"), changed: "c1", rival: true},
		{name: "naming a continent, on its own map", path: "c1", after: named("c1"), changed: "c1", rival: true},
		{name: "naming a continent, on a region's map", path: region, after: named("c1"), changed: "c1", rival: true},
		{name: "naming a region, on its own map", path: renamed, after: named(renamed), changed: renamed, rival: true},
		{
			name:    "adding a city, on its continent's map",
			path:    "c1",
			after:   add(settlement.City, "", 50000),
			changed: added,
			rival:   true,
		},
		{
			name:    "adding a city, on its region's map",
			path:    region,
			after:   add(settlement.City, "", 50000),
			changed: added,
			rival:   true,
		},
		{
			name:    "adding a village, on its region's map",
			path:    region,
			after:   add(settlement.Village, "", 1000),
			changed: added,
			rival:   true,
		},
		{
			name:    "adding a city beside one that is given the same name",
			path:    "c1",
			before:  alone(settlement.City, 60000, 50000),
			after:   add(settlement.City, "", 60000, 50000),
			changed: added,
		},
		{
			name:    "adding a village beside one that is given the same name",
			path:    region,
			before:  alone(settlement.Village, 1000, 900),
			after:   add(settlement.Village, "", 1000, 900),
			changed: added,
		},
		{
			name:   "changing which of two added cities in a cell is the larger",
			path:   "c1",
			before: add(settlement.City, "", 60000, 50000),
			after:  add(settlement.City, "", 40000, 50000),
		},
		{
			name:    "naming one of two added cities in a cell",
			path:    "c1",
			before:  add(settlement.City, "", 60000, 50000),
			after:   add(settlement.City, "Highgate", 60000, 50000),
			changed: added,
		},
		{
			name:    "naming one of two added villages in a cell",
			path:    region,
			before:  add(settlement.Village, "", 1000, 900),
			after:   add(settlement.Village, "Highgate", 1000, 900),
			changed: added,
		},
		{name: "naming a region as it is named already", path: "c1", changed: "c1/r66", own: true},
		{name: "naming a village as it is named already", path: region, changed: region + "/s14", own: true},
		{name: "naming a continent as one of its regions is named", path: "c1", changed: "c1", as: "c1/r66"},
		{name: "naming a region as a city is named", path: "c1", changed: "c1/r66", as: "c1/r2/s1"},
		{name: "naming a region as a village in another is named", path: region, changed: renamed, as: "c1/r4/s3"},
		{name: "naming a village as another is named", path: region, changed: region + "/s4", as: "c1/r4/s3"},
	} {
		t.Run(one.name, func(t *testing.T) {
			t.Parallel()
			before := generateWithID(t, one.path, one.before, None, 0)
			river, id := None, uint64(0)
			if one.own {
				one.after = map[spec.Path]spec.Node{one.changed: {Name: allNames(before)[string(one.changed)]}}
				river, id = rivalRiver(t, before, nextName(t, before, one.changed))
				before = generateWithID(t, one.path, one.before, river, id)
			}
			if one.as != "" {
				name := allNames(before)[one.as]
				if name == "" {
					t.Fatalf("%s has no name", one.as)
				}
				one.after = map[spec.Path]spec.Node{one.changed: {Name: name}}
			}
			after := generateWithID(t, one.path, one.after, river, id)
			if one.rival {
				// What is added has a name only after the change, and what is named has its generated one before it.
				name := allNames(before)[string(one.changed)]
				if name == "" {
					name = allNames(after)[string(one.changed)]
				}
				river, id = rivalRiver(t, before, name)
				before = generateWithID(t, one.path, one.before, river, id)
				after = generateWithID(t, one.path, one.after, river, id)
			}
			was, is := allNames(before), allNames(after)
			for _, key := range slices.Sorted(maps.Keys(is)) {
				if key != string(one.changed) && was[key] != is[key] {
					t.Errorf("the name of %s changed from %q to %q", key, was[key], is[key])
				}
			}
		})
	}
}

// generateWithID returns the map of a node of the world with the given overrides. If river is not None, the ID of the
// cell that the river with that index starts at is replaced before anything is named. The maps are coarse, which keeps
// the many that are generated quick.
func generateWithID(t *testing.T, path spec.Path, nodes map[spec.Path]spec.Node, river int, id uint64) *Map {
	t.Helper()
	s := smallWorld("hydrology")
	s.World.MeshLevel.Continent = new(6)
	s.World.MeshLevel.Region = new(9)
	s.Nodes = nodes
	watched := maps.Clone(pipelines)
	stages := slices.Clone(pipelines[path.Level()])
	last := &stages[len(stages)-1]
	run := last.Run
	last.Run = func(ctx *StageCtx) error {
		if river != None {
			ctx.Map.Mesh.IDs[ctx.Map.Rivers[river].Cells[0]] = id
		}
		return run(ctx)
	}
	watched[path.Level()] = stages
	m, err := newAtlas(s, watched).Node(t.Context(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// rivalRiver returns the index of a river on the first continent that the map names itself, and an ID for the cell it
// starts at that makes the given name the first one it is offered.
func rivalRiver(t *testing.T, m *Map, name string) (river int, id uint64) {
	t.Helper()
	world := m
	for world.Parent != nil {
		world = world.Parent
	}
	from := m.Seed.Derive(namesStage)
	if m == world {
		from = m.Seed.Derive("c1").DeriveN(0)
	}
	from = from.Derive("river")
	river = slices.IndexFunc(m.Rivers, func(one River) bool {
		return one.Name != "" && one.Parent == None && (m != world || m.Continent[one.Cells[0]] == 0)
	})
	if river < 0 {
		t.Fatal("the map names no river itself")
	}
	for id = range uint64(20_000_000) {
		if world.Continents[0].Language.Name(from.DeriveN(id).DeriveN(0)) == name {
			return river, id
		}
	}
	t.Fatalf("no cell gives a river the name %q", name)
	return None, 0
}

// nextName returns the name that a region of the map, or a town or village of it, would have if the one it has were
// taken.
func nextName(t *testing.T, m *Map, path spec.Path) string {
	t.Helper()
	from := m.Seed.Derive(namesStage)
	world := m.Parent
	if world.Parent != nil {
		world = world.Parent
	}
	if slices.ContainsFunc(m.Regions, func(one Region) bool { return one.ID == path.ID() }) {
		from = from.Derive("region").Derive(path.ID())
	} else {
		at := slices.IndexFunc(m.Settlements, func(one Settlement) bool { return one.ID == path.ID() })
		if at < 0 {
			t.Fatalf("the map has no %q", path)
		}
		from = from.Derive("settlement").DeriveN(m.Mesh.IDs[m.Settlements[at].Cell])
	}
	first := ""
	for attempt := uint64(0); ; attempt++ {
		switch name := world.Continents[0].Language.Name(from.DeriveN(attempt)); {
		case reservedName(name):
		case first == "":
			first = name
		default:
			return name
		}
	}
}

// allNames returns the names on a map and those of the nodes that hold it, by what has them.
func allNames(m *Map) map[string]string {
	all := make(map[string]string)
	for up := m; up != nil; up = up.Parent {
		all[string(up.Path)] = up.Name
	}
	for i := range m.Continents {
		all[m.Continents[i].ID] = m.Continents[i].Name
	}
	for i := range m.Regions {
		all[string(m.Path.Child(m.Regions[i].ID))] = m.Regions[i].Name
	}
	for i := range m.Cities {
		city := &m.Cities[i]
		all[string(m.Path.Child(m.Regions[city.Region].ID).Child(city.ID))] = city.Name
	}
	for i := range m.Settlements {
		all[string(m.Path.Child(m.Settlements[i].ID))] = m.Settlements[i].Name
	}
	for i := range m.Lakes {
		all["lake "+strconv.Itoa(i)] = m.Lakes[i].Name
	}
	for i := range m.Rivers {
		all["river "+strconv.Itoa(i)] = m.Rivers[i].Name
	}
	return all
}
