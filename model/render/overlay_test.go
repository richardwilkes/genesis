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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
)

// picture returns the pixels of a map drawn with a set of overlays.
func picture(t *testing.T, m *gen.Map, view *render.View, which render.Overlays) *image.NRGBA {
	t.Helper()
	img, err := render.Picture(m, style.Elevation, view, which)
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := img.ToNRGBA()
	if err != nil {
		t.Fatal(err)
	}
	return pixels
}

func TestOverlays(t *testing.T) {
	m := smallWorld(t)
	for _, projection := range []render.Projection{
		render.Equirectangular{},
		render.NewLambert(sphere.FromLatLon(20, 30)),
		render.NewOrthographic(sphere.FromLatLon(20, 30)),
	} {
		view := render.Fit(projection, 256, 256)
		// point returns the point of the sphere shown at a pixel.
		point := func(px, py int) (sphere.Vec3, bool) {
			return projection.Inverse(view.Plane(float64(px)+0.5, float64(py)+0.5))
		}
		_, wraps := projection.(render.Equirectangular)
		// A globe hides what is past its edge, which may be the other side of a coast that runs along the edge.
		_, hides := projection.(*render.Orthographic)
		// water reports whether a point of the sphere is under water, and returns the cells around it.
		water := func(p sphere.Vec3) (wet bool, cells [3]int32) {
			cells, weights, ok := m.Mesh.Locate(p, 0)
			if !ok {
				t.Fatalf("no cell holds %v", p)
			}
			var height, lake float64
			for i, cell := range cells {
				height += weights[i] * m.Elevation[cell]
				if m.Lake[cell] != gen.None {
					lake += weights[i]
				}
			}
			return height < 0 || lake > 0.5, cells
		}
		// course holds each step of each river, as the pixel positions of its two ends. A step from one edge of the map
		// to the other is left out, since nothing may be drawn across the map for it.
		var course [][4]float64
		for i := range m.Rivers {
			cells := m.Rivers[i].Cells
			for k := range len(cells) - 1 {
				x1, y1, ok1 := projection.Forward(m.Mesh.Pos[cells[k]])
				x2, y2, ok2 := projection.Forward(m.Mesh.Pos[cells[k+1]])
				if !ok1 || !ok2 {
					continue
				}
				px1, py1 := view.Pixel(x1, y1)
				px2, py2 := view.Pixel(x2, y2)
				if math.Hypot(px2-px1, py2-py1) < float64(view.Width)/2 {
					course = append(course, [4]float64{px1, py1, px2, py2})
				}
			}
		}

		plain := picture(t, m, &view, 0)
		for _, tc := range []struct {
			// expected reports whether the overlay may change a pixel.
			expected func(px, py int) bool
			kind     overlay.Overlay
		}{
			{
				// A line of the graticule runs along every 30 degrees of latitude and longitude, so the pixels a
				// couple of pixels to either side of it are not all between the same pair of lines.
				kind: overlay.Graticule,
				expected: func(px, py int) bool {
					var first [2]float64
					for dy := -2; dy <= 2; dy += 2 {
						for dx := -2; dx <= 2; dx += 2 {
							p, ok := point(px+dx, py+dy)
							if !ok {
								return true
							}
							lat, lon := p.LatLon()
							between := [2]float64{math.Floor(lat / 30), math.Floor(lon / 30)}
							if dx == -2 && dy == -2 {
								first = between
							} else if between != first {
								return true
							}
						}
					}
					return false
				},
			},
			{
				// The coastline runs where land and water meet, so both lie within a couple of pixels of it. Near a
				// pole a map of the world stretches an island into a sliver, which takes a fine search to find, and
				// an island smaller than a pixel is found only at the cell in its middle.
				kind: overlay.Coastline,
				expected: func(px, py int) bool {
					var wet, dry, edge bool
					note := func(isWet bool) {
						wet = wet || isWet
						dry = dry || !isWet
					}
					for dy := -2.0; dy <= 2; dy += 0.25 {
						for dx := -2.0; dx <= 2; dx += 0.25 {
							x, y := view.Plane(float64(px)+0.5+dx, float64(py)+0.5+dy)
							if wraps {
								// The map carries on at its other edge.
								x = math.Remainder(x, 2*math.Pi)
							}
							p, ok := projection.Inverse(x, y)
							if !ok {
								edge = true
								continue
							}
							isWet, cells := water(p)
							note(isWet)
							for _, cell := range cells {
								cx, cy, _ := projection.Forward(m.Mesh.Pos[cell])
								cpx, cpy := view.Pixel(cx, cy)
								across := math.Abs(cpx - float64(px) - 0.5)
								if wraps {
									across = min(across, float64(view.Width)-across)
								}
								if across < 2.5 && math.Abs(cpy-float64(py)-0.5) < 2.5 {
									note(m.Elevation[cell] < 0 || m.Lake[cell] != gen.None)
								}
							}
						}
					}
					return wet && dry || hides && edge
				},
			},
			{
				// A river runs from each of its cells to the next.
				kind: overlay.Rivers,
				expected: func(px, py int) bool {
					x := float64(px) + 0.5
					y := float64(py) + 0.5
					for _, step := range course {
						dx := step[2] - step[0]
						dy := step[3] - step[1]
						along := 0.0
						if length := dx*dx + dy*dy; length > 0 {
							along = min(max(((x-step[0])*dx+(y-step[1])*dy)/length, 0), 1)
						}
						if math.Hypot(x-step[0]-along*dx, y-step[1]-along*dy) < 3 {
							return true
						}
					}
					return false
				},
			},
		} {
			drawn := picture(t, m, &view, render.NewOverlays(tc.kind))
			changed := 0
			for py := range view.Height {
				for px := range view.Width {
					if drawn.NRGBAAt(px, py) == plain.NRGBAAt(px, py) {
						continue
					}
					changed++
					if !tc.expected(px, py) {
						t.Fatalf("%T: the %v overlay changed pixel %d, %d", projection, tc.kind, px, py)
					}
				}
			}
			if changed == 0 {
				t.Errorf("%T: the %v overlay changed nothing", projection, tc.kind)
			}
		}
	}
}
