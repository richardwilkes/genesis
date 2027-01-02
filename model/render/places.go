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
	"cmp"
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/strokecap"
)

// These sizes are in points, which are pixels on a display of ordinary density, and are for a map at placeScale or
// less. They grow with the square root of the scale beyond that, as the widths of the other lines do, until they are
// placeGrowth times as large. Names and the marks of cities grow half as fast.
const (
	placeScale  = 2.25 * referenceScale
	placeGrowth = 2.5
	// A border is a line borderWidth wide, in dashes borderDash long with gaps of borderGap between them.
	borderWidth = 1.4
	borderDash  = 5
	borderGap   = 3
	// borderPasses is how many times each point of a border is moved toward the two beside it, and roadPasses how
	// many times each point of a road is.
	borderPasses = 4
	roadPasses   = 2
	// A highway is a line roadHighway wide, a road one roadRoad wide and a track one roadTrack wide.
	roadHighway = 1.7
	roadRoad    = 1.2
	roadTrack   = 0.7
	// cityRadius is the radius of the mark of a city of fewer than cityLarger people. The mark of one with that many
	// is cityRadiusStep larger, and so again for each cityGrowth times as many, as far as cityRadiusLimit.
	cityRadius      = 2.2
	cityRadiusStep  = 1.1
	cityRadiusLimit = 5.5
	cityLarger      = 50000
	cityGrowth      = 4
	// cityOutline is the width of the line around a city's mark, and citySpace the least space between two marks. A
	// city whose mark would come nearer than that to the mark of a larger one is left out.
	cityOutline = 1.1
	citySpace   = 2
	// townRadius and villageRadius are the radii of the marks of a town and of a village, and villageOutline the
	// width of the line around a village's.
	townRadius     = 1.8
	villageRadius  = 1.2
	villageOutline = 0.8
	// labelSize is the size of the letters of a name, labelHalo the width of the pale edge that sets them off from the
	// map, and labelGap the space between a mark and its name.
	labelSize = 9
	labelHalo = 2.4
	labelGap  = 2
	// claimStep is the side of the squares of an image that the marks and the names are kept by, in points.
	claimStep = 32
	// villageLabel is the size of the letters of the name of a village.
	villageLabel = 7.5
)

var (
	borderColor = unison.ARGB(0.85, 118, 44, 168)
	roadColor   = unison.RGB(104, 58, 30)
	cityColor   = unison.RGB(30, 26, 26)
	cityFill    = unison.RGB(250, 246, 236)
	labelColor  = unison.RGB(26, 24, 24)
	haloColor   = unison.ARGB(0.75, 255, 252, 244)
)

// placeSize returns how large to draw what marks the places of a map, as a multiple of the sizes given in points: the
// first for lines and the second for names and marks.
func placeSize(view *View) (lines, marks float32) {
	density := view.density()
	grown := min(max(math.Sqrt(view.Scale/(density*placeScale)), 1), placeGrowth)
	return float32(density * grown), float32(density * math.Sqrt(grown))
}

// startRegions starts working out the borders between the regions of each continent that a scene has the map of, and
// the border between the continent and the land of another that lies against it, and returns a function that draws
// them as dashed lines.
func startRegions(s *Scene, view *View) func(canvas *unison.Canvas) {
	size, _ := placeSize(view)
	// dashed returns the paint that draws the borders.
	dashed := func() *unison.Paint {
		paint := strokePaint(borderColor, borderWidth*float64(size))
		// A dash that is still being drawn where its line ends stops there. Rounded ends would reach past it.
		paint.SetStrokeCap(strokecap.Butt)
		paint.SetPathEffect(unison.NewDashPathEffect([]float32{borderDash * size, borderGap * size}, 0))
		return paint
	}
	continents := s.continents()
	jobs := make([]func() []*unison.Path, 0, len(continents))
	for _, i := range continents {
		m := s.maps[i]
		jobs = append(jobs, func() []*unison.Path {
			spots := newSpotter(view)
			image := geom.NewRect(0, 0, float32(view.Width), float32(view.Height))
			path := unison.NewPath()
			one := unison.NewPath()
			for _, border := range regionBorders(m) {
				one.Reset()
				// A dash falls where it does by how long the line is up to it, so the whole of the line is traced.
				spots.trace(one, border, -1)
				// Dashes take as long to make out of sight as in it, so a line that does not come into the image is
				// left out.
				if one.Bounds().Inset(geom.NewUniformInsets(-borderWidth * size)).Intersects(image) {
					path.Path(one, false)
				}
			}
			return []*unison.Path{inkable(view, path, dashed())}
		})
	}
	lines := drawn(jobs)
	return func(canvas *unison.Canvas) {
		for _, path := range lines() {
			ink(canvas, path, dashed())
		}
	}
}

