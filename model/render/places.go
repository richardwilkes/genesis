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
	"slices"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/patheffect"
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
	// borderPasses is how many times each point of a border is moved toward the two beside it.
	borderPasses = 4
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
	// labelSize is the size of the letters of a name, labelHalo the width of the pale edge that sets them off from the
	// map, and labelGap the space between a mark and its name.
	labelSize = 9
	labelHalo = 2.4
	labelGap  = 2
)

var (
	borderColor = unison.ARGB(0.85, 96, 22, 44)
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

// placed returns the nearest of a map and the maps above it that has what a continent's map does, or nil.
func placed(m *gen.Map) *gen.Map {
	for ; m != nil && m.Region == nil; m = m.Parent {
	}
	return m
}

// drawRegions draws the borders between a continent's regions as dashed lines, and the border between the continent
// and the land of another that lies against it.
func drawRegions(canvas *unison.Canvas, m *gen.Map, view *View) {
	if m = placed(m); m == nil {
		return
	}
	spots := newSpotter(view)
	path := unison.NewPath()
	var line []spot
	for _, border := range regionBorders(m) {
		line = line[:0]
		for _, p := range border {
			line = append(line, spots.spot(p))
		}
		// The line bends around each point on its way from the middle of one step to the middle of the next, which
		// rounds off the corners that following the edges of the cells gives it.
		last := len(line) - 1
		for k := range last {
			if !spots.joined(line[k], line[k+1]) {
				continue
			}
			middle := line[k].at.Add(line[k+1].at).Mul(0.5)
			switch {
			case k == 0:
				path.MoveTo(line[0].at)
				path.LineTo(middle)
			case spots.joined(line[k-1], line[k]):
				path.QuadTo(line[k].at, middle)
			default:
				path.MoveTo(line[k].at)
				path.LineTo(middle)
			}
			if k+1 == last {
				path.LineTo(line[last].at)
			}
		}
	}
	size, _ := placeSize(view)
	dash := unison.NewPath()
	dash.Rect(geom.NewRect(0, -borderWidth*size/2, borderDash*size, borderWidth*size))
	paint := unison.NewPaint()
	paint.SetStyle(paintstyle.Fill)
	paint.SetColor(borderColor)
	paint.SetPathEffect(unison.New1dPathPathEffect(dash, (borderDash+borderGap)*size, 0, patheffect.Rotate))
	canvas.DrawPath(path, paint)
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
		lines = append(lines, soften(line))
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

// soften returns a line with the turns it makes from one cell to the next evened out. The ends of a line stay where
// they are, so that the lines that meet there still do, unless it is a loop.
func soften(line []sphere.Vec3) []sphere.Vec3 {
	last := len(line) - 1
	loop := line[0] == line[last]
	next := make([]sphere.Vec3, len(line))
	for range borderPasses {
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

// drawCities marks a continent's cities, larger the more people they have, and names them, the largest first. A city
// whose mark there is no room for is left out, as is a name that there is no room for.
func drawCities(canvas *unison.Canvas, m *gen.Map, view *View) {
	if m = placed(m); m == nil || len(m.Cities) == 0 {
		return
	}
	_, size := placeSize(view)
	spots := newSpotter(view)
	font := unison.LabelFont.Face().Font(labelSize * size)
	height := font.LineHeight()
	type mark struct {
		name   string
		at     geom.Point
		radius float32
	}
	var marks []mark
	// taken holds the parts of the image that a name may not cover.
	var taken []geom.Rect
	for i := range m.Cities {
		city := &m.Cities[i]
		at := spots.spot(m.Mesh.Pos[city.Cell])
		if !at.shown || at.at.X < 0 || at.at.Y < 0 || at.at.X > float32(view.Width) || at.at.Y > float32(view.Height) {
			continue
		}
		radius := float32(cityRadius)
		for people := city.Population; people >= cityLarger; people /= cityGrowth {
			radius += cityRadiusStep
		}
		radius = min(radius, cityRadiusLimit) * size
		if slices.ContainsFunc(marks, func(other mark) bool {
			apart := at.at.Sub(other.at)
			return math.Hypot(float64(apart.X), float64(apart.Y)) < float64(radius+other.radius+citySpace*size)
		}) {
			continue
		}
		marks = append(marks, mark{name: city.Name, at: at.at, radius: radius})
		taken = append(taken, geom.NewRect(at.at.X-radius, at.at.Y-radius, 2*radius, 2*radius))
	}
	fill := unison.NewPaint()
	fill.SetColor(cityFill)
	outline := strokePaint(cityColor, cityOutline*float64(size))
	for i := range marks {
		canvas.DrawCircle(marks[i].at, marks[i].radius, fill)
		canvas.DrawCircle(marks[i].at, marks[i].radius, outline)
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
		width := font.SimpleWidth(one.name)
		reach := one.radius + labelGap*size
		for _, corner := range []geom.Point{
			geom.NewPoint(one.at.X+reach, one.at.Y-height/2),
			geom.NewPoint(one.at.X-reach-width, one.at.Y-height/2),
			geom.NewPoint(one.at.X-width/2, one.at.Y-reach-height),
			geom.NewPoint(one.at.X-width/2, one.at.Y+reach),
		} {
			box := geom.NewRect(corner.X, corner.Y, width, height)
			if !slices.ContainsFunc(taken, box.Intersects) {
				taken = append(taken, box)
				baseline := geom.NewPoint(corner.X, corner.Y+font.Baseline())
				canvas.DrawSimpleString(one.name, baseline, font, halo)
				canvas.DrawSimpleString(one.name, baseline, font, ink)
				break
			}
		}
	}
}
