// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package spec

import (
	"encoding/json/v2"
	"io/fs"
	"maps"
	"math"
	"slices"
	"strconv"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// FileType is the kind of data a spec file's header declares.
	FileType = "world"
	// Extension is the file name extension of a spec file.
	Extension = ".genesis"
)

// Spec is a world's seed and the overrides made to what that seed generates.
type Spec struct {
	jio.Header
	// GenVersion is the version of the generation algorithms the world was last generated with. A different version
	// may generate a different world from the same spec.
	GenVersion int `json:"gen_version"`
	// Seed is the text everything random in the world is derived from. Any text is valid.
	Seed string `json:"seed"`
	// World holds the overrides of the world parameters.
	World World `json:"world,omitzero"`
	// Nodes holds the overrides of individual nodes. Use SetNode to change it, which keeps it free of empty entries.
	Nodes map[Path]Node `json:"nodes,omitempty"`
}

// Node holds the overrides of one node.
type Node struct {
	// Name replaces the generated name.
	Name string `json:"name,omitzero"`
	// Reroll generates the node afresh each time it is changed, leaving the rest of the world as it was. Only a
	// continent or a region has one. For the world, change the seed instead.
	Reroll int `json:"reroll,omitzero"`
	// Removed leaves a settlement out of the world. Only a settlement that is generated can be removed this way: one
	// that the spec adds is taken out of its region's Settlements instead.
	Removed bool `json:"removed,omitzero"`
	// Settlements holds the settlements added to a region.
	Settlements []Placed `json:"settlements,omitempty"`
}

// Placed is a settlement that the spec adds to a region, at a place of its choosing.
type Placed struct {
	// ID identifies the settlement within its region. It is the letter p followed by a number, as in "p1".
	ID string `json:"id"`
	// Name is the settlement's name. One is generated if it is empty.
	Name string `json:"name,omitzero"`
	// Lat and Lon are where the settlement is, in degrees north and east. It stands on the land of its region that is
	// nearest to there.
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
	// Population is how many people live there. A usual number for a place of its kind is used if it is 0.
	Population int `json:"population,omitzero"`
	// Kind says how large a place it is. A city is one of its continent's, and so is on the continent's map too.
	Kind settlement.Kind `json:"type,omitzero"`
}

// empty reports whether the node overrides nothing.
func (n *Node) empty() bool {
	return n.Name == "" && n.Reroll == 0 && !n.Removed && len(n.Settlements) == 0
}

// New returns a spec with the given seed and no overrides, for the given version of the generation algorithms.
func New(seedText string, genVersion int) *Spec {
	return &Spec{
		Header:     jio.NewHeader(FileType),
		GenVersion: genVersion,
		Seed:       seedText,
	}
}

