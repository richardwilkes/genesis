// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"math"
	"testing"

	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// testCells is how far apart the finest cells of the maps of the tests are, in radians.
const testCells = 0.0002

// testFrames holds a frame for a map of the world and one for a map of part of it.
func testFrames() map[string]render.View {
	return map[string]render.View{
		"world":     render.Flat(0, 0, 2048/(2*math.Pi), 2048, 1024),
		"continent": render.Frame(sphere.FromLatLon(40, 100), 0.4, 500),
	}
}

func TestViewportFitShowsTheWholeFrame(t *testing.T) {
	for name, frame := range testFrames() {
		for _, size := range [][2]int{{900, 300}, {300, 900}} {
			t.Run(name, func(t *testing.T) {
				c := check.New(t)
				port := newViewport(&frame, testCells)
				port.resize(size[0], size[1], 1)
				left, top := port.view.Pixel(frame.Plane(0, 0))
				right, bottom := port.view.Pixel(frame.Plane(float64(frame.Width), float64(frame.Height)))
				// The frame is centered, and reaches the edges of the panel in one direction.
				c.True(math.Abs(left+right-float64(size[0])) < 1e-6)
				c.True(math.Abs(top+bottom-float64(size[1])) < 1e-6)
				c.True(math.Abs(min(left, top)) < 1e-6)
			})
		}
	}
}

func TestViewportZoomKeepsThePointUnderTheMouse(t *testing.T) {
	for name, frame := range testFrames() {
		t.Run(name, func(t *testing.T) {
			c := check.New(t)
			port := newViewport(&frame, testCells)
			port.resize(800, 400, 1)
			port.zoom(3, 400, 200)
			// The last of these take the flat map of the world back to the equirectangular.
			for _, factor := range []float64{1.5, 2, 0.75, 0.6, 0.6, 0.8} {
				p, ok := port.view.Projection.Inverse(port.view.Plane(620, 90))
				c.True(ok)
				scale := port.view.Scale
				port.zoom(factor, 620, 90)
				c.True(math.Abs(port.view.Scale/scale-factor) < 1e-9)
				x, y, ok := port.view.Projection.Forward(p)
				c.True(ok)
				px, py := port.view.Pixel(x, y)
				c.True(math.Abs(px-620) < 1e-6 && math.Abs(py-90) < 1e-6, "zoomed by %v, the point is at %v, %v", factor, px, py)
			}
		})
	}
}

func TestViewportStaysWithinTheMap(t *testing.T) {
	for name, frame := range testFrames() {
		t.Run(name, func(t *testing.T) {
			c := check.New(t)
			port := newViewport(&frame, testCells)
			port.resize(900, 300, 1)
			halfWidth, halfHeight := frame.Projection.Extent()
			least := min(900/(2*halfWidth), 300/(2*halfHeight))

			port.zoom(1e-6, 100, 100)
			c.Equal(least, port.view.Scale)
			c.Equal(0.0, port.view.X)
			c.Equal(0.0, port.view.Y)

			// As far in as can be, the finest cells are as many points apart as they may be, whatever the display.
			port.zoom(1e6, 450, 150)
			c.Equal(finestApart/testCells, port.view.Scale)
			port.resize(1800, 600, 2)
			c.Equal(2*finestApart/testCells, port.view.Scale)
			port.resize(900, 300, 1)
			if follows(frame.Projection) {
				return
			}

			// Dragged as far as can be, the corners of the map end up in the corners of the panel.
			port.hold(0, 0, 1e9, 1e9)
			x, y := port.view.Plane(0, 0)
			c.True(math.Abs(x+halfWidth) < 1e-9 && math.Abs(y-halfHeight) < 1e-9)
			port.hold(0, 0, -1e9, -1e9)
			x, y = port.view.Plane(900, 300)
			c.True(math.Abs(x-halfWidth) < 1e-9 && math.Abs(y+halfHeight) < 1e-9)
		})
	}
}

