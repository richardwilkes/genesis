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
	"github.com/richardwilkes/toolbox/v3/check"
)

// coarseWorld returns a small and coarse world, and the path of the smallest region of one of its continents whose map
// has a lake at one of the continent's cells, which every coarse map of the region therefore has too.
func coarseWorld(t *testing.T) (s *spec.Spec, region spec.Path) {
	t.Helper()
	s = smallWorld("hydrology")
	s.World.MeshLevel.Continent = new(6)
	s.World.MeshLevel.Region = new(9)
	a := NewAtlas(s)
	continent, err := a.Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range slices.Backward(continent.Regions) {
		var m *Map
		if m, err = a.Node(t.Context(), continent.Path.Child(continent.Regions[i].ID), nil); err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(m.Lake[:len(m.Mesh.Source)], func(lake int32) bool { return lake != None }) {
			return s, m.Path
		}
	}
	t.Fatal("no region has a lake at a cell of the continent's")
	return nil, ""
}

// TestCoarse pins that a coarse map of a region has the cells that the mesh of the region's own map has at its level,
// as a mesh of that level, and at each of them the height, the climate, the biome and the lake that the region's map
// has there, with the lakes cut down to those cells, and none of the region's rivers, places or roads.
func TestCoarse(t *testing.T) {
	c := check.New(t)
	s, path := coarseWorld(t)
	a := NewAtlas(s)
	m, err := a.Node(t.Context(), path, nil)
	c.NoError(err)
	params := s.Params()
	levels := CoarseLevels(&params)
	c.Equal([]int{params.RegionMeshLevel - 2, params.RegionMeshLevel - 1}, levels)
	c.False(m.Coarse())
	lakes := 0
	for _, meshLevel := range levels {
		var coarse *Map
		coarse, err = a.Coarse(t.Context(), path, meshLevel, nil)
		c.NoError(err)
		c.True(coarse.Coarse())
		c.True(coarse.Parent == m.Parent, "the coarse map is not below the continent's map")
		c.Equal(path, coarse.Path)
		c.Equal(m.Name, coarse.Name)
		c.Equal(meshLevel, coarse.Mesh.Level)
		_, cells := m.Mesh.Added(meshLevel)
		c.Equal(m.Mesh.IDs[:cells], coarse.Mesh.IDs)
		c.Equal(m.Mesh.Source, coarse.Mesh.Source)
		c.Equal(m.Elevation[:cells], coarse.Elevation)
		c.Equal(m.MeanTemperature[:cells], coarse.MeanTemperature)
		c.Equal(m.AnnualPrecipitation[:cells], coarse.AnnualPrecipitation)
		c.Equal(m.Biome[:cells], coarse.Biome)
		c.Equal(m.Lake[:cells], coarse.Lake)
		c.Equal(len(m.Lakes), len(coarse.Lakes))
		for i := range coarse.Lakes {
			lake := &coarse.Lakes[i]
			c.Equal(m.Lakes[i].Level, lake.Level)
			c.Equal(m.Lakes[i].Parent, lake.Parent)
			c.Equal(slices.DeleteFunc(slices.Clone(m.Lakes[i].Cells), func(cell int32) bool { return cell >= cells }),
				lake.Cells)
			lakes += len(lake.Cells)
		}
		c.Equal(0, len(coarse.Rivers)+len(coarse.Settlements)+len(coarse.Roads))
		c.True(coarse.Flow == nil, "a coarse map has the water of the region's map")
	}
	c.True(lakes > 0, "no coarse map has a cell of a lake")
	_, err = a.Coarse(t.Context(), path, params.RegionMeshLevel, nil)
	c.HasError(err)
	_, err = a.Coarse(t.Context(), path.Parent(), levels[0], nil)
	c.HasError(err)
}

