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
	"image"
	"image/color"
	"runtime"
	"slices"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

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
// drawn from the one of the scene's maps that is nearest to it, from the map above them where they do not reach, and
// wholly from the nearest map above them that has what the style draws when they do not. Pixels that show nothing of
// the world are left transparent.
func Raster(s *Scene, look style.Style, view *View) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, view.Width, view.Height))
	s = s.drawnFrom(look)
	maps := s.lineage()
	shades := make([]shader, len(maps))
	for i, one := range maps {
		shades[i] = shaders[look.EnsureValid()].shade(one)
	}
	rows := func(start, end int) {
		find := newFinder(s)
		for py := start; py < end; py++ {
			// Every row starts its search afresh, so that no pixel depends on how the rows were shared out.
			find.reset()
			for px := range view.Width {
				x, y := view.Plane(float64(px)+0.5, float64(py)+0.5)
				p, ok := view.Projection.Inverse(x, y)
				if !ok {
					continue
				}
				if one, at, found := find.sample(p); found {
					img.SetRGBA(px, py, shades[at](&one))
				}
			}
		}
	}
	workers := min(runtime.GOMAXPROCS(0), view.Height)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { rows(i*view.Height/workers, (i+1)*view.Height/workers) })
	}
	wg.Wait()
	return img
}

// styling is how a style is drawn.
type styling struct {
	// shade makes the shader for a map.
	shade func(m *gen.Map) shader
	// holds reports whether a map has the layers the style draws.
	holds func(m *gen.Map) bool
}