// traceBorders returns the lines along which the regions of a continent's map meet, each as the points of the unit
// sphere it passes through. A line runs between the cells of the land that are in different regions, from the middle
// of one edge that joins two such cells to the middle of the next, and ends where three regions meet or at the coast.
// Its turns are then evened out.
func traceBorders(m *gen.Map) [][]sphere.Vec3 {
	mesh := m.Mesh
	// A node is a point that lines pass through or end at. No more than three other nodes are joined to it.
	type node struct {
		at     sphere.Vec3
		joined [3]int32
		count  int
		used   [3]bool
	}
	var nodes []node
	onEdge := make(map[[2]int32]int32)
	join := func(a, b int32) {
		nodes[a].joined[nodes[a].count] = b
		nodes[a].count++
		nodes[b].joined[nodes[b].count] = a
		nodes[b].count++
	}
	for _, tri := range mesh.Tris {
		var crossed [3]int32
		count := 0
		for k, from := range tri {
			to := tri[(k+1)%3]
			if m.Region[from] == m.Region[to] || m.Elevation[from] < 0 || m.Elevation[to] < 0 {
				continue
			}
			edge := [2]int32{min(from, to), max(from, to)}
			at, found := onEdge[edge]
			if !found {
				at = int32(len(nodes))
				onEdge[edge] = at
				nodes = append(nodes, node{at: mesh.Pos[from].Add(mesh.Pos[to]).Normalize()})
			}
			crossed[count] = at
			count++
		}
		switch count {
		case 0:
		case 2:
			join(crossed[0], crossed[1])
		default:
			// Three regions meet in the triangle, or two do at the coast.
			middle := int32(len(nodes))
			nodes = append(nodes, node{at: mesh.Pos[tri[0]].Add(mesh.Pos[tri[1]]).Add(mesh.Pos[tri[2]]).Normalize()})
			for _, at := range crossed[:count] {
				join(at, middle)
			}
		}
	}

	var lines [][]sphere.Vec3
	// follow adds the line that leaves a node by one of the ways out of it, as far as the next node that is not just a
	// point along the way.
	follow := func(from int32, way int) {
		line := []sphere.Vec3{nodes[from].at}
		for {
			nodes[from].used[way] = true
			to := nodes[from].joined[way]
			line = append(line, nodes[to].at)
			// Leave the next node by the way that does not lead back.
			back := 0
			for nodes[to].joined[back] != from || nodes[to].used[back] {
				back++
			}
			nodes[to].used[back] = true
			if nodes[to].count != 2 || nodes[to].used[1-back] {
				break
			}
			from, way = to, 1-back
		}
		lines = append(lines, soften(line, borderPasses))
	}
	for _, loops := range []bool{false, true} {
		// Once every line with an end has been followed, what is left goes around and meets itself.
		for i := range nodes {
			if nodes[i].count == 2 && !loops {
				continue
			}
			for way := range nodes[i].count {
				if !nodes[i].used[way] {
					follow(int32(i), way)
				}
			}
		}
	}
	return lines
}

