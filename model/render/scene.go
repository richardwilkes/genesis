// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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
// none of them has it. A map has a triangle if it has the whole of one of its cells, so a map that is the only one
// below its parent is drawn wherever it has such a triangle. A Scene is safe for concurrent use.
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
	// grounds holds what the maps below each map that has any have of its cells, once ground has been asked for it.
	grounds []ground
	// turfs holds what each of the maps that has a parent draws.
	turfs []turf
	// overviews holds the overviews that the scene was given, less those that were left out, in the order given, and
	// fars what they have of the regions of each map, which is nil for a map with no such region.
	overviews []*gen.Overview
	fars      []*far
}

// ground is what the maps of a scene that were refined from one of its maps have of that map's cells. A scene may have
// the maps of scores of regions below that of a continent, of which only a few have any one cell.
type ground struct {
	// first holds where in held what the maps have of each cell starts, and after the last cell where it ends. What
	// they have of a cell is in the order of the maps.
	first []int32
	held  []holding
	once  sync.Once
}

// holding is what one of the maps below another has of a cell of that one.
type holding struct {
	// by is the index of the map among the scene's.
	by int32
	// steps is what reach gives the map for the cell.
	steps uint8
	// whole is true if the map has the whole of the cell.
	whole bool
}

// of returns what the maps have of a cell.
func (g *ground) of(cell int32) []holding {
	return g.held[g.first[cell]:g.first[cell+1]]
}

// steps returns how many steps a cell is from the cells of the map at an index, or unreached if that map does not
// have it.
func (g *ground) steps(by, cell int32) int {
	for _, one := range g.of(cell) {
		if one.by == by {
			return int(one.steps)
		}
	}
	return unreached
}

// drawer returns the index of the map that the triangle between three cells is drawn from, or -1 if none of the maps
// has it. That is the map with the fewest steps from its own cells to the three, taken together, and of two that are
// as near the one that came into the scene first.
func (g *ground) drawer(a, b, c int32) int {
	best := int32(-1)
	var least int
	for _, cell := range [...]int32{a, b, c} {
		// A map has a triangle if it has the whole of one of the cells at its corners.
		for _, one := range g.of(cell) {
			if !one.whole || one.by == best {
				continue
			}
			sum := g.steps(one.by, a) + g.steps(one.by, b) + g.steps(one.by, c)
			if best < 0 || sum < least || (sum == least && one.by < best) {
				best, least = one.by, sum
			}
		}
	}
	return int(best)
}

// keeper returns the index of the map that is nearest to a cell among those that have the whole of it, or -1 if none
// does.
func (g *ground) keeper(cell int32) int {
	best := -1
	var least uint8
	for _, one := range g.of(cell) {
		if one.whole && (best < 0 || one.steps < least) {
			best, least = int(one.by), one.steps
		}
	}
	return best
}