// Load reads and validates the spec file at path. 'fileSystem' may be nil, in which case the local disk is used.
func Load(fileSystem fs.FS, path string) (*Spec, error) {
	var s Spec
	if err := jio.LoadFromFile(fileSystem, path, FileType, &s, json.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	if err := s.Validate(); err != nil {
		return nil, errs.NewWithCause(jio.InvalidFileData(), err)
	}
	return &s, nil
}

// Save writes the spec to the file at path, in the current file format.
func (s *Spec) Save(path string) error {
	s.Header = jio.NewHeader(FileType)
	return jio.SaveToFile(path, s)
}

// Validate returns an error if the spec holds a value generation cannot work with.
func (s *Spec) Validate() error {
	if s.GenVersion < 0 {
		return errs.New(i18n.Text("gen_version must not be negative"))
	}
	if err := s.World.validate(); err != nil {
		return err
	}
	for _, p := range slices.Sorted(maps.Keys(s.Nodes)) {
		if err := p.Validate(); err != nil {
			return err
		}
		node := s.Nodes[p]
		if node.Reroll < 0 || (node.Reroll != 0 && p.Level() != level.Continent && p.Level() != level.Region) {
			return errs.New(i18n.Text("the reroll of %q is not valid", string(p)))
		}
		if p.Placed() {
			return errs.New(i18n.Text("%q is added by its region, which holds all that is said of it", string(p)))
		}
		if node.Removed && p.Level() != level.Settlement {
			return errs.New(i18n.Text("only a settlement can be removed, which %q is not", string(p)))
		}
		if len(node.Settlements) != 0 && p.Level() != level.Region {
			return errs.New(i18n.Text("only a region can have settlements added, which %q is not", string(p)))
		}
		for i := range node.Settlements {
			one := &node.Settlements[i]
			if !PlacedID(one.ID) ||
				slices.ContainsFunc(node.Settlements[:i], func(other Placed) bool { return other.ID == one.ID }) {
				return errs.New(i18n.Text("the settlement %q added to %q has an ID that is not valid", one.ID, string(p)))
			}
			if math.Abs(one.Lat) > 90 || math.Abs(one.Lon) > 180 || one.Population < 0 ||
				one.Kind > settlement.LastKind {
				return errs.New(i18n.Text("the settlement %q added to %q is not valid", one.ID, string(p)))
			}
		}
	}
	return nil
}

// Clone returns a copy of the spec that shares nothing with it.
func (s *Spec) Clone() *Spec {
	c := *s
	c.World = World{
		RadiusKM:      clonePtr(s.World.RadiusKM),
		OceanFraction: clonePtr(s.World.OceanFraction),
		Plates:        clonePtr(s.World.Plates),
		AxialTiltDeg:  clonePtr(s.World.AxialTiltDeg),
		Retrograde:    clonePtr(s.World.Retrograde),
		TempOffsetC:   clonePtr(s.World.TempOffsetC),
		Moisture:      clonePtr(s.World.Moisture),
		MeshLevel: MeshLevel{
			World:     clonePtr(s.World.MeshLevel.World),
			Continent: clonePtr(s.World.MeshLevel.Continent),
			Region:    clonePtr(s.World.MeshLevel.Region),
		},
	}
	c.Nodes = maps.Clone(s.Nodes)
	for p, node := range c.Nodes {
		node.Settlements = slices.Clone(node.Settlements)
		c.Nodes[p] = node
	}
	return &c
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return new(*p)
}

// Params returns the world parameters generation runs with.
func (s *Spec) Params() Params {
	return s.World.resolve(seed.New(s.Seed))
}

// SetNode replaces the overrides of the node at path, removing its entry when there are none.
func (s *Spec) SetNode(path Path, node Node) {
	if node.empty() {
		delete(s.Nodes, path)
		return
	}
	if s.Nodes == nil {
		s.Nodes = make(map[Path]Node)
	}
	s.Nodes[path] = node
}

// Name returns the name that the spec gives the node at path in place of the one generated for it, which is empty if
// it gives none.
func (s *Spec) Name(path Path) string {
	if path.Placed() {
		if placed := s.PlacedAt(path); placed != nil {
			return placed.Name
		}
		return ""
	}
	return s.Nodes[path].Name
}

// SetName gives the node at path a name in place of the one generated for it, or leaves it with that one if the name
// is empty. It does nothing for a settlement that the spec no longer adds.
func (s *Spec) SetName(path Path, name string) {
	if path.Placed() {
		if placed := s.PlacedAt(path); placed != nil {
			placed.Name = name
		}
		return
	}
	node := s.Nodes[path]
	node.Name = name
	s.SetNode(path, node)
}

// AddSettlement adds a settlement to the region at path and returns the settlement's path. Its ID is one that no
// settlement added to the region has.
func (s *Spec) AddSettlement(region Path, placed Placed) Path {
	node := s.Nodes[region]
	highest := 0
	for i := range node.Settlements {
		if n, err := strconv.Atoi(node.Settlements[i].ID[1:]); err == nil {
			highest = max(highest, n)
		}
	}
	idFor := func(number int) string { return string(placedPrefix) + strconv.Itoa(number) }
	if highest < math.MaxInt {
		placed.ID = idFor(highest + 1)
	} else {
		// No number is left above the highest, so take the lowest that is free.
		number := 1
		for s.PlacedAt(region.Child(idFor(number))) != nil {
			number++
		}
		placed.ID = idFor(number)
	}
	node.Settlements = append(slices.Clone(node.Settlements), placed)
	s.SetNode(region, node)
	return region.Child(placed.ID)
}

// PlacedAt returns the settlement that the spec adds at path, or nil if it adds none there. A change made to it is a
// change to the spec.
func (s *Spec) PlacedAt(path Path) *Placed {
	if !path.Placed() {
		return nil
	}
	added := s.Nodes[path.Parent()].Settlements
	if i := slices.IndexFunc(added, func(one Placed) bool { return one.ID == path.ID() }); i >= 0 {
		return &added[i]
	}
	return nil
}

// RemoveSettlement leaves the settlement at path out of the world. One that the spec adds is no longer added, and one
// that is generated is marked as removed.
func (s *Spec) RemoveSettlement(path Path) {
	if !path.Placed() {
		node := s.Nodes[path]
		node.Removed = true
		s.SetNode(path, node)
		return
	}
	region := s.Nodes[path.Parent()]
	region.Settlements = slices.DeleteFunc(slices.Clone(region.Settlements),
		func(one Placed) bool { return one.ID == path.ID() })
	s.SetNode(path.Parent(), region)
}

// NodeSeed returns the seed everything random in the node at path is derived from. A node's seed depends on its own ID
// and reroll and on those of the nodes that hold it, so re-rolling it changes neither its parent nor its siblings.
func (s *Spec) NodeSeed(path Path) seed.Seed {
	if path == WorldPath {
		return seed.New(s.Seed)
	}
	return s.NodeSeed(path.Parent()).Derive(path.ID()).DeriveN(uint64(s.Nodes[path].Reroll))
}
