// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render_test

import (
	"image"
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/unison"
)

// sideBySide holds the maps of two regions that lie side by side, and cells of their continent's map that tell what
// is drawn from which.
type sideBySide struct {
	continent *gen.Map
	// a and b are the maps of the two regions, and first and second their indexes among the continent's.
	a      *gen.Map
	b      *gen.Map
	first  int32
	second int32
	// inner is a cell of a's region with only cells of that region around it. deep is a cell of b's region with only
	// cells of that region within two steps of it, the whole of which a's map has. before and past are cells beside
	// deep, the one nearer to a's region and the other further from it.
	inner  int32
	deep   int32
	before int32
	past   int32
}

// neighbors returns the first two regions that lie side by side as sideBySide needs them to, the second of which has
// a city.
func neighbors(t *testing.T) *sideBySide {
	t.Helper()
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	mesh := continent.Mesh
	// around reports whether every cell within the given number of steps of a cell is of a region.
	var around func(cell, region int32, steps int) bool
	around = func(cell, region int32, steps int) bool {
		if continent.Region[cell] != region {
			return false
		}
		return steps == 0 || !slices.ContainsFunc(mesh.Neighbors(cell), func(neighbor int32) bool {
			return !around(neighbor, region, steps-1)
		})
	}
	for first := range continent.Regions {
		// The cells three steps from the region are the last that its map has the whole of.
		steps := make([]int, len(mesh.Pos))
		for i := range steps {
			steps[i] = -1
		}
		frontier := continent.Regions[first].Cells
		for _, cell := range frontier {
			steps[cell] = 0
		}
		for ring := 1; ring <= 3; ring++ {
			var next []int32
			for _, cell := range frontier {
				for _, neighbor := range mesh.Neighbors(cell) {
					if steps[neighbor] < 0 {
						steps[neighbor] = ring
						next = append(next, neighbor)
					}
				}
			}
			frontier = next
		}
		for _, deep := range frontier {
			second := continent.Region[deep]
			if second == gen.None || len(continent.Regions[second].Cities) == 0 || !around(deep, second, 2) {
				continue
			}
			side := &sideBySide{continent: continent, first: int32(first), second: second, inner: gen.None, deep: deep}
			for _, cell := range continent.Regions[first].Cells {
				if around(cell, int32(first), 1) && (side.inner == gen.None ||
					mesh.Pos[cell].AngleTo(mesh.Pos[deep]) < mesh.Pos[side.inner].AngleTo(mesh.Pos[deep])) {
					side.inner = cell
				}
			}
			beside := mesh.Neighbors(deep)
			before := slices.IndexFunc(beside, func(neighbor int32) bool { return steps[neighbor] == 2 })
			past := slices.IndexFunc(beside, func(neighbor int32) bool { return steps[neighbor] < 0 })
			if side.inner == gen.None || before < 0 || past < 0 {
				continue
			}
			side.before, side.past = beside[before], beside[past]
			if side.a, err = atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[first].ID), nil); err != nil {
				t.Fatal(err)
			}
			if side.b, err = atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[second].ID), nil); err != nil {
				t.Fatal(err)
			}
			return side
		}
	}
	t.Fatal("no two regions lie side by side as the test needs them to")
	return nil
}

