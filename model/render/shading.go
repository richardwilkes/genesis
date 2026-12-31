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
	"slices"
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
	reach      []uint8
	roots      []int32
	borders    [][]sphere.Vec3
	roads      [][]sphere.Vec3
	roadCaps   []sphere.Cap
	riverCaps  [][]sphere.Cap
	coast      []chain
	most       float64
	lightOnce  sync.Once
	lakesOnce  sync.Once
	coverOnce  sync.Once
	reachOnce  sync.Once
	rootOnce   sync.Once
	borderOnce sync.Once
	roadOnce   sync.Once
	coastOnce  sync.Once
	mostOnce   sync.Once
	riverOnce  sync.Once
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

// coast returns the lines along which the land of a map meets its seas and its lakes, which are where the base layer
// changes from the one to the other.
func coast(m *gen.Map) []chain {
	s := shadingOf(m)
	s.coastOnce.Do(func() {
		s.coast = traceContour(m.Mesh, m.Elevation, 0)
		if len(m.Lakes) != 0 {
			s.coast = append(s.coast, traceContour(m.Mesh, lakeCover(m), 0.5)...)
		}
	})
	return s.coast
}

// mostFlow returns the most water that any cell of a map carries, in cubic meters a second.
func mostFlow(m *gen.Map) float64 {
	s := shadingOf(m)
	s.mostOnce.Do(func() {
		if len(m.Flow) != 0 {
			s.most = slices.Max(m.Flow)
		}
	})
	return s.most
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

// unreached is what reach gives a cell that a map does not have.
const unreached = 255

// reach returns, for each cell of the map above m, how many steps it is from the cells of the node that m is the map
// of, going by way of the cells that m has the whole of, or unreached if m does not have it.
func reach(m *gen.Map) []uint8 {
	s := shadingOf(m)
	s.reachOnce.Do(func() {
		above := m.Parent
		whole := covered(m)
		s.reach = make([]uint8, len(above.Mesh.Pos))
		for i := range s.reach {
			s.reach[i] = unreached
		}
		var frontier []int32
		id := m.Path.ID()
		for i := range above.Continents {
			if above.Continents[i].ID == id {
				frontier = above.Continents[i].Cells
			}
		}
		for i := range above.Regions {
			if above.Regions[i].ID == id {
				frontier = above.Regions[i].Cells
			}
		}
		for _, cell := range frontier {
			s.reach[cell] = 0
		}
		for steps := uint8(1); len(frontier) != 0 && steps < unreached; steps++ {
			var next []int32
			for _, cell := range frontier {
				if !whole[cell] {
					continue
				}
				for _, neighbor := range above.Mesh.Neighbors(cell) {
					if s.reach[neighbor] == unreached && m.Mesh.Carried(neighbor) != sphere.NoVertex {
						s.reach[neighbor] = steps
						next = append(next, neighbor)
					}
				}
			}
			frontier = next
		}
	})
	return s.reach
}

// rooted returns, for each cell of a map, the index of the first of the triangles that the map's mesh started with that
// the cell is in or on the edge of. Those are in the order that the mesh they were taken from has them in.
func rooted(m *gen.Map) []int32 {
	s := shadingOf(m)
	s.rootOnce.Do(func() {
		mesh := m.Mesh
		_, each := mesh.Roots()
		s.roots = make([]int32, len(mesh.Pos))
		for i := range s.roots {
			s.roots[i] = gen.None
		}
		for i, tri := range mesh.Tris {
			for _, cell := range tri {
				if s.roots[cell] == gen.None {
					s.roots[cell] = int32(i / each)
				}
			}
		}
	})
	return s.roots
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

// roadLines returns the line of each of a map's roads, as the points of the unit sphere it passes through, with the
// turns it makes from one cell to the next evened out.
func roadLines(m *gen.Map) [][]sphere.Vec3 {
	s := shadingOf(m)
	s.roadOnce.Do(func() {
		s.roads = make([][]sphere.Vec3, len(m.Roads))
		s.roadCaps = make([]sphere.Cap, len(m.Roads))
		for i := range m.Roads {
			line := make([]sphere.Vec3, len(m.Roads[i].Cells))
			for k, cell := range m.Roads[i].Cells {
				line[k] = m.Mesh.Pos[cell]
			}
			line = soften(line, roadPasses)
			s.roads[i] = line
			s.roadCaps[i] = capOf(0, len(line)-1, func(k int) sphere.Vec3 { return line[k] })
		}
	})
	return s.roads
}

// roadCaps returns a cap that holds each of the lines that roadLines returns.
func roadCaps(m *gen.Map) []sphere.Cap {
	roadLines(m)
	return shadingOf(m).roadCaps
}

// riverCaps returns what capsOf gives for the cells that each of a map's rivers runs through.
func riverCaps(m *gen.Map) [][]sphere.Cap {
	s := shadingOf(m)
	s.riverOnce.Do(func() {
		s.riverCaps = make([][]sphere.Cap, len(m.Rivers))
		for i := range m.Rivers {
			cells := m.Rivers[i].Cells
			s.riverCaps[i] = capsOf(len(cells), func(k int) sphere.Vec3 { return m.Mesh.Pos[cells[k]] })
		}
	})
	return s.riverCaps
}
