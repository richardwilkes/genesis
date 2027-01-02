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
	"cmp"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/strokecap"
	"github.com/richardwilkes/unison/enums/strokejoin"
)

// picture returns the pixels of a map drawn with a set of overlays.
func picture(t *testing.T, m *gen.Map, view *render.View, which render.Overlays) *image.NRGBA {
	t.Helper()
	img, err := render.Picture(render.NewScene(m), style.Elevation, view, which)
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := img.ToNRGBA()
	if err != nil {
		t.Fatal(err)
	}
	return pixels
}

// coastPoint returns the middle of the first stretch of coast that crosses one of the mesh's triangles.
func coastPoint(t *testing.T, m *gen.Map) sphere.Vec3 {
	t.Helper()
	for _, tri := range m.Mesh.Tris {
		var middle sphere.Vec3
		crossings := 0
		for k, from := range tri {
			to := tri[(k+1)%3]
			a, b := m.Elevation[from], m.Elevation[to]
			if (a < 0) != (b < 0) {
				p := m.Mesh.Pos[from]
				middle = middle.Add(p.Add(m.Mesh.Pos[to].Sub(p).Scale(a / (a - b))))
				crossings++
			}
		}
		if crossings == 2 {
			return middle.Normalize()
		}
	}
	t.Fatal("the world has no coast")
	return sphere.Vec3{}
}

