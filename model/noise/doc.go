// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package noise provides seeded 3D simplex noise and the fractal sums built on it.
//
// Results are identical on every architecture. Go may fuse a multiply and an add into one instruction where the CPU
// has one, which rounds differently, so every product that feeds an add or subtract here is first rounded with an
// explicit float64 conversion. Keep to that rule when changing this package.
package noise