// TestSceneRaster checks that a scene of two regions' maps is drawn from each where the continent's cells are all its
// own, that the second map adds to what the first shows alone, that a map with another parent is left out, that a
// finder finds a point in the map that it is drawn from, and that the picture does not depend on how many goroutines
// drew it.
func TestSceneRaster(t *testing.T) {
	c := check.New(t)
	side := neighbors(t)
	continent := side.continent
	mesh := continent.Mesh
	from, to := mesh.Pos[side.inner], mesh.Pos[side.deep]
	view := render.Frame(from.Add(to).Normalize(), 3*from.AngleTo(to), 192)
	both := render.NewScene(side.a, side.b)
	drawn := render.Raster(both, style.Elevation, &view)
	alone := [2]*image.RGBA{
		render.Raster(render.NewScene(side.a), style.Elevation, &view),
		render.Raster(render.NewScene(side.b), style.Elevation, &view),
	}
	var own [2]int
	added := 0
	near := int32(0)
	for py := range view.Height {
		for px := range view.Width {
			p, ok := view.Projection.Inverse(view.Plane(float64(px)+0.5, float64(py)+0.5))
			if !ok {
				t.Fatalf("pixel %d, %d shows nothing", px, py)
			}
			cells, _, found := mesh.Locate(p, near)
			if !found {
				continue
			}
			near = cells[0]
			for i, region := range [2]int32{side.first, side.second} {
				if slices.ContainsFunc(cells[:], func(cell int32) bool { return continent.Region[cell] != region }) {
					continue
				}
				own[i]++
				if drawn.RGBAAt(px, py) != alone[i].RGBAAt(px, py) {
					t.Fatalf("pixel %d, %d is not drawn from the map of the region it is in", px, py)
				}
				if i == 1 && drawn.RGBAAt(px, py) != alone[0].RGBAAt(px, py) {
					added++
				}
			}
		}
	}
	c.True(own[0] > 100 && own[1] > 100, "%v pixels are within the two regions", own)
	c.True(added > 0, "the second map adds nothing to the picture")

	// A map that has another parent is left out of a scene.
	stray := *side.b
	stray.Parent = side.continent.Parent
	c.Equal([]*gen.Map{side.a}, render.NewScene(side.a, &stray).Maps())

	finder := render.NewFinder(both)
	for i, cell := range [2]int32{side.inner, side.deep} {
		m, _, _, ok := finder.Find(mesh.Pos[cell])
		c.True(ok)
		c.True(m == both.Maps()[i], "the cell of map %d is found in the map of %s", i, m.Path)
	}

	previous := runtime.GOMAXPROCS(1)
	single := render.Raster(both, style.Elevation, &view)
	runtime.GOMAXPROCS(previous)
	c.True(slices.Equal(drawn.Pix, single.Pix), "the picture depends on how many goroutines drew it")
}

