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
	"runtime"
	"sync"
	"weak"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

// shading holds what is worked out from a map in order to draw it. It is worked out when first needed and kept for
// as long as the map is, since a map is drawn many times over and its finer levels have millions of cells.
type shading struct {
	light      []float64
	lakes      []float64
	covers     []bool
	borders    [][]sphere.Vec3
	roads      [][]sphere.Vec3
	lightOnce  sync.Once
	lakesOnce  sync.Once
	coverOnce  sync.Once
	borderOnce sync.Once
	roadOnce   sync.Once
}

var (
	shadingLock sync.Mutex
	// shadings holds the shading of each map that has been drawn and is still in use.
	shadings = make(map[weak.Pointer[gen.Map]]*shading)
)

func shadingOf(m *gen.Map) *shading {
	key := weak.Make(m)
	shadingLock.Lock()
	defer shadingLock.Unlock()
	s := shadings[key]
	if s == nil {
		s = &shading{}
		shadings[key] = s
		runtime.AddCleanup(m, func(key weak.Pointer[gen.Map]) {
			shadingLock.Lock()
			delete(shadings, key)
			shadingLock.Unlock()
		}, key)
	}
	return s
}

// hillshade returns how brightly each cell is lit by a sun in the northwest, halfway up the sky: 1 for level ground,
// more for slopes that face the sun and less for those that face away.
func hillshade(m *gen.Map) []float64 {
	s := shadingOf(m)
	s.lightOnce.Do(func() { s.light = shadeHills(m) })
	return s.light
}

// lakeCover returns a layer that is 1 for the cells of a lake and 0 for the rest, so that a point is in a lake where
// the value interpolated between cells is more than a half.
func lakeCover(m *gen.Map) []float64 {
	s := shadingOf(m)
	s.lakesOnce.Do(func() {
		s.lakes = make([]float64, len(m.Mesh.Pos))
		for i, lake := range m.Lake {
			if lake != gen.None {
				s.lakes[i] = 1
			}
		}
	})
	return s.lakes
}

// covered returns, for each cell of the map above m, whether m has the whole of it, in which case m is what that part
// of the world is drawn from.
func covered(m *gen.Map) []bool {
	s := shadingOf(m)
	s.coverOnce.Do(func() {
		s.covers = make([]bool, len(m.Parent.Mesh.Pos))
		for i, source := range m.Mesh.Source {
			s.covers[source] = m.Mesh.Complete(int32(i))
		}
	})
	return s.covers
}

// regionBorders returns the lines along which the regions of a continent's map meet, as traceBorders has them.
func regionBorders(m *gen.Map) [][]sphere.Vec3 {
	s := shadingOf(m)
	s.borderOnce.Do(func() { s.borders = traceBorders(m) })
	return s.borders
}

// coveredBy returns a function that reports whether any of up to three cells of the map above m, which are the
// corners of a triangle or the ends of a step between cells, is one that m covers. A cell given as sphere.NoVertex is
// not. With no m, none is.
func coveredBy(m *gen.Map) func(a, b, c int32) bool {
	if m == nil {
		return func(_, _, _ int32) bool { return false }
	}
	covers := covered(m)
	return func(a, b, c int32) bool {
		return covers[a] || covers[b] || (c != sphere.NoVertex && covers[c])
	}
}

// roadLines returns the line of each of a region's roads, as the points of the unit sphere it passes through, with
// the turns it makes from one cell to the next evened out.
func roadLines(m *gen.Map) [][]sphere.Vec3 {
	s := shadingOf(m)
	s.roadOnce.Do(func() {
		s.roads = make([][]sphere.Vec3, len(m.Roads))
		for i := range m.Roads {
			line := make([]sphere.Vec3, len(m.Roads[i].Cells))
			for k, cell := range m.Roads[i].Cells {
				line[k] = m.Mesh.Pos[cell]
			}
			s.roads[i] = soften(line, roadPasses)
		}
	})
	return s.roads
}
