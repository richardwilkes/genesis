// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render_test

import (
	"math"
	"runtime"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func smallWorld(t *testing.T) *gen.Map {
	t.Helper()
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), spec.WorldPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFit(t *testing.T) {
	c := check.New(t)
	view := render.Fit(render.Equirectangular{}, 400, 400)
	c.Equal(400, view.Width)
	c.Equal(200, view.Height)

	// The top left of the image is the north-west corner of the map, and the bottom right the south-east.
	x, y := view.Plane(0, 0)
	p, ok := view.Projection.Inverse(x, y)
	c.True(ok)
	lat, lon := p.LatLon()
	c.True(lat > 89.999 && (p.Z > 0.999999 || lon < -179.999), "%v, %v", lat, lon)
	x, y = view.Plane(400, 200)
	c.True(x > 3.14159 && y < -1.57079)
	px, py := view.Pixel(x, y)
	c.True(px > 399.999 && px < 400.001 && py > 199.999 && py < 200.001)
}

func TestFrame(t *testing.T) {
	center := sphere.FromLatLon(30, 50)
	for name, view := range map[string]render.View{
		"map":   render.Frame(center, 0.4, 200),
		"globe": render.Globe(center, 0.4, 200),
	} {
		t.Run(name, func(t *testing.T) {
			c := check.New(t)
			c.Equal(200, view.Width)
			c.Equal(200, view.Height)
			// The center is in the middle of the image, and a point at the edge of what is framed is at the image's
			// edge.
			x, y, ok := view.Projection.Forward(center)
			c.True(ok)
			px, py := view.Pixel(x, y)
			c.True(math.Abs(px-100) < 1e-9 && math.Abs(py-100) < 1e-9, "%v, %v", px, py)
			x, y, ok = view.Projection.Forward(sphere.FromLatLon(30+0.4*180/math.Pi, 50))
			c.True(ok)
			px, py = view.Pixel(x, y)
			c.True(math.Abs(px-100) < 1e-9 && math.Abs(py) < 1e-9, "%v, %v", px, py)
		})
	}

	// A globe framed for more than the half of it that can be seen shows that half.
	view := render.Globe(center, 3, 200)
	check.New(t).Equal(100.0, view.Scale)

	// A place with no size is not enlarged without limit.
	for name, one := range map[string]render.View{
		"map":   render.Frame(center, 0, 200),
		"globe": render.Globe(center, 0, 200),
	} {
		x, y := one.Plane(0, 100)
		check.New(t).True(x < 0 && x > -0.1 && y == 0, "the edge of the %s is at %v, %v", name, x, y)
	}
}

// TestViewShows checks which parts of the sphere a view is taken to show: one in the middle of the image, one whose
// edge reaches into it, and one too large for any but its inside to be in it, and not one that lies beyond the image
// or on the far side of a globe.
func TestViewShows(t *testing.T) {
	center := sphere.FromLatLon(30, 50)
	flat := render.Frame(center, 0.2, 200)
	globe := render.Globe(center, math.Pi/2, 200)
	for _, tc := range []struct {
		name   string
		view   *render.View
		lat    float64
		lon    float64
		radius float64
		want   bool
	}{
		{name: "in the middle", view: &flat, lat: 30, lon: 50, radius: 0.01, want: true},
		{name: "beyond the edge", view: &flat, lat: 30, lon: 80, radius: 0.05},
		{name: "reaching in from beyond the edge", view: &flat, lat: 47, lon: 50, radius: 0.15, want: true},
		{name: "all around the image", view: &flat, lat: -20, lon: 50, radius: 1.2, want: true},
		{name: "on the far side of a globe", view: &globe, lat: -30, lon: -130, radius: 0.3},
		{name: "at the edge of a globe", view: &globe, lat: -30, lon: 50, radius: 0.3, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check.New(t).Equal(tc.want, tc.view.Shows(sphere.FromLatLon(tc.lat, tc.lon), tc.radius))
		})
	}
}

