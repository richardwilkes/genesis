// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// overviewWorld returns a small and coarse world, and the path of the region of one of its continents that has the
// most cities.
func overviewWorld(t *testing.T) (s *spec.Spec, region spec.Path) {
	t.Helper()
	s = smallWorld("hydrology")
	s.World.MeshLevel.Continent = new(6)
	s.World.MeshLevel.Region = new(9)
	continent, err := NewAtlas(s).Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	most := slices.MaxFunc(continent.Regions, func(a, b Region) int { return len(a.Cities) - len(b.Cities) })
	if len(most.Cities) == 0 {
		t.Fatal("no region has a city")
	}
	return s, continent.Path.Child(most.ID)
}

// TestOverview pins that the overview of a region has its continent's cities where the region's map has them, a way on
// from each of the region's cells that a river of the continent's leaves, and a way for each step of a highway of the
// continent's from one of those cells, that each way runs from and to where the continent's map has the line, by way of
// the cells that the region's map has it in, and passes close by all of those, and that it has what covers each of the
// region's cells that the two maps have another biome for.
func TestOverview(t *testing.T) {
	c := check.New(t)
	s, path := overviewWorld(t)
	a := NewAtlas(s)
	m, err := a.Node(t.Context(), path, nil)
	c.NoError(err)
	continent := m.Parent
	o, err := a.Overview(t.Context(), path, nil)
	c.NoError(err)
	c.True(o.Parent == continent, "the overview is not of the continent's map")
	c.Equal(path, o.Path)
	own := int32(slices.IndexFunc(continent.Regions, func(one Region) bool { return one.ID == path.ID() }))
	// A way may pass a sixteenth of the way from one of the continent's cells to the next from a cell.
	slack := sphere.Spacing(continent.Mesh.Level)/16 + 1e-12

	var sites []Site
	for i := range m.Settlements {
		if one := &m.Settlements[i]; one.Kind == settlement.City {
			sites = append(sites, Site{At: m.Mesh.Pos[one.Cell], City: one.City})
		}
	}
	c.Equal(sites, o.Cities)

	// along checks that the points of a way are where some of the given cells of the region's map are, in their order,
	// starting with the first of them, and that the way passes within the slack of each of them up to its last point.
	along := func(points []sphere.Vec3, cells []int32, what string) {
		t.Helper()
		pos := m.Mesh.Pos
		c.Equal(pos[cells[0]], points[0], what)
		at := 0
		for k := 1; k < len(points); k++ {
			from := at
			for at++; at < len(cells) && pos[cells[at]] != points[k]; at++ {
			}
			if at == len(cells) {
				t.Fatalf("%s: point %d is at none of the cells that follow the one before it", what, k)
			}
			span := points[k].Sub(points[k-1])
			for _, cell := range cells[from+1 : at] {
				off := pos[cell].Sub(points[k-1])
				off = off.Sub(span.Scale(min(max(off.Dot(span)/span.Dot(span), 0), 1)))
				c.True(off.Length() <= slack, "%s: the way passes %v from a cell, and may pass %v", what, off.Length(), slack)
			}
		}
	}

	// ways holds the cells of the region's map that each of its rivers has from each of the continent's cells on.
	carried := int32(len(m.Mesh.Source))
	ways := make(map[int32][]int32)
	for i := range m.Rivers {
		cells := m.Rivers[i].Cells
		for k, cell := range cells[:len(cells)-1] {
			if cell < carried {
				ways[m.Mesh.Source[cell]] = cells[k:]
			}
		}
	}
	courses := 0
	for i := range continent.Rivers {
		cells := continent.Rivers[i].Cells
		for k, cell := range cells[:len(cells)-1] {
			if continent.Region[cell] != own {
				continue
			}
			at, found := slices.BinarySearchFunc(o.Rivers, cell, func(one Course, cell int32) int {
				return int(one.Cell - cell)
			})
			if !found {
				t.Fatalf("no way on from cell %d, which river %d leaves", cell, i)
			}
			courses++
			points := o.Rivers[at].Points
			along(points, ways[cell], "a river")
			if last := points[len(points)-1]; last != continent.Mesh.Pos[cells[k+1]] {
				way := ways[cell]
				c.Equal(m.Mesh.Pos[way[len(way)-1]], last, "a river ends neither at the next cell nor where the region has it end")
				c.Equal(len(cells)-2, k, "a river ends before its last step")
			}
		}
	}
	c.True(courses > 0, "no river of the continent's runs through the region")
	c.Equal(courses, len(o.Rivers))

	stretches := 0
	for p := range continent.Roads {
		highway := &continent.Roads[p]
		for j, cell := range highway.Cells[:len(highway.Cells)-1] {
			if continent.Region[cell] != own {
				continue
			}
			var covers []int
			for i := range o.Highways {
				if one := &o.Highways[i]; int(one.Road) == p && int(one.From) <= j && j < int(one.To) {
					covers = append(covers, i)
				}
			}
			if len(covers) != 1 {
				t.Fatalf("step %d of highway %d has %d ways", j, p, len(covers))
			}
			one := &o.Highways[covers[0]]
			if int(one.From) != j {
				continue
			}
			stretches++
			// The way is part of one of the region's stretches of the highway, and ends at the continent's cells or at
			// the cities that the highway joins.
			ends := [2]sphere.Vec3{continent.Mesh.Pos[highway.Cells[one.From]], continent.Mesh.Pos[highway.Cells[one.To]]}
			for i := range sites {
				if one.From == 0 && sites[i].City == highway.From {
					ends[0] = sites[i].At
				}
				if int(one.To) == len(highway.Cells)-1 && sites[i].City == highway.To {
					ends[1] = sites[i].At
				}
			}
			c.Equal(ends[0], one.Points[0], "where a way of highway %d starts", p)
			c.Equal(ends[1], one.Points[len(one.Points)-1], "where a way of highway %d ends", p)
			found := false
			for i := range m.Roads {
				stretch := &m.Roads[i]
				if int(stretch.Parent) != p {
					continue
				}
				if k := slices.IndexFunc(stretch.Cells, func(cell int32) bool {
					return m.Mesh.Pos[cell] == one.Points[0]
				}); k >= 0 {
					along(one.Points, stretch.Cells[k:], "a highway")
					found = true
				}
			}
			c.True(found, "a way of highway %d is on none of the region's stretches of it", p)
		}
	}
	c.True(stretches > 0, "no highway of the continent's runs through the region")
	c.Equal(stretches, len(o.Highways))

	var covers []Cover
	for i, source := range m.Mesh.Source {
		if continent.Region[source] == own && m.Biome[i] != continent.Biome[source] {
			covers = append(covers, Cover{Cell: source, Biome: m.Biome[i]})
		}
	}
	slices.SortFunc(covers, func(a, b Cover) int { return int(a.Cell - b.Cell) })
	c.True(len(covers) > 0, "the region's map has the biome of the continent's at every cell")
	c.Equal(covers, o.Biomes)
}

