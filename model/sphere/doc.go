// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package sphere provides the geometry worlds are built on: points on a unit sphere and the subdivided icosahedron
// whose vertices are a map's cells.
//
// Vertex positions are identical on every architecture, so no product here may be fused into an add or subtract; see
// the noise package comment. Latitude, longitude, angles and areas go through the math package's trigonometry, which
// does not make that promise.
package sphere
