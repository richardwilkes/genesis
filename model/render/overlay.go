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
	"math"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/strokecap"
	"github.com/richardwilkes/unison/enums/strokejoin"
)

const (
	// referenceScale is the scale of a map of the world 2048 pixels wide. The widths of the lines are given for a map
	// at that scale.
	referenceScale = 2048 / (2 * math.Pi)
	// riverWidth is the width, in pixels, of a river that carries riverWidthFlow cubic meters a second. A river's
	// width grows with its flow raised to riverWidthPower.
	riverWidth      = 0.7
	riverWidthFlow  = 400
	riverWidthPower = 0.4
	// thinnestRiver is the width, in pixels, below which a river is not drawn.
	thinnestRiver = 0.3
	// riverWidthStep is the step, in pixels, that river widths are rounded to, so that stretches of about the same
	// width can be drawn together.
	riverWidthStep = 0.25
	// graticuleSpacing is the least distance, in pixels, between neighboring lines of the graticule.
	graticuleSpacing = 90
	// lineFlatness is how far, in pixels, a line drawn by a pen may stray from where it belongs, and lineHalvings the
	// most times that a stretch of it is halved to keep it from doing so.
	lineFlatness = 0.25
	lineHalvings = 14
)

var (
	coastColor     = unison.RGB(38, 58, 92)
	riverColor     = unison.RGB(60, 118, 186)
	graticuleColor = unison.ARGB(0.22, 0, 0, 0)
	// graticuleSteps holds the spacings a graticule may have, in degrees, widest first.
	graticuleSteps = []float64{30, 15, 10, 5, 2, 1}
)

// Overlays is a set of the overlays that can be drawn over a map.
type Overlays uint32

// NewOverlays returns the set that holds the given overlays.
func NewOverlays(kinds ...overlay.Overlay) Overlays {
	var set Overlays
	for _, kind := range kinds {
		set = set.With(kind, true)
	}
	return set
}

// Has reports whether the set holds an overlay.
func (o Overlays) Has(kind overlay.Overlay) bool {
	return o&(1<<kind) != 0
}

// With returns the set with an overlay added to it or taken out of it.
func (o Overlays) With(kind overlay.Overlay, on bool) Overlays {
	if on {
		return o | 1<<kind
	}
	return o &^ (1 << kind)
}

// DrawOverlays draws the overlays in the set for the part of a scene the view shows, and of the maps above the scene's
// where the view reaches past them. The canvas must have the top left corner of the view's image at its origin and
// one pixel of that image to the unit.
func DrawOverlays(canvas *unison.Canvas, s *Scene, view *View, which Overlays) {
	if which.Has(overlay.Coastline) {
		drawCoastline(canvas, s, view)
	}
	if which.Has(overlay.Rivers) {
		drawRivers(canvas, s, view)
	}
	if which.Has(overlay.Graticule) {
		drawGraticule(canvas, view)
	}
	if which.Has(overlay.Regions) {
		drawRegions(canvas, s, view)
	}
	if which.Has(overlay.Roads) {
		drawRoads(canvas, s, view)
	}
	if which.Has(overlay.Cities) {
		drawCities(canvas, s, view)
	}
}

// strokePaint returns a paint that draws lines of the given color and width, in pixels, with rounded ends and corners.
func strokePaint(color unison.Color, width float64) *unison.Paint {
	paint := unison.NewPaint()
	paint.SetStyle(paintstyle.Stroke)
	paint.SetColor(color)
	paint.SetStrokeWidth(float32(width))
	paint.SetStrokeCap(strokecap.Round)
	paint.SetStrokeJoin(strokejoin.Round)
	return paint
}

// spot is a point of the sphere as a view shows it.
type spot struct {
	// p is the point of the unit sphere.
	p sphere.Vec3
	// x and y are the point's position on the projection's plane.
	x float64
	y float64
	// at is its position in the image.
	at geom.Point
	// shown is false for a point the projection cannot show.
	shown bool
}

// spotter finds where points of the sphere are shown in a view.
type spotter struct {
	view       *View
	halfWidth  float64
	halfHeight float64
}

func newSpotter(view *View) spotter {
	halfWidth, halfHeight := view.Projection.Extent()
	return spotter{view: view, halfWidth: halfWidth, halfHeight: halfHeight}
}

