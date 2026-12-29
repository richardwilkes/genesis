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
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
)

// A highlight is drawn in a color that no style uses, over a darker line that sets it off from whatever is under it.
// The sizes are in points.
const (
	highlightWidth  = 2.5
	highlightCasing = 5
	highlightRing   = 9
)

// HighlightColor is the color a highlight is drawn in.
var HighlightColor = unison.RGB(255, 0, 200)

var highlightCasingColor = unison.ARGB(0.7, 40, 0, 32)

// Highlight is what to draw attention to on a map.
type Highlight struct {
	// Lines holds the lines to draw, each as the points of the unit sphere it passes through.
	Lines [][]sphere.Vec3
	// Spots holds the points of the unit sphere to draw a ring around.
	Spots []sphere.Vec3
}

// Outline returns the lines around the part of a map's land whose cells part reports, each as the points of the unit
// sphere it passes through. A line follows the coast where the part meets the sea, just as the map draws it, and runs
// midway between the cells where it meets other land, with its turns there evened out.
func Outline(m *gen.Map, part func(cell int32) bool) [][]sphere.Vec3 {
	mesh := m.Mesh
	// A node is where a line crosses an edge of the mesh. It is joined to no more than two others, since an edge has
	// no more than two triangles beside it.
	type node struct {
		at     sphere.Vec3
		joined [2]int32
		count  int
		coast  bool
		used   bool
	}
	var nodes []node
	onEdge := make(map[[2]int32]int32)
	for _, tri := range mesh.Tris {
		var crossed [3]int32
		count := 0
		for k, from := range tri {
			to := tri[(k+1)%3]
			inside, outside := from, to
			if !part(inside) {
				inside, outside = outside, inside
			}
			if !part(inside) || part(outside) {
				continue
			}
			edge := [2]int32{min(from, to), max(from, to)}
			at, found := onEdge[edge]
			if !found {
				at = int32(len(nodes))
				onEdge[edge] = at
				one := node{at: mesh.Pos[inside].Add(mesh.Pos[outside]).Normalize()}
				if high, low := m.Elevation[inside], m.Elevation[outside]; high >= 0 && low < 0 {
					one.at = mesh.Pos[inside].Add(mesh.Pos[outside].Sub(mesh.Pos[inside]).Scale(high / (high - low))).
						Normalize()
					one.coast = true
				}
				nodes = append(nodes, one)
			}
			crossed[count] = at
			count++
		}
		// The part has either one or two of a triangle's corners, so a line crosses two of its edges or none.
		if count == 2 {
			for k, at := range crossed[:2] {
				nodes[at].joined[nodes[at].count] = crossed[1-k]
				nodes[at].count++
			}
		}
	}

	var lines [][]sphere.Vec3
	follow := func(from int32) {
		line := []sphere.Vec3{nodes[from].at}
		coast := []bool{nodes[from].coast}
		nodes[from].used = true
		for at := from; ; {
			next := int32(-1)
			for _, to := range nodes[at].joined[:nodes[at].count] {
				if !nodes[to].used {
					next = to
					break
				}
			}
			if next < 0 {
				// A line that has come back around to where it started is closed.
				if nodes[at].count == 2 && len(line) > 2 && (nodes[at].joined[0] == from || nodes[at].joined[1] == from) {
					line = append(line, line[0])
					coast = append(coast, coast[0])
				}
				break
			}
			nodes[next].used = true
			line = append(line, nodes[next].at)
			coast = append(coast, nodes[next].coast)
			at = next
		}
		if len(line) > 1 {
			lines = append(lines, even(line, coast, borderPasses))
		}
	}
	// The lines with an end, which are those that run off the edge of the map, are followed from it. What is left goes
	// around and meets itself.
	for _, ends := range []int{1, 2} {
		for i := range nodes {
			if nodes[i].count == ends && !nodes[i].used {
				follow(int32(i))
			}
		}
	}
	return lines
}

// even returns a line with its turns evened out as soften does, other than at the points that are held where they
// are.
func even(line []sphere.Vec3, held []bool, passes int) []sphere.Vec3 {
	last := len(line) - 1
	loop := line[0] == line[last] && last > 2
	next := make([]sphere.Vec3, len(line))
	for range passes {
		copy(next, line)
		for i := range line {
			before, after := i-1, i+1
			if i == 0 || i == last {
				if !loop {
					continue
				}
				before, after = last-1, 1
			}
			if !held[i] {
				next[i] = line[before].Add(line[i].Scale(2)).Add(line[after]).Normalize()
			}
		}
		line, next = next, line
	}
	return line
}

// DrawHighlight draws what a highlight holds as a view shows it: its lines, and a ring around each of its spots.
func DrawHighlight(canvas *unison.Canvas, view *View, highlight *Highlight) {
	spots := newSpotter(view)
	density := view.density()
	path := unison.NewPath()
	for _, line := range highlight.Lines {
		previous := spot{}
		drawing := false
		for _, p := range line {
			next := spots.spot(p)
			if spots.joined(previous, next) {
				if !drawing {
					path.MoveTo(previous.at)
				}
				path.LineTo(next.at)
				drawing = true
			} else {
				drawing = false
			}
			previous = next
		}
	}
	for _, p := range highlight.Spots {
		if at := spots.spot(p); at.shown {
			path.Circle(geom.NewPoint(at.at.X, at.at.Y), float32(highlightRing*density))
		}
	}
	canvas.DrawPath(path, strokePaint(highlightCasingColor, highlightCasing*density))
	canvas.DrawPath(path, strokePaint(HighlightColor, highlightWidth*density))
}
