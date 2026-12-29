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
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// Map is the generated data for one node: a mesh and, for each of its cells, a value in each layer. A layer is nil
// until the stage that fills it in has run. Treat a map obtained from an Atlas as read-only.
type Map struct {
	// Path is the node the map belongs to.
	Path spec.Path
	// Params holds the world parameters the map was generated with.
	Params spec.Params
	// Seed is the node's seed.
	Seed seed.Seed
	// Mesh holds the cells. Every layer has one entry per cell, at the cell's index.
	Mesh *sphere.Mesh
}
