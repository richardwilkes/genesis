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
	"strings"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// WorldPath is the path of the world itself.
const WorldPath Path = ""

// placedPrefix is the letter that starts the ID of a settlement that the spec adds, in place of the one that starts
// the ID of a settlement that is generated.
const placedPrefix = 'p'

// idPrefixes holds the letter that starts the ID of a node at each level below the world.
var idPrefixes = map[level.Level]byte{
	level.Continent:  'c',
	level.Region:     'r',
	level.Settlement: 's',
}

// Path addresses a node by the IDs that lead to it from the world: "" is the world, "c2" a continent, "c2/r5" a region
// of that continent and "c2/r5/s17" a settlement in that region, or "c2/r5/p1" for one that the spec adds to it.
type Path string

// Placed reports whether the path addresses a settlement that the spec adds.
func (p Path) Placed() bool {
	return p.Level() == level.Settlement && PlacedID(p.ID())
}

// PlacedID reports whether the ID is that of a settlement that the spec adds.
func PlacedID(id string) bool {
	return validID(id, placedPrefix)
}

// Level returns the level of the node the path addresses. Only meaningful for a valid path.
func (p Path) Level() level.Level {
	if p == WorldPath {
		return level.World
	}
	return level.Level(strings.Count(string(p), "/") + 1)
}

// Parent returns the path of the node that holds this one. The world is its own parent.
func (p Path) Parent() Path {
	if i := strings.LastIndexByte(string(p), '/'); i >= 0 {
		return p[:i]
	}
	return WorldPath
}

// ID returns the ID of the node within its parent, which is empty for the world.
func (p Path) ID() string {
	return string(p[strings.LastIndexByte(string(p), '/')+1:])
}

// Child returns the path of the node with the given ID within this one.
func (p Path) Child(id string) Path {
	if p == WorldPath {
		return Path(id)
	}
	return p + "/" + Path(id)
}

// Validate returns an error unless the path is the world's or a chain of IDs, each made of the letter for its level
// followed by a number, that goes no deeper than a settlement.
func (p Path) Validate() error {
	if p == WorldPath {
		return nil
	}
	ids := strings.Split(string(p), "/")
	if len(ids) > int(level.LastLevel) {
		return errs.New(i18n.Text("the path %q is too deep", string(p)))
	}
	for i, id := range ids {
		at := level.Level(i + 1)
		if !validID(id, idPrefixes[at]) && (at != level.Settlement || !validID(id, placedPrefix)) {
			return errs.New(i18n.Text("the path %q is not valid", string(p)))
		}
	}
	return nil
}

// validID reports whether id is the prefix followed by a number with no leading zero.
func validID(id string, prefix byte) bool {
	if len(id) < 2 || id[0] != prefix || (id[1] == '0' && len(id) > 2) {
		return false
	}
	for i := 1; i < len(id); i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
	}
	return true
}
