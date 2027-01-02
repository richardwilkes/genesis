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
	"math"
	"sync"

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
	// lineSlack is how far, in pixels, a pen may move a line to draw a curve of it straight, and as far again to leave
	// out a point of it.
	lineSlack = lineFlatness / 2
	// spotWithin is how near to where a point falls, in pixels, its spot is to be where the projection has a chart
	// to find it from or steps to find it by. spotNear is how near to the last spot that was found by steps, in
	// radians, a point has to be for its own to be looked for from there. The steps close in by about the square of
	// what is left, so a spot found by them is far nearer than spotWithin.
	spotWithin = 0.01
	spotNear   = 0.1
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

// DrawOverlays draws the overlays in the set for the part of a scene the view shows, each part of the world from the
// map that has it there. The canvas must have the top left corner of the view's image at its origin and one pixel of
// that image to the unit.
func DrawOverlays(canvas *unison.Canvas, s *Scene, view *View, which Overlays) {
	startOverlays(s, view, which)(canvas)
}

// startOverlays starts working out the lines of the overlays in the set, those of each map on a goroutine of its own,
// and returns a function that draws the overlays as DrawOverlays does. It waits for the lines of each overlay as it
// comes to it, and is to be called once.
func startOverlays(s *Scene, view *View, which Overlays) func(canvas *unison.Canvas) {
	var draws []func(canvas *unison.Canvas)
	if which.Has(overlay.Coastline) {
		draws = append(draws, startCoastline(s, view))
	}
	if which.Has(overlay.Rivers) {
		draws = append(draws, startRivers(s, view))
	}
	if which.Has(overlay.Graticule) {
		draws = append(draws, func(canvas *unison.Canvas) { drawGraticule(canvas, view) })
	}
	if which.Has(overlay.Regions) {
		draws = append(draws, startRegions(s, view))
	}
	if which.Has(overlay.Roads) {
		draws = append(draws, startRoads(s, view))
	}
	if which.Has(overlay.Cities) {
		draws = append(draws, func(canvas *unison.Canvas) { drawCities(canvas, s, view) })
	}
	return func(canvas *unison.Canvas) {
		for _, draw := range draws {
			draw(canvas)
		}
	}
}

// apart starts each of the given jobs on a goroutine of its own, and returns a function that waits for them all and
// returns what each of them returned, in the order that the jobs were given. What is made of that therefore does not
// depend on which of them was done first.
func apart[T any](jobs []func() T) func() []T {
	results := make([]T, len(jobs))
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Go(func() { results[i] = job() })
	}
	return func() []T {
		wg.Wait()
		return results
	}
}

// joined returns, for each index that any of the given parts has a path at, one path that holds what the parts' paths
// at that index do, one part after another. It is the first of those paths with the rest added to it.
func joined(parts [][]*unison.Path) []*unison.Path {
	var whole []*unison.Path
	for _, part := range parts {
		for i, path := range part {
			if path == nil {
				continue
			}
			for len(whole) <= i {
				whole = append(whole, nil)
			}
			if whole[i] == nil {
				whole[i] = path
			} else {
				whole[i].Path(path, false)
			}
		}
	}
	return whole
}

// drawn starts each of the given jobs on a goroutine of its own, as apart does, and returns a function that waits for
// what joined makes of the paths that they return. That is made while the base layer is drawn, and not by the
// goroutine that draws the overlays.
func drawn(jobs []func() []*unison.Path) func() []*unison.Path {
	lines := apart(jobs)
	var whole []*unison.Path
	done := make(chan struct{})
	go func() {
		defer close(done)
		whole = joined(lines())
	}()
	return func() []*unison.Path {
		<-done
		return whole
	}
}

// filled reports whether the canvas draws a line with a paint by filling the outline of its stroke. It draws a line
// that is no wider than a pixel as a hairline, which has no outline.
func filled(paint *unison.Paint) bool {
	return paint.StrokeWidth() > 1
}