// between returns the spot of the point of the sphere midway between two others.
func (s *spotter) between(a, b spot) spot {
	return s.spot(a.p.Add(b.p).Normalize())
}

func (s *spotter) spot(p sphere.Vec3) spot {
	x, y, ok := s.view.Projection.Forward(p)
	if !ok {
		return spot{p: p}
	}
	px, py := s.view.Pixel(x, y)
	return spot{p: p, x: x, y: y, at: geom.NewPoint(float32(px), float32(py)), shown: true}
}

// joined reports whether a line can be drawn straight from one spot to another. It cannot when either is not shown,
// or when they lie on opposite sides of a seam in the projection, such as the date line on a map of the world.
func (s *spotter) joined(a, b spot) bool {
	return a.shown && b.shown && math.Abs(a.x-b.x) < s.halfWidth && math.Abs(a.y-b.y) < s.halfHeight
}

// inReach reports whether a line of latitude or longitude that starts or ends at a spot that is shown may come into the
// image within the given number of radians of longitude or latitude.
func (s *spotter) inReach(from spot, radians float64) bool {
	// Along such a line, the other projections cover no more of the plane than the longitude or latitude covered.
	reach := radians
	if _, ok := s.view.Projection.(*Lambert); ok {
		// The map is stretched by at most one over the cosine of half the angle from its center. That cosine falls by
		// no more than half the angle moved.
		least := math.Sqrt(max(1-(from.x*from.x+from.y*from.y)/4, 0)) - radians/2
		if least <= 0 {
			return true
		}
		reach /= least
	}
	// The extra pixel leaves room for the width of the line.
	reach = reach*s.view.Scale + 1
	x, y := s.view.Pixel(from.x, from.y)
	return x >= -reach && y >= -reach && x <= float64(s.view.Width)+reach && y <= float64(s.view.Height)+reach
}

// pen adds to a path lines that are smooth on the sphere but may be curved on the map, and sharply so near the point
// opposite the center of a Lambert map. It halves each stretch of a line until the pieces are as good as straight, and
// leaves out what the projection cannot show and what crosses a seam in it.
type pen struct {
	spots *spotter
	path  *unison.Path
	// at returns the point of the unit sphere at a position along the line that stretch follows.
	at func(along float64) sphere.Vec3
	// inReach reports whether a stretch of the line of the given length, one end of which is at a spot that is shown,
	// may come into the image. The stretches that cannot are left out. If nil, none are.
	inReach func(from spot, length float64) bool
	// drawing is whether the path ends where the last stretch did.
	drawing bool
}

// stretch adds the part of the line between two positions along it, shown at the spots a and b, halving it no more than
// the given number of times. A stretch that starts where the last one ended carries its line on.
func (p *pen) stretch(start, end float64, a, b spot, halvings int) {
	shown := a
	if !a.shown {
		shown = b
	}
	if !shown.shown || p.inReach != nil && !p.inReach(shown, end-start) {
		p.drawing = false
		return
	}
	middle := (start + end) / 2
	half := p.spots.spot(p.at(middle))
	if p.spots.joined(a, b) && half.shown &&
		math.Hypot(half.x-(a.x+b.x)/2, half.y-(a.y+b.y)/2)*p.spots.view.Scale <= lineFlatness {
		if !p.drawing {
			p.path.MoveTo(a.at)
		}
		p.path.LineTo(b.at)
		p.drawing = true
		return
	}
	if halvings == 0 {
		p.drawing = false
		return
	}
	p.stretch(start, middle, a, half, halvings-1)
	p.stretch(middle, end, half, b, halvings-1)
}

// straight adds the line that runs straight on the sphere from one spot to another.
func (p *pen) straight(a, b spot) {
	p.at = func(along float64) sphere.Vec3 { return a.p.Add(b.p.Sub(a.p).Scale(along)).Normalize() }
	p.stretch(0, 1, a, b, lineHalvings)
}

