// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package naming generates place names. Each Language is a made-up phonology, so the names it gives look related to
// each other and unlike those of other languages.
//
// The inventories, the odds and the order of the random draws all determine the names, so changing any of them renames
// places in every generated world, which requires a new gen.Version.
package naming
