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
	"image"
	"image/color"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

// rowBand is how many rows of an image a goroutine draws before it takes the next that are left.
const rowBand = 8

// sample is a point of a map to be colored: the triangle of cells around it and the weight of each at the point. The
// first cell is the one that holds the point.
type sample struct {
	m       *gen.Map
	cells   [3]int32
	weights [3]float64
}

// value returns the layer's value at the point, interpolated from the cells around it.
func (s *sample) value(layer []float64) float64 {
	return s.weights[0]*layer[s.cells[0]] + s.weights[1]*layer[s.cells[1]] + s.weights[2]*layer[s.cells[2]]
}

// shader returns the color of a point of a map.
type shader func(s *sample) color.RGBA

// Raster returns an image of the part of a scene the view shows, colored in the given style. Each part of the world is
// drawn from the finest of the scene's maps that has it, and where several with the same parent do, from the one that
// is nearest to it. A scene whose maps lack what the style draws is drawn from those of them that have it, or failing
// any from the nearest map above them that does. Pixels that show nothing of the world are left transparent.
func Raster(s *Scene, look style.Style, view *View) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, view.Width, view.Height))
	s = s.drawnFrom(look)
	// What a map is shaded by is worked out the first time that it is drawn, so the maps are seen to at once.
	shade := shaders[look.EnsureValid()].shade
	jobs := make([]func() shader, len(s.maps))
	for i, one := range s.maps {
		jobs[i] = func() shader { return shade(one, s.fars[i]) }
	}
	shades := apart(jobs)()
	// one is a sample for the rows to use, which is kept from one pixel to the next: a shader is handed it by its
	// address, so one made for each pixel would be made on the heap.
	rows := func(find *finder, one *sample, start, end int) {
		for py := start; py < end; py++ {
			// Every row starts its search afresh, so that no pixel depends on how the rows were shared out.
			find.reset()
			for px := range view.Width {
				x, y := view.Plane(float64(px)+0.5, float64(py)+0.5)
				p, ok := view.Projection.Inverse(x, y)
				if !ok {
					continue
				}
				if at, found := find.sample(p, one); found {
					img.SetRGBA(px, py, shades[at](one))
				}
			}
		}
	}
	// A goroutine takes the next band of rows that is left once it is done with one, so that a core which is slower
	// than the others, or has the lines of an overlay to work out as well, holds up no more than a band.
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), (view.Height+rowBand-1)/rowBand) {
		wg.Go(func() {
			find := newFinder(s)
			var one sample
			for {
				start := int(next.Add(rowBand)) - rowBand
				if start >= view.Height {
					return
				}
				rows(find, &one, start, min(start+rowBand, view.Height))
			}
		})
	}
	wg.Wait()
	return img
}

// styling is how a style is drawn.
type styling struct {
	// shade makes the shader for a map, given what the overviews of a scene have of its regions, which may be nil.
	shade func(m *gen.Map, over *far) shader
	// holds reports whether a map has the layers the style draws.
	holds func(m *gen.Map) bool
}

// shaders holds how each style is drawn.
var shaders = map[style.Style]styling{
	style.Biome:       {shade: biomeShader, holds: func(m *gen.Map) bool { return m.Biome != nil }},
	style.Elevation:   {shade: alone(elevationShader), holds: func(m *gen.Map) bool { return m.Elevation != nil }},
	style.Temperature: {shade: alone(temperatureShader), holds: func(m *gen.Map) bool { return m.MeanTemperature != nil }},
	style.Precipitation: {
		shade: alone(precipitationShader),
		holds: func(m *gen.Map) bool { return m.AnnualPrecipitation != nil },
	},
	style.Plates: {shade: alone(platesShader), holds: func(m *gen.Map) bool { return m.Plate != nil }},
}

// alone makes what shades a map in a style that draws nothing of an overview.
func alone(shade func(m *gen.Map) shader) func(m *gen.Map, over *far) shader {
	return func(m *gen.Map, _ *far) shader { return shade(m) }
}

// drawnFrom returns the map that a picture of m in a style is drawn from: m itself, or the nearest map above it that
// has the layers the style draws.
func drawnFrom(m *gen.Map, look style.Style) *gen.Map {
	holds := shaders[look.EnsureValid()].holds
	for m.Parent != nil && !holds(m) {
		m = m.Parent
	}
	return m
}

// Finder finds the points of the sphere in the maps of a scene. Each search starts from where the last one ended, so it
// is quick for points that lie close to one another. It is not safe for concurrent use.
type Finder struct {
	find *finder
}

// NewFinder returns a Finder for a scene.
func NewFinder(s *Scene) *Finder {
	return &Finder{find: newFinder(s)}
}

