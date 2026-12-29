// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import "github.com/richardwilkes/genesis/model/gen"

// This file gives the tests in package render_test access to what only they have a use for.

// TraceBorders returns the lines along which the regions of a continent's map meet.
var TraceBorders = traceBorders

// PlaceCount returns how many places the cities overlay has to mark on a map.
func PlaceCount(m *gen.Map) int {
	return len(placesOf(m))
}
