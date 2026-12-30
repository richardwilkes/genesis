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
	"sync"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

// Scene is what a picture is drawn from: a map, the maps of those of its siblings that are drawn beside it, and the
// maps above them. The siblings of a map are the other nodes that its parent is made up of. Each triangle of the
// parent's cells is drawn from the one of those maps that is nearest to it, and from the parent's map if none of them
// has it. A Scene is safe for concurrent use.
type Scene struct {
	// maps holds the map and then its siblings.
	maps []*gen.Map
	// whole and steps hold what covered and reach return for each of the maps, once ready has set them.
	whole [][]bool
	steps [][]uint8
	// turfs holds what each of the maps draws, if there is more than one.
	turfs []turf
	ready sync.Once
}

// turf is the part of one map of a scene that is drawn from it.
type turf struct {
	// runs holds the ranges of the map's triangles that are drawn from it, as the indexes of the first of each range
	// and of the one after the last.
	runs [][2]int
	// by holds the index of the map that each of the triangles that the map's mesh started with is drawn from.
	by   []int32
	once sync.Once
}

// NewScene returns the scene of a map with the maps of the given siblings beside it, each of which must hold the
// layers that the map does. A map that does not have the same parent as m is left out, as one made before the parent
// was last generated would be. Where two of the maps are as near to a part of the parent as each other, the one given
// first draws it.
func NewScene(m *gen.Map, beside ...*gen.Map) *Scene {
	s := &Scene{maps: []*gen.Map{m}}
	for _, one := range beside {
		if one != m && one.Parent == m.Parent && m.Parent != nil {
			s.maps = append(s.maps, one)
		}
	}
	if !s.alone() {
		s.turfs = make([]turf, len(s.maps))
	}
	return s
}

// Map returns the map that the scene is of.
func (s *Scene) Map() *gen.Map {
	return s.maps[0]
}

// Maps returns the map that the scene is of and then the maps of its siblings. Treat it as read-only.
func (s *Scene) Maps() []*gen.Map {
	return s.maps
}

// alone reports whether the scene's map has no siblings beside it, in which case all of it is drawn.
func (s *Scene) alone() bool {
	return len(s.maps) == 1
}

// drawnFrom returns the scene that a picture of this one in a style is drawn from: the scene itself, or that of the
// nearest map above it that has the layers the style draws.
func (s *Scene) drawnFrom(look style.Style) *Scene {
	if m := drawnFrom(s.maps[0], look); m != s.maps[0] {
		return NewScene(m)
	}
	return s
}

// reaches fills in how far each of the scene's maps reaches over the parent's cells.
func (s *Scene) reaches() {
	s.ready.Do(func() {
		s.whole = make([][]bool, len(s.maps))
		s.steps = make([][]uint8, len(s.maps))
		for i, m := range s.maps {
			s.whole[i] = covered(m)
			s.steps[i] = reach(m)
		}
	})
}

// drawer returns the index of the map that the triangle between three of the parent's cells is drawn from, or -1 if
// none of the maps has it. That is the map with the fewest steps from its own cells to the three, taken together.
func (s *Scene) drawer(a, b, c int32) int {
	best := -1
	var least int
	for i, whole := range s.whole {
		// A map has a triangle if it has the whole of one of the cells at its corners.
		if !whole[a] && !whole[b] && !whole[c] {
			continue
		}
		steps := s.steps[i]
		if sum := int(steps[a]) + int(steps[b]) + int(steps[c]); best < 0 || sum < least {
			best, least = i, sum
		}
	}
	return best
}

// keeper returns the index of the map that is nearest to one of the parent's cells among those that have the whole of
// it, or -1 if none does.
func (s *Scene) keeper(cell int32) int {
	best := -1
	for i, whole := range s.whole {
		if whole[cell] && (best < 0 || s.steps[i][cell] < s.steps[best][cell]) {
			best = i
		}
	}
	return best
}

// turf returns the part of one of the scene's maps that is drawn from it, or nil if the map is alone.
func (s *Scene) turf(i int) *turf {
	if s.alone() {
		return nil
	}
	s.reaches()
	own := &s.turfs[i]
	own.once.Do(func() {
		mesh := s.maps[i].Mesh
		roots, each := mesh.Roots()
		own.by = make([]int32, len(roots))
		for k, root := range roots {
			own.by[k] = int32(s.drawer(mesh.Source[root[0]], mesh.Source[root[1]], mesh.Source[root[2]]))
			if own.by[k] != int32(i) {
				continue
			}
			start := k * each
			if last := len(own.runs) - 1; last >= 0 && own.runs[last][1] == start {
				own.runs[last][1] += each
			} else {
				own.runs = append(own.runs, [2]int{start, start + each})
			}
		}
	})
	return own
}

// triangles returns the ranges of the triangles of one of the scene's maps that are drawn from it, as the indexes of
// the first of each range and of the one after the last.
func (s *Scene) triangles(i int) [][2]int {
	if own := s.turf(i); own != nil {
		return own.runs
	}
	return [][2]int{{0, len(s.maps[i].Mesh.Tris)}}
}

// draws returns a function that reports whether what is at a cell of one of the scene's maps is drawn from it. A cell
// on the line between two triangles goes with the one that rooted gives it, which is the same one in each map that
// has all of the triangles around the cell.
func (s *Scene) draws(i int) func(cell int32) bool {
	own := s.turf(i)
	if own == nil {
		return func(_ int32) bool { return true }
	}
	roots := rooted(s.maps[i])
	return func(cell int32) bool { return own.by[roots[cell]] == int32(i) }
}

// coveredBy returns a function that reports whether any of up to three cells of the map above the scene's, which are
// the corners of a triangle or the ends of a step between cells, is one that one of the scene's maps covers, counting
// only the maps that has reports as having what is being drawn. A cell given as sphere.NoVertex is not.
func (s *Scene) coveredBy(has func(m *gen.Map) bool) func(a, b, c int32) bool {
	var covers [][]bool
	if s.maps[0].Parent != nil {
		for _, m := range s.maps {
			if has(m) {
				covers = append(covers, covered(m))
			}
		}
	}
	return func(a, b, c int32) bool {
		for _, one := range covers {
			if one[a] || one[b] || (c != sphere.NoVertex && one[c]) {
				return true
			}
		}
		return false
	}
}

// above calls a function for each of the maps above the scene's, nearest first, giving it a function that reports
// whether the scene's maps or a map nearer to them covers any of up to three of its cells, as coveredBy does. Only
// the maps that has reports as having what is being drawn count, and only those are passed on.
func (s *Scene) above(has func(m *gen.Map) bool, draw func(m *gen.Map, skip func(a, b, c int32) bool)) {
	skip := s.coveredBy(has)
	for m := s.maps[0].Parent; m != nil; m = m.Parent {
		if !has(m) {
			continue
		}
		draw(m, skip)
		if m.Parent != nil {
			skip = coveredBy(m)
		}
	}
}

// continents returns the maps of the scene that have what a continent's map does, or failing that the nearest map
// above them that does.
func (s *Scene) continents() []*gen.Map {
	if s.maps[0].Region != nil {
		return s.maps
	}
	if m := placed(s.maps[0].Parent); m != nil {
		return []*gen.Map{m}
	}
	return nil
}