// TestAtlasOverview pins that an atlas lets go of the map that it generated for an overview alone and keeps one that
// was asked for, gives the same overview again without generating anything, takes from a cache the overview that
// another atlas cut, and once revised keeps an overview that the change to the spec does not bear on, as one of the
// continent's map as it then is, and cuts another in place of one whose region the change does bear on. An overview
// that it keeps has no hold on a map of its continent that the atlas has let go.
func TestAtlasOverview(t *testing.T) {
	c := check.New(t)
	s, path := overviewWorld(t)
	const room = 1 << 30
	tag := func() string { return "one" }
	dir := t.TempDir()
	cache := newCache(dir, room, tag)
	var ran []string
	overview := func(a *Atlas) *Overview {
		t.Helper()
		ran = nil
		o, err := a.Overview(t.Context(), path, nil)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	of := func(region string) []string {
		return slices.DeleteFunc(slices.Clone(ran), func(stage string) bool { return stage[:len(region)] != region })
	}
	a := newAtlas(s, watched(&ran))
	a.SetCache(cache)
	first := overview(a)
	c.True(len(of(string(path))) != 0, "the region's map was not generated")
	c.Equal(int64(0), a.Size(path), "the region's map is kept")
	c.True(a.ReadyOverview(path) == first)
	c.True(overview(a) == first, "the atlas cut another overview")
	c.Equal(0, len(ran), "%v ran for an overview that the atlas has", ran)
	cache.Wait()

	// An atlas whose cache has the overview and no map generates nothing of the region.
	alone := t.TempDir()
	root, err := os.OpenRoot(alone)
	c.NoError(err)
	for file := range files(t, dir) {
		var data []byte
		data, err = os.ReadFile(file)
		c.NoError(err)
		if bytes.HasPrefix(data, []byte(overviewMagic)) {
			var rel string
			rel, err = filepath.Rel(dir, file)
			c.NoError(err)
			c.NoError(root.MkdirAll(filepath.Dir(rel), 0o755))
			c.NoError(root.WriteFile(rel, data, 0o644))
		}
	}
	c.NoError(root.Close())
	other := newAtlas(s, watched(&ran))
	other.SetCache(newCache(alone, room, tag))
	read := overview(other)
	c.Equal(0, len(of(string(path))), "%v ran for an overview that the cache has", ran)
	c.Equal(first.Cities, read.Cities)
	c.Equal(first.Rivers, read.Rivers)
	c.Equal(first.Highways, read.Highways)
	c.Equal(first.Biomes, read.Biomes)
	c.Equal(path, read.Path)

	// An atlas that has been asked for the region's map keeps it.
	_, err = other.Node(t.Context(), path, nil)
	c.NoError(err)
	kept := other.Size(path)
	c.True(kept > 0)
	overview(other)
	c.Equal(kept, other.Size(path), "the region's map was let go though it had been asked for")
	other.Forget(path.Parent())
	c.True(other.overviews[path].o.Parent == nil, "an overview holds on to the map of a continent that was forgotten")

	// A name is nothing that an overview goes by, so one given to the continent leaves the overview standing, as one
	// of the continent's map by that name.
	s.SetName(path.Parent(), "Renamed")
	a = a.Revise(s)
	c.True(a.overviews[path].o.Parent == nil, "an overview holds on to the map of a continent that has another name")
	c.True(a.ReadyOverview(path) == nil, "the overview is ready before the continent's map is")
	renamed := overview(a)
	c.Equal(0, len(of(string(path))), "%v ran for an overview that a name does not bear on", ran)
	c.Equal("Renamed", renamed.Parent.Name)
	c.True(&renamed.Rivers[0] == &first.Rivers[0], "the overview was read again")
	c.True(a.ReadyOverview(path) == renamed)

	// A village that is added to the region has the region's map made again, and so another overview cut from it.
	continent := renamed.Parent
	own := slices.IndexFunc(continent.Regions, func(one Region) bool { return one.ID == path.ID() })
	lat, lon := continent.Mesh.Pos[continent.Regions[own].Cells[0]].LatLon()
	s.AddSettlement(path, spec.Placed{Kind: settlement.Village, Lat: lat, Lon: lon})
	a = a.Revise(s)
	_, err = a.Node(t.Context(), path.Parent(), nil)
	c.NoError(err)
	c.True(a.ReadyOverview(path) == nil, "the overview stands though a village was added")
	added := overview(a)
	c.True(len(of(string(path))) != 0, "the region's map was not generated again")
	c.Equal(first.Cities, added.Cities)
}
