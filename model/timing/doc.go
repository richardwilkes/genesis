// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package timing registers the -timing run mode, which reports how long a world takes to generate and to draw, and
// what its maps take in memory and on disk. The performance phases of the plan measure with it, so what it measures
// is to stay the same from one of them to the next.
package timing