// Find returns the map of the scene that the point p is drawn from, along with the triangle of its cells around the
// point and their weights there, as sphere.Mesh.Locate gives them. ok is false if no map holds the point within a
// whole cell.
func (f *Finder) Find(p sphere.Vec3) (m *gen.Map, cells [3]int32, weights [3]float64, ok bool) {
	at, ok := f.find.locate(p)
	if !ok {
		return nil, cells, weights, false
	}
	return f.find.maps[at], f.find.cells, f.find.weights, true
}

// finder finds the points of the sphere in the maps of a scene, each of which but the last is refined from part of
// another of them.
type finder struct {
	scene *Scene
	// maps holds the scene's maps, the last of which all the rest are below.
	maps []*gen.Map
	// near holds the cell of each map that held the last point found in it, or sphere.NoVertex, and fixes the triangle
	// that the point was in.
	near  []int32
	fixes []sphere.Fix
	// shared holds, for each map whose triangles the maps below it share out, what was last worked out of which of
	// them a point is drawn from.
	shared []sharing
	// above holds the index of the parent of each map, which is -1 for the last, and below those of the maps of the
	// scene that it is the parent of.
	above []int
	below [][]int
	// sole holds what the scene's sole gives for each map.
	sole []int
	// from is the index of the map that a search starts below, which is the last that one went down from, or -1 if the
	// scene has one map.
	from int
	// cells and weights hold the triangle of cells around the last point that was found, in the map that it was found
	// in, and the weight of each there. A search that has found the point in a map leaves them there for the search of
	// the maps below that one to go by, and to stand if none of those holds the point.
	cells   [3]int32
	weights [3]float64
}

// sharing holds the cells of a map that the last point looked for among the maps below it lay between, the index of
// the map that the triangle between them is drawn from, or -1 if it is none of those, and what a point within that
// triangle is on the positive side of, for each of the triangle's sides.
type sharing struct {
	between [3]int32
	by      int
	sides   [3]sphere.Vec3
}

func newFinder(s *Scene) *finder {
	f := &finder{
		scene:  s,
		maps:   s.maps,
		near:   make([]int32, len(s.maps)),
		fixes:  make([]sphere.Fix, len(s.maps)),
		shared: make([]sharing, len(s.maps)),
		above:  s.above,
		below:  s.below,
		sole:   make([]int, len(s.maps)),
	}
	for i := range f.sole {
		f.sole[i] = s.sole(i)
	}
	f.reset()
	return f
}

// reset forgets where the last point was, so that what is found next does not depend on what was found before.
func (f *finder) reset() {
	for i := range f.near {
		f.near[i] = sphere.NoVertex
		f.fixes[i].Forget()
		f.shared[i] = sharing{between: [3]int32{sphere.NoVertex, sphere.NoVertex, sphere.NoVertex}, by: -1}
	}
	last := len(f.maps) - 1
	f.near[last] = 0
	f.from = -1
	if len(f.below[last]) != 0 {
		f.from = last
	}
}

// sample makes s the point p as a sample of the map that it is drawn from, and returns that map's place among the
// finder's. ok is false if none holds it within a whole cell, and s is then left as it was.
func (f *finder) sample(p sphere.Vec3, s *sample) (at int, ok bool) {
	if at, ok = f.locate(p); ok {
		s.m = f.maps[at]
		s.cells = f.cells
		s.weights = f.weights
	}
	return at, ok
}

// locate finds p in the map that it is drawn from, and returns that map's place among the finder's. Where it was found
// there is in cells and weights.
func (f *finder) locate(p sphere.Vec3) (at int, ok bool) {
	if f.from < 0 {
		return f.top(p)
	}
	at, ok = f.under(f.from, p)
	// A map that the point was found in by another way than through the maps below it has yet to have those looked in.
	for ok && len(f.below[at]) != 0 && !f.leads(at) {
		f.from = at
		at = f.down(at, p)
	}
	return at, ok
}

// leads reports whether the map at an index is the one that the search started below, or is above that one.
func (f *finder) leads(i int) bool {
	for at := f.from; at >= 0; at = f.above[at] {
		if at == i {
			return true
		}
	}
	return false
}

// top finds p in the map that all the rest are below.
func (f *finder) top(p sphere.Vec3) (at int, ok bool) {
	at = len(f.maps) - 1
	cells, weights, ok := f.maps[at].Mesh.LocateNear(p, f.near[at], &f.fixes[at])
	if ok {
		f.near[at] = cells[0]
		f.cells, f.weights = cells, weights
	}
	return at, ok
}

// in finds p in the map at an index, or in whichever other map it is drawn from if not from that one or one below it.
func (f *finder) in(i int, p sphere.Vec3) (at int, ok bool) {
	if above := f.above[i]; above >= 0 {
		return f.under(above, p)
	}
	return f.top(p)
}

// under finds p in the map that it is drawn from among those below the map at an index, that map itself and the maps
// that are not below it.
func (f *finder) under(above int, p sphere.Vec3) (at int, ok bool) {
	if only := f.sole[above]; only >= 0 {
		return f.only(only, p)
	}
	return f.among(above, p)
}