// shaders holds how each style is drawn.
var shaders = map[style.Style]styling{
	style.Biome:         {shade: biomeShader, holds: func(m *gen.Map) bool { return m.Biome != nil }},
	style.Elevation:     {shade: elevationShader, holds: func(m *gen.Map) bool { return m.Elevation != nil }},
	style.Temperature:   {shade: temperatureShader, holds: func(m *gen.Map) bool { return m.MeanTemperature != nil }},
	style.Precipitation: {shade: precipitationShader, holds: func(m *gen.Map) bool { return m.AnnualPrecipitation != nil }},
	style.Plates:        {shade: platesShader, holds: func(m *gen.Map) bool { return m.Plate != nil }},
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

// lineage returns the scene's maps and then each of the maps above them, the nearest first.
func (s *Scene) lineage() []*gen.Map {
	maps := slices.Clone(s.maps)
	for m := s.maps[0].Parent; m != nil; m = m.Parent {
		maps = append(maps, m)
	}
	return maps
}

// Finder finds the points of the sphere in the maps of a scene and, where those do not reach, in the maps above them.
// Each search starts from where the last one ended, so it is quick for points that lie close to one another. It is not
// safe for concurrent use.
type Finder struct {
	find *finder
}

// NewFinder returns a Finder for a scene.
func NewFinder(s *Scene) *Finder {
	return &Finder{find: newFinder(s)}
}

// Find returns the map that the point p is drawn from, which is the first of the scene's maps and the maps above them
// that holds it within a whole cell, along with the triangle of its cells around the point and their weights there,
// as sphere.Mesh.Locate gives them. ok is false if none does.
func (f *Finder) Find(p sphere.Vec3) (m *gen.Map, cells [3]int32, weights [3]float64, ok bool) {
	var at int
	if cells, weights, at, ok = f.find.locate(p); ok {
		m = f.find.maps[at]
	}
	return m, cells, weights, ok
}

// finder finds the points of the sphere in the maps of a scene, which lie side by side, and in the maps above them,
// each of which is refined from part of the next.
type finder struct {
	scene *Scene
	// maps holds the scene's maps and then the maps above them.
	maps []*gen.Map
	// near holds the cell of each map that held the last point found in it, or sphere.NoVertex.
	near []int32
	// between holds the cells of the map above the scene's that the last point looked for among several of the
	// scene's maps lay between, by the index of the map that the triangle between them is drawn from, and sides what
	// a point within that triangle is on the positive side of, for each of the triangle's sides.
	between [3]int32
	by      int
	sides   [3]sphere.Vec3
}

func newFinder(s *Scene) *finder {
	f := &finder{scene: s, maps: s.lineage()}
	f.near = make([]int32, len(f.maps))
	if !s.alone() {
		s.reaches()
	}
	f.reset()
	return f
}

// reset forgets where the last point was, so that what is found next does not depend on what was found before.
func (f *finder) reset() {
	for i := range f.near {
		f.near[i] = sphere.NoVertex
	}
	f.near[len(f.near)-1] = 0
	f.between = [3]int32{sphere.NoVertex, sphere.NoVertex, sphere.NoVertex}
	f.by = -1
}

// sample returns the point p as a sample of the map that it is drawn from, and that map's place among the finder's.
// ok is false if none holds it within a whole cell.
func (f *finder) sample(p sphere.Vec3) (s sample, at int, ok bool) {
	if s.cells, s.weights, at, ok = f.locate(p); ok {
		s.m = f.maps[at]
	}
	return s, at, ok
}

// locate finds p in the map that it is drawn from, and returns that map's place among the finder's.
func (f *finder) locate(p sphere.Vec3) (cells [3]int32, weights [3]float64, at int, ok bool) {
	if f.scene.alone() {
		return f.descend(p, 0)
	}
	// Which of several maps a point is drawn from goes by the triangle of the cells above them that it is in. A point
	// that is still in the triangle that the last one was in is drawn from the same map, so only that one is searched.
	missed := false
	if f.by >= 0 && p.Dot(f.sides[0]) > 0 && p.Dot(f.sides[1]) > 0 && p.Dot(f.sides[2]) > 0 {
		if cells, weights, ok = f.drawn(p); ok {
			return cells, weights, f.by, true
		}
		missed = true
	}
	above := len(f.scene.maps)
	if cells, weights, at, ok = f.descend(p, above); !ok || at != above {
		return cells, weights, at, ok
	}
	if cells != f.between {
		f.between = cells
		f.by = f.scene.drawer(cells[0], cells[1], cells[2])
		pos := f.maps[above].Mesh.Pos
		a, b, c := pos[cells[0]], pos[cells[1]], pos[cells[2]]
		f.sides = [3]sphere.Vec3{b.Cross(c), c.Cross(a), a.Cross(b)}
		missed = false
	}
	if f.by >= 0 && !missed {
		if own, ownWeights, found := f.drawn(p); found {
			return own, ownWeights, f.by, true
		}
	}
	return cells, weights, at, true
}

// drawn finds p in the map that the triangle it lies in is drawn from. The search starts from where the last point
// was found in that map, and failing that from the map's cell at the corner of the triangle nearest to p, since it
// could stop at the wrong side of a gap in the map from elsewhere.
func (f *finder) drawn(p sphere.Vec3) (cells [3]int32, weights [3]float64, ok bool) {
	mesh := f.maps[f.by].Mesh
	if start := f.near[f.by]; start != sphere.NoVertex {
		if cells, weights, ok = mesh.Locate(p, start); ok {
			f.near[f.by] = cells[0]
			return cells, weights, true
		}
	}
	pos := f.maps[len(f.scene.maps)].Mesh.Pos
	corner := f.between[0]
	for _, other := range f.between[1:] {
		if p.Dot(pos[other]) > p.Dot(pos[corner]) {
			corner = other
		}
	}
	if start := mesh.Carried(corner); start != sphere.NoVertex {
		if cells, weights, ok = mesh.Locate(p, start); ok {
			f.near[f.by] = cells[0]
			return cells, weights, true
		}
	}
	f.near[f.by] = sphere.NoVertex
	return cells, weights, false
}

// descend finds p in the first map that holds it, among the map at a place among the finder's and those after it,
// each of which is refined from part of the next.
func (f *finder) descend(p sphere.Vec3, level int) (cells [3]int32, weights [3]float64, at int, ok bool) {
	mesh := f.maps[level].Mesh
	if level == len(f.maps)-1 || f.near[level] != sphere.NoVertex {
		if cells, weights, ok = mesh.Locate(p, f.near[level]); ok {
			f.near[level] = cells[0]
			return cells, weights, level, true
		}
		if level == len(f.maps)-1 {
			return cells, weights, level, false
		}
		f.near[level] = sphere.NoVertex
	}
	// The search of a map that is part of another starts from the cell of the other that holds the point, if the map
	// has that cell. Without one to start from, it could stop at the wrong side of a gap in the map.
	if cells, weights, at, ok = f.descend(p, level+1); !ok || at != level+1 {
		return cells, weights, at, ok
	}
	start := mesh.Carried(cells[0])
	if start == sphere.NoVertex {
		return cells, weights, at, true
	}
	if own, ownWeights, found := mesh.Locate(p, start); found {
		f.near[level] = own[0]
		return own, ownWeights, level, true
	}
	return cells, weights, at, true
}