func TestOverlays(t *testing.T) {
	m := smallWorld(t)
	// The line of 30 degrees south passes close to the point opposite the center of this map, and so runs along the rim
	// there. Only the graticule is checked on it.
	rim := render.NewLambert(sphere.FromLatLon(29.4, 45))
	// So does a stretch of coast on this map. Only the coastline is checked on it.
	coastRim := render.NewLambert(coastPoint(t, m).Add(sphere.Vec3{X: 0.001, Y: 0.002, Z: 0.003}).Scale(-1))
	// A flat map between the equirectangular and Lambert's, with the north pole and a little of what lies beyond it in
	// view.
	flat := render.Flat(0.5, 0.9, flatScale(256, 256, 0.8), 256, 256)
	if mixed, ok := flat.Projection.(*render.Mixed); !ok || mixed.Share() < 0.2 || mixed.Share() > 0.8 {
		t.Fatalf("the flat map is not between the equirectangular and Lambert's: %v", flat.Projection)
	}
	for _, projection := range []render.Projection{
		flat.Projection,
		render.Equirectangular{},
		render.NewLambert(sphere.FromLatLon(20, 30)),
		rim,
		coastRim,
		render.NewOrthographic(sphere.FromLatLon(20, 30)),
	} {
		view := render.Fit(projection, 256, 256)
		if projection == flat.Projection {
			view = flat
		}
		// point returns the point of the sphere shown at a pixel.
		point := func(px, py int) (sphere.Vec3, bool) {
			return projection.Inverse(view.Plane(float64(px)+0.5, float64(py)+0.5))
		}
		_, wraps := projection.(render.Equirectangular)
		// A globe hides what is past its edge, which may be the other side of a coast that runs along the edge. The rim
		// of coastRim squeezes that side into too little of a pixel to be found.
		_, hides := projection.(*render.Orthographic)
		hides = hides || projection == coastRim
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
		// course holds each step of each river, as the pixel positions of its two ends. A step that crosses an edge of
		// the map, or that the map bends, is held as short pieces, without any that still do, since nothing may be
		// drawn across the map for them.
		var course [][4]float64
		add := func(from, to sphere.Vec3) bool {
			x1, y1, ok1 := projection.Forward(from.Normalize())
			x2, y2, ok2 := projection.Forward(to.Normalize())
			mx, my, ok3 := projection.Forward(from.Add(to).Normalize())
			px1, py1 := view.Pixel(x1, y1)
			px2, py2 := view.Pixel(x2, y2)
			mpx, mpy := view.Pixel(mx, my)
			if !ok1 || !ok2 || !ok3 || math.Hypot(mpx-(px1+px2)/2, mpy-(py1+py2)/2) > 0.5 {
				return false
			}
			course = append(course, [4]float64{px1, py1, px2, py2})
			return true
		}
		for i := range m.Rivers {
			cells := m.Rivers[i].Cells
			for k := range len(cells) - 1 {
				from, to := m.Mesh.Pos[cells[k]], m.Mesh.Pos[cells[k+1]]
				if add(from, to) {
					continue
				}
				const pieces = 16
				piece := to.Sub(from).Scale(1.0 / pieces)
				for n := range pieces {
					add(from.Add(piece.Scale(float64(n))), from.Add(piece.Scale(float64(n+1))))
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
				// The coastline runs where land and water meet, so both lie within a couple of pixels of it. A map of
				// the world stretches what is near a pole into a sliver, and a Lambert map what is near its rim, where
				// the tip of a cape can be less than a tenth of a pixel wide. Only a fine search finds that, so one is
				// made where a coarser one fails. An island smaller than a pixel is found only at the cell in its
				// middle.
				kind: overlay.Coastline,
				expected: func(px, py int) bool {
					var wet, dry, edge bool
					note := func(isWet bool) {
						wet = wet || isWet
						dry = dry || !isWet
					}
					for _, step := range []float64{0.25, 0.05} {
						for dy := -2.0; dy <= 2; dy += step {
							for dx := -2.0; dx <= 2; dx += step {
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
						if wet && dry {
							break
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
			if projection == rim && tc.kind != overlay.Graticule ||
				projection == coastRim && tc.kind != overlay.Coastline {
				continue
			}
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

// TestApartKeepsOrder checks that what jobs return comes back in the order that the jobs were given, when they are done
// in the opposite order.
func TestApartKeepsOrder(t *testing.T) {
	const count = 8
	done := make([]chan struct{}, count+1)
	for i := range done {
		done[i] = make(chan struct{})
	}
	jobs := make([]func() int, count)
	want := make([]int, count)
	for i := range jobs {
		want[i] = i
		// Each job waits for the one after it.
		jobs[i] = func() int {
			<-done[i+1]
			defer close(done[i])
			return i
		}
	}
	wait := render.Apart(jobs)
	close(done[count])
	check.New(t).Equal(want, wait())
}

// TestJoinedKeepsPathsApart checks that the paths of several parts are joined with those at their own index and no
// others, whichever of the parts have one there.
func TestJoinedKeepsPathsApart(t *testing.T) {
	c := check.New(t)
	square := func(x float32) *unison.Path {
		path := unison.NewPath()
		path.Rect(geom.NewRect(x, 0, 1, 1))
		return path
	}
	whole := render.Joined([][]*unison.Path{
		{nil, square(10)},
		{square(0), square(20), nil},
		{nil, nil, square(30)},
		{square(5)},
	})
	c.Equal(3, len(whole))
	for i, want := range []geom.Rect{geom.NewRect(0, 0, 6, 1), geom.NewRect(10, 0, 11, 1), geom.NewRect(30, 0, 1, 1)} {
		c.Equal(want, whole[i].Bounds(), "index %d", i)
	}
}

// TestClaimsKeepRectanglesApart checks that a rectangle is taken unless it intersects one that was taken before it,
// whichever squares of the image the two come into and whether or not they lie on it.
func TestClaimsKeepRectanglesApart(t *testing.T) {
	// The image is 100 by 60 pixels and its squares 16, so some of these have an edge on the edge of a square, and
	// some lie off the image.
	sizes := [][2]float32{{3, 3}, {40, 5}, {5, 40}, {300, 300}}
	left := []float32{-320, -40, -1, 0, 15.5, 16, 31.5, 47, 96, 101, 130}
	top := []float32{-40, 0, 16, 31, 59, 80}
	boxes := make([]geom.Rect, 0, len(sizes)*len(left)*len(top))
	for _, size := range sizes {
		for _, x := range left {
			for _, y := range top {
				boxes = append(boxes, geom.NewRect(x, y, size[0], size[1]))
			}
		}
	}
	for _, held := range boxes {
		for _, box := range boxes {
			if got := render.Taken(100, 60, 16, held, box); !got[0] || got[1] == box.Intersects(held) {
				t.Fatalf("%v and then %v: taken %v", held, box, got)
			}
		}
	}
}

// TestSpacedKeepsCirclesApart checks that a circle is left out when one added before it is nearer to it than the space
// between circles, and only then, whichever squares of the image the two are in, and that a circle left out keeps no
// other out.
func TestSpacedKeepsCirclesApart(t *testing.T) {
	const space = 2
	// The squares are 32 pixels, so the first circles are beside the edges of squares, on them and clear of them.
	for _, first := range [][3]float32{{33.5, 40, 1.2}, {30.5, 34, 5.5}, {48, 48, 1.2}, {1, 95, 5.5}} {
		for _, radius := range []float32{1.2, 5.5} {
			for dx := float32(-15); dx <= 15; dx += 0.75 {
				for dy := float32(-15); dy <= 15; dy += 0.75 {
					want := math.Hypot(float64(dx), float64(dy)) >= float64(first[2]+radius+space)
					second := [3]float32{first[0] + dx, first[1] + dy, radius}
					if got := render.Spaced(96, 96, 32, space, [][3]float32{first, second}); !got[0] || got[1] != want {
						t.Fatalf("%v after %v: added %v", second, first, got)
					}
				}
			}
		}
	}
	check.New(t).Equal([]bool{true, false, true},
		render.Spaced(96, 96, 32, space, [][3]float32{{40, 40, 1.2}, {43, 40, 1.2}, {46.5, 40, 1.2}}))
}

// TestGraticuleReachesEdge pins that a line of the graticule is drawn up to the edge of the globe, not just up to the
// last whole degree before it.
func TestGraticuleReachesEdge(t *testing.T) {
	c := check.New(t)
	m := smallWorld(t)
	const lat = 10.0
	center := sphere.FromLatLon(20, 30.3)
	// The line of latitude passes behind the globe this many degrees east of the center.
	edge := 30.3 + math.Acos(-math.Tan(lat*math.Pi/180)*math.Tan(20*math.Pi/180))*180/math.Pi
	c.True(edge-math.Floor(edge) > 0.9, "the edge, at %v degrees, is too near a whole degree", edge)
	view := render.Globe(center, math.Pi/2, 1024)
	view.Scale *= 64
	at := func(lon float64) (x, y float64) {
		x, y, ok := view.Projection.Forward(sphere.FromLatLon(lat, lon))
		c.True(ok)
		return x, y
	}
	view.X, view.Y = at((math.Floor(edge) + edge) / 2)
	plain := picture(t, m, &view, 0)
	drawn := picture(t, m, &view, render.NewOverlays(overlay.Graticule))
	checked := 0
	for lon := math.Floor(edge) + 0.02; lon < edge; lon += 0.02 {
		x, y := at(lon)
		px, py := view.Pixel(x, y)
		// The outline of the globe covers what is nearer the edge than this.
		if (1-math.Hypot(x, y))*view.Scale < 1.5 || px < 0 || py < 0 || px >= 1024 || py >= 1024 {
			continue
		}
		checked++
		c.NotEqual(plain.NRGBAAt(int(px), int(py)), drawn.NRGBAAt(int(px), int(py)),
			"the line is missing at %v degrees, where the edge is at %v", lon, edge)
	}
	c.True(checked > 5, "only %d points are checked", checked)
}

// TestLinesNearRim pins that a line passing close to the point opposite the center of a Lambert map is drawn around the
// rim there, not across the map.
func TestLinesNearRim(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	at := slices.IndexFunc(continent.Regions, func(region gen.Region) bool { return len(region.Cities) != 0 })
	if at < 0 {
		t.Fatal("no region has a city")
	}
	region, err := atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[at].ID), nil)
	c.NoError(err)
	world := continent.Parent
	rivers := make([][]sphere.Vec3, 0, len(world.Rivers))
	for i := range world.Rivers {
		line := make([]sphere.Vec3, len(world.Rivers[i].Cells))
		for k, cell := range world.Rivers[i].Cells {
			line[k] = world.Mesh.Pos[cell]
		}
		rivers = append(rivers, line)
	}
	outline := render.Outline(continent, func(cell int32) bool { return continent.Region[cell] == int32(at) })
	// A region's map shows the continent's highways beyond its own roads.
	roads := slices.Concat(render.RoadLines(region), render.RoadLines(continent))
	overlaid := func(m *gen.Map, kind overlay.Overlay) func(view *render.View) *image.NRGBA {
		return func(view *render.View) *image.NRGBA { return picture(t, m, view, render.NewOverlays(kind)) }
	}
	for _, tc := range []struct {
		draw  func(view *render.View) *image.NRGBA
		m     *gen.Map
		name  string
		lines [][]sphere.Vec3
	}{
		{name: "river", m: world, lines: rivers, draw: overlaid(world, overlay.Rivers)},
		{name: "border", m: continent, lines: render.TraceBorders(continent), draw: overlaid(continent, overlay.Regions)},
		{name: "road", m: region, lines: roads, draw: overlaid(region, overlay.Roads)},
		{name: "highlight", m: continent, lines: outline, draw: func(view *render.View) *image.NRGBA {
			base, imgErr := render.Picture(render.NewScene(continent), style.Elevation, view, 0)
			c.NoError(imgErr)
			img, imgErr := unison.NewImageFromDrawing(view.Width, view.Height, 72, func(canvas *unison.Canvas) {
				canvas.DrawImage(base, geom.Point{}, nil, nil)
				render.DrawHighlight(canvas, view, &render.Highlight{Lines: outline})
			})
			c.NoError(imgErr)
			pixels, imgErr := img.ToNRGBA()
			c.NoError(imgErr)
			return pixels
		}},
	} {
		// The point opposite the center is as far to the side of the middle step of the longest line as that step is
		// long, so the step takes up about 53 degrees of the rim.
		longest := slices.MaxFunc(tc.lines, func(a, b []sphere.Vec3) int { return len(a) - len(b) })
		from, to := longest[len(longest)/2-1], longest[len(longest)/2]
		view := render.Fit(render.NewLambert(from.Add(to).Scale(0.5).Add(from.Cross(to)).Scale(-1)), 512, 512)
		pixel := func(p sphere.Vec3) (px, py float64) {
			x, y, ok := view.Projection.Forward(p.Normalize())
			c.True(ok)
			return view.Pixel(x, y)
		}
		// Nothing may be drawn further than this from the rim or from where the lines are shown.
		const reach = 5
		allowed := make(map[[2]int]bool)
		for _, line := range tc.lines {
			for i := range len(line) - 1 {
				for k := range 9 {
					px, py := pixel(line[i].Add(line[i+1].Sub(line[i]).Scale(float64(k) / 8)))
					for dy := -reach; dy <= reach; dy++ {
						for dx := -reach; dx <= reach; dx++ {
							allowed[[2]int{int(px) + dx, int(py) + dy}] = true
						}
					}
				}
			}
		}
		plain := picture(t, tc.m, &view, 0)
		drawn := tc.draw(&view)
		stray := 0
		for py := range view.Height {
			for px := range view.Width {
				if drawn.NRGBAAt(px, py) != plain.NRGBAAt(px, py) && !allowed[[2]int{px, py}] &&
					math.Hypot(float64(px)+0.5-256, float64(py)+0.5-256) < 256-reach {
					stray++
				}
			}
		}
		c.Equal(0, stray, "%s: pixels drawn on away from the line", tc.name)
		covered := 0
		for k := range 20 {
			px, py := pixel(from.Add(to.Sub(from).Scale((float64(k) + 0.5) / 20)))
			// Half a pixel in from the rim is sure to be on the map.
			px += (256 - px) / 512
			py += (256 - py) / 512
			if drawn.NRGBAAt(int(px), int(py)) != plain.NRGBAAt(int(px), int(py)) {
				covered++
			}
		}
		// A border is dashed, so it does not cover all of them.
		c.True(covered >= 10, "%s: only %d of 20 points of the line along the rim are drawn on", tc.name, covered)
	}
}

// TestLinesAreDrawnWhole pins that the coastline, a river and the roads of a map are drawn all the way along what a
// view shows of them and nowhere else, whether the view shows all of the map, a small part of it, or so much that the
// steps of a line are far smaller than a pixel, and that a line which leaves the view and comes back into it is not
// drawn across what lies between.
func TestLinesAreDrawnWhole(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	at := slices.IndexFunc(continent.Regions, func(region gen.Region) bool { return len(region.Cities) != 0 })
	if at < 0 {
		t.Fatal("no region has a city")
	}
	m, err := atlas.Node(t.Context(), spec.Path("c1").Child(continent.Regions[at].ID), nil)
	c.NoError(err)
	if len(m.Rivers) == 0 || len(m.Roads) == 0 {
		t.Fatalf("the region has %d rivers and %d roads", len(m.Rivers), len(m.Roads))
	}
	mesh := m.Mesh
	// The maps above the copies of the region's map that follow have no rivers or roads of their own to draw.
	top := *continent.Parent
	top.Rivers = nil
	above := *continent
	above.Parent = &top
	above.Rivers, above.Roads = nil, nil
	// along returns the points that a line which bends around the given ones is drawn through: its ends, midway
	// between each two that follow one another, and the middle of the bend around each of the rest.
	along := func(line []sphere.Vec3) []sphere.Vec3 {
		points := []sphere.Vec3{line[0]}
		for i := 1; i < len(line); i++ {
			points = append(points, line[i-1].Add(line[i]).Normalize())
			if i+1 < len(line) {
				points = append(points, line[i-1].Add(line[i].Scale(6)).Add(line[i+1]).Normalize())
			}
		}
		return append(points, line[len(line)-1])
	}

	// The coastline passes through each point at which an edge of the mesh runs from the land into the sea.
	var coast []sphere.Vec3
	for _, tri := range mesh.Tris {
		for k, from := range tri {
			to := tri[(k+1)%3]
			if a, b := m.Elevation[from], m.Elevation[to]; a >= 0 && b < 0 {
				p := mesh.Pos[from]
				coast = append(coast, p.Add(mesh.Pos[to].Sub(p).Scale(a/(a-b))).Normalize())
			}
		}
	}
	// river returns a copy of the map whose only river runs through the given cells and carries the given flow all
	// the way, along with the middles of those cells.
	river := func(cells []int32, flow float64) (*gen.Map, []sphere.Vec3) {
		wet := *m
		wet.Parent = &above
		wet.Flow = slices.Clone(m.Flow)
		course := make([]sphere.Vec3, len(cells))
		for i, cell := range cells {
			wet.Flow[cell] = flow
			course[i] = mesh.Pos[cell]
		}
		wet.Rivers = []gen.River{{Cells: cells, Flow: flow, Into: gen.None, Parent: gen.None}}
		return &wet, course
	}
	longest := slices.MaxFunc(m.Rivers, func(a, b gen.River) int { return len(a.Cells) - len(b.Cells) })
	// The flow is enough for the river to be drawn at any scale.
	wet, course := river(longest.Cells, 2000)
	// Every road is a highway, which is drawn at any scale.
	own := *m
	own.Parent = &above
	own.Roads = slices.Clone(m.Roads)
	for i := range own.Roads {
		own.Roads[i].Kind = road.Highway
	}
	var roads []sphere.Vec3
	for _, line := range render.RoadLines(&own) {
		if len(line) > 1 {
			roads = append(roads, along(line)...)
		}
	}
	// A line that leaves a view and comes back follows the rows of the mesh, which run six ways from a cell, the
	// first of them here the one nearest to the east and each of the rest a sixth of a turn on from the one before.
	// The view shows two and a half steps to each side of a cell. The line starts above that cell, runs straight for
	// two steps and turns before it leaves the view. It goes around the view further from it than any step that is
	// drawn, and comes back below the cell from the other side.
	region := &continent.Regions[at]
	extent := region.Extent
	start := mesh.Carried(slices.MinFunc(region.Cells, func(a, b int32) int {
		return cmp.Compare(continent.Mesh.Pos[a].AngleTo(region.Center), continent.Mesh.Pos[b].AngleTo(region.Center))
	}))
	east, north := sphere.Tangent(mesh.Pos[start])
	toward := func(from, to int32, way sphere.Vec3) float64 { return mesh.Pos[to].Sub(mesh.Pos[from]).Dot(way) }
	beside := slices.MaxFunc(mesh.Neighbors(start), func(a, b int32) int {
		return cmp.Compare(toward(start, a, east), toward(start, b, east))
	})
	stride := mesh.Pos[start].AngleTo(mesh.Pos[beside])
	leans := math.Atan2(toward(start, beside, north), toward(start, beside, east))
	// Each leg is the way that it goes and how many steps it takes. The first leads to where the line starts.
	legs := [][2]int{{2, 2}, {0, 2}, {1, 7}, {0, 9}, {4, 18}, {3, 14}, {1, 7}, {0, 6}}
	loop := []int32{start}
	for i, leg := range legs {
		angle := leans + float64(leg[0])*math.Pi/3
		way := east.Scale(math.Cos(angle)).Add(north.Scale(math.Sin(angle)))
		for range leg[1] {
			from := loop[len(loop)-1]
			next := slices.MaxFunc(mesh.Neighbors(from), func(a, b int32) int {
				return cmp.Compare(toward(from, a, way), toward(from, b, way))
			})
			if toward(from, next, way) < 0.9*stride {
				t.Fatalf("the mesh has no row for leg %d of the line that leaves the view", i)
			}
			loop = append(loop, next)
		}
	}
	loop = loop[legs[0][1]:]
	around := render.Frame(mesh.Pos[start], 2.5*stride, 512)
	// The flow is little enough for the river to be a thin line where a view shows so few cells.
	streaming, stream := river(loop, 2)
	looped := *m
	looped.Parent = &above
	looped.Roads = []gen.Road{{Cells: loop, From: gen.None, To: gen.None, Kind: road.Highway, Parent: gen.None}}

	whole := render.Frame(extent.Center, extent.Radius, 512)
	far := whole
	far.Scale /= 16
	// part returns the view of a small part of the map that has the last of the given points at its middle.
	part := func(points []sphere.Vec3) *render.View {
		view := whole
		view.Scale *= 8
		x, y, ok := view.Projection.Forward(points[len(points)-1])
		c.True(ok)
		view.X, view.Y = x, y
		return &view
	}
	// byWater returns a function that reports whether a pixel of a view of the region's map has both land and water
	// within three pixels of it, as one that the coastline is drawn on does. A lake or an island that is smaller than
	// a pixel is found only at the cell in its middle.
	byWater := func(view *render.View) func(px, py int) bool {
		finder := render.NewFinder(render.NewScene(m))
		return func(px, py int) bool {
			var wet, dry bool
			note := func(isWet bool) {
				wet = wet || isWet
				dry = dry || !isWet
			}
			for dy := -3.0; dy <= 3 && (!wet || !dry); dy += 0.5 {
				for dx := -3.0; dx <= 3; dx += 0.5 {
					p, ok := view.Projection.Inverse(view.Plane(float64(px)+0.5+dx, float64(py)+0.5+dy))
					if !ok {
						continue
					}
					from, cells, weights, found := finder.Find(p)
					if !found {
						continue
					}
					var height, lake float64
					for i, cell := range cells {
						height += weights[i] * from.Elevation[cell]
						if from.Lake[cell] != gen.None {
							lake += weights[i]
						}
						x, y, _ := view.Projection.Forward(from.Mesh.Pos[cell])
						cpx, cpy := view.Pixel(x, y)
						if math.Abs(cpx-float64(px)-0.5) < 3.5 && math.Abs(cpy-float64(py)-0.5) < 3.5 {
							note(from.Elevation[cell] < 0 || from.Lake[cell] != gen.None)
						}
					}
					note(height < 0 || lake > 0.5)
				}
			}
			return wet && dry
		}
	}
	// byPoints returns a function that reports whether a pixel of a view is no further from one of the given points
	// than three quarters of a step between cells and the width of a line.
	byPoints := func(points []sphere.Vec3) func(view *render.View) func(px, py int) bool {
		return func(view *render.View) func(px, py int) bool {
			reach := int(0.75*stride*view.Scale) + 4
			allowed := make(map[[2]int]bool)
			for _, p := range points {
				x, y, ok := view.Projection.Forward(p)
				if !ok {
					continue
				}
				px, py := view.Pixel(x, y)
				if px < float64(-reach) || py < float64(-reach) || px > float64(view.Width+reach) ||
					py > float64(view.Height+reach) {
					continue
				}
				for dy := -reach; dy <= reach; dy++ {
					for dx := -reach; dx <= reach; dx++ {
						allowed[[2]int{int(px) + dx, int(py) + dy}] = true
					}
				}
			}
			return func(px, py int) bool { return allowed[[2]int{px, py}] }
		}
	}
	type shown struct {
		view *render.View
		name string
	}
	for _, tc := range []struct {
		m      *gen.Map
		near   func(view *render.View) func(px, py int) bool
		name   string
		points []sphere.Vec3
		views  []shown
		kind   overlay.Overlay
	}{
		{
			name:   "coastline",
			m:      m,
			kind:   overlay.Coastline,
			points: coast,
			near:   byWater,
			// Where the cells are far smaller than a pixel, so are the bays and the islands.
			views: []shown{{name: "all of the map", view: &whole}, {name: "part of it", view: part(coast)}},
		},
		{name: "coastline", m: m, kind: overlay.Coastline, points: coast, views: []shown{{name: "far more", view: &far}}},
		{
			name:   "river",
			m:      wet,
			kind:   overlay.Rivers,
			points: along(course),
			near:   byPoints(course),
			views: []shown{
				{name: "all of the map", view: &whole},
				{name: "part of it", view: part(course)},
				{name: "far more", view: &far},
			},
		},
		{
			name:   "roads",
			m:      &own,
			kind:   overlay.Roads,
			points: roads,
			near:   byPoints(roads),
			views: []shown{
				{name: "all of the map", view: &whole},
				{name: "part of it", view: part(roads)},
				{name: "far more", view: &far},
			},
		},
		{
			name:   "river that leaves and comes back",
			m:      streaming,
			kind:   overlay.Rivers,
			points: along(stream),
			near:   byPoints(stream),
			views:  []shown{{name: "part of it", view: &around}},
		},
		{
			name:   "road that leaves and comes back",
			m:      &looped,
			kind:   overlay.Roads,
			points: along(render.RoadLines(&looped)[0]),
			near:   byPoints(render.RoadLines(&looped)[0]),
			views:  []shown{{name: "part of it", view: &around}},
		},
	} {
		if len(tc.points) < 20 {
			t.Fatalf("the %s passes through %d points", tc.name, len(tc.points))
		}
		for _, one := range tc.views {
			view := one.view
			plain := picture(t, tc.m, view, 0)
			drawn := picture(t, tc.m, view, render.NewOverlays(tc.kind))
			changed := func(px, py int) bool { return drawn.NRGBAAt(px, py) != plain.NRGBAAt(px, py) }
			count := 0
			for _, p := range tc.points {
				x, y, ok := view.Projection.Forward(p)
				if !ok {
					continue
				}
				px, py := view.Pixel(x, y)
				if px < 2 || py < 2 || px > float64(view.Width-2) || py > float64(view.Height-2) {
					continue
				}
				count++
				marked := false
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						marked = marked || changed(int(px)+dx, int(py)+dy)
					}
				}
				if !marked {
					t.Fatalf("the %s is not drawn at pixel %d, %d of a view of %s", tc.name, int(px), int(py), one.name)
				}
			}
			c.True(count > 5, "a view of %s shows %d points of the %s", one.name, count, tc.name)
			if tc.near == nil {
				continue
			}
			near := tc.near(view)
			for py := range view.Height {
				for px := range view.Width {
					if changed(px, py) && !near(px, py) {
						t.Fatalf("pixel %d, %d of a view of %s is drawn on, away from the %s", px, py, one.name, tc.name)
					}
				}
			}
		}
	}
}

func TestContinentOverlays(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), "c1", nil)
	c.NoError(err)
	continent := &m.Parent.Continents[0]
	view := render.Frame(continent.Center, continent.Radius, 512)
	// changed returns the pixels that an overlay draws on.
	changed := func(view *render.View, kind overlay.Overlay) [][2]int {
		plain := picture(t, m, view, 0)
		drawn := picture(t, m, view, render.NewOverlays(kind))
		var pixels [][2]int
		for py := range view.Height {
			for px := range view.Width {
				if drawn.NRGBAAt(px, py) != plain.NRGBAAt(px, py) {
					pixels = append(pixels, [2]int{px, py})
				}
			}
		}
		return pixels
	}

	// A border is drawn only where land of more than one region lies within a few pixels. A point is looked for in the
	// continent's map from the cell of the world's that holds it, since a search across a gap in the map can fail.
	world := m.Parent
	var from int32
	borders := changed(&view, overlay.Regions)
	c.True(len(borders) > 0, "no border is drawn")
	for _, pixel := range borders {
		first := int32(-2)
		parted := false
		for dy := -4; dy <= 4 && !parted; dy++ {
			for dx := -4; dx <= 4 && !parted; dx++ {
				p, ok := view.Projection.Inverse(view.Plane(float64(pixel[0]+dx)+0.5, float64(pixel[1]+dy)+0.5))
				if !ok {
					continue
				}
				held, _, _ := world.Mesh.Locate(p, from)
				from = held[0]
				start := m.Mesh.Carried(from)
				if start == sphere.NoVertex {
					continue
				}
				cells, _, found := m.Mesh.Locate(p, start)
				if !found {
					continue
				}
				for _, cell := range cells {
					switch {
					case m.Elevation[cell] < 0:
					case first == -2:
						first = m.Region[cell]
					case m.Region[cell] != first:
						parted = true
					}
				}
			}
		}
		if !parted {
			t.Fatalf("a border is drawn at pixel %d, %d, where no regions meet", pixel[0], pixel[1])
		}
	}

	// A border does not turn at every cell, as the edges between the cells that it follows do.
	var turned float64
	points := 0
	for _, line := range render.TraceBorders(m) {
		for i := 1; i+1 < len(line); i++ {
			turned += line[i].Sub(line[i-1]).AngleTo(line[i+1].Sub(line[i]))
			points++
		}
	}
	turned *= 180 / math.Pi / float64(points)
	c.True(turned < 10, "the borders turn by %v degrees a point", turned)

	// Each city is marked where it is, and nothing is drawn further from a city than its name reaches. On a map of so
	// small a scale that the marks would crowd one another, a city too near a larger one is left out. No name covers
	// the middle of a mark, so the marks of the cities that no larger one is near are all of one color there.
	roomy := render.Frame(continent.Center, continent.Radius, 1024)
	far := view
	far.Scale /= 4
	for _, shown := range []*render.View{&roomy, &far} {
		spots := make([][2]float64, len(m.Cities))
		for i := range m.Cities {
			x, y, ok := shown.Projection.Forward(m.Mesh.Pos[m.Cities[i].Cell])
			c.True(ok)
			spots[i][0], spots[i][1] = shown.Pixel(x, y)
		}
		marks := changed(shown, overlay.Cities)
		marked := make(map[[2]int]bool, len(marks))
		named := 0
		for _, pixel := range marks {
			marked[pixel] = true
			near, beside := false, false
			for _, spot := range spots {
				dx := math.Abs(float64(pixel[0]) + 0.5 - spot[0])
				dy := math.Abs(float64(pixel[1]) + 0.5 - spot[1])
				near = near || dx < 110 && dy < 26
				beside = beside || dx < 8 && dy < 8
			}
			if !near {
				t.Fatalf("pixel %d, %d is drawn on, far from any city", pixel[0], pixel[1])
			}
			if !beside {
				named++
			}
		}
		c.True(len(spots) > 0 && named > 0, "%d cities have %d pixels of names", len(spots), named)
		hidden := 0
		drawn := picture(t, m, shown, render.NewOverlays(overlay.Cities))
		first := -1
		for i, spot := range spots {
			if spot[0] < 0 || spot[1] < 0 || spot[0] >= float64(shown.Width) || spot[1] >= float64(shown.Height) {
				continue
			}
			crowded := slices.ContainsFunc(spots[:i], func(larger [2]float64) bool {
				return math.Hypot(larger[0]-spot[0], larger[1]-spot[1]) < 13.5
			})
			switch {
			case !marked[[2]int{int(spot[0]), int(spot[1])}]:
				hidden++
				c.True(crowded, "city %d is not marked", i)
			case crowded:
			case first < 0:
				first = i
			default:
				c.Equal(drawn.NRGBAAt(int(spots[first][0]), int(spots[first][1])),
					drawn.NRGBAAt(int(spot[0]), int(spot[1])), "a name covers the mark of city %d", i)
			}
		}
		c.Equal(shown == &far, hidden > 0, "%d cities are left out", hidden)
	}

	// On a denser display, what is drawn is larger.
	dense := view
	dense.Density = 2
	wider := len(changed(&dense, overlay.Regions))
	c.True(float64(wider) > 1.3*float64(len(borders)), "%d pixels of borders, and %d at twice the density", len(borders),
		wider)
}

func TestRegionOverlays(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	// The region is the first with a city, since a city is a settlement too, and with no islands, since the view
	// frames what is not one.
	at := slices.IndexFunc(continent.Regions, func(region gen.Region) bool {
		return len(region.Cities) != 0 && !slices.ContainsFunc(region.Cells, func(cell int32) bool {
			return continent.Mesh.Pos[cell].AngleTo(region.Center) > region.Radius+1e-9
		})
	})
	if at < 0 {
		t.Fatal("no region has a city and no islands")
	}
	region := &continent.Regions[at]
	m, err := atlas.Node(t.Context(), spec.Path("c1").Child(region.ID), nil)
	c.NoError(err)
	if len(m.Settlements) < 5 || len(m.Roads) < 5 {
		t.Fatalf("the region has %d settlements and %d roads", len(m.Settlements), len(m.Roads))
	}
	// The world is taken to be so small that a view of the whole region is near enough to mark all that its map has.
	small := *m
	small.Params.RadiusKM = spec.MinRadiusKM
	m = &small
	view := render.Frame(region.Center, region.Radius, 512)
	// spot returns where the view shows a point of the sphere.
	spot := func(p sphere.Vec3) [2]float64 {
		x, y, ok := view.Projection.Forward(p)
		c.True(ok)
		px, py := view.Pixel(x, y)
		return [2]float64{px, py}
	}
	// near returns a function that reports whether a pixel is within reach of one of the spots.
	near := func(spots [][2]float64, reachX, reachY float64) func(px, py int) bool {
		return func(px, py int) bool {
			return slices.ContainsFunc(spots, func(one [2]float64) bool {
				return math.Abs(float64(px)+0.5-one[0]) < reachX && math.Abs(float64(py)+0.5-one[1]) < reachY
			})
		}
	}
	// changed returns the pixels that an overlay draws on, which must not be empty, having checked that each is one
	// that the overlay has something to show at.
	changed := func(kind overlay.Overlay, shown func(px, py int) bool) map[[2]int]bool {
		plain := picture(t, m, &view, 0)
		drawn := picture(t, m, &view, render.NewOverlays(kind))
		pixels := make(map[[2]int]bool)
		for py := range view.Height {
			for px := range view.Width {
				if drawn.NRGBAAt(px, py) == plain.NRGBAAt(px, py) {
					continue
				}
				pixels[[2]int{px, py}] = true
				if !shown(px, py) {
					t.Fatalf("the %v overlay draws on pixel %d, %d, where it has nothing to show", kind, px, py)
				}
			}
		}
		c.True(len(pixels) > 0, "the %v overlay draws nothing", kind)
		return pixels
	}

	// A road is drawn along the cells it runs through. So are the continent's highways, but only where the region's
	// map has the whole of neither cell of a step, which is where its own stretch of the highway leaves off. The steps
	// of those are longer, and evening out the turns of a line can move it by half a step.
	var along, highways [][2]float64
	for i := range m.Roads {
		for _, cell := range m.Roads[i].Cells {
			along = append(along, spot(m.Mesh.Pos[cell]))
		}
	}
	whole := func(cell int32) bool {
		held := m.Mesh.Carried(cell)
		return held != sphere.NoVertex && m.Mesh.Complete(held)
	}
	var step float64
	for i := range continent.Roads {
		cells := continent.Roads[i].Cells
		for k := 1; k < len(cells); k++ {
			if whole(cells[k-1]) || whole(cells[k]) {
				continue
			}
			from, to := continent.Mesh.Pos[cells[k-1]], continent.Mesh.Pos[cells[k]]
			for part := range 8 {
				highways = append(highways, spot(from.Add(to.Sub(from).Scale(float64(part)/8)).Normalize()))
			}
			a, b := spot(from), spot(to)
			if a[0] >= 0 && a[1] >= 0 && a[0] < float64(view.Width) && a[1] < float64(view.Height) {
				step = max(step, math.Hypot(b[0]-a[0], b[1]-a[1]))
			}
		}
	}
	local := near(along, 6, 6)
	beyond := near(highways, step/2, step/2)
	left := 0
	for pixel := range changed(overlay.Roads, func(px, py int) bool { return local(px, py) || beyond(px, py) }) {
		if !local(pixel[0], pixel[1]) {
			left++
		}
	}
	c.True(left > 0, "no highway is drawn beyond the region's own roads")

	// The region's settlements are marked where its own map has them, and the cities of the rest of the continent
	// where the continent's has them. Nothing else is drawn but their names.
	var places [][2]float64
	for i := range m.Settlements {
		places = append(places, spot(m.Mesh.Pos[m.Settlements[i].Cell]))
	}
	own := len(places)
	elsewhere := 0
	for i := range continent.Cities {
		if city := &continent.Cities[i]; int(city.Region) != at {
			elsewhere++
			if x, y, ok := view.Projection.Forward(continent.Mesh.Pos[city.Cell]); ok {
				px, py := view.Pixel(x, y)
				places = append(places, [2]float64{px, py})
			}
		}
	}
	c.Equal(own+elsewhere, len(render.Places(render.NewScene(m))))
	marks := changed(overlay.Cities, near(places, 110, 26))
	marked := 0
	for _, one := range places[:own] {
		if marks[[2]int{int(one[0]), int(one[1])}] {
			marked++
		}
	}
	c.True(marked > own/2, "%d of the region's %d settlements are marked", marked, own)

	// A road between two places in the same cell goes nowhere, so nothing is drawn for it.
	cell := m.Settlements[0].Cell
	home := spot(m.Mesh.Pos[cell])
	c.True(home[0] > 0 && home[1] > 0 && home[0] < float64(view.Width) && home[1] < float64(view.Height))
	// The lines of a map's roads are kept once drawn, so the road goes on a copy of the map, and the continent above
	// the copy has no highways to draw.
	above := *continent
	above.Roads = nil
	other := *m
	other.Parent = &above
	other.Roads = []gen.Road{{Cells: []int32{cell}, Kind: road.Highway}}
	c.True(slices.Equal(picture(t, m, &view, 0).Pix, picture(t, &other, &view, render.NewOverlays(overlay.Roads)).Pix),
		"a road of one cell is drawn")

	// What is marked goes by how many kilometers there are to a point of the view, which here the size of the world
	// sets. A kind of place or of road that the view marks makes a difference to the picture, and no other does.
	points, ok := view.Apart(1)
	c.True(ok)
	both := render.NewOverlays(overlay.Cities, overlay.Roads)
	for _, one := range []struct {
		km     float64
		places settlement.Kind
		roads  road.Kind
	}{
		{km: 2 * render.TownScale, places: settlement.City, roads: road.Highway},
		{km: math.Sqrt(render.TownScale * render.VillageScale), places: settlement.Town, roads: road.Road},
		{km: render.VillageScale / 2, places: settlement.Village, roads: road.Track},
	} {
		sized := *m
		sized.Params.RadiusKM = one.km * points
		all := picture(t, &sized, &view, both).Pix
		for _, kind := range settlement.Kinds {
			less := sized
			less.Settlements = slices.DeleteFunc(slices.Clone(m.Settlements), func(place gen.Settlement) bool {
				return place.Kind == kind
			})
			c.Equal(kind >= one.places, !slices.Equal(all, picture(t, &less, &view, both).Pix),
				"at %v km to a point, the picture shows each %v", one.km, kind)
		}
		for _, kind := range road.Kinds {
			less := sized
			less.Roads = slices.DeleteFunc(slices.Clone(m.Roads), func(way gen.Road) bool { return way.Kind == kind })
			c.Equal(kind >= one.roads, !slices.Equal(all, picture(t, &less, &view, both).Pix),
				"at %v km to a point, the picture shows each %v", one.km, kind)
		}
	}
}

// TestInkDrawsWhatTheCanvasStrokes pins that a line drawn from what was worked out of it beforehand has the pixels
// of the line that the canvas strokes, whether or not the canvas draws a line of that width as a hairline, for lines
// that run far beyond the image and for lines in dashes. A path of one line that runs straight across is what dashes
// are left out of beyond the image.
func TestInkDrawsWhatTheCanvasStrokes(t *testing.T) {
	c := check.New(t)
	view := &render.View{Width: 200, Height: 120}
	bent := unison.NewPath()
	bent.MoveTo(geom.NewPoint(-5000, 40))
	for i := range 40 {
		bent.LineTo(geom.NewPoint(float32(i*7)-30.5, 60+float32(i%5)*11.3-float32(i)))
	}
	bent.LineTo(geom.NewPoint(100.25, 5000))
	bent.MoveTo(geom.NewPoint(-0.5, 110))
	bent.CubicTo(geom.NewPoint(60, -40), geom.NewPoint(140, 200), geom.NewPoint(200.5, 3))
	straight := unison.NewPath()
	straight.MoveTo(geom.NewPoint(-5000.5, 31.3))
	straight.LineTo(geom.NewPoint(5000, 31.3))
	pixels := func(draw func(canvas *unison.Canvas)) []uint8 {
		img, err := unison.NewImageFromDrawing(view.Width, view.Height, 72, draw)
		c.NoError(err)
		drawn, err := img.ToNRGBA()
		c.NoError(err)
		return drawn.Pix
	}
	blank := pixels(func(*unison.Canvas) {})
	for _, width := range []float32{0.5, 1, 1.0001, 1.4, 2.8, 6} {
		for at, path := range []*unison.Path{bent, straight} {
			for _, dashes := range []bool{false, true} {
				paint := unison.NewPaint()
				paint.SetStyle(paintstyle.Stroke)
				paint.SetColor(unison.RGB(40, 90, 160))
				paint.SetStrokeWidth(width)
				paint.SetStrokeJoin(strokejoin.Round)
				if dashes {
					paint.SetPathEffect(unison.NewDashPathEffect([]float32{5 * width, 3 * width}, 0))
				} else {
					paint.SetStrokeCap(strokecap.Round)
				}
				stroked := pixels(func(canvas *unison.Canvas) { canvas.DrawPath(path, paint) })
				c.False(slices.Equal(blank, stroked), "path %d is not drawn at a width of %v, dashes %v", at, width, dashes)
				inked := pixels(func(canvas *unison.Canvas) { render.Ink(canvas, view, path, paint) })
				c.True(slices.Equal(stroked, inked), "path %d differs at a width of %v, dashes %v", at, width, dashes)
			}
		}
	}
}

// TestOutline pins that the line around a region crosses every edge of the mesh that leaves the region, does so where
// the map draws the coast if the edge runs out to sea, and ends where it began.
func TestOutline(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), "c1", nil)
	c.NoError(err)
	mesh := m.Mesh
	// The region is the first with both a coast and a border with another region.
	var part func(cell int32) bool
	var leaving, toSea int
	for region := range m.Regions {
		part = func(cell int32) bool { return m.Region[cell] == int32(region) }
		leaving, toSea = 0, 0
		for i := range mesh.Pos {
			for _, other := range mesh.Neighbors(int32(i)) {
				if part(int32(i)) && !part(other) {
					leaving++
					if m.Elevation[other] < 0 {
						toSea++
					}
				}
			}
		}
		if toSea > 20 && leaving-toSea > 20 {
			break
		}
	}
	if toSea <= 20 || leaving-toSea <= 20 {
		t.Fatal("no region has both a coast and a border with another")
	}
	var points, onCoast int
	for _, line := range render.Outline(m, part) {
		c.Equal(line[0], line[len(line)-1], "a line does not end where it began")
		points += len(line) - 1
		// The search for each point starts from the last, and for the first from the cell nearest to it, since a walk
		// from further away can stop at a bay in the edge of the mesh.
		near := int32(0)
		for i := range mesh.Pos {
			if line[0].Dot(mesh.Pos[i]) > line[0].Dot(mesh.Pos[near]) {
				near = int32(i)
			}
		}
		for _, p := range line[1:] {
			cells, weights, ok := mesh.Locate(p, near)
			c.True(ok)
			near = cells[0]
			var height float64
			for k, cell := range cells {
				height += weights[k] * m.Elevation[cell]
			}
			if math.Abs(height) < 0.01 {
				onCoast++
			}
		}
	}
	c.Equal(leaving, points)
	c.Equal(toSea, onCoast)
}