// soften returns a line with the turns it makes from one cell to the next evened out, by moving each of its points
// toward the two beside it the given number of times. The ends of a line stay where they are, so that the lines that
// meet there still do, unless it is a loop.
func soften(line []sphere.Vec3, passes int) []sphere.Vec3 {
	last := len(line) - 1
	loop := line[0] == line[last]
	next := make([]sphere.Vec3, len(line))
	for range passes {
		next[0], next[last] = line[0], line[last]
		if loop && last > 2 {
			next[0] = line[last-1].Add(line[0].Scale(2)).Add(line[1]).Normalize()
			next[last] = next[0]
		}
		for i := 1; i < last; i++ {
			next[i] = line[i-1].Add(line[i].Scale(2)).Add(line[i+1]).Normalize()
		}
		line, next = next, line
	}
	return line
}

// trace adds a line through the given points of the unit sphere to a path, as far as the view shows it. The line bends
// around each point on its way from the middle of one step to the middle of the next, which rounds off the corners
// that following the cells of a mesh gives it. Nothing is added for fewer than two points, as for a road between two
// places in the same cell. Unless reach is negative, it is how far from its middle what is drawn of the line may
// reach, in pixels: what is then sure to miss the image is left out, as is a point that is beside the one before or
// that the line can do without.
func (s *spotter) trace(path *unison.Path, points []sphere.Vec3, reach float32) {
	if len(points) < 2 {
		return
	}
	line := pen{spots: s, path: path}
	if reach >= 0 {
		line.thin.slack = lineSlack
	}
	// back and previous are the spots of the last two points that the line makes for, and start is that of the middle
	// between them, once known is true.
	previous := s.spot(points[0])
	back, start := previous, previous
	known := true
	first := true
	last := len(points) - 1
	for i := 1; i <= last; i++ {
		next := s.spot(points[i])
		if reach >= 0 && i != last && s.beside(previous, next) {
			continue
		}
		// What is drawn on the way to a point lies between it and the two before it.
		if reach >= 0 && s.outside(back, previous, next, reach) {
			line.lift()
			known = false
		} else {
			if !known {
				start = s.between(back, previous)
			}
			middle := s.between(previous, next)
			if first {
				line.straight(previous, middle)
			} else {
				line.bend(start, previous, middle, lineHalvings)
			}
			start, known = middle, true
		}
		back, previous = previous, next
		first = false
	}
	if reach < 0 || !s.outside(back, previous, previous, reach) {
		if !known {
			start = s.between(back, previous)
		}
		line.straight(start, previous)
	}
	line.lift()
}

// startRoads starts working out a scene's roads, and returns a function that draws them, the wider the more of a road
// each is, with the lesser ones beneath. Each part of the world has the roads of the finest map that covers it, among
// those that have any: a region's own, and beyond them the highways of the rest of its continent. Where the maps of
// several regions lie side by side, each has all of the roads between its own places, and of a highway what kept
// gives it. A highway takes the way that an overview has for it from each cell of a region that the scene has an
// overview of. The kinds of road that Marked leaves out of the view are not drawn.
func startRoads(s *Scene, view *View) func(canvas *unison.Canvas) {
	size, _ := placeSize(view)
	// What is drawn of a road reaches no further from its middle than this.
	reach := float32(roadHighway*float64(size)/2 + 1)
	_, least := Marked(s, view)
	widths := [...]float64{
		road.Track:   roadTrack * float64(size),
		road.Road:    roadRoad * float64(size),
		road.Highway: roadHighway * float64(size),
	}
	var jobs []func() []*unison.Path
	for i, m := range s.maps {
		if hasRoads(m) {
			jobs = append(jobs, func() []*unison.Path {
				paths := s.roadPaths(i, view, reach, least)
				for kind, path := range paths {
					if path != nil {
						paths[kind] = inkable(view, path, strokePaint(roadColor, widths[kind]))
					}
				}
				return paths
			})
		}
	}
	lines := drawn(jobs)
	return func(canvas *unison.Canvas) {
		paths := lines()
		for kind, width := range widths {
			if kind < len(paths) && paths[kind] != nil {
				ink(canvas, paths[kind], strokePaint(roadColor, width))
			}
		}
	}
}

