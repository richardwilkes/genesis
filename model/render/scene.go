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
	"sync"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// Scene is what a picture is drawn from: the maps of any of the nodes of a world, and the maps above each of them. The
// maps of a scene that have the same parent, which is the map that each was refined from, are drawn side by side: each
// triangle of the parent's cells is drawn from the one of them that is nearest to it, and from the parent's map if
// none of them has it. A map that is the only one below its parent is drawn wherever it reaches. A Scene is safe for
// concurrent use.
type Scene struct {
	// given holds the maps that the scene was made from, less those that were left out, in the order given.
	given []*gen.Map
	// maps holds every map of the scene, each after the maps of the scene that it is the parent of, in the order that
	// those came into the scene. The last is the one that all the rest are below.
	maps []*gen.Map
	// above holds the index in maps of the parent of each map, which is -1 for the last, and below the indexes of the
	// maps that it is the parent of.
	above []int
	below [][]int
	// whole and steps hold what covered and reach return for each of the maps that is one of several below its parent,
	// once ready has set them.
	whole [][]bool
	steps [][]uint8
	// turfs holds what each of those maps draws.
	turfs []turf
	ready sync.Once
	// overviews holds the overviews that the scene was given, less those that were left out, in the order given, and
	// fars what they have of the regions of each map, which is nil for a map with no such region.
	overviews []*gen.Overview
	fars      []*far
}

// turf is the part of one map of a scene that is drawn from it.
type turf struct {
	// by holds the index of the map that each of the triangles that the map's mesh started with is drawn from, which is
	// -1 for one that is left to the map above, and each is how many of the mesh's triangles every one of those has
	// become.
	by   []int32
	each int
	once sync.Once
}

// NewScene returns the scene of the given maps and of the maps above each of them. The first is always part of it. Any
// other is left out unless it is below the map that the first is below all of, which for the maps of one world is the
// world's, and each map that it brings into the scene is of a node of its parent's and the only map of that node
// there. So a map that was made before its parent was last generated is left out. Each map must hold the layers that
// the first does. Where two maps with the same parent are as near to a part of it as each other, the one that came
// into the scene first draws it.
func NewScene(first *gen.Map, rest ...*gen.Map) *Scene {
	return NewSceneOver(nil, first, rest...)
}

// NewSceneOver returns the scene of the given maps, as NewScene does, which has the cities, the rivers, the highways
// and the biomes of each region that it has an overview of as the overview has them, and not as the map of the
// region's continent does. An overview is left out unless it is of a continent's map that is in the scene and of a
// region that the scene has no map of.
func NewSceneOver(overviews []*gen.Overview, first *gen.Map, rest ...*gen.Map) *Scene {
	// held is a map that has come into the scene, with the place among them of its parent and of the maps below it.
	type held struct {
		m     *gen.Map
		below []int
		above int
	}
	var all []held
	places := make(map[*gen.Map]int)
	s := &Scene{}
	add := func(m *gen.Map) {
		var chain []*gen.Map
		top := m
		for ; top != nil; top = top.Parent {
			if _, found := places[top]; found {
				break
			}
			chain = append(chain, top)
		}
		above := -1
		if len(all) != 0 {
			if top == nil {
				return
			}
			above = places[top]
			for _, one := range chain {
				if one.Path == spec.WorldPath || one.Path.Parent() != one.Parent.Path {
					return
				}
			}
			if len(chain) != 0 && slices.ContainsFunc(all[above].below, func(i int) bool {
				return all[i].m.Path == chain[len(chain)-1].Path
			}) {
				return
			}
		}
		for _, one := range slices.Backward(chain) {
			places[one] = len(all)
			if above >= 0 {
				all[above].below = append(all[above].below, len(all))
			}
			all = append(all, held{m: one, above: above})
			above = len(all) - 1
		}
		if !slices.Contains(s.given, m) {
			s.given = append(s.given, m)
		}
	}
	add(first)
	for _, m := range rest {
		add(m)
	}
	// Each map is numbered after those below it.
	order := make([]int, len(all))
	count := 0
	var number func(i int)
	number = func(i int) {
		for _, one := range all[i].below {
			number(one)
		}
		order[i] = count
		count++
	}
	number(0)
	s.maps = make([]*gen.Map, len(all))
	s.above = make([]int, len(all))
	s.below = make([][]int, len(all))
	for i := range all {
		at := order[i]
		s.maps[at] = all[i].m
		s.above[at] = -1
		if all[i].above >= 0 {
			s.above[at] = order[all[i].above]
		}
		for _, one := range all[i].below {
			s.below[at] = append(s.below[at], order[one])
		}
	}
	s.turfs = make([]turf, len(s.maps))
	s.fars = make([]*far, len(s.maps))
	for _, o := range overviews {
		at := slices.Index(s.maps, o.Parent)
		if at < 0 || slices.ContainsFunc(s.maps, func(m *gen.Map) bool { return m.Path == o.Path }) {
			continue
		}
		region := slices.IndexFunc(o.Parent.Regions, func(one gen.Region) bool { return one.ID == o.Path.ID() })
		if region < 0 {
			continue
		}
		if s.fars[at] == nil {
			s.fars[at] = newFar(o.Parent)
		}
		if s.fars[at].by[region] == nil {
			s.fars[at].by[region] = o
			s.overviews = append(s.overviews, o)
		}
	}
	return s
}