// bend adds the curve that leaves the spot a toward b and bends around to arrive at c from the direction of b, halving
// it no more than the given number of times. It is a quadratic curve on the sphere, and each piece of it is drawn as
// one on the map once the two are as good as the same. A curve that starts where the last line ended carries that line
// on.
func (p *pen) bend(a, b, c spot, halvings int) {
	if !a.shown && !b.shown && !c.shown {
		p.drawing = false
		return
	}
	before := p.spots.between(a, b)
	after := p.spots.between(b, c)
	half := p.spots.between(before, after)
	if p.spots.joined(a, b) && p.spots.joined(b, c) && half.shown &&
		math.Hypot(half.x-(a.x+2*b.x+c.x)/4, half.y-(a.y+2*b.y+c.y)/4)*p.spots.view.Scale <= lineFlatness {
		if !p.drawing {
			p.path.MoveTo(a.at)
		}
		p.path.QuadTo(b.at, c.at)
		p.drawing = true
		return
	}
	if halvings == 0 {
		p.drawing = false
		return
	}
	p.bend(a, before, half, halvings-1)
	p.bend(half, after, c, halvings-1)
}

// drawCoastline outlines the seas and the lakes, along the same lines that the base layer changes from land to water.
// Each part of the world is outlined from the map that the base layer draws it from.
func drawCoastline(canvas *unison.Canvas, s *Scene, view *View) {
	spots := newSpotter(view)
	path := unison.NewPath()
	trace := func(m *gen.Map, tris [][3]int32, skip func(a, b, c int32) bool) {
		traceContour(path, m.Mesh, tris, &spots, m.Elevation, 0, skip)
		if len(m.Lakes) != 0 {
			traceContour(path, m.Mesh, tris, &spots, lakeCover(m), 0.5, skip)
		}
	}
	for i, m := range s.maps {
		for _, run := range s.triangles(i) {
			trace(m, m.Mesh.Tris[run[0]:run[1]], nil)
		}
	}
	s.above(func(_ *gen.Map) bool { return true }, func(m *gen.Map, skip func(a, b, c int32) bool) {
		trace(m, m.Mesh.Tris, skip)
	})
	canvas.DrawPath(path, strokePaint(coastColor, max(math.Sqrt(view.Scale/referenceScale), 0.75)))
}

// traceContour adds to the path the line along which a layer's value, interpolated between cells, crosses a level in
// the given triangles of a mesh, leaving out those that skip reports, if it is not nil.
func traceContour(path *unison.Path, mesh *sphere.Mesh, tris [][3]int32, spots *spotter, layer []float64,
	level float64, skip func(a, b, c int32) bool,
) {
	// The line crosses a triangle straight from one of its sides to another.
	var ends [2]sphere.Vec3
	line := pen{spots: spots, path: path}
	for _, tri := range tris {
		if skip != nil && skip(tri[0], tri[1], tri[2]) {
			continue
		}
		count := 0
		for k, from := range tri {
			to := tri[(k+1)%3]
			a := layer[from] - level
			b := layer[to] - level
			if (a < 0) == (b < 0) {
				continue
			}
			p := mesh.Pos[from]
			ends[count] = p.Add(mesh.Pos[to].Sub(p).Scale(a / (a - b)))
			count++
		}
		if count != 2 {
			continue
		}
		line.drawing = false
		line.straight(spots.spot(ends[0].Normalize()), spots.spot(ends[1].Normalize()))
	}
}