// turf is the part of one map of a scene that is drawn from it.
type turf struct {
	// by holds the index of the map that each of the triangles that the map's mesh started with is drawn from, which is
	// -1 for one that is left to the map above, and each is how many of the mesh's triangles every one of those has
	// become.
	by   []int32
	each int
	// all is true if every one of those triangles is drawn from the map.
	all  bool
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
// region that the scene has no map of, or only a coarse one, which has the region's land and nothing that an overview
// holds.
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
	s.grounds = make([]ground, len(s.maps))
	s.turfs = make([]turf, len(s.maps))
	s.fars = make([]*far, len(s.maps))
	for _, o := range overviews {
		at := slices.Index(s.maps, o.Parent)
		if at < 0 || slices.ContainsFunc(s.maps, func(m *gen.Map) bool { return m.Path == o.Path && !m.Coarse() }) {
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
// share what they draw between them.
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

// ground returns what the maps of the scene below the one at an index have of that map's cells.
func (s *Scene) ground(above int) *ground {
	g := &s.grounds[above]
	g.once.Do(func() {
		below := s.below[above]
		// How far each map reaches is worked out once and kept with it, which takes the longest the first time.
		jobs := make([]func() []uint8, len(below))
		for k, i := range below {
			jobs[k] = func() []uint8 { return reach(s.maps[i]) }
		}
		reaches := apart(jobs)()
		g.first = make([]int32, len(s.maps[above].Mesh.Pos)+1)
		for k, i := range below {
			for at, source := range s.maps[i].Mesh.Source {
				if reaches[k][at] != unreached {
					g.first[source+1]++
				}
			}
		}
		for cell := range len(g.first) - 1 {
			g.first[cell+1] += g.first[cell]
		}
		g.held = make([]holding, g.first[len(g.first)-1])
		next := slices.Clone(g.first[:len(g.first)-1])
		for k, i := range below {
			mesh := s.maps[i].Mesh
			for at, source := range mesh.Source {
				if steps := reaches[k][at]; steps != unreached {
					g.held[next[source]] = holding{by: int32(i), steps: steps, whole: mesh.Complete(int32(at))}
					next[source]++
				}
			}
		}
	})
	return g
}

// drawer returns the index of the map that the triangle between three cells of the map at the index above is drawn
// from, among the maps of the scene below that one, or -1 if none of them has it.
func (s *Scene) drawer(above int, a, b, c int32) int {
	return s.ground(above).drawer(a, b, c)
}

// keeper returns the index of the map that is nearest to a cell of the map at the index above, among the maps of the
// scene below that one that have the whole of the cell, or -1 if none does.
func (s *Scene) keeper(above int, cell int32) int {
	return s.ground(above).keeper(cell)
}

// turf returns the part of one of the scene's maps that is drawn from it, or nil if all of it is: the map has no
// parent, or each of its triangles is drawn from it.
func (s *Scene) turf(i int) *turf {
	above := s.above[i]
	if above < 0 {
		return nil
	}
	own := &s.turfs[i]
	own.once.Do(func() {
		mesh := s.maps[i].Mesh
		roots, each := mesh.Roots()
		own.each = each
		own.by = make([]int32, len(roots))
		own.all = true
		shared := s.ground(above)
		for k, root := range roots {
			own.by[k] = int32(shared.drawer(mesh.Source[root[0]], mesh.Source[root[1]], mesh.Source[root[2]]))
			own.all = own.all && own.by[k] == int32(i)
		}
	})
	if own.all {
		return nil
	}
	return own
}

// sole returns the index of the only map of the scene below the one at an index, if all of that map is drawn from it,
// and otherwise -1: the maps below share out the triangles of the one at the index, or leave some to it.
func (s *Scene) sole(above int) int {
	if below := s.below[above]; len(below) == 1 && s.turf(below[0]) == nil {
		return below[0]
	}
	return -1
}

// drawsTriangle returns a function that reports whether one of the triangles of one of the scene's maps is drawn from
// that map, and neither from another with the same parent nor from the parent's.
func (s *Scene) drawsTriangle(i int) func(tri int32) bool {
	own := s.turf(i)
	if own == nil {
		return func(_ int32) bool { return true }
	}
	return func(tri int32) bool { return own.by[int(tri)/own.each] == int32(i) }
}

// draws returns a function that reports whether what is at a cell of one of the scene's maps is drawn from it, and
// neither from another with the same parent nor from the parent's. A cell on the line between two triangles goes with
// the one that rooted gives it, which is the same one in each map that has all of the triangles around the cell.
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
	counts := make([]bool, len(s.maps))
	none := true
	for _, one := range s.below[i] {
		if has(s.maps[one]) {
			counts[one] = true
			none = false
		}
	}
	if none {
		return nil
	}
	shared := s.ground(i)
	covers := func(cell int32) bool {
		for _, one := range shared.of(cell) {
			if one.whole && counts[one.by] {
				return true
			}
		}
		return false
	}
	return func(a, b, c int32) bool {
		return covers(a) || covers(b) || (c != sphere.NoVertex && covers(c))
	}
}

// showsTriangle returns a function that reports whether one of the triangles of one of the scene's maps is drawn from
// that map: from neither another with the same parent, the parent's nor one below it.
func (s *Scene) showsTriangle(i int) func(tri int32) bool {
	draws := s.drawsTriangle(i)
	hidden := s.hides(i, func(_ *gen.Map) bool { return true })
	if hidden == nil {
		return draws
	}
	tris := s.maps[i].Mesh.Tris
	if s.turf(i) == nil {
		return func(tri int32) bool { return !hidden(tris[tri][0], tris[tri][1], tris[tri][2]) }
	}
	return func(tri int32) bool { return draws(tri) && !hidden(tris[tri][0], tris[tri][1], tris[tri][2]) }
}

// showsStep returns a function that reports whether a step from one cell of one of the scene's maps to another is
// drawn from that map: the cell that it leaves is drawn neither from another map with the same parent nor from the
// parent's, and neither cell is covered by a map below that has reports as having what is being drawn.
func (s *Scene) showsStep(i int, has func(m *gen.Map) bool) func(from, to int32) bool {
	draws := s.draws(i)
	hidden := s.hides(i, has)
	switch {
	case hidden == nil:
		return func(from, _ int32) bool { return draws(from) }
	case s.turf(i) == nil:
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