// TestSceneOverlays checks that an overlay shows what a map has where the scene is drawn from it and not where the
// scene is drawn from the map of a sibling, and that the places of both are among the scene's.
func TestSceneOverlays(t *testing.T) {
	c := check.New(t)
	side := neighbors(t)
	continent := side.continent
	a := side.a
	mesh := a.Mesh
	// walk returns the cells on the way from one toward a point, as far as the cell nearest to it or the given number
	// of steps.
	walk := func(from int32, toward sphere.Vec3, steps int) []int32 {
		cells := []int32{from}
		for range steps {
			next := from
			for _, neighbor := range mesh.Neighbors(from) {
				if mesh.Pos[neighbor].Dot(toward) > mesh.Pos[next].Dot(toward) {
					next = neighbor
				}
			}
			if next == from {
				break
			}
			from = next
			cells = append(cells, from)
		}
		return cells
	}
	// The way runs from the middle of a cell of the first region to that of a cell of the second, by way of the cell
	// before that one, and six cells on. The continent's highway has the cells at the two ends, so the second map's
	// stretch of it would start at the latter.
	start, before, border := mesh.Carried(side.inner), mesh.Carried(side.before), mesh.Carried(side.deep)
	if border == sphere.NoVertex || !mesh.Complete(border) {
		t.Fatal("the first map does not have the whole of the second region's cell")
	}
	way := walk(start, mesh.Pos[before], len(mesh.Pos))
	way = append(way, walk(before, mesh.Pos[border], len(mesh.Pos))[1:]...)
	if way[len(way)-1] != border {
		t.Fatal("the way does not reach the second region's cell")
	}
	held := len(way)
	way = append(way, walk(border, continent.Mesh.Pos[side.past], 6)[1:]...)
	end := way[len(way)-1]
	if len(way) != held+6 {
		t.Fatalf("the way goes %d cells past the second region's cell", len(way)-held)
	}
	// far is the cell of the second region nearest to that one that the first map has nothing of.
	far := int32(gen.None)
	for _, cell := range continent.Regions[side.second].Cells {
		if mesh.Carried(cell) == sphere.NoVertex && (far == gen.None ||
			continent.Mesh.Pos[cell].AngleTo(mesh.Pos[border]) < continent.Mesh.Pos[far].AngleTo(mesh.Pos[border])) {
			far = cell
		}
	}
	if far == gen.None {
		t.Fatal("the first map has all of the second region")
	}

	// Each map is level ground with nothing on it, but for the continent's, which has a pit at the far cell, and the
	// first, which has a pit at each end of the way, and a river and a highway that run along it.
	above := *continent
	above.Elevation = make([]float64, len(above.Mesh.Pos))
	above.Lake = make([]int32, len(above.Mesh.Pos))
	for i := range above.Elevation {
		above.Elevation[i] = 100
		above.Lake[i] = gen.None
	}
	above.Elevation[far] = -100
	above.Lakes, above.Rivers = nil, nil
	above.Roads = []gen.Road{{Cells: []int32{side.inner, side.deep}, From: gen.None, To: gen.None, Kind: road.Highway}}
	bare := func(m *gen.Map) *gen.Map {
		level := *m
		level.Parent = &above
		level.Elevation = make([]float64, len(m.Mesh.Pos))
		level.Lake = make([]int32, len(m.Mesh.Pos))
		level.Flow = make([]float64, len(m.Mesh.Pos))
		for i := range level.Elevation {
			level.Elevation[i] = 100
			level.Lake[i] = gen.None
		}
		level.Lakes, level.Rivers, level.Roads = nil, nil, nil
		return &level
	}
	first, second := bare(a), bare(side.b)
	first.Elevation[start], first.Elevation[end] = -100, -100
	for _, cell := range way {
		first.Flow[cell] = 400
	}
	first.Rivers = []gen.River{{Cells: way, Flow: 400, Parent: gen.None}}
	first.Roads = []gen.Road{{Cells: way, From: gen.None, To: gen.None, Kind: road.Highway, Parent: 0}}

	view := render.Frame(mesh.Pos[border], 2*mesh.Pos[start].AngleTo(mesh.Pos[border]), 384)
	// shows reports whether an overlay draws within the given number of pixels of a point, in a picture of a scene.
	shows := func(scene *render.Scene, kind overlay.Overlay, p sphere.Vec3, reach int) bool {
		var pixels [2]*image.NRGBA
		for i, which := range [2]render.Overlays{0, render.NewOverlays(kind)} {
			img, err := render.Picture(scene, style.Elevation, &view, which)
			if err != nil {
				t.Fatal(err)
			}
			if pixels[i], err = img.ToNRGBA(); err != nil {
				t.Fatal(err)
			}
		}
		x, y, ok := view.Projection.Forward(p)
		c.True(ok)
		px, py := view.Pixel(x, y)
		for dy := -reach; dy <= reach; dy++ {
			for dx := -reach; dx <= reach; dx++ {
				if at := image.Pt(int(math.Floor(px))+dx, int(math.Floor(py))+dy); pixels[0].NRGBAAt(at.X, at.Y) !=
					pixels[1].NRGBAAt(at.X, at.Y) {
					return true
				}
			}
		}
		return false
	}
	alone, both, turned := render.NewScene(first), render.NewScene(first, second), render.NewScene(second, first)
	for _, kind := range []overlay.Overlay{overlay.Coastline, overlay.Rivers, overlay.Roads} {
		c.True(shows(alone, kind, mesh.Pos[end], 5), "%v: the first map has nothing at the far end of the way", kind)
		c.True(shows(both, kind, mesh.Pos[start], 5), "%v: nothing is drawn where the scene is drawn from the first map",
			kind)
		c.True(shows(turned, kind, mesh.Pos[start], 5), "%v: nothing is drawn of a map that is beside the scene's", kind)
		c.False(shows(both, kind, mesh.Pos[end], 5), "%v: the first map is drawn where the scene is drawn from the second",
			kind)
	}
	// The highway is drawn from the first map as far as the cell that the second map's stretch of it would start at,
	// though the scene is drawn from the second map before that.
	c.True(shows(both, overlay.Roads, mesh.Pos[border], 1), "the highway stops short of the second map's stretch")
	// It is drawn from the same maps in a scene that nothing has been drawn of before.
	roads, err := unison.NewImageFromDrawing(view.Width, view.Height, 72, func(canvas *unison.Canvas) {
		render.DrawOverlays(canvas, render.NewScene(first, second), &view, render.NewOverlays(overlay.Roads))
	})
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := roads.ToNRGBA()
	if err != nil {
		t.Fatal(err)
	}
	// near reports whether the roads are drawn within five pixels of a point.
	near := func(p sphere.Vec3) bool {
		x, y, ok := view.Projection.Forward(p)
		c.True(ok)
		px, py := view.Pixel(x, y)
		for dy := -5; dy <= 5; dy++ {
			for dx := -5; dx <= 5; dx++ {
				if pixels.NRGBAAt(int(math.Floor(px))+dx, int(math.Floor(py))+dy).A != 0 {
					return true
				}
			}
		}
		return false
	}
	c.True(near(mesh.Pos[start]), "no road is drawn in a scene that nothing has been drawn of")
	c.False(near(mesh.Pos[end]), "the first map's roads are drawn where a scene that nothing has been drawn of is drawn "+
		"from the second")
	// The continent's map is drawn only where neither of the others is.
	c.True(shows(alone, overlay.Coastline, continent.Mesh.Pos[far], 12), "the continent's map has nothing at the far cell")
	c.False(shows(both, overlay.Coastline, continent.Mesh.Pos[far], 12),
		"the continent's map is drawn where the scene is drawn from the second")

	// The settlements of both regions are among the scene's places, with the cities of the rest of the continent.
	elsewhere := 0
	for i := range continent.Cities {
		if region := continent.Cities[i].Region; region != side.first && region != side.second {
			elsewhere++
		}
	}
	c.Equal(len(a.Settlements)+len(side.b.Settlements)+elsewhere, len(render.Places(render.NewScene(a, side.b))))

	// A step of a highway from a cell at the rim of both maps to one that both have the whole of is drawn from one of
	// them only.
	state := func(m *gen.Map, cell int32) (has, whole bool) {
		held := m.Mesh.Carried(cell)
		return held != sphere.NoVertex, held != sphere.NoVertex && m.Mesh.Complete(held)
	}
	var step []int32
	for cell := range int32(len(continent.Mesh.Pos)) {
		hasA, wholeA := state(a, cell)
		hasB, wholeB := state(side.b, cell)
		if !hasA || !hasB || wholeA || wholeB {
			continue
		}
		for _, neighbor := range continent.Mesh.Neighbors(cell) {
			_, wholeA = state(a, neighbor)
			if _, wholeB = state(side.b, neighbor); wholeA && wholeB {
				step = []int32{cell, neighbor}
			}
		}
	}
	if step == nil {
		t.Fatal("no cell at the rim of both maps is beside one that both have the whole of")
	}
	above.Roads = append(above.Roads, gen.Road{Cells: step, From: gen.None, To: gen.None, Kind: road.Highway})
	drawn := 0
	for i, m := range both.Maps() {
		drawn += len(render.Kept(both, i, &gen.Road{
			Cells:  []int32{m.Mesh.Carried(step[0]), m.Mesh.Carried(step[1])},
			From:   gen.None,
			To:     gen.None,
			Kind:   road.Highway,
			Parent: 1,
		}))
	}
	c.Equal(1, drawn, "the maps that draw a step of a highway from a cell at the rim of both")
}