// drawRivers draws each river as a curve through the cells it crosses, wider the more water it carries there. Rivers
// too small to see at the view's scale are left out. Each part of the world has the rivers of the map that the base
// layer draws it from, or of the finest map that covers it among those whose rivers have been worked out.
func drawRivers(canvas *unison.Canvas, s *Scene, view *View) {
	spots := newSpotter(view)
	zoom := math.Sqrt(view.Scale / referenceScale)
	// Stretches of about the same width share a path.
	var paths []*unison.Path
	var course []spot
	line := pen{spots: &spots}
	// rivers draws the rivers of a map, leaving out each step between two cells that skip reports.
	rivers := func(m *gen.Map, skip func(from, to int32) bool) {
		for i := range m.Rivers {
			river := &m.Rivers[i]
			if riverWidth*zoom*math.Pow(river.Flow/riverWidthFlow, riverWidthPower) < thinnestRiver {
				// The rivers are in order of size, so the rest are smaller still.
				break
			}
			course = course[:0]
			for _, cell := range river.Cells {
				course = append(course, spots.spot(m.Mesh.Pos[cell]))
			}
			last := len(course) - 1
			for k := range last {
				if skip(river.Cells[k], river.Cells[k+1]) {
					continue
				}
				width := riverWidth * zoom * math.Pow(m.Flow[river.Cells[k]]/riverWidthFlow, riverWidthPower)
				if width < thinnestRiver {
					continue
				}
				step := int(width/riverWidthStep + 0.5)
				for len(paths) <= step {
					paths = append(paths, nil)
				}
				if paths[step] == nil {
					paths[step] = unison.NewPath()
				}
				line.path = paths[step]
				line.drawing = false
				// The curve runs from the middle of one step between cells to the middle of the next, bending around
				// the cell between them. The first and last steps are straight from and to the ends.
				middle := spots.between(course[k], course[k+1])
				if k == 0 {
					line.straight(course[0], middle)
				} else {
					line.bend(spots.between(course[k-1], course[k]), course[k], middle, lineHalvings)
				}
				if k+1 == last {
					line.straight(middle, course[last])
				}
			}
		}
	}
	worked := func(m *gen.Map) bool { return m.Flow != nil }
	for i, m := range s.maps {
		if worked(m) {
			// A step is drawn from the map that draws the cell it leaves, which is the one the curve bends around.
			draws := s.draws(i)
			rivers(m, func(from, _ int32) bool { return !draws(from) })
		}
	}
	s.above(worked, func(m *gen.Map, skip func(a, b, c int32) bool) {
		rivers(m, func(from, to int32) bool { return skip(from, to, sphere.NoVertex) })
	})
	for step, path := range paths {
		if path != nil {
			canvas.DrawPath(path, strokePaint(riverColor, float64(step)*riverWidthStep))
		}
	}
}

// drawGraticule draws lines of latitude and longitude, spaced as closely as the view's scale leaves room for.
func drawGraticule(canvas *unison.Canvas, view *View) {
	step := graticuleSteps[0]
	for _, one := range graticuleSteps {
		if one*math.Pi/180*view.Scale < graticuleSpacing {
			break
		}
		step = one
	}
	spots := newSpotter(view)
	path := unison.NewPath()
	line := func(from, to int, at func(degrees float64) sphere.Vec3) {
		one := pen{
			spots:   &spots,
			path:    path,
			at:      at,
			inReach: func(from spot, degrees float64) bool { return spots.inReach(from, degrees*math.Pi/180) },
		}
		previous := spots.spot(at(float64(from)))
		for i := from; i < to; i++ {
			next := spots.spot(at(float64(i + 1)))
			one.stretch(float64(i), float64(i+1), previous, next, lineHalvings)
			previous = next
		}
	}
	for lat := -90 + step; lat < 90; lat += step {
		line(-180, 180, func(lon float64) sphere.Vec3 { return sphere.FromLatLon(lat, lon) })
	}
	for lon := -180.0; lon < 180; lon += step {
		// Stopping just short of the poles keeps each line on its own longitude all the way.
		line(-90, 90, func(lat float64) sphere.Vec3 { return sphere.FromLatLon(min(max(lat, -89.999), 89.999), lon) })
	}
	canvas.DrawPath(path, strokePaint(graticuleColor, 1))
}

// Picture returns an image of the part of a scene the view shows, colored in the given style, with the overlays in the
// set drawn over it. It is drawn from the maps that Raster draws from. A globe is given an outline, which also smooths
// its edge.
func Picture(s *Scene, look style.Style, view *View, which Overlays) (*unison.Image, error) {
	s = s.drawnFrom(look)
	base, err := unison.NewImageFromPixels(view.Width, view.Height, Raster(s, look, view).Pix, geom.NewPoint(1, 1))
	_, globe := view.Projection.(*Orthographic)
	if err != nil || which == 0 && !globe {
		return base, err
	}
	return unison.NewImageFromDrawing(view.Width, view.Height, 72, func(canvas *unison.Canvas) {
		canvas.DrawImage(base, geom.Point{}, nil, nil)
		DrawOverlays(canvas, s, view, which)
		if globe {
			x, y := view.Pixel(0, 0)
			canvas.DrawCircle(geom.NewPoint(float32(x), float32(y)), float32(view.Scale), strokePaint(coastColor, 1.5))
		}
	})
}