// inkable returns what ink draws a path from with a paint that strokes it, in a picture of a view: the outline that
// the canvas would fill, if it would fill one, and otherwise the path. An outline can be worked out on any
// goroutine, where the canvas works it out on the one that draws, and filling it gives the same picture to the last
// bit.
func inkable(view *View, path *unison.Path, paint *unison.Paint) *unison.Path {
	if !filled(paint) {
		return path
	}
	// The canvas has a path effect leave out what lies beyond its clip, which is the image and a pixel around it.
	cull := geom.NewRect(-1, -1, float32(view.Width)+2, float32(view.Height)+2)
	outline, _ := paint.FillPathWithCull(path, &cull, 1)
	return outline
}

// ink draws what inkable returned for a path, or for several that have since been joined, with the paint that it was
// given.
func ink(canvas *unison.Canvas, path *unison.Path, paint *unison.Paint) {
	if filled(paint) {
		fill := unison.NewPaint()
		fill.SetColor(paint.Color())
		paint = fill
	}
	canvas.DrawPath(path, paint)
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
	// mixed is the view's projection if that is between the equirectangular and Lambert's, which has where a point
	// falls from its chart, or failing that by steps, and within is then how near to there the point's spot is to be,
	// in radians. The steps are fewer from where a point near it falls: landed is true once steps have found a point,
	// and last is where the last such fell.
	mixed  *Mixed
	last   landing
	within float64
	landed bool
	// seen is what sight last returned, for the reach that is seenReach, once sighted is true.
	seen      sphere.Cap
	seenReach float32
	sighted   bool
}

func newSpotter(view *View) spotter {
	halfWidth, halfHeight := view.Projection.Extent()
	s := spotter{view: view, halfWidth: halfWidth, halfHeight: halfHeight}
	if mixed, ok := view.Projection.(*Mixed); ok && mixed.share > 0 && mixed.share < 1 {
		s.mixed = mixed
		s.within = max(spotWithin/view.Scale, mixedNear)
	}
	return s
}

// between returns the spot of the point of the sphere midway between two others.
func (s *spotter) between(a, b spot) spot {
	return s.spot(a.p.Add(b.p).Normalize())
}

func (s *spotter) spot(p sphere.Vec3) spot {
	var x, y float64
	var ok bool
	if s.mixed == nil {
		x, y, ok = s.view.Projection.Forward(p)
	} else {
		var known bool
		if x, y, ok, known = s.mixed.charted(p, float32(s.within)); !known {
			x, y, ok = s.steps(p)
		}
	}
	if !ok {
		return spot{p: p}
	}
	px, py := s.view.Pixel(x, y)
	return spot{p: p, x: x, y: y, at: geom.NewPoint(float32(px), float32(py)), shown: true}
}