// Overviews returns the overviews that the scene was made with, less those that were left out, in the order given.
// Treat it as read-only.
func (s *Scene) Overviews() []*gen.Overview {
	return s.overviews
}

// Biome returns what covers a cell of one of the scene's maps as the scene draws it, which is what the overview of
// the cell's region has, if the scene has one that has other than the map does there.
func (s *Scene) Biome(m *gen.Map, cell int32) biome.Biome {
	if i := slices.Index(s.maps, m); i >= 0 && s.fars[i] != nil {
		return s.fars[i].biomes()[cell]
	}
	return m.Biome[cell]
}

// farAbove returns what the scene's overviews have of the regions of the map that the one at an index was refined
// from, which is nil if they have nothing of them.
func (s *Scene) farAbove(i int) *far {
	if above := s.above[i]; above >= 0 {
		return s.fars[above]
	}
	return nil
}

// Maps returns the maps that the scene was made from, less those that were left out, in the order given, so the first
// is the first that was given. Treat it as read-only.
func (s *Scene) Maps() []*gen.Map {
	return s.given
}

// several reports whether the map at an index is one of several of the scene's that have the same parent, which
// share what they draw between them. One that is not draws all that it has.
func (s *Scene) several(i int) bool {
	return s.above[i] >= 0 && len(s.below[s.above[i]]) > 1
}

// drawnFrom returns the scene that a picture of this one in a style is drawn from: the scene itself, or that of the
// maps that it was made from that have the layers the style draws, or failing any that of the nearest map above the
// first of them that has those layers.
func (s *Scene) drawnFrom(look style.Style) *Scene {
	holds := shaders[look.EnsureValid()].holds
	var held []*gen.Map
	for _, m := range s.given {
		if holds(m) {
			held = append(held, m)
		}
	}
	switch len(held) {
	case len(s.given):
		return s
	case 0:
		return NewScene(drawnFrom(s.given[0], look))
	default:
		return NewSceneOver(s.overviews, held[0], held[1:]...)
	}
}

// reaches fills in how far each of the scene's maps that is one of several below its parent reaches over the parent's
// cells.
func (s *Scene) reaches() {
	s.ready.Do(func() {
		s.whole = make([][]bool, len(s.maps))
		s.steps = make([][]uint8, len(s.maps))
		for i, m := range s.maps {
			if s.several(i) {
				s.whole[i] = covered(m)
				s.steps[i] = reach(m)
			}
		}
	})
}

