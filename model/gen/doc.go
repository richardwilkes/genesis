// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package gen generates the maps of a world from its spec. Each level of the world has a pipeline of stages that fill
// in a map in turn, and an Atlas generates the maps on demand and keeps them.
//
// The same spec always generates the same maps. To keep that true, a stage draws random values only from the seed it
// is given, never depends on map iteration order or goroutine scheduling, and splits parallel work by index so that
// each index's result depends on nothing the other goroutines write.
package gen
