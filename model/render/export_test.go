// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

// This file gives the tests in package render_test access to what only they have a use for.

// TraceBorders returns the lines along which the regions of a continent's map meet.
var TraceBorders = traceBorders

// Hillshade returns how brightly each cell of a map is lit.
var Hillshade = hillshade