// only finds p in the map at an index, which is the only one below its parent and all of which is drawn from it, if
// that map holds it, and otherwise in whichever other map it is drawn from.
func (f *finder) only(i int, p sphere.Vec3) (at int, ok bool) {
	if f.near[i] != sphere.NoVertex {
		if cells, weights, found := f.maps[i].Mesh.LocateNear(p, f.near[i], &f.fixes[i]); found {
			f.near[i] = cells[0]
			f.cells, f.weights = cells, weights
			return i, true
		}
		f.near[i] = sphere.NoVertex
	}
	above := f.above[i]
	if at, ok = f.in(above, p); !ok || at != above {
		return at, ok
	}
	return f.enter(i, p), true
}

// enter finds p in the map at an index, which is the only one below its parent and all of which is drawn from it, once
// it has been found in the parent's map, and returns the parent's index if the map does not hold it. The search starts
// from the cell of the parent's that holds the point, if the map has that cell. Without one to start from, it could
// stop at the wrong side of a gap in the map.
func (f *finder) enter(i int, p sphere.Vec3) int {
	mesh := f.maps[i].Mesh
	if start := mesh.Carried(f.cells[0]); start != sphere.NoVertex {
		if cells, weights, found := mesh.LocateNear(p, start, &f.fixes[i]); found {
			f.near[i] = cells[0]
			f.cells, f.weights = cells, weights
			return i
		}
	}
	f.near[i] = sphere.NoVertex
	return f.above[i]
}

// among finds p in the map that it is drawn from among those below the map at an index, which share out its
// triangles, and otherwise in whichever other map it is drawn from. Which of the maps a point is drawn from goes by
// the triangle of the cells above them that it is in. A point that is still in the triangle that the last one was in
// is drawn from the same map, so only that one is searched.
func (f *finder) among(above int, p sphere.Vec3) (at int, ok bool) {
	shared := &f.shared[above]
	missed := false
	if shared.by >= 0 && p.Dot(shared.sides[0]) > 0 && p.Dot(shared.sides[1]) > 0 && p.Dot(shared.sides[2]) > 0 {
		if f.drawn(above, p) {
			return shared.by, true
		}
		missed = true
	}
	if at, ok = f.in(above, p); !ok || at != above {
		return at, ok
	}
	return f.pick(above, p, missed), true
}

// pick finds p in the one of the maps below the map at an index, which share out its triangles, that the triangle
// around it there is drawn from, once it has been found in that map, and returns the index if the triangle is drawn
// from none of them or the one does not hold the point. missed is true if the map that the last point's triangle is
// drawn from has been searched for p in vain.
func (f *finder) pick(above int, p sphere.Vec3, missed bool) int {
	shared := &f.shared[above]
	if f.cells != shared.between {
		shared.between = f.cells
		shared.by = f.scene.drawer(above, f.cells[0], f.cells[1], f.cells[2])
		pos := f.maps[above].Mesh.Pos
		a, b, c := pos[f.cells[0]], pos[f.cells[1]], pos[f.cells[2]]
		shared.sides = [3]sphere.Vec3{b.Cross(c), c.Cross(a), a.Cross(b)}
		missed = false
	}
	if shared.by >= 0 && !missed && f.drawn(above, p) {
		return shared.by
	}
	return above
}

// down finds p in the maps below the one at an index, once it has been found in that one, and returns the index if
// none of them draws it.
func (f *finder) down(at int, p sphere.Vec3) int {
	if only := f.sole[at]; only >= 0 {
		return f.enter(only, p)
	}
	return f.pick(at, p, false)
}

// drawn finds p in the map that the triangle it lies in, of the cells of the map at an index, is drawn from, and
// reports whether that map holds it. The search starts from where the last point was found in that map, and failing
// that from the map's cell at the corner of the triangle nearest to p, since it could stop at the wrong side of a gap
// in the map from elsewhere.
func (f *finder) drawn(above int, p sphere.Vec3) bool {
	shared := &f.shared[above]
	mesh := f.maps[shared.by].Mesh
	if start := f.near[shared.by]; start != sphere.NoVertex {
		if cells, weights, ok := mesh.LocateNear(p, start, &f.fixes[shared.by]); ok {
			f.near[shared.by] = cells[0]
			f.cells, f.weights = cells, weights
			return true
		}
	}
	pos := f.maps[above].Mesh.Pos
	corner := shared.between[0]
	for _, other := range shared.between[1:] {
		if p.Dot(pos[other]) > p.Dot(pos[corner]) {
			corner = other
		}
	}
	if start := mesh.Carried(corner); start != sphere.NoVertex {
		if cells, weights, ok := mesh.LocateNear(p, start, &f.fixes[shared.by]); ok {
			f.near[shared.by] = cells[0]
			f.cells, f.weights = cells, weights
			return true
		}
	}
	f.near[shared.by] = sphere.NoVertex
	return false
}
