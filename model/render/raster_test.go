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
	"math"
	"runtime"
	"testing"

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
}

func TestRaster(t *testing.T) {
	c := check.New(t)
	m := smallWorld(t)
	for _, look := range style.Styles {
		// A map of the whole world has no gaps.
		view := render.Fit(render.Equirectangular{}, 64, 64)
		img := render.Raster(m, look, &view)
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 255 {
				t.Fatalf("%v: pixel %d of the world map is not opaque", look, i/4)
			}
		}

		// A Lambert map is a disc, with nothing outside it.
		view = render.Fit(render.NewLambert(sphere.FromLatLon(20, 30)), 64, 64)
		img = render.Raster(m, look, &view)
		c.Equal(uint8(255), img.RGBAAt(32, 32).A, "%v", look)
		c.Equal(uint8(0), img.RGBAAt(0, 0).A, "%v", look)
		c.Equal(uint8(0), img.RGBAAt(63, 63).A, "%v", look)

		// The image does not depend on how many goroutines drew it.
		previous := runtime.GOMAXPROCS(1)
		alone := render.Raster(m, look, &view)
		runtime.GOMAXPROCS(previous)
		c.Equal(img.Pix, alone.Pix, "%v", look)
	}
}