// TestViewportDragsTheFlatMap pins that dragging the flat map of a world keeps what was grabbed under the mouse
// however the map is drawn there, and whichever way the mouse went: as the equirectangular, which stays within its
// edges, as Lambert's about the middle of the panel, which goes on over a pole and around the world, and as what lies
// between them.
func TestViewportDragsTheFlatMap(t *testing.T) {
	frame := render.Flat(0, 0, 2048/(2*math.Pi), 2048, 1024)
	for _, tc := range []struct {
		name string
		zoom float64
		// share is how far the map is to be from the equirectangular to Lambert's: 0, 1 or anything between.
		share float64
	}{
		{name: "the equirectangular", zoom: 1.9, share: 0},
		{name: "between the two", zoom: 2.3, share: 0.5},
		{name: "Lambert's", zoom: 12, share: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			port := newViewport(&frame, testCells)
			port.resize(900, 450, 1)
			port.zoom(tc.zoom, 450, 225)
			mixed, ok := port.view.Projection.(*render.Mixed)
			c.True(ok)
			if tc.share == 0 || tc.share == 1 {
				c.Equal(tc.share, mixed.Share())
			} else {
				c.True(mixed.Share() > 0.1 && mixed.Share() < 0.4, "the map is %v of the way to Lambert's", mixed.Share())
			}
			under := func(px, py float64) sphere.Vec3 {
				p, shown := port.view.Projection.Inverse(port.view.Plane(px, py))
				c.True(shown)
				return p
			}
			// about returns the middle that the map is drawn about, and how far it is to Lambert's.
			about := func() (lon, lat, share float64) {
				drawn, flat := port.view.Projection.(*render.Mixed)
				if !flat {
					t.Fatalf("the flat map is drawn with a %T", port.view.Projection)
				}
				lon, lat = drawn.About()
				return lon, lat, drawn.Share()
			}
			grabbed := under(300, 150)
			port.grab(300, 150)
			port.drag(800, 400)
			port.drag(380, 260)
			c.True(under(380, 260).Sub(grabbed).Length() < 1e-9, "what was grabbed is not under the mouse")
			c.False(port.fitted)
			c.Equal(0.0, port.view.X)
			c.Equal(0.0, port.view.Y)
			_, _, share := about()
			c.Equal(mixed.Share(), share, "the drag changed how the map is drawn")

			// Dragged down and to the right for as long as it goes, the equirectangular ends with its corner in that
			// of the panel. What lies between ends with the north pole a little way into the panel and the date line
			// some way into it. Lambert's ends with the pole in the middle, and still turns about it.
			port.grab(450, 225)
			port.drag(1e6, 1e6)
			var before render.View
			for range 40 {
				before = port.view
				port.grab(450, 225)
				port.drag(900, 450)
			}
			c.Equal(before, port.view)
			lon, lat, _ := about()
			wide, high := 900/port.view.Scale, 450/port.view.Scale
			switch tc.share {
			case 0:
				c.True(math.Abs(lon+math.Pi-wide/2) < 1e-9, "the middle is at longitude %v", lon)
				c.True(math.Abs(lat-math.Pi/2+high/2) < 1e-9, "the middle is at latitude %v", lat)
			case 1:
				c.Equal(math.Pi/2, lat)
				grabbed = under(300, 150)
				port.grab(300, 150)
				port.drag(600, 150)
				c.True(under(600, 150).Sub(grabbed).Length() < 1e-9, "what was grabbed is not under the mouse")
				_, lat, _ = about()
				c.True(math.Abs(lat-math.Pi/2) < 1e-9, "the middle is at latitude %v", lat)
			default:
				c.True(math.Abs(lon+math.Pi-(1-mixed.Share())*wide/2) < 1e-9, "the middle is at longitude %v", lon)
				c.True(lat > math.Pi/2-high/2+0.001 && lat < math.Pi/2-high/4, "the middle is at latitude %v", lat)
			}
		})
	}
}

func TestViewportSetFrame(t *testing.T) {
	c := check.New(t)
	frame := render.Frame(sphere.FromLatLon(40, 100), 0.4, 500)
	port := newViewport(&frame, testCells)
	port.resize(900, 300, 2)
	port.zoom(5, 100, 100)

	center := sphere.FromLatLon(-20, 30)
	frame = render.Frame(center, 0.2, 500)
	port.setFrame(&frame)
	p, ok := port.view.Projection.Inverse(port.view.Plane(450, 150))
	c.True(ok)
	c.True(p.Sub(center).Length() < 1e-9, "centered on the new frame")
	want := frame.Scale * 300 / 500
	c.True(math.Abs(port.view.Scale/want-1) < 1e-9, "zoomed to fit the new frame")
	port.resize(900, 600, 2)
	c.True(math.Abs(port.view.Scale/(2*want)-1) < 1e-9, "and still fits when resized")
}