func hasRoads(m *gen.Map) bool {
	return len(m.Roads) != 0
}

// roadPaths returns the roads of one of a scene's maps as a view shows them, those of each kind in the path at its
// index, given how far from its middle what is drawn of a road may reach, in pixels, and the least kind of road to
// draw.
func (s *Scene) roadPaths(i int, view *View, reach float32, least road.Kind) []*unison.Path {
	m := s.maps[i]
	lines := newRoadTracer(view, reach)
	several := s.several(i)
	hidden := s.hides(i, hasRoads)
	own := s.fars[i]
	above := s.farAbove(i)
	// highways holds the cells of each highway of the map above that a stretch has been drawn of, in the order of
	// their indexes.
	highways := make(map[int32][]int32)
	var points []sphere.Vec3
	for k := range m.Roads {
		one := &m.Roads[k]
		switch {
		case one.Kind < least:
		case own != nil:
			// A way that an overview has is drawn as it is, and what lies between two of them a stretch at a time, as
			// below. What leaves a cell of a region that has an overview is drawn whatever other map has the cell.
			points = points[:0]
			cells := one.Cells
			for at := 0; at+1 < len(cells); at++ {
				owned := own.owns(cells[at])
				var way *gen.Stretch
				if owned {
					way = own.stretch(k, at)
				}
				if way != nil || (!owned && hidden != nil && hidden(cells[at], cells[at+1], sphere.NoVertex)) {
					lines.part(one.Kind, points)
					points = points[:0]
					if way != nil {
						lines.trace(one.Kind, way.Points)
						at = int(way.To) - 1
					}
					continue
				}
				if len(points) == 0 {
					points = append(points, m.Mesh.Pos[cells[at]])
				}
				points = append(points, m.Mesh.Pos[cells[at+1]])
			}
			lines.part(one.Kind, points)
		case (several || above != nil) && one.Parent != gen.None:
			highway, found := highways[one.Parent]
			if !found {
				highway = slices.Sorted(slices.Values(m.Parent.Roads[one.Parent].Cells))
				highways[one.Parent] = highway
			}
			for _, part := range s.kept(i, one, highway) {
				if len(part) == len(one.Cells) {
					lines.whole(m, k)
				} else {
					lines.part(one.Kind, part)
				}
			}
		case hidden == nil:
			lines.whole(m, k)
		default:
			// What is left of a road that a finer map covers a part of is drawn a stretch at a time. The ends of a
			// stretch stay where they are, which is where the finer map takes the road up.
			points = points[:0]
			for at, cell := range one.Cells {
				if at > 0 && hidden(one.Cells[at-1], cell, sphere.NoVertex) {
					lines.part(one.Kind, points)
					points = points[:0]
					continue
				}
				if len(points) == 0 && at > 0 {
					points = append(points, m.Mesh.Pos[one.Cells[at-1]])
				}
				points = append(points, m.Mesh.Pos[cell])
			}
			lines.part(one.Kind, points)
		}
	}
	return lines.paths
}

// roadTracer adds the lines of roads to the paths that it holds, one for each kind of road that it has a line of, at
// the index of that kind.
type roadTracer struct {
	paths []*unison.Path
	spots spotter
	sight sphere.Cap
	reach float32
}

func newRoadTracer(view *View, reach float32) *roadTracer {
	t := &roadTracer{paths: make([]*unison.Path, road.Highway+1), spots: newSpotter(view), reach: reach}
	t.sight = t.spots.sight(reach)
	return t
}

// whole adds the whole of a road of a map, unless the cap that holds its line is out of sight.
func (t *roadTracer) whole(m *gen.Map, i int) {
	if caps := roadCaps(m); !misses(&caps[i], &t.sight) {
		t.trace(m.Roads[i].Kind, roadLines(m)[i])
	}
}