// drawer returns the index of the map that the triangle between three cells of the map at the index above is drawn
// from, among the maps of the scene below that one, or -1 if none of them has it. That is the map with the fewest
// steps from its own cells to the three, taken together.
func (s *Scene) drawer(above int, a, b, c int32) int {
	best := -1
	var least int
	for _, i := range s.below[above] {
		// A map has a triangle if it has the whole of one of the cells at its corners.
		whole := s.whole[i]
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

// keeper returns the index of the map that is nearest to a cell of the map at the index above, among the maps of the
// scene below that one that have the whole of the cell, or -1 if none does.
func (s *Scene) keeper(above int, cell int32) int {
	best := -1
	for _, i := range s.below[above] {
		if s.whole[i][cell] && (best < 0 || s.steps[i][cell] < s.steps[best][cell]) {
			best = i
		}
	}
	return best
}

// turf returns the part of one of the scene's maps that is drawn from it, or nil if the map is not one of several
// below its parent.
func (s *Scene) turf(i int) *turf {
	if !s.several(i) {
		return nil
	}
	s.reaches()
	own := &s.turfs[i]
	own.once.Do(func() {
		mesh := s.maps[i].Mesh
		roots, each := mesh.Roots()
		own.each = each
		own.by = make([]int32, len(roots))
		for k, root := range roots {
			own.by[k] = int32(s.drawer(s.above[i], mesh.Source[root[0]], mesh.Source[root[1]], mesh.Source[root[2]]))
		}
	})
	return own
}

// drawsTriangle returns a function that reports whether one of the triangles of one of the scene's maps is drawn from
// that map and not from another with the same parent, as all of them are if there is no other.
func (s *Scene) drawsTriangle(i int) func(tri int32) bool {
	own := s.turf(i)
	if own == nil {
		return func(_ int32) bool { return true }
	}
	return func(tri int32) bool { return own.by[int(tri)/own.each] == int32(i) }
}

// draws returns a function that reports whether what is at a cell of one of the scene's maps is drawn from it and not
// from another with the same parent. A cell on the line between two triangles goes with the one that rooted gives it,
// which is the same one in each map that has all of the triangles around the cell.
func (s *Scene) draws(i int) func(cell int32) bool {
	own := s.turf(i)
	if own == nil {
		return func(_ int32) bool { return true }
	}
	roots := rooted(s.maps[i])
	return func(cell int32) bool { return own.by[roots[cell]] == int32(i) }
}

// hides returns a function that reports whether any of up to three cells of the map at an index, which are the corners
// of a triangle or the ends of a step between cells, is one that a map of the scene below it covers, so that what is
// there is drawn from that map. Only the maps that has reports as having what is being drawn count. A cell given as
// sphere.NoVertex is not covered. It returns nil if no map counts.
func (s *Scene) hides(i int, has func(m *gen.Map) bool) func(a, b, c int32) bool {
	var covers [][]bool
	for _, one := range s.below[i] {
		if m := s.maps[one]; has(m) {
			covers = append(covers, covered(m))
		}
	}
	if len(covers) == 0 {
		return nil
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

// showsTriangle returns a function that reports whether one of the triangles of one of the scene's maps is drawn from
// that map: from neither another with the same parent nor one below it.
func (s *Scene) showsTriangle(i int) func(tri int32) bool {
	draws := s.drawsTriangle(i)
	hidden := s.hides(i, func(_ *gen.Map) bool { return true })
	if hidden == nil {
		return draws
	}
	tris := s.maps[i].Mesh.Tris
	if !s.several(i) {
		return func(tri int32) bool { return !hidden(tris[tri][0], tris[tri][1], tris[tri][2]) }
	}
	return func(tri int32) bool { return draws(tri) && !hidden(tris[tri][0], tris[tri][1], tris[tri][2]) }
}

// showsStep returns a function that reports whether a step from one cell of one of the scene's maps to another is
// drawn from that map: the cell that it leaves is not drawn from another map with the same parent, and neither cell
// is covered by a map below that has reports as having what is being drawn.
func (s *Scene) showsStep(i int, has func(m *gen.Map) bool) func(from, to int32) bool {
	draws := s.draws(i)
	hidden := s.hides(i, has)
	switch {
	case hidden == nil:
		return func(from, _ int32) bool { return draws(from) }
	case !s.several(i):
		return func(from, to int32) bool { return !hidden(from, to, sphere.NoVertex) }
	default:
		return func(from, to int32) bool { return draws(from) && !hidden(from, to, sphere.NoVertex) }
	}
}

// continents returns the indexes of the maps of the scene that have what a continent's map does.
func (s *Scene) continents() []int {
	var continents []int
	for i, m := range s.maps {
		if m.Region != nil {
			continents = append(continents, i)
		}
	}
	return continents
}
