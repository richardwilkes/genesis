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
	"cmp"
	"slices"
	"strconv"

	"github.com/richardwilkes/genesis/model/naming"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// names gives the world, its continents and their lakes and rivers their names. Each continent has a language of its
// own, which names it and everything on it, so the names of one continent sound alike and unlike those of another. A
// name the spec gives a node replaces the generated one.
func names(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	if m.Name = ctx.Spec.Nodes[m.Path].Name; m.Name == "" {
		m.Name = naming.New(ctx.Seed.Derive("language")).Name(ctx.Seed.Derive("name"))
	}

	// Everything about a continent's names comes from the continent's own seed, so that generating one continent
	// afresh leaves the names of the others alone. For the same reason a name is only kept from being used twice
	// within one continent.
	seeds := make([]seed.Seed, len(m.Continents))
	used := make([]map[string]bool, len(m.Continents))
	for i := range m.Continents {
		continent := &m.Continents[i]
		path := m.Path.Child(continent.ID)
		seeds[i] = ctx.Spec.NodeSeed(path)
		continent.Language = naming.New(seeds[i].Derive("language"))
		if continent.Name = ctx.Spec.Nodes[path].Name; continent.Name == "" {
			continent.Name = continent.Language.Name(seeds[i].Derive("name"))
		}
		used[i] = map[string]bool{continent.Name: true}
	}
	// name returns a name for the feature of the given kind that starts at a cell, in the language of the continent
	// the cell is part of. The cell's ID identifies the feature, so its name does not depend on what else there is.
	name := func(kind string, cell int32) string {
		i := m.Continent[cell]
		from := seeds[i].Derive(kind).DeriveN(mesh.IDs[cell])
		for attempt := uint64(0); ; attempt++ {
			if one := m.Continents[i].Language.Name(from.DeriveN(attempt)); !used[i][one] {
				used[i][one] = true
				return one
			}
		}
	}
	for i := range m.Lakes {
		m.Lakes[i].Name = name("lake", m.Lakes[i].Cells[0])
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	for i := range m.Rivers {
		m.Rivers[i].Name = name("river", m.Rivers[i].Cells[0])
	}
	return nil
}

// nameContinent names a continent's regions and cities, and those of its lakes and rivers that the world's map does not
// have, in the continent's language. A lake or river that the world's map has keeps its name from there. Those on land
// that is another continent's are left without one, so that nothing about the map depends on that continent's seed. A
// name the spec gives a region or a city replaces the generated one.
func nameContinent(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	continent := int32(slices.IndexFunc(parent.Continents, func(one Continent) bool { return one.ID == m.Path.ID() }))
	if continent < 0 {
		return errs.New(i18n.Text("the world has no %q", string(m.Path)))
	}
	language := parent.Continents[continent].Language

	// No name is used twice on the continent, counting those the world's map has there and those the spec gives.
	used := map[string]bool{m.Name: true}
	for i := range parent.Lakes {
		if parent.Continent[parent.Lakes[i].Cells[0]] == continent {
			used[parent.Lakes[i].Name] = true
		}
	}
	for i := range parent.Rivers {
		if parent.Continent[parent.Rivers[i].Cells[0]] == continent {
			used[parent.Rivers[i].Name] = true
		}
	}
	given := func(region *Region, city *City) string {
		path := m.Path.Child(region.ID)
		if city != nil {
			path = path.Child(city.ID)
		}
		return ctx.Spec.Nodes[path].Name
	}
	for i := range m.Regions {
		used[given(&m.Regions[i], nil)] = true
	}
	for i := range m.Cities {
		used[given(&m.Regions[m.Cities[i].Region], &m.Cities[i])] = true
		// A city that the spec adds may come with its name.
		used[m.Cities[i].Name] = true
	}
	name := func(from seed.Seed) string {
		for attempt := uint64(0); ; attempt++ {
			if one := language.Name(from.DeriveN(attempt)); !used[one] {
				used[one] = true
				return one
			}
		}
	}

	// A region or a city that the spec names still takes up the name it would have had, so that naming one leaves
	// every other name as it was.
	regions := ctx.Seed.Derive("region")
	for i := range m.Regions {
		region := &m.Regions[i]
		region.Name = name(regions.Derive(region.ID))
		if replaced := given(region, nil); replaced != "" {
			region.Name = replaced
		}
	}
	// A city, a lake or a river is known by the ID of the cell it stands in or starts at, so that its name does not
	// depend on what else there is.
	// The cities that were generated are named first, the ones that the spec removes among them, so that the spec
	// adding or removing a city changes no other name.
	towns := ctx.Seed.Derive("city")
	order := make([]*City, 0, len(m.Cities)+len(m.Removed))
	var added []*City
	for i := range m.Cities {
		if spec.PlacedID(m.Cities[i].ID) {
			added = append(added, &m.Cities[i])
		} else {
			order = append(order, &m.Cities[i])
		}
	}
	for i := range m.Removed {
		order = append(order, &m.Removed[i])
	}
	slices.SortStableFunc(order, func(a, b *City) int {
		if a.Population != b.Population {
			return cmp.Compare(b.Population, a.Population)
		}
		return cmp.Compare(mesh.IDs[a.Cell], mesh.IDs[b.Cell])
	})
	for _, city := range append(order, added...) {
		if city.Name != "" {
			// The spec added it, and named it.
			continue
		}
		city.Name = name(towns.DeriveN(mesh.IDs[city.Cell]))
		if replaced := given(&m.Regions[city.Region], city); replaced != "" {
			city.Name = replaced
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	lakes := ctx.Seed.Derive("lake")
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		switch {
		case m.Region[lake.Cells[0]] == None:
		case lake.Parent != None:
			lake.Name = parent.Lakes[lake.Parent].Name
		default:
			lake.Name = name(lakes.DeriveN(mesh.IDs[lake.Cells[0]]))
		}
	}
	// Where the world's river has become more than one, the largest of them keeps its name.
	rivers := ctx.Seed.Derive("river")
	kept := make([]bool, len(parent.Rivers))
	for i := range m.Rivers {
		river := &m.Rivers[i]
		switch {
		case m.Region[river.Cells[0]] == None:
		case river.Parent != None && !kept[river.Parent]:
			kept[river.Parent] = true
			river.Name = parent.Rivers[river.Parent].Name
		default:
			river.Name = name(rivers.DeriveN(mesh.IDs[river.Cells[0]]))
		}
	}
	return nil
}

// nameRegion names a region's towns and villages, and those of its lakes and rivers that its continent's map does not
// have, in the continent's language. A city, a lake or a river that the continent's map has keeps its name from there.
// A lake or a river that the region's map has on land that is not the region's is left without one, since the map of
// the region whose land it is has that land differently. A name the spec gives a settlement replaces the generated
// one.
func nameRegion(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	world := parent.Parent
	continent := slices.IndexFunc(world.Continents, func(one Continent) bool { return one.ID == parent.Path.ID() })
	at := slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() })
	if continent < 0 || at < 0 {
		return errs.New(i18n.Text("the continent has no %q", string(m.Path)))
	}
	language := world.Continents[continent].Language

	// No name on the continent's map is used again, nor any that the spec gives a place in the region.
	used := map[string]bool{parent.Name: true}
	for i := range parent.Regions {
		used[parent.Regions[i].Name] = true
	}
	for i := range parent.Cities {
		used[parent.Cities[i].Name] = true
	}
	for i := range parent.Removed {
		used[parent.Removed[i].Name] = true
	}
	for i := range parent.Lakes {
		used[parent.Lakes[i].Name] = true
	}
	for i := range parent.Rivers {
		used[parent.Rivers[i].Name] = true
	}
	given := func(one *Settlement) string { return ctx.Spec.Nodes[m.Path.Child(one.ID)].Name }
	for i := range m.Settlements {
		used[given(&m.Settlements[i])] = true
		// A place that the spec adds may come with its name.
		used[m.Settlements[i].Name] = true
	}
	name := func(from seed.Seed) string {
		for attempt := uint64(0); ; attempt++ {
			if one := language.Name(from.DeriveN(attempt)); !used[one] {
				used[one] = true
				return one
			}
		}
	}

	// The towns and villages that were generated are named in the order of their numbers, the ones that were dropped
	// among them, and the places that the spec adds after them, so that the spec changes no name but the one it gives.
	var order, added []*Settlement
	for i := range m.Settlements {
		switch one := &m.Settlements[i]; {
		case one.City != None:
		case spec.PlacedID(one.ID):
			added = append(added, one)
		default:
			order = append(order, one)
		}
	}
	for i := range m.Dropped {
		order = append(order, &m.Dropped[i])
	}
	number := func(one *Settlement) int {
		n, _ := strconv.Atoi(one.ID[1:]) //nolint:errcheck // The stage that numbered it wrote the number.
		return n
	}
	slices.SortFunc(order, func(a, b *Settlement) int { return cmp.Compare(number(a), number(b)) })
	slices.SortFunc(added, func(a, b *Settlement) int { return cmp.Compare(number(a), number(b)) })
	towns := ctx.Seed.Derive("settlement")
	for _, one := range append(order, added...) {
		if one.Name != "" {
			// The spec added it, and named it.
			continue
		}
		one.Name = name(towns.DeriveN(mesh.IDs[one.Cell]))
		if replaced := given(one); replaced != "" {
			one.Name = replaced
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}

	home := regionHome(m, int32(at))
	lakes := ctx.Seed.Derive("lake")
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		switch {
		case lake.Parent != None:
			lake.Name = parent.Lakes[lake.Parent].Name
		case home[lake.Cells[0]] != None:
			lake.Name = name(lakes.DeriveN(mesh.IDs[lake.Cells[0]]))
		}
	}
	// Where the continent's river has become more than one, the largest of them keeps its name.
	rivers := ctx.Seed.Derive("river")
	kept := make([]bool, len(parent.Rivers))
	for i := range m.Rivers {
		river := &m.Rivers[i]
		switch {
		case river.Parent != None && !kept[river.Parent]:
			kept[river.Parent] = true
			river.Name = parent.Rivers[river.Parent].Name
		case home[river.Cells[0]] != None:
			river.Name = name(rivers.DeriveN(mesh.IDs[river.Cells[0]]))
		}
	}
	return nil
}