// part adds a stretch of a road of the given kind that passes through the given points, if there are two or more.
func (t *roadTracer) part(kind road.Kind, points []sphere.Vec3) {
	if len(points) > 1 {
		t.trace(kind, soften(points, roadPasses))
	}
}

func (t *roadTracer) trace(kind road.Kind, line []sphere.Vec3) {
	if t.paths[kind] == nil {
		t.paths[kind] = unison.NewPath()
	}
	t.spots.trace(t.paths[kind], line, t.reach)
}

// kept returns the parts of a stretch of a highway on one of a scene's maps that are drawn from that map, each as the
// points of the unit sphere it passes through. The maps of regions that lie side by side each have a stretch of a
// highway that crosses them, and those go the same way only through the cells of the continent's that the highway
// runs through outside the regions of both or beside the border of either. So a stretch is drawn as far as the first
// such cell that another map is nearer to, where that map's stretch takes the highway up, and again from the next
// that this map is the nearest to. From one that no map has the whole of, it is drawn if this map is the nearest to
// the one after it. A cell of a region that the scene has an overview of is the overview's, which has the highway from
// there on. highway holds the cells of the continent's that the highway runs through, in the order of their indexes.
func (s *Scene) kept(i int, stretch *gen.Road, highway []int32) [][]sphere.Vec3 {
	mesh := s.maps[i].Mesh
	above := s.farAbove(i)
	several := s.several(i)
	// overviewed stands for an overview among the maps that keep a cell.
	const overviewed = -2
	// held returns whether a cell of the stretch is one of the continent's that the highway runs through, and the
	// map that keeps it if so.
	held := func(cell int32) (nearest int, ok bool) {
		if int(cell) >= len(mesh.Source) {
			return -1, false
		}
		if _, found := slices.BinarySearch(highway, mesh.Source[cell]); !found {
			return -1, false
		}
		switch {
		case above.owns(mesh.Source[cell]):
			return overviewed, true
		case several:
			return s.keeper(s.above[i], mesh.Source[cell]), true
		default:
			return i, true
		}
	}
	var parts [][]sphere.Vec3
	var part []sphere.Vec3
	by := i
	for k, cell := range stretch.Cells {
		switch {
		case k == 0:
		case by == i:
			if len(part) == 0 {
				part = append(part, mesh.Pos[stretch.Cells[k-1]])
			}
			part = append(part, mesh.Pos[cell])
		case len(part) != 0:
			parts = append(parts, part)
			part = nil
		}
		nearest, ok := held(cell)
		if ok && nearest == -1 {
			for _, next := range stretch.Cells[k+1:] {
				if nearest, ok = held(next); ok {
					break
				}
			}
		}
		if nearest != -1 {
			by = nearest
		}
	}
	if len(part) != 0 {
		parts = append(parts, part)
	}
	return parts
}

// Place is somewhere that people live, as the cities overlay shows it.
type Place struct {
	// Path is the path of the place's node.
	Path spec.Path
	// Name is the place's name.
	Name string
	// At is the point of the unit sphere that the place is at.
	At sphere.Vec3
	// People is how many people live there.
	People int
	// Kind says how large a place it is.
	Kind settlement.Kind
}

