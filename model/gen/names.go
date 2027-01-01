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
	"slices"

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
	if m.Name = ctx.Name(m.Path); m.Name == "" {
		m.Name = naming.New(ctx.Seed.Derive("language")).Name(ctx.Seed.Derive("name"))
	}

	// Everything about a continent's names comes from the continent's own seed, so that generating one continent
	// afresh leaves the names of the others alone. For the same reason a name is only kept from being used twice
	// within one continent.
	seeds := make([]seed.Seed, len(m.Continents))
	namers := make([]nameGiver, len(m.Continents))
	for i := range m.Continents {
		continent := &m.Continents[i]
		path := m.Path.Child(continent.ID)
		seeds[i] = ctx.NodeSeed(path)
		continent.Language = naming.New(seeds[i].Derive("language"))
		generated := continentName(continent.Language, seeds[i])
		continent.Name = cmp.Or(ctx.Name(path), generated)
		namers[i] = nameGiver{language: continent.Language, used: map[string]bool{generated: true}}
	}
	// name returns a name for the feature of the given kind that starts at a cell, in the language of the continent
	// the cell is part of. The cell's ID identifies the feature, so its name does not depend on what else there is.
	name := func(kind string, cell int32) string {
		i := m.Continent[cell]
		return namers[i].name(seeds[i].Derive(kind).DeriveN(mesh.IDs[cell]))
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

// continentName returns the name that is generated for the continent with the given language and seed. It stays taken
// on the continent's maps when the spec gives the continent another.
func continentName(language *naming.Language, from seed.Seed) string {
	from = from.Derive("name")
	one := language.Name(from)
	for attempt := uint64(0); reservedName(one); attempt++ {
		one = language.Name(from.DeriveN(attempt))
	}
	return one
}

// reservedShare is how many names there are for each one that is set aside for the places that the spec adds. One in
// 16 leaves over a thousand for them in the poorest of languages, and costs the rest few of the names they could have.
const reservedShare = 16

// reservedName returns whether a name is set aside for the places that the spec adds, which no map gives to anything
// that is generated. It depends on nothing but the name, so that every map agrees on it.
func reservedName(name string) bool {
	return uint64(seed.New(name).Derive("added city"))%reservedShare == 0
}

// addedName returns the name for the place at path, which the spec adds without one. It depends on nothing but the
// world's seed, the language and the path, so two such places can have the same name, but neither can change the
// other's.
func addedName(world seed.Seed, language *naming.Language, path spec.Path) string {
	from := world.Derive("added", string(path))
	for attempt := uint64(0); ; attempt++ {
		if one := language.Name(from.DeriveN(attempt)); reservedName(one) {
			return one
		}
	}
}

// nameGiver gives out names in one language to what is generated, none of them twice.
type nameGiver struct {
	language *naming.Language
	// used holds the generated names that are taken. The names that the spec gives are not among them, so that giving
	// one changes no other name.
	used map[string]bool
}

// name returns a name that is neither taken nor reserved, and takes it.
func (n *nameGiver) name(from seed.Seed) string {
	for attempt := uint64(0); ; attempt++ {
		if one := n.language.Name(from.DeriveN(attempt)); !n.used[one] && !reservedName(one) {
			n.used[one] = true
			return one
		}
	}
}

// nameContinent gives a continent's map the name that the world's map has for the continent, and names its regions and
// cities, and those of its lakes and rivers that the world's map does not have, in the continent's language. A lake or
// river that the world's map has keeps its name from there. Those on land that is another continent's are left without
// one, so that nothing about the map depends on that continent's seed. A name the spec gives a region or a city
// replaces the generated one.
func nameContinent(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	continent := int32(slices.IndexFunc(parent.Continents, func(one Continent) bool { return one.ID == m.Path.ID() }))
	if continent < 0 {
		return errs.New(i18n.Text("the world has no %q", string(m.Path)))
	}
	m.Name = parent.Continents[continent].Name
	language := parent.Continents[continent].Language

	// No generated name is used twice on the continent, counting those the world's map has there.
	namer := nameGiver{language: language, used: map[string]bool{continentName(language, m.Seed): true}}
	for i := range parent.Lakes {
		if parent.Continent[parent.Lakes[i].Cells[0]] == continent {
			namer.used[parent.Lakes[i].Name] = true
		}
	}
	for i := range parent.Rivers {
		if parent.Continent[parent.Rivers[i].Cells[0]] == continent {
			namer.used[parent.Rivers[i].Name] = true
		}
	}

	// take records a generated name that something on the map takes up. A region or a city does so even if the spec
	// gives it another or removes it, so that no such change frees a name for something else, here or on the maps of
	// the regions.
	take := func(name string) string {
		m.Taken = append(m.Taken, name)
		return name
	}
	regions := ctx.Seed.Derive("region")
	for i := range m.Regions {
		region := &m.Regions[i]
		region.Name = cmp.Or(ctx.Name(m.Path.Child(region.ID)), take(namer.name(regions.Derive(region.ID))))
	}
	// A city, a lake or a river is known by the ID of the cell it stands in or starts at, so that its name does not
	// depend on what else there is.
	towns := ctx.Seed.Derive("city")
	order := make([]*City, 0, len(m.Cities)+len(m.Removed))
	for i := range m.Cities {
		city := &m.Cities[i]
		if !spec.PlacedID(city.ID) {
			order = append(order, city)
			continue
		}
		path := m.Path.Child(m.Regions[city.Region].ID).Child(city.ID)
		if city.Name = ctx.Name(path); city.Name == "" {
			city.Name = addedName(parent.Seed, language, path)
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
	for _, city := range order {
		path := m.Path.Child(m.Regions[city.Region].ID).Child(city.ID)
		city.Name = cmp.Or(ctx.Name(path), take(namer.name(towns.DeriveN(mesh.IDs[city.Cell]))))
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
			lake.Name = take(parent.Lakes[lake.Parent].Name)
		default:
			lake.Name = take(namer.name(lakes.DeriveN(mesh.IDs[lake.Cells[0]])))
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
			river.Name = take(parent.Rivers[river.Parent].Name)
		default:
			river.Name = take(namer.name(rivers.DeriveN(mesh.IDs[river.Cells[0]])))
		}
	}
	return nil
}

// nameRegion gives a region's map the name that its continent's map has for the region, and names its towns and
// villages, and those of its lakes and rivers that the continent's map does not have, in the continent's language. A
// city, a lake or a river that the continent's map has keeps its name from there. A lake or a river that the region's
// map has on land that is not the region's is left without one, since the map of the region whose land it is has that
// land differently. A name the spec gives a settlement replaces the generated one.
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
	m.Name = parent.Regions[at].Name
	language := world.Continents[continent].Language

	// No generated name that the continent's map takes up is used again.
	namer := nameGiver{language: language, used: map[string]bool{continentName(language, parent.Seed): true}}
	for _, one := range parent.Taken {
		namer.used[one] = true
	}

	// The towns and villages that were generated are named in the order of their numbers, the ones that were dropped
	// among them. Each takes up a generated name even if the spec gives it another, so that naming one frees no name
	// for another.
	var order []*Settlement
	for i := range m.Settlements {
		switch one := &m.Settlements[i]; {
		case one.City != None:
			one.Name = parent.Cities[one.City].Name
		case !spec.PlacedID(one.ID):
			order = append(order, one)
		default:
			path := m.Path.Child(one.ID)
			if one.Name = ctx.Name(path); one.Name == "" {
				one.Name = addedName(world.Seed, language, path)
			}
		}
	}
	for i := range m.Dropped {
		order = append(order, &m.Dropped[i])
	}
	// The IDs differ only in their numbers, of which the longer is the larger.
	slices.SortFunc(order, func(a, b *Settlement) int {
		return cmp.Or(cmp.Compare(len(a.ID), len(b.ID)), cmp.Compare(a.ID, b.ID))
	})
	towns := ctx.Seed.Derive("settlement")
	for _, one := range order {
		one.Name = cmp.Or(ctx.Name(m.Path.Child(one.ID)), namer.name(towns.DeriveN(mesh.IDs[one.Cell])))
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
			lake.Name = namer.name(lakes.DeriveN(mesh.IDs[lake.Cells[0]]))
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
			river.Name = namer.name(rivers.DeriveN(mesh.IDs[river.Cells[0]]))
		}
	}
	return nil
}
