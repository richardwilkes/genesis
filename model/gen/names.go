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
	"github.com/richardwilkes/genesis/model/naming"
	"github.com/richardwilkes/genesis/model/seed"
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