// Places returns the places that the cities overlay marks on a scene, the largest first: the cities of each continent
// that the scene has the map of, and the settlements of each region that it has the map of in place of those of the
// continent's cities that are in the region. A city of a region that the scene has an overview of is where the
// overview has it.
func Places(s *Scene) []Place {
	var places []Place
	for _, m := range s.maps {
		for i := range m.Settlements {
			one := &m.Settlements[i]
			places = append(places, Place{
				Path:   m.Path.Child(one.ID),
				Name:   one.Name,
				At:     m.Mesh.Pos[one.Cell],
				People: one.Population,
				Kind:   one.Kind,
			})
		}
	}
	for _, at := range s.continents() {
		continent := s.maps[at]
		// The cities of a region that has its own map drawn are among its settlements.
		var within []int
		for _, i := range s.below[at] {
			if m := s.maps[i]; len(m.Settlements) != 0 {
				within = append(within, slices.IndexFunc(continent.Regions, func(region gen.Region) bool {
					return region.ID == m.Path.ID()
				}))
			}
		}
		for i := range continent.Cities {
			if city := &continent.Cities[i]; !slices.Contains(within, int(city.Region)) {
				where, found := s.fars[at].site(i)
				if !found {
					where = continent.Mesh.Pos[city.Cell]
				}
				places = append(places, Place{
					Path:   continent.Path.Child(continent.Regions[city.Region].ID).Child(city.ID),
					Name:   city.Name,
					At:     where,
					People: city.Population,
					Kind:   settlement.City,
				})
			}
		}
	}
	slices.SortStableFunc(places, func(a, b Place) int { return cmp.Compare(b.People, a.People) })
	return places
}

// drawCities marks the places where people live, larger the more of them there are, and names them, the largest
// first. A place whose mark there is no room for is left out, as is a name that there is no room for, and so are the
// kinds of place that Marked leaves out of the view.
func drawCities(canvas *unison.Canvas, s *Scene, view *View) {
	places := Places(s)
	if len(places) == 0 {
		return
	}
	least, _ := Marked(s, view)
	_, size := placeSize(view)
	spots := newSpotter(view)
	fonts := [...]unison.Font{
		settlement.Village: unison.LabelFont.Face().Font(villageLabel * size),
		settlement.Town:    unison.LabelFont.Face().Font(labelSize * size),
		settlement.City:    unison.LabelFont.Face().Font(labelSize * size),
	}
	type mark struct {
		name   string
		at     geom.Point
		radius float32
		kind   settlement.Kind
	}
	var marks []mark
	// taken holds the parts of the image that a name may not cover: the marks, and then the names.
	taken := newClaims(view.Width, view.Height, claimStep*size)
	apart := spaced{taken: taken, space: citySpace * size}
	for i := range places {
		one := &places[i]
		if one.Kind < least {
			continue
		}
		at := spots.spot(one.At)
		if !at.shown || at.at.X < 0 || at.at.Y < 0 || at.at.X > float32(view.Width) || at.at.Y > float32(view.Height) {
			continue
		}
		var radius float32
		switch one.Kind {
		case settlement.Village:
			radius = villageRadius
		case settlement.Town:
			radius = townRadius
		default:
			radius = cityRadius
			for people := one.People; people >= cityLarger; people /= cityGrowth {
				radius += cityRadiusStep
			}
			radius = min(radius, cityRadiusLimit)
		}
		radius *= size
		if apart.add(at.at, radius) {
			marks = append(marks, mark{name: one.Name, at: at.at, radius: radius, kind: one.Kind})
		}
	}
	fill := unison.NewPaint()
	fill.SetColor(cityFill)
	outline := strokePaint(cityColor, cityOutline*float64(size))
	thin := strokePaint(cityColor, villageOutline*float64(size))
	for i := range marks {
		canvas.DrawCircle(marks[i].at, marks[i].radius, fill)
		if marks[i].kind == settlement.Village {
			canvas.DrawCircle(marks[i].at, marks[i].radius, thin)
		} else {
			canvas.DrawCircle(marks[i].at, marks[i].radius, outline)
		}
	}
	halo := strokePaint(haloColor, labelHalo*float64(size))
	ink := unison.NewPaint()
	ink.SetColor(labelColor)
	for i := range marks {
		one := &marks[i]
		if one.name == "" {
			continue
		}
		// A name goes to the right of its mark if there is room for it there, and failing that to the left of it,
		// above it or below it.
		font := fonts[one.kind]
		height := font.LineHeight()
		width := font.SimpleWidth(one.name)
		reach := one.radius + labelGap*size
		for _, corner := range []geom.Point{
			geom.NewPoint(one.at.X+reach, one.at.Y-height/2),
			geom.NewPoint(one.at.X-reach-width, one.at.Y-height/2),
			geom.NewPoint(one.at.X-width/2, one.at.Y-reach-height),
			geom.NewPoint(one.at.X-width/2, one.at.Y+reach),
		} {
			box := geom.NewRect(corner.X, corner.Y, width, height)
			if taken.take(box) {
				baseline := geom.NewPoint(corner.X, corner.Y+font.Baseline())
				canvas.DrawSimpleString(one.name, baseline, font, halo)
				canvas.DrawSimpleString(one.name, baseline, font, ink)
				break
			}
		}
	}
}