func TestRaster(t *testing.T) {
	c := check.New(t)
	m := smallWorld(t)
	for _, look := range style.Styles {
		// A map of the whole world has no gaps.
		view := render.Fit(render.Equirectangular{}, 64, 64)
		img := render.Raster(render.NewScene(m), look, &view)
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 255 {
				t.Fatalf("%v: pixel %d of the world map is not opaque", look, i/4)
			}
		}

		// A Lambert map is a disc, with nothing outside it.
		view = render.Fit(render.NewLambert(sphere.FromLatLon(20, 30)), 64, 64)
		img = render.Raster(render.NewScene(m), look, &view)
		c.Equal(uint8(255), img.RGBAAt(32, 32).A, "%v", look)
		c.Equal(uint8(0), img.RGBAAt(0, 0).A, "%v", look)
		c.Equal(uint8(0), img.RGBAAt(63, 63).A, "%v", look)

		// The image does not depend on how many goroutines drew it.
		previous := runtime.GOMAXPROCS(1)
		alone := render.Raster(render.NewScene(m), look, &view)
		runtime.GOMAXPROCS(previous)
		c.Equal(img.Pix, alone.Pix, "%v", look)
	}
}

// TestRasterOfPatch checks that a map that covers only part of the world is drawn from itself where it reaches and from
// its parent's map elsewhere, and from its parent's alone in a style whose layers it lacks.
func TestRasterOfPatch(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), "c1", nil)
	c.NoError(err)
	world := m.Parent
	continent := &world.Continents[0]
	view := render.Frame(continent.Center, math.Pi, 96)
	projection := view.Projection
	which := render.NewOverlays(overlay.Coastline, overlay.Rivers)
	own := picture(t, m, &view, which)
	parents := picture(t, world, &view, which)
	// near reports whether the continent's map has any of the world's cells around a pixel, in which case the pixel
	// may be drawn from it.
	near := func(px, py int) bool {
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				p, ok := projection.Inverse(view.Plane(float64(px+dx)+0.5, float64(py+dy)+0.5))
				if !ok {
					continue
				}
				cells, _, _ := world.Mesh.Locate(p, 0)
				for _, cell := range cells {
					if m.Mesh.Carried(cell) != sphere.NoVertex {
						return true
					}
				}
			}
		}
		return false
	}
	var differ, beyond int
	for py := range view.Height {
		for px := range view.Width {
			if own.NRGBAAt(px, py).A != parents.NRGBAAt(px, py).A {
				t.Fatalf("pixel %d, %d is drawn in one picture and not in the other", px, py)
			}
			switch {
			case own.NRGBAAt(px, py) != parents.NRGBAAt(px, py):
				differ++
				if !near(px, py) {
					t.Fatalf("pixel %d, %d is beyond the continent's map, but is not drawn as the world's map has it", px, py)
				}
			case !near(px, py):
				beyond++
			}
		}
	}
	c.True(differ > 0, "nothing was drawn from the continent's map")
	c.True(beyond > 0, "the view shows nothing beyond the continent's map")

	// The continent's map has no plates.
	c.Equal(render.Raster(render.NewScene(world), style.Plates, &view).Pix,
		render.Raster(render.NewScene(m), style.Plates, &view).Pix)
}

// TestRegionRelief pins that a region's map is shaded much as its continent's map shades the same ground, and not by
// every slope between its own far smaller cells.
func TestRegionRelief(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	m, err := atlas.Node(t.Context(), "c1/r1", nil)
	c.NoError(err)
	continent := m.Parent
	own := render.Hillshade(m)
	around := render.Hillshade(continent)
	var apart float64
	var count int
	for cell := range around {
		at := m.Mesh.Carried(int32(cell))
		if at != sphere.NoVertex && m.Mesh.Complete(at) && continent.Elevation[cell] > 0 {
			apart += math.Abs(own[at] - around[cell])
			count++
		}
	}
	if count < 100 {
		t.Fatalf("the region's map has %d of the continent's cells", count)
	}
	apart /= float64(count)
	c.True(apart < 0.03, "the light on a cell differs by %.3f on average", apart)
}
