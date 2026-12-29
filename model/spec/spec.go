// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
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
	// Reroll generates the node afresh each time it is changed, leaving the rest of the world as it was. The world
	// itself has none: change the seed instead.
	Reroll int `json:"reroll,omitzero"`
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
		if node := s.Nodes[p]; node.Reroll < 0 || (node.Reroll != 0 && p.Level() == level.World) {
			return errs.New(i18n.Text("the reroll of %q is not valid", string(p)))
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
	if node == (Node{}) {
		delete(s.Nodes, path)
		return
	}
	if s.Nodes == nil {
		s.Nodes = make(map[Path]Node)
	}
	s.Nodes[path] = node
}

// NodeSeed returns the seed everything random in the node at path is derived from. A node's seed depends on its own ID
// and reroll and on those of the nodes that hold it, so re-rolling it changes neither its parent nor its siblings.
func (s *Spec) NodeSeed(path Path) seed.Seed {
	if path == WorldPath {
		return seed.New(s.Seed)
	}
	return s.NodeSeed(path.Parent()).Derive(path.ID()).DeriveN(uint64(s.Nodes[path].Reroll))
}
