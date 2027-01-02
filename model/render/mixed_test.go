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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// flatScale returns the scale at which a view of the flat map in an image of the given size shows the given share of
// what it shows when the map starts to leave the equirectangular.
func flatScale(width, height int, shown float64) float64 {
	return max(float64(width)/render.FlatWide, float64(height)/render.FlatHigh) / shown
}

// TestFlatShowsEachPointOnce pins that a view of the flat map shows each point of the sphere in one place and the
// right way round, wherever it may be moved to and however far the map is from the equirectangular to Lambert's, and
// that the projection finds that place for the point, from afresh, from a place near it and from its chart.
func TestFlatShowsEachPointOnce(t *testing.T) {
	const steps = 20
	for _, size := range [][2]int{{1200, 800}, {800, 800}, {1600, 400}, {400, 1000}} {
		for _, shown := range []float64{1.3, 0.995, 0.97, 0.9, 0.8, 0.7, 0.62, 0.5} {
			for _, lat := range []float64{0, 0.6, -1.1, 1.45, math.Pi / 2, -math.Pi / 2} {
				for _, lon := range []float64{0.7, -3.1} {
					view := render.Flat(lon, lat, flatScale(size[0], size[1], shown), size[0], size[1])
					mixed, ok := view.Projection.(*render.Mixed)
					if !ok {
						t.Fatalf("the flat map is drawn with a %T", view.Projection)
					}
					// at returns the point shown at a position on the plane, which every position in the image has.
					at := func(x, y float64) sphere.Vec3 {
						p, shows := view.Projection.Inverse(x, y)
						if !shows {
							t.Fatalf("share %v about %v, %v: nothing is shown at %v, %v", mixed.Share(), lon, lat, x, y)
						}
						return p
					}
					for row := range steps + 1 {
						for column := range steps + 1 {
							// The equirectangular has a pole all along its edge, so the edge itself is left out.
							px := 0.5 + float64(column)*float64(size[0]-1)/steps
							py := 0.5 + float64(row)*float64(size[1]-1)/steps
							x, y := view.Plane(px, py)
							p := at(x, y)
							const nudge = 1e-6
							if at(x+nudge, y).Sub(p).Cross(at(x, y+nudge).Sub(p)).Dot(p) <= 0 {
								t.Fatalf("share %v about %v, %v: the map is folded at %v, %v", mixed.Share(), lon, lat, x, y)
							}
							gotX, gotY, found := mixed.Forward(p)
							if !found || math.Hypot(gotX-x, gotY-y) > 1e-9 {
								t.Fatalf("share %v about %v, %v: the point at %v, %v is found at %v, %v (%v)", mixed.Share(),
									lon, lat, x, y, gotX, gotY, found)
							}
							if mixed.Share() == 0 || mixed.Share() == 1 {
								continue
							}
							// From near, it is found as nearly as is asked for.
							const within = 1e-5
							gotX, gotY, found = render.ForwardNear(mixed, p, x+0.02, y-0.01, within)
							if !found || math.Hypot(gotX-x, gotY-y) > within {
								t.Fatalf("share %v about %v, %v: the point at %v, %v is found from near at %v, %v (%v)",
									mixed.Share(), lon, lat, x, y, gotX, gotY, found)
							}
							// The chart has it as nearly, wherever it has it at all, which near Lambert's is
							// everywhere.
							gotX, gotY, found, known := render.Charted(mixed, p, within)
							off := math.Hypot(gotX-x, gotY-y)
							if known && (!found || off > within) || !known && mixed.Share() > 0.9 {
								t.Fatalf("share %v about %v, %v: the chart has the point at %v, %v at %v, %v (%v, %v)",
									mixed.Share(), lon, lat, x, y, gotX, gotY, found, known)
							}
						}
					}
				}
			}
		}
	}
}