func TestViewportResize(t *testing.T) {
	c := check.New(t)
	frame := render.Flat(0, 0, 2048/(2*math.Pi), 2048, 1024)
	port := newViewport(&frame, testCells)
	port.resize(800, 400, 1)
	port.resize(400, 200, 1)
	c.True(math.Abs(port.view.Scale-400/(2*math.Pi)) < 1e-9, "still fits when made smaller")

	port.zoom(8, 100, 50)
	want := port.view
	middle, ok := want.Projection.Inverse(want.Plane(200, 100))
	c.True(ok)
	port.resize(1000, 600, 2)
	c.Equal(want.Scale*2, port.view.Scale, "the same size in points")
	still, ok := port.view.Projection.Inverse(port.view.Plane(500, 300))
	c.True(ok)
	c.True(still.Sub(middle).Length() < 1e-12, "what was at the middle is no longer there")

	port.resize(400, 200, 1)
	port.zoom(1e-6, 0, 0)
	port.resize(2000, 1000, 1)
	c.True(math.Abs(port.view.Scale-2000/(2*math.Pi)) < 1e-9, "zooming all the way out has the map fit from then on")
}

// TestViewportTurnsAGlobe pins that dragging a globe turns it to keep what was grabbed under the mouse, wherever the
// mouse went on the way, that zooming leaves it turned as it is and in the middle of the panel, that fitting turns it
// back, and that it can be turned about its middle until north is straight up there.
func TestViewportTurnsAGlobe(t *testing.T) {
	c := check.New(t)
	frame := render.Globe(sphere.FromLatLon(40, 100), 0.4, 500)
	dragged := func(by ...[2]float64) *viewport {
		port := newViewport(&frame, testCells)
		port.resize(900, 300, 1)
		port.grab(400, 100)
		for _, to := range by {
			port.drag(to[0], to[1])
		}
		return &port
	}
	under := func(port *viewport, px, py float64) sphere.Vec3 {
		p, ok := port.view.Projection.Inverse(port.view.Plane(px, py))
		c.True(ok)
		return p
	}
	grabbed := under(dragged(), 400, 100)
	port := dragged([2]float64{700, 250}, [2]float64{520, 180})
	c.True(under(port, 520, 180).Sub(grabbed).Length() < 1e-9, "what was grabbed is not under the mouse")
	c.True(under(port, 450, 150).Sub(under(dragged([2]float64{520, 180}), 450, 150)).Length() < 1e-9,
		"the way there made a difference")
	c.False(port.fitted)

	turned := port.view.Projection
	scale := port.view.Scale
	port.zoom(2, 100, 50)
	c.True(port.view.Projection == turned)
	c.Equal(2*scale, port.view.Scale)
	c.Equal(0.0, port.view.X)
	c.Equal(0.0, port.view.Y)

	port.fit()
	c.True(port.view.Projection == frame.Projection)
	c.Equal(scale, port.view.Scale)
	port.resize(900, 600, 1)
	c.Equal(2*scale, port.view.Scale, "still fits when resized")

	port = dragged([2]float64{700, 250}, [2]float64{520, 180})
	middle := under(port, 450, 150)
	north, ok := port.view.NorthAt(450, 150)
	c.True(ok)
	c.True(math.Abs(north.Angle) > 0.01, "the drag left north straight up")
	c.True(port.upright())
	c.True(under(port, 450, 150).Sub(middle).Length() < 1e-9, "what was at the middle is no longer there")
	north, ok = port.view.NorthAt(450, 150)
	c.True(ok)
	c.Equal(0, north.Pole)
	c.True(math.Abs(north.Angle) < 1e-9, "north is %v clockwise of up once the globe is upright", north.Angle)
	c.False(port.upright(), "a globe that has north straight up was turned")
}

