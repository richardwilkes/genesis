// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"slices"
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// This file gives the tests in package render_test access to what only they have a use for.

// TraceBorders returns the lines along which the regions of a continent's map meet.
var TraceBorders = traceBorders

// RoadLines returns the lines that a map's roads are drawn along.
var RoadLines = roadLines

// Kept returns the parts of a stretch of a highway on the map at an index among a scene's that are drawn from it.
func Kept(s *Scene, i int, stretch *gen.Road) [][]sphere.Vec3 {
	s.reaches()
	return s.kept(i, stretch, slices.Sorted(slices.Values(s.maps[i].Parent.Roads[stretch.Parent].Cells)))
}

// Hillshade returns how brightly each cell of a map is lit.
var Hillshade = hillshade

// PlainMessage returns the text that a failure of the render run mode is reported with.
var PlainMessage = plainMessage

// StageTimes returns how long each stage took, given the progress reported at the end of each second.
func StageTimes(reports [][2]string) map[string]time.Duration {
	var now time.Time
	timer := stageTimer{started: now}
	for _, report := range reports {
		now = now.Add(time.Second)
		timer.note(spec.Path(report[0]), report[1], now)
	}
	times := make(map[string]time.Duration, len(timer.stages))
	for _, one := range timer.stages {
		times[one.stage] = one.took
	}
	return times
}