// TestFlat pins what the flat map is drawn with as it is zoomed, and how far it can be moved: it is the equirectangular
// kept within its edges while a view shows half of the way around the world or more, Lambert's about any point once a
// view shows little enough, and never jumps on the way from the one to the other.
func TestFlat(t *testing.T) {
	c := check.New(t)
	const width, height = 1000, 400
	about := func(lon, lat, shown float64) (gotLon, gotLat, share float64) {
		view := render.Flat(lon, lat, flatScale(width, height, shown), width, height)
		mixed, ok := view.Projection.(*render.Mixed)
		if !ok {
			t.Fatalf("the flat map is drawn with a %T", view.Projection)
		}
		c.Equal(0.0, view.X)
		c.Equal(0.0, view.Y)
		gotLon, gotLat = mixed.About()
		return gotLon, gotLat, mixed.Share()
	}

	// The image is 1000 wide, which is the whole of the way around the world when it shows twice what it does as the
	// map starts to leave the equirectangular.
	high := float64(height) / flatScale(width, height, 1.5)
	lon, lat, share := about(3, 1.5, 1.5)
	c.Equal(0.0, share)
	c.True(math.Abs(lon-math.Pi/4) < 1e-12, "the middle is at longitude %v", lon)
	c.True(math.Abs(lat-(math.Pi/2-high/2)) < 1e-12, "the middle is at latitude %v", lat)
	lon, lat, share = about(-0.3, 0.2, 2.5)
	c.Equal(0.0, share)
	c.True(lon == 0 && lat == 0, "a map that is no larger than the image is about %v, %v in it", lon, lat)
	_, _, share = about(0, 0, 1)
	c.Equal(0.0, share)

	lon, lat, share = about(4, math.Pi/2, render.FlatTo)
	c.Equal(1.0, share)
	c.True(math.Abs(lon-(4-2*math.Pi)) < 1e-12, "the middle is at longitude %v", lon)
	c.Equal(math.Pi/2, lat)
	lon, lat, share = about(-3.1, -2, render.FlatTo/8)
	c.Equal(1.0, share)
	c.Equal(-3.1, lon)
	c.Equal(-math.Pi/2, lat)

	// Asked to show the far corner of the map at each zoom, the view moves toward it a little at a time.
	wasLon, wasLat, wasShare := about(math.Pi, math.Pi/2, 2.2)
	for shown := 2.2; shown > render.FlatTo/1.1; shown /= 1.005 {
		lon, lat, share = about(math.Pi, math.Pi/2, shown)
		if lon < wasLon || lon-wasLon > 0.06 || lat < wasLat || lat-wasLat > 0.06 || share < wasShare ||
			share-wasShare > 0.02 {
			t.Fatalf("showing %v, the view goes from %v, %v at a share of %v to %v, %v at %v", shown, wasLon, wasLat,
				wasShare, lon, lat, share)
		}
		wasLon, wasLat, wasShare = lon, lat, share
	}
	c.True(math.Abs(math.Abs(wasLon)-math.Pi) < 1e-12 && wasLat == math.Pi/2 && wasShare == 1,
		"zoomed in, the view is about %v, %v at a share of %v", wasLon, wasLat, wasShare)
}

// TestFlatRaster pins that the flat map is drawn as the equirectangular is while it shows much of the world, and as
// Lambert's about the middle of the view is once it is zoomed in.
func TestFlatRaster(t *testing.T) {
	c := check.New(t)
	scene := render.NewScene(smallWorld(t))
	const width, height = 256, 128
	for _, tc := range []struct {
		name  string
		shown float64
		share float64
		lat   float64
	}{
		{name: "the equirectangular", shown: 1.4, share: 0, lat: 0.2},
		{name: "Lambert's", shown: 0.3, share: 1, lat: 1.2},
	} {
		view := render.Flat(0.4, tc.lat, flatScale(width, height, tc.shown), width, height)
		mixed, ok := view.Projection.(*render.Mixed)
		if !ok {
			t.Fatalf("the flat map is drawn with a %T", view.Projection)
		}
		c.Equal(tc.share, mixed.Share(), tc.name)
		lon, lat := mixed.About()
		c.Equal(0.4, lon, tc.name)
		c.Equal(tc.lat, lat, tc.name)
		want := view
		if tc.share == 0 {
			want.Projection = render.Equirectangular{}
			want.X, want.Y = lon, lat
		} else {
			sinLat, cosLat := math.Sincos(lat)
			sinLon, cosLon := math.Sincos(lon)
			want.Projection = render.NewLambert(sphere.Vec3{X: cosLat * cosLon, Y: cosLat * sinLon, Z: sinLat})
		}
		c.Equal(render.Raster(scene, style.Biome, &want).Pix, render.Raster(scene, style.Biome, &view).Pix, tc.name)
	}
}