// claims holds rectangles of an image by the squares of it that each comes into, so that those near a rectangle can be
// gone through without the rest.
type claims struct {
	boxes []geom.Rect
	// cells holds the indexes of the rectangles that come into each square, a row of squares at a time. What lies off
	// the image counts as in the squares along the nearest edge of it.
	cells [][]int32
	cols  int
	rows  int
	step  float32
}

// newClaims returns claims on an image of the given size, in pixels, that go by squares with sides of the given
// number of pixels.
func newClaims(width, height int, step float32) *claims {
	c := &claims{cols: int(float32(width)/step) + 1, rows: int(float32(height)/step) + 1, step: step}
	c.cells = make([][]int32, c.cols*c.rows)
	return c
}

// span returns the first and the last column and row of the squares that a rectangle comes into.
func (c *claims) span(box geom.Rect) (left, right, top, bottom int) {
	at := func(v float32, count int) int { return int(min(max(v/c.step, 0), float32(count-1))) }
	return at(box.X, c.cols), at(box.Right(), c.cols), at(box.Y, c.rows), at(box.Bottom(), c.rows)
}

// add adds a rectangle, at the index after that of the one added before it.
func (c *claims) add(box geom.Rect) {
	i := int32(len(c.boxes))
	c.boxes = append(c.boxes, box)
	left, right, top, bottom := c.span(box)
	for row := top; row <= bottom; row++ {
		for col := left; col <= right; col++ {
			c.cells[row*c.cols+col] = append(c.cells[row*c.cols+col], i)
		}
	}
}

// any reports whether hit does for any of the rectangles that come into a square that box does, each given as its
// index. Every rectangle that intersects box is one of them.
func (c *claims) any(box geom.Rect, hit func(i int32) bool) bool {
	left, right, top, bottom := c.span(box)
	for row := top; row <= bottom; row++ {
		for col := left; col <= right; col++ {
			if slices.ContainsFunc(c.cells[row*c.cols+col], hit) {
				return true
			}
		}
	}
	return false
}

// take adds a rectangle and returns true, unless it intersects one that was added before it.
func (c *claims) take(box geom.Rect) bool {
	if c.any(box, func(i int32) bool { return box.Intersects(c.boxes[i]) }) {
		return false
	}
	c.add(box)
	return true
}

// spaced holds circles on an image that keep a space between them. The square around each is a claim on the image, at
// the index that the circle has, so no other claim may be made before the last of the circles is added.
type spaced struct {
	taken  *claims
	at     []geom.Point
	radius []float32
	space  float32
}

// add adds a circle and returns true, unless one that was added before it is nearer to it than the space.
func (s *spaced) add(at geom.Point, radius float32) bool {
	// The square around a circle that is too near comes within the space of the square around this one. The pixel more
	// is for rounding.
	reach := radius + s.space + 1
	if s.taken.any(geom.NewRect(at.X-reach, at.Y-reach, 2*reach, 2*reach), func(i int32) bool {
		apart := at.Sub(s.at[i])
		return math.Hypot(float64(apart.X), float64(apart.Y)) < float64(radius+s.radius[i]+s.space)
	}) {
		return false
	}
	s.at = append(s.at, at)
	s.radius = append(s.radius, radius)
	s.taken.add(geom.NewRect(at.X-radius, at.Y-radius, 2*radius, 2*radius))
	return true
}