// TestViewportReveal pins that revealing a part of the sphere leaves a view that shows all of it as it is, and
// otherwise brings the part to the middle of the panel, making the map smaller only if the part would not fit.
func TestViewportReveal(t *testing.T) {
	frames := testFrames()
	frames["globe"] = render.Globe(sphere.FromLatLon(40, 100), 0.4, 500)
	// Each of the maps can be moved to put this in the middle, and none shows it to begin with.
	far := sphere.FromLatLon(50, -20)
	east, north := sphere.Tangent(far)
	// edge returns the points to the east, north, west and south of far, at an angle from it.
	edge := func(radius float64) []sphere.Vec3 {
		points := make([]sphere.Vec3, 0, 4)
		for _, toward := range []sphere.Vec3{east, north, east.Scale(-1), north.Scale(-1)} {
			points = append(points, far.Scale(math.Cos(radius)).Add(toward.Scale(math.Sin(radius))))
		}
		return points
	}
	for name, frame := range frames {
		t.Run(name, func(t *testing.T) {
			c := check.New(t)
			port := newViewport(&frame, testCells)
			port.resize(900, 300, 1)
			port.zoom(4, 450, 150)
			under := func(px, py float64) sphere.Vec3 {
				p, ok := port.view.Projection.Inverse(port.view.Plane(px, py))
				c.True(ok)
				return p
			}

			before := port.view
			c.False(port.reveal(under(450, 150), 0.01))
			c.Equal(before, port.view)

			c.False(port.shows(far))
			c.True(port.reveal(far, 0.01))
			c.True(under(450, 150).Sub(far).Length() < 1e-9, "what was revealed is not in the middle")
			c.Equal(before.Scale, port.view.Scale)

			// What is too large to fit comes close to the edge of the panel.
			c.True(port.reveal(far, 0.5))
			c.True(port.view.Scale < before.Scale)
			var reach float64
			for _, p := range edge(0.5) {
				c.True(port.shows(p))
				x, y, ok := port.view.Projection.Forward(p)
				c.True(ok)
				px, py := port.view.Pixel(x, y)
				reach = max(reach, math.Hypot(px-450, py-150))
			}
			c.True(reach > 0.85*150, "the map was made smaller than it had to be")
		})
	}
}

// TestViewportFramesAPart pins that framing a part of the sphere brings it to the middle of the panel and makes the
// map larger or smaller, whichever it takes, until the part comes close to the edge of the panel.
func TestViewportFramesAPart(t *testing.T) {
	// These are the maps that can show any part of the sphere in the middle of the panel.
	frames := map[string]render.View{
		"world": testFrames()["world"],
		"globe": render.Globe(sphere.FromLatLon(40, 100), 0.4, 500),
	}
	far := sphere.FromLatLon(50, -20)
	east, north := sphere.Tangent(far)
	for name, frame := range frames {
		t.Run(name, func(t *testing.T) {
			c := check.New(t)
			port := newViewport(&frame, testCells)
			port.resize(900, 300, 1)
			// fills checks that the panel shows the points to the east, north, west and south of far at an angle from
			// it, the farthest of them close to its edge.
			fills := func(radius float64) {
				t.Helper()
				p, ok := port.view.Projection.Inverse(port.view.Plane(450, 150))
				c.True(ok)
				c.True(p.Sub(far).Length() < 1e-9, "what was framed is not in the middle")
				var reach float64
				for _, toward := range []sphere.Vec3{east, north, east.Scale(-1), north.Scale(-1)} {
					edge := far.Scale(math.Cos(radius)).Add(toward.Scale(math.Sin(radius)))
					c.True(port.shows(edge))
					x, y, shown := port.view.Projection.Forward(edge)
					c.True(shown)
					px, py := port.view.Pixel(x, y)
					reach = max(reach, math.Hypot(px-450, py-150))
				}
				c.True(reach > 0.85*150, "the part reaches %v pixels from the middle of a panel 300 high", reach)
			}
			port.zoom(4, 450, 150)
			before := port.view.Scale
			c.True(port.frameOn(far, 0.5))
			c.True(port.view.Scale < before, "the map was not made smaller")
			fills(0.5)
			before = port.view.Scale
			c.True(port.frameOn(far, 0.05))
			c.True(port.view.Scale > before, "the map was not made larger")
			fills(0.05)
			c.False(port.frameOn(far, 0.05), "a part that is framed was framed again")
		})
	}
}