// TestAtlasCoarse pins where an atlas gets a coarse map and how long it has it. It lets go of the map of a region that
// it generated for a coarse map alone, gives the same coarse map again without generating anything, and has one at a
// time of a region. Cutting an overview leaves the coarse maps of both levels in the cache, from which another atlas
// takes them. Once revised, an atlas keeps a coarse map that the change to the spec does not bear on, as one below
// the continent's map as it then is, and cuts another in place of one whose region the change does bear on. It lets
// go of one when told to, and of those of a continent that it forgets.
func TestAtlasCoarse(t *testing.T) {
	c := check.New(t)
	s, path := coarseWorld(t)
	params := s.Params()
	levels := CoarseLevels(&params)
	const room = 1 << 30
	tag := func() string { return "one" }
	var ran []string
	coarse := func(a *Atlas, meshLevel int) *Map {
		t.Helper()
		ran = nil
		m, err := a.Coarse(t.Context(), path, meshLevel, nil)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	of := func(region string) []string {
		return slices.DeleteFunc(slices.Clone(ran), func(stage string) bool { return stage[:len(region)] != region })
	}
	a := newAtlas(s, watched(&ran))
	_, err := a.Node(t.Context(), path.Parent(), nil)
	c.NoError(err)
	c.False(a.CoarseAtHand(path, levels[0]))
	first := coarse(a, levels[0])
	c.True(len(of(string(path))) != 0, "the region's map was not generated")
	c.Equal(int64(0), a.Size(path), "the region's map is kept")
	c.True(a.ReadyCoarse(path) == first)
	c.True(a.CoarseAtHand(path, levels[0]))
	c.False(a.CoarseAtHand(path, levels[1]))
	c.True(coarse(a, levels[0]) == first, "the atlas cut another coarse map")
	c.Equal(0, len(ran), "%v ran for a coarse map that the atlas has", ran)
	// What a coarse map is taken to need is no less than what it takes.
	continent := first.Parent
	own := slices.IndexFunc(continent.Regions, func(one Region) bool { return one.ID == path.ID() })
	held := a.CoarseSize(path)
	c.True(held > 0)
	c.True(CoarseShare(continent.ChildSizes()[own], params.RegionMeshLevel-levels[0]) >= held)
	finer := coarse(a, levels[1])
	c.True(a.ReadyCoarse(path) == finer, "the atlas has another coarse map than the last it was asked for")
	c.True(a.CoarseSize(path) > held)

	// An atlas whose cache has the coarse maps that were kept when an overview was cut, and no map, generates
	// nothing of the region.
	dir := t.TempDir()
	cache := newCache(dir, room, tag)
	cutter := newAtlas(s, watched(&ran))
	cutter.SetCache(cache)
	_, err = cutter.Overview(t.Context(), path, nil)
	c.NoError(err)
	cache.Wait()
	alone := t.TempDir()
	root, err := os.OpenRoot(alone)
	c.NoError(err)
	for file := range files(t, dir) {
		var data []byte
		data, err = os.ReadFile(file)
		c.NoError(err)
		if bytes.HasPrefix(data, []byte(coarseMagic)) {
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
	_, err = other.Node(t.Context(), path.Parent(), nil)
	c.NoError(err)
	for i, was := range []*Map{first, finer} {
		c.True(other.CoarseAtHand(path, levels[i]))
		read := coarse(other, levels[i])
		c.Equal(0, len(of(string(path))), "%v ran for a coarse map that the cache has", ran)
		c.Equal(was.Mesh.IDs, read.Mesh.IDs)
		c.Equal(was.Elevation, read.Elevation)
		c.Equal(was.MeanTemperature, read.MeanTemperature)
		c.Equal(was.AnnualPrecipitation, read.AnnualPrecipitation)
		c.Equal(was.Biome, read.Biome)
		c.Equal(was.Lake, read.Lake)
		c.Equal(was.Lakes, read.Lakes)
		c.Equal(was.Name, read.Name)
	}

	// A name is nothing that the land goes by, so one given to the continent leaves the coarse map standing, as one
	// below the continent's map by that name.
	s.SetName(path.Parent(), "Renamed")
	a = a.Revise(s)
	c.True(a.coarser[path].m.Parent == nil, "a coarse map holds on to the map of a continent that has another name")
	c.True(a.ReadyCoarse(path) == nil, "the coarse map is ready before the continent's map is")
	renamed := coarse(a, levels[1])
	c.Equal(0, len(of(string(path))), "%v ran for a coarse map that a name does not bear on", ran)
	c.Equal("Renamed", renamed.Parent.Name)
	c.True(&renamed.Elevation[0] == &finer.Elevation[0], "the coarse map was cut again")
	c.True(a.ReadyCoarse(path) == renamed)

	// A village that is added to the region has the region's map made again, and so another coarse map cut from it.
	lat, lon := continent.Mesh.Pos[continent.Regions[own].Cells[0]].LatLon()
	s.AddSettlement(path, spec.Placed{Kind: settlement.Village, Lat: lat, Lon: lon})
	a = a.Revise(s)
	_, err = a.Node(t.Context(), path.Parent(), nil)
	c.NoError(err)
	c.True(a.ReadyCoarse(path) == nil, "the coarse map stands though a village was added")
	coarse(a, levels[1])
	c.True(len(of(string(path))) != 0, "the region's map was not generated again")

	a.DropCoarse(path)
	c.True(a.ReadyCoarse(path) == nil, "the atlas has a coarse map that it was told to let go of")
	c.Equal(int64(0), a.CoarseSize(path))
	coarse(a, levels[0])
	a.Forget(path)
	c.True(a.coarser[path] != nil, "the coarse map of a region went with the region's own")
	a.Forget(path.Parent())
	c.True(a.coarser[path] == nil, "the atlas has a coarse map of a continent that it forgot")
}