// steps returns where a point falls on the plane of a projection between the equirectangular and Lambert's, found by
// steps: from where the last point so found fell, if that is near.
func (s *spotter) steps(p sphere.Vec3) (x, y float64, ok bool) {
	var to landing
	if apart := p.Sub(s.last.at); s.landed && apart.Dot(apart) < spotNear*spotNear {
		to, ok = s.mixed.forwardNear(p, &s.last, s.within)
	} else {
		to, ok = s.mixed.forward(p)
	}
	if ok {
		s.last, s.landed = to, true
	}
	return to.x, to.y, ok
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
	stretched := false
	switch projection := s.view.Projection.(type) {
	case *Lambert:
		stretched = true
	case *Mixed:
		if projection.share > 0 && projection.share < 1 {
			// Between the equirectangular and Lambert's, a map has no such limit near a pole.
			return true
		}
		stretched = projection.share == 1
	}
	if stretched {
		// Lambert's map is stretched by at most one over the cosine of half the angle from its center. That cosine
		// falls by no more than half the angle moved.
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
// leaves out what the projection cannot show and what crosses a seam in it. A pen that is drawing a line is to be
// lifted before its path is used or changed.
type pen struct {
	spots *spotter
	path  *unison.Path
	// at returns the point of the unit sphere at a position along the line that stretch follows.
	at func(along float64) sphere.Vec3
	// inReach reports whether a stretch of the line of the given length, one end of which is at a spot that is shown,
	// may come into the image. The stretches that cannot are left out. If nil, none are.
	inReach func(from spot, length float64) bool
	// thin leaves out the points that the line can do without, if it has any slack. A line without is drawn through
	// every point that it is given.
	thin thinner
	// drawing is whether the line ends where the last stretch did.
	drawing bool
}

// lift ends the line that the pen is drawing, if it is drawing one.
func (p *pen) lift() {
	if to, ok := p.thin.rest(); ok {
		p.path.LineTo(to)
	}
	p.drawing = false
}

// moveTo starts a line at a point.
func (p *pen) moveTo(at geom.Point) {
	p.lift()
	p.path.MoveTo(at)
	p.thin.start(at)
	p.drawing = true
}

// lineTo carries the line straight on to a point.
func (p *pen) lineTo(to geom.Point) {
	if p.thin.slack == 0 {
		p.path.LineTo(to)
	} else if through, ok := p.thin.next(to); ok {
		p.path.LineTo(through)
	}
}

// quadTo carries the line on to a point along a curve.
func (p *pen) quadTo(control, to geom.Point) {
	if from, ok := p.thin.rest(); ok {
		p.path.LineTo(from)
	}
	p.path.QuadTo(control, to)
	p.thin.start(to)
}

// stretch adds the part of the line between two positions along it, shown at the spots a and b, halving it no more than
// the given number of times. A stretch that starts where the last one ended carries its line on.
func (p *pen) stretch(start, end float64, a, b spot, halvings int) {
	shown := a
	if !a.shown {
		shown = b
	}
	if !shown.shown || p.inReach != nil && !p.inReach(shown, end-start) {
		p.lift()
		return
	}
	middle := (start + end) / 2
	half := p.spots.spot(p.at(middle))
	if p.spots.joined(a, b) && half.shown &&
		math.Hypot(half.x-(a.x+b.x)/2, half.y-(a.y+b.y)/2)*p.spots.view.Scale <= lineFlatness {
		if !p.drawing {
			p.moveTo(a.at)
		}
		p.lineTo(b.at)
		return
	}
	if halvings == 0 {
		p.lift()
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
// one on the map once the two are as good as the same, or straight if the pen has the slack for that. A curve that
// starts where the last line ended carries that line on.
func (p *pen) bend(a, b, c spot, halvings int) {
	if !a.shown && !b.shown && !c.shown {
		p.lift()
		return
	}
	before := p.spots.between(a, b)
	after := p.spots.between(b, c)
	half := p.spots.between(before, after)
	if p.spots.joined(a, b) && p.spots.joined(b, c) && half.shown &&
		math.Hypot(half.x-(a.x+2*b.x+c.x)/4, half.y-(a.y+2*b.y+c.y)/4)*p.spots.view.Scale <= lineFlatness {
		if !p.drawing {
			p.moveTo(a.at)
		}
		// The curve is no further from the straight line between its ends than half of what b is from the middle of
		// that line.
		x, y := 2*b.at.X-a.at.X-c.at.X, 2*b.at.Y-a.at.Y-c.at.Y
		if x*x+y*y <= 16*p.thin.slack*p.thin.slack {
			p.lineTo(c.at)
		} else {
			p.quadTo(b.at, c.at)
		}
		return
	}
	if halvings == 0 {
		p.lift()
		return
	}
	p.bend(a, before, half, halvings-1)
	p.bend(half, after, c, halvings-1)
}

// outside reports whether a line or a curve between three spots, two of which may be the same, is sure to miss the
// image, given how far from its middle what is drawn of it may reach, in pixels. It may bulge beyond the spots, but by
// less than they are apart.
func (s *spotter) outside(a, b, c spot, reach float32) bool {
	if !a.shown || !b.shown || !c.shown {
		return false
	}
	left, right := min(a.at.X, b.at.X, c.at.X), max(a.at.X, b.at.X, c.at.X)
	top, bottom := min(a.at.Y, b.at.Y, c.at.Y), max(a.at.Y, b.at.Y, c.at.Y)
	reach += max(right-left, bottom-top)
	return right < -reach || bottom < -reach || left > float32(s.view.Width)+reach || top > float32(s.view.Height)+reach
}

// beside reports whether two spots are shown no further apart than a line may stray from where it belongs.
func (s *spotter) beside(a, b spot) bool {
	return a.shown && b.shown && math.Hypot(float64(a.at.X-b.at.X), float64(a.at.Y-b.at.Y)) <= lineFlatness
}

// chain is a run of the steps of a line that follow one another, each of which crosses one triangle of a mesh. Step i
// runs from points[i] to points[i+1], which are points of the unit sphere, across the triangle tris[i]. caps holds what
// capsOf gives for the points.
type chain struct {
	points []sphere.Vec3
	tris   []int32
	caps   []sphere.Cap
}

// traceContour returns the line along which a layer's value, interpolated between cells, crosses a level, as the
// chains that its steps make up. The line crosses a triangle straight from one of its sides to another.
func traceContour(mesh *sphere.Mesh, layer []float64, level float64) []chain {
	// step is the part of the line in one triangle, with the edge of the mesh that each of its ends is on.
	type step struct {
		ends  [2]sphere.Vec3
		edges [2][2]int32
		tri   int32
	}
	var steps []step
	for i, tri := range mesh.Tris {
		var one step
		count := 0
		for k, from := range tri {
			to := tri[(k+1)%3]
			a := layer[from] - level
			b := layer[to] - level
			if (a < 0) == (b < 0) {
				continue
			}
			p := mesh.Pos[from]
			one.ends[count] = p.Add(mesh.Pos[to].Sub(p).Scale(a / (a - b))).Normalize()
			one.edges[count] = [2]int32{min(from, to), max(from, to)}
			count++
		}
		if count == 2 {
			one.tri = int32(i)
			steps = append(steps, one)
		}
	}
	// No more than two steps end on an edge, one in each of the triangles beside it.
	onEdge := make(map[[2]int32][2]int32, len(steps))
	for i := range steps {
		for _, edge := range steps[i].edges {
			pair, found := onEdge[edge]
			if found {
				pair[1] = int32(i)
			} else {
				pair = [2]int32{int32(i), -1}
			}
			onEdge[edge] = pair
		}
	}
	// other returns the step that ends on an edge where the given one does, or -1 if there is none.
	other := func(i int32, edge [2]int32) int32 {
		pair := onEdge[edge]
		if pair[0] == i {
			return pair[1]
		}
		return pair[0]
	}
	used := make([]bool, len(steps))
	var chains []chain
	// follow adds the chain that starts with a step and leaves it by one of its ends.
	follow := func(i int32, end int) {
		one := chain{points: []sphere.Vec3{steps[i].ends[1-end]}}
		for {
			used[i] = true
			one.points = append(one.points, steps[i].ends[end])
			one.tris = append(one.tris, steps[i].tri)
			edge := steps[i].edges[end]
			if i = other(i, edge); i < 0 || used[i] {
				break
			}
			// The next step is left by the end that it was not reached by.
			end = 0
			if steps[i].edges[0] == edge {
				end = 1
			}
		}
		one.caps = capsOf(len(one.points), func(k int) sphere.Vec3 { return one.points[k] })
		chains = append(chains, one)
	}
	// The chains with an end, which are those that run off the rim of the mesh, are followed from it. What is left goes
	// around and meets itself.
	for _, loops := range []bool{false, true} {
		for i := range steps {
			at := int32(i)
			switch {
			case used[i]:
			case loops || other(at, steps[i].edges[0]) < 0:
				follow(at, 1)
			case other(at, steps[i].edges[1]) < 0:
				follow(at, 0)
			}
		}
	}
	return chains
}

// chains adds to a path the steps of the chains that cross the triangles that drawn reports, other than those that
// are sure to miss the image, given how far from its middle what is drawn of a line may reach, in pixels. The steps
// that follow one another are drawn as one line, which leaves out a point that is beside the one before.
func (s *spotter) chains(path *unison.Path, chains []chain, drawn func(tri int32) bool, reach float32) {
	line := pen{spots: s, path: path, thin: thinner{slack: lineSlack}}
	sight := s.sight(reach)
	for i := range chains {
		one := &chains[i]
		line.lift()
		// from is where the line has got to or, when it is to start again, where the next step starts.
		var from spot
		known := false
		for k := 0; k < len(one.tris); k++ {
			if k%capRun == 0 && misses(&one.caps[k/capRun], &sight) {
				line.lift()
				known = false
				k += capRun - 1
				continue
			}
			tri := one.tris[k]
			if !drawn(tri) {
				line.lift()
				known = false
				continue
			}
			if !known {
				from = s.spot(one.points[k])
				known = true
			}
			to := s.spot(one.points[k+1])
			switch {
			case s.outside(from, to, to, reach):
				line.lift()
				from = to
			case line.drawing && k+1 < len(one.tris) && s.beside(from, to):
				// The line goes on from where it has got to.
			default:
				line.straight(from, to)
				from = to
			}
		}
	}
	line.lift()
}

// startCoastline starts working out the outlines of the seas and the lakes, along the same lines that the base layer
// changes from land to water, and returns a function that draws them. Each part of the world is outlined from the map
// that has it there.
func startCoastline(s *Scene, view *View) func(canvas *unison.Canvas) {
	width := max(math.Sqrt(view.Scale/referenceScale), 0.75)
	reach := float32(width/2 + 1)
	jobs := make([]func() []*unison.Path, len(s.maps))
	for i, m := range s.maps {
		jobs[i] = func() []*unison.Path {
			spots := newSpotter(view)
			path := unison.NewPath()
			spots.chains(path, coast(m), s.showsTriangle(i), reach)
			return []*unison.Path{inkable(view, path, strokePaint(coastColor, width))}
		}
	}
	lines := drawn(jobs)
	return func(canvas *unison.Canvas) {
		ink(canvas, lines()[0], strokePaint(coastColor, width))
	}
}

// startRivers starts working out the rivers, and returns a function that draws them: each as a curve through the cells
// it crosses, wider the more water it carries there. Rivers too small to see at the view's scale are left out, as is
// what is sure to miss the image. Each part of the world has the rivers of the map that has it there, among those
// whose rivers have been worked out. Where a river is drawn from a continent's map, it takes the way that an overview
// has for it from each cell of a region that the scene has an overview of. That is the way that the map of any region
// has it take from there, so the river is the same whichever of them draws a step of it.
func startRivers(s *Scene, view *View) func(canvas *unison.Canvas) {
	worked := func(m *gen.Map) bool { return m.Flow != nil }
	var jobs []func() []*unison.Path
	for i, m := range s.maps {
		if worked(m) {
			jobs = append(jobs, func() []*unison.Path {
				// Among maps with the same parent, a step is drawn from the one that draws the cell it leaves, which is
				// the one the curve bends around.
				shows := s.showsStep(i, worked)
				paths := riverPaths(view, m, func(river, step int) bool {
					cells := m.Rivers[river].Cells
					return !shows(cells[step], cells[step+1])
				}, s.fars[i])
				for step, path := range paths {
					if path != nil {
						paths[step] = inkable(view, path, strokePaint(riverColor, float64(step)*riverWidthStep))
					}
				}
				return paths
			})
		}
	}
	lines := drawn(jobs)
	return func(canvas *unison.Canvas) {
		for step, path := range lines() {
			if path != nil {
				ink(canvas, path, strokePaint(riverColor, float64(step)*riverWidthStep))
			}
		}
	}
}

// riverPaths returns the rivers of a map as a view shows them, leaving out each step from one cell to the next that
// skip reports, given the river's index and that of the cell that the step leaves among the river's own. Stretches of
// about the same width share a path, which is at the index of that width in steps of riverWidthStep. A river that
// overviews, which may be nil, has a way for passes through the points of that way.
func riverPaths(view *View, m *gen.Map, skip func(river, step int) bool, overviews *far) []*unison.Path {
	spots := newSpotter(view)
	zoom := math.Sqrt(view.Scale / referenceScale)
	var paths []*unison.Path
	line := pen{spots: &spots, thin: thinner{slack: lineSlack}}
	// A step that carries less than this is too narrow to draw.
	least := riverWidthFlow * math.Pow(thinnestRiver/(riverWidth*zoom), 1/riverWidthPower)
	pos := m.Mesh.Pos
	// No river of the map is drawn wider than its widest, so what is drawn of one reaches no further from its middle
	// than this.
	far := float32(riverWidth*zoom*math.Pow(mostFlow(m)/riverWidthFlow, riverWidthPower)/2 + 1)
	sight := spots.sight(far)
	caps := riverCaps(m)
	for i := range m.Rivers {
		river := &m.Rivers[i]
		if river.Flow < least {
			// The rivers are in order of size, so the rest are smaller still.
			break
		}
		cells := river.Cells
		// The river passes through its cells, or through the points that the overviews have for it, each of which
		// follows the cell at the index that steps holds for it.
		runs := caps[i]
		var points []sphere.Vec3
		var steps []int32
		if overviews != nil {
			if way := overviews.river(i); way != nil {
				runs, points, steps = way.caps, way.points, way.steps
			}
		}
		at := func(k int) sphere.Vec3 {
			if points != nil {
				return points[k]
			}
			return pos[cells[k]]
		}
		last := len(cells) - 1
		if points != nil {
			last = len(points) - 1
		}
		line.lift()
		// back, from and to are the spots of the cell before a step and of those at its ends, before is that of the
		// middle of the step before it, and end is where the line has got to.
		var back, from, to, before, end spot
		held := -2    // The step that back, from and to were last worked out for
		middled := -2 // The step that before was last worked out for
		for k := 0; k < last; k++ {
			if k%capRun == 0 && misses(&runs[k/capRun], &sight) {
				line.lift()
				k += capRun - 1
				continue
			}
			left := k
			if steps != nil {
				left = int(steps[k])
			}
			if m.Flow[cells[left]] < least || skip(i, left) {
				line.lift()
				continue
			}
			if held == k-1 {
				back, from = from, to
			} else {
				from = spots.spot(at(k))
				back = from
				if k > 0 {
					back = spots.spot(at(k - 1))
				}
			}
			held = k
			to = spots.spot(at(k + 1))
			// What is drawn for a step lies between the cells at its ends and the one before them.
			if spots.outside(back, from, to, far) {
				line.lift()
				continue
			}
			width := riverWidth * zoom * math.Pow(m.Flow[cells[left]]/riverWidthFlow, riverWidthPower)
			step := int(width/riverWidthStep + 0.5)
			for len(paths) <= step {
				paths = append(paths, nil)
			}
			if paths[step] == nil {
				paths[step] = unison.NewPath()
			}
			// The steps that follow one another at about the same width are drawn as one line.
			if line.path != paths[step] {
				line.lift()
				line.path = paths[step]
			}
			// The curve runs from the middle of one step between cells to the middle of the next, bending around the
			// cell between them. The first and last steps are straight from and to the ends.
			if k > 0 && middled != k {
				before = spots.between(back, from)
			}
			middle := spots.between(from, to)
			start := before
			if line.drawing {
				start = end
			}
			switch {
			case k == 0:
				line.straight(from, middle)
				end = middle
			case line.drawing && k+1 != last && spots.beside(start, from) && spots.beside(start, middle):
				// A curve that would end beside where the line has got to is left out.
			default:
				line.bend(start, from, middle, lineHalvings)
				end = middle
			}
			if k+1 == last {
				line.straight(middle, to)
			}
			before, middled = middle, k+1
		}
	}
	line.lift()
	return paths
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
	// The lines of the overlays are worked out while the base layer is.
	overlays := startOverlays(s, view, which)
	base, err := unison.NewImageFromPixels(view.Width, view.Height, Raster(s, look, view).Pix, geom.NewPoint(1, 1))
	_, globe := view.Projection.(*Orthographic)
	if err != nil || which == 0 && !globe {
		return base, err
	}
	return unison.NewImageFromDrawing(view.Width, view.Height, 72, func(canvas *unison.Canvas) {
		canvas.DrawImage(base, geom.Point{}, nil, nil)
		overlays(canvas)
		if globe {
			x, y := view.Pixel(0, 0)
			canvas.DrawCircle(geom.NewPoint(float32(x), float32(y)), float32(view.Scale), strokePaint(coastColor, 1.5))
		}
	})
}
