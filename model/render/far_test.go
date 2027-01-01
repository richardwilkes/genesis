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
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestSceneWithOverview pins that a scene with the overview of a region marks the region's cities where a scene with
// the region's map does, and draws the rivers and the highways of the continent's there along the ways that the
// region's map has them take, that the map of the region beside it gives up a highway at the first cell of the region
// with the overview, from where the overview's way is drawn though that map reaches further, that a cell which the
// overview has another biome for is drawn as that, and that an overview of a region whose map the scene has is left
// out. A scene that has a coarse map of the region keeps the overview: it draws the region's land from the coarse map,
// and marks the cities and draws the rivers and the highways as the overview has them.
func TestSceneWithOverview(t *testing.T) {
	c := check.New(t)
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	atlas := gen.NewAtlas(s)
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	// The regions are the first two that a highway runs from the one into the other of, the second of which has a
	// city.
	beside, far, crossing := gen.None, gen.None, gen.None
	for p := range continent.Roads {
		cells := continent.Roads[p].Cells
		for j := 1; j < len(cells) && crossing == gen.None; j++ {
			from, to := continent.Region[cells[j-1]], continent.Region[cells[j]]
			if from != gen.None && to != gen.None && from != to && len(continent.Regions[to].Cities) != 0 {
				beside, far, crossing = int(from), int(to), p
			}
		}
	}
	if crossing == gen.None {
		t.Fatal("no highway runs from one region into another that has a city")
	}
	path := continent.Path.Child(continent.Regions[far].ID)
	m, err := atlas.Node(t.Context(), path, nil)
	c.NoError(err)
	o, err := atlas.Overview(t.Context(), path, nil)
	c.NoError(err)
	other, err := atlas.Node(t.Context(), continent.Path.Child(continent.Regions[beside].ID), nil)
	c.NoError(err)

	over := render.NewSceneOver([]*gen.Overview{o}, continent)
	c.Equal([]*gen.Overview{o}, over.Overviews())
	c.Equal(0, len(render.NewSceneOver([]*gen.Overview{o}, continent, m).Overviews()),
		"a scene has both the map of a region and its overview")

	params := s.Params()
	cut, err := atlas.Coarse(t.Context(), path, gen.CoarseLevels(&params)[0], nil)
	c.NoError(err)
	coarse := render.NewSceneOver([]*gen.Overview{o}, continent, cut)
	c.Equal([]*gen.Overview{o}, coarse.Overviews(), "a scene with a coarse map of a region lacks the region's overview")
	drawnFrom, _, _, shown := render.NewFinder(coarse).Find(continent.Regions[far].Center)
	c.True(shown)
	c.True(drawnFrom == cut, "the land of the region is not drawn from its coarse map")

	// The cities of the region are where its own map has them.
	for _, scene := range []*render.Scene{over, coarse} {
		var sites, found []sphere.Vec3
		for i := range m.Settlements {
			if one := &m.Settlements[i]; one.Kind == settlement.City {
				sites = append(sites, m.Mesh.Pos[one.Cell])
				at := slices.IndexFunc(render.Places(scene), func(place render.Place) bool {
					return place.Path == path.Child(one.ID)
				})
				if at < 0 {
					t.Fatalf("the scene does not mark %s", one.Name)
				}
				found = append(found, render.Places(scene)[at].At)
			}
		}
		c.True(len(sites) > 0)
		c.Equal(sites, found)
	}

	// A line of the continent's that is drawn over the region's own land is within a few pixels of a cell that the
	// region's map has the line in, which it is not if it is drawn from the one of the continent's cells straight to
	// the next.
	region := &continent.Regions[far]
	view := render.Frame(region.Center, region.Radius, 1024)
	draw := func(scene *render.Scene, which render.Overlays) *image.NRGBA {
		t.Helper()
		img, drawErr := render.Picture(scene, style.Elevation, &view, which)
		c.NoError(drawErr)
		pixels, drawErr := img.ToNRGBA()
		c.NoError(drawErr)
		return pixels
	}
	const reach = 4
	follows := func(scene *render.Scene, kind overlay.Overlay, cells []int32, what string) {
		t.Helper()
		plain := draw(scene, 0)
		near := make([]bool, view.Width*view.Height)
		for _, cell := range cells {
			x, y, ok := view.Projection.Forward(m.Mesh.Pos[cell])
			if !ok {
				continue
			}
			px, py := view.Pixel(x, y)
			for dy := -reach; dy <= reach; dy++ {
				for dx := -reach; dx <= reach; dx++ {
					if at := image.Pt(int(px)+dx, int(py)+dy); at.In(plain.Rect) {
						near[at.Y*view.Width+at.X] = true
					}
				}
			}
		}
		drawn := draw(scene, render.NewOverlays(kind))
		count := 0
		var from int32
		for py := range view.Height {
			for px := range view.Width {
				if drawn.NRGBAAt(px, py) == plain.NRGBAAt(px, py) {
					continue
				}
				p, ok := view.Projection.Inverse(view.Plane(float64(px)+0.5, float64(py)+0.5))
				c.True(ok)
				from = continent.Mesh.Nearest(p, from)
				// The cells beside another region's are left out, since a line is drawn from there on as that region
				// has it.
				if slices.ContainsFunc(append(continent.Mesh.Neighbors(from), from), func(cell int32) bool {
					return continent.Region[cell] != int32(far)
				}) {
					continue
				}
				count++
				if !near[py*view.Width+px] {
					t.Fatalf("%s is drawn at pixel %d, %d, where the region's map has none", what, px, py)
				}
			}
		}
		c.True(count > 200, "%d pixels of %s are drawn over the region", count, what)
	}
	var rivers, highways []int32
	for i := range m.Rivers {
		rivers = append(rivers, m.Rivers[i].Cells...)
	}
	for i := range m.Roads {
		if m.Roads[i].Parent != gen.None {
			highways = append(highways, m.Roads[i].Cells...)
		}
	}
	for _, scene := range []*render.Scene{over, coarse} {
		follows(scene, overlay.Rivers, rivers, "a river")
		follows(scene, overlay.Roads, highways, "a highway")
	}

	// The map of the region beside it has its own stretch of the highway, which it draws all of when the scene has
	// nothing else of the highway, and otherwise no further than the first cell of the region with the overview.
	at := slices.IndexFunc(other.Roads, func(one gen.Road) bool { return int(one.Parent) == crossing })
	if at < 0 {
		t.Fatal("the map of the region beside has no stretch of the highway")
	}
	stretch := &other.Roads[at]
	whole := render.Kept(render.NewScene(other), other, stretch)
	c.Equal(1, len(whole))
	c.Equal(len(stretch.Cells), len(whole[0]))
	var taken []sphere.Vec3
	for _, cell := range continent.Roads[crossing].Cells {
		if continent.Region[cell] == int32(far) {
			taken = append(taken, continent.Mesh.Pos[cell])
		}
	}
	both := render.NewSceneOver([]*gen.Overview{o}, other)
	parts := render.Kept(both, other, stretch)
	c.True(len(parts) > 0, "nothing is drawn of the stretch")
	ends := 0
	for _, part := range parts {
		c.False(slices.ContainsFunc(part[:len(part)-1], func(p sphere.Vec3) bool { return slices.Contains(taken, p) }),
			"the stretch is drawn on from a cell of the region with the overview")
		if slices.Contains(taken, part[len(part)-1]) {
			ends++
		}
	}
	c.True(ends > 0, "the stretch does not reach the region with the overview")

	// The overview's way for the highway from a cell that the map beside it has the whole of is drawn all the same,
	// as the middle of it shows.
	way := slices.IndexFunc(o.Highways, func(one gen.Stretch) bool {
		held := other.Mesh.Carried(continent.Roads[crossing].Cells[one.From])
		return int(one.Road) == crossing && held != sphere.NoVertex && other.Mesh.Complete(held) && len(one.Points) > 2
	})
	if way < 0 {
		t.Fatal("the highway has no way from a cell of the region that the map of the region beside has")
	}
	points := o.Highways[way].Points
	x, y, ok := view.Projection.Forward(points[len(points)/2])
	c.True(ok)
	px, py := view.Pixel(x, y)
	at = int(py)*view.Width + int(px)
	c.True(!slices.Equal(draw(both, render.NewOverlays(overlay.Roads)).Pix[4*at:4*at+4], draw(both, 0).Pix[4*at:4*at+4]),
		"the highway is not drawn where the map of the region beside reaches")

	// A cell that the region's map has another biome for is covered by that one, in the picture too.
	if len(o.Biomes) == 0 {
		t.Fatal("the region's map has the biome of the continent's at every cell")
	}
	cover := o.Biomes[0]
	alone := render.NewScene(continent)
	c.Equal(cover.Biome, over.Biome(continent, cover.Cell))
	c.Equal(continent.Biome[cover.Cell], alone.Biome(continent, cover.Cell))
	x, y, ok = view.Projection.Forward(continent.Mesh.Pos[cover.Cell])
	c.True(ok)
	px, py = view.Pixel(x, y)
	colored := func(scene *render.Scene) color.RGBA {
		return render.Raster(scene, style.Biome, &view).RGBAAt(int(px), int(py))
	}
	c.True(colored(over) != colored(alone), "the cell is drawn as the continent's map has it")
}
