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
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

// placedPrecision is how many steps to a degree the place of a settlement that is added from the map is rounded to,
// which is to some ten meters.
const placedPrecision = 1e4

// settled is one of a region's settlements, as the spec and the maps generated so far have it.
type settled struct {
	id string
	// name is empty for one that the spec adds without a name, until a map has it.
	name string
	at   sphere.Vec3
	// people is 0 for one that the spec adds, until a map has it.
	people int
	kind   settlement.Kind
	// removed is true for one that was generated and that the spec leaves out of the world.
	removed bool
}

// title returns what to call the settlement where there is only room for a name.
func (s *settled) title() string {
	title := s.name
	if title == "" {
		title = s.id
	}
	if s.removed {
		return i18n.Text("%s (removed)", title)
	}
	return title
}

// settlements returns the settlements of the region at path: those on the region's own map, if the world keeps it, and
// otherwise the cities that its continent's map has there, where the overview of the region has them if the world has
// that, then those that the spec adds and that no map has yet, and then those that the maps keep aside because the
// spec removes them. There are none until the continent's map has the region.
func (d *WorldDockable) settlements(path spec.Path) []settled {
	continent := d.nodeMap(path.Parent())
	if continent == nil {
		return nil
	}
	region := slices.IndexFunc(continent.Regions, func(one gen.Region) bool { return one.ID == path.ID() })
	if region < 0 {
		return nil
	}
	added := d.spec.Nodes[path].Settlements
	var all []settled
	seen := make(map[string]bool)
	add := func(one settled) {
		// A map may be older than the spec, and still have what the spec no longer adds.
		if seen[one.id] || spec.PlacedID(one.id) &&
			!slices.ContainsFunc(added, func(placed spec.Placed) bool { return placed.ID == one.id }) {
			return
		}
		seen[one.id] = true
		one.removed = d.spec.Nodes[path.Child(one.id)].Removed
		all = append(all, one)
	}
	city := func(one *gen.City) settled {
		return settled{
			id:     one.ID,
			name:   one.Name,
			at:     continent.Mesh.Pos[one.Cell],
			people: one.Population,
			kind:   settlement.City,
		}
	}
	// sited is city for one that the region has, which stands where the overview of the region has it, if there is one.
	sited := func(at int32) settled {
		one := city(&continent.Cities[at])
		if d.hasOverview(path) {
			sites := d.overviews[path].Cities
			if i := slices.IndexFunc(sites, func(site gen.Site) bool { return site.City == at }); i >= 0 {
				one.at = sites[i].At
			}
		}
		return one
	}
	own := d.nodeMap(path)
	town := func(one *gen.Settlement) settled {
		return settled{id: one.ID, name: one.Name, at: own.Mesh.Pos[one.Cell], people: one.Population, kind: one.Kind}
	}
	if own != nil {
		for i := range own.Settlements {
			add(town(&own.Settlements[i]))
		}
	} else {
		for _, at := range continent.Regions[region].Cities {
			add(sited(at))
		}
	}
	for i := range added {
		one := &added[i]
		add(settled{id: one.ID, name: one.Name, at: sphere.FromLatLon(one.Lat, one.Lon), kind: one.Kind})
	}
	for i := range continent.Removed {
		if int(continent.Removed[i].Region) == region {
			add(city(&continent.Removed[i]))
		}
	}
	if own != nil {
		for i := range own.Dropped {
			if own.Dropped[i].Removed {
				add(town(&own.Dropped[i]))
			}
		}
	}
	return all
}

// settlement returns the settlement at path, as settlements has it. ok is false if there is none.
func (d *WorldDockable) settlement(path spec.Path) (one settled, ok bool) {
	all := d.settlements(path.Parent())
	if i := slices.IndexFunc(all, func(other settled) bool { return other.id == path.ID() }); i >= 0 {
		return all[i], true
	}
	return one, false
}

// edit makes an undoable change to the world's spec, and says so if the change cannot be made, in which case it
// returns false.
func (d *WorldDockable) edit(title string, change func(s *spec.Spec)) bool {
	if err := d.editor.edit(title, change); err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to change\n%s", title), err)
		return false
	}
	return true
}

// addSettlement adds a settlement of the given kind to a region at a point of the unit sphere, and has the navigator
// select it.
func (d *WorldDockable) addSettlement(region spec.Path, kind settlement.Kind, at sphere.Vec3) {
	Workspace.Inspector.commit()
	lat, lon := at.LatLon()
	placed := spec.Placed{
		Lat:  math.Round(lat*placedPrecision) / placedPrecision,
		Lon:  math.Round(lon*placedPrecision) / placedPrecision,
		Kind: kind,
	}
	var added spec.Path
	if d.edit(addSettlementTitle(kind), func(s *spec.Spec) { added = s.AddSettlement(region, placed) }) {
		Workspace.Navigator.selectNode(d, added)
		d.reveal(added)
	}
}

// removeSettlement leaves a settlement out of the world.
func (d *WorldDockable) removeSettlement(path spec.Path) {
	Workspace.Inspector.commit()
	d.edit(i18n.Text("Remove Settlement"), func(s *spec.Spec) { s.RemoveSettlement(path) })
}

// placeMenu returns the contextual menu for a point of the unit sphere on one of the world's maps, given what
// describes the map and how near to a place the point has to be to be taken for it, in radians. It offers to add a
// settlement to the region there, of the kinds that the map shows there, and to remove the place there.
func (d *WorldDockable) placeMenu(readout *mapReadout, p sphere.Vec3, reach float64) unison.Menu {
	f := unison.DefaultMenuFactory()
	menu := f.NewMenu(unison.PopupMenuTemporaryBaseID|unison.ContextMenuIDFlag, "", nil)
	offer := func(title string, action func()) {
		menu.InsertItem(-1, f.NewItem(-1, title, unison.KeyBinding{}, nil, func(unison.MenuItem) { action() }))
	}
	if region, kinds, ok := readout.addable(p); ok {
		for _, kind := range kinds {
			offer(addHereTitle(kind), func() { d.addSettlement(region, kind, p) })
		}
	}
	if place := readout.placeNear(p, reach); place != nil {
		menu.InsertSeparator(-1, true)
		path := place.Path
		offer(i18n.Text("Remove %s", place.Name), func() { d.removeSettlement(path) })
	}
	return menu
}

func addSettlementTitle(kind settlement.Kind) string {
	switch kind {
	case settlement.Village:
		return i18n.Text("Add Village")
	case settlement.Town:
		return i18n.Text("Add Town")
	default:
		return i18n.Text("Add City")
	}
}

func addHereTitle(kind settlement.Kind) string {
	switch kind {
	case settlement.Village:
		return i18n.Text("Add Village Here")
	case settlement.Town:
		return i18n.Text("Add Town Here")
	default:
		return i18n.Text("Add City Here")
	}
}
