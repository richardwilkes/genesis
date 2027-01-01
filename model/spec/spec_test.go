// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package spec_test

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

const savedSpec = `{
	"file_type": "world",
	"version": 1,
	"gen_version": 3,
	"seed": "my-campaign",
	"world": {
		"ocean_fraction": 0.6,
		"plates": 14,
		"retrograde": true,
		"temp_offset_c": 0,
		"mesh_level": {
			"world": 6
		}
	},
	"nodes": {
		"": {
			"name": "Aerth"
		},
		"c2": {
			"name": "Ardenmark",
			"reroll": 1
		},
		"c2/r5": {
			"reroll": 2,
			"settlements": [
				{
					"id": "p1",
					"name": "Highgate",
					"lat": 41.2,
					"lon": -3.5,
					"type": "city"
				},
				{
					"id": "p2",
					"lat": -40,
					"lon": 3,
					"population": 800
				}
			]
		},
		"c2/r5/s17": {
			"removed": true
		}
	}
}
`

func TestSaveThenLoad(t *testing.T) {
	c := check.New(t)
	s := spec.New("my-campaign", 3)
	s.World.OceanFraction = new(0.6)
	s.World.Plates = new(14)
	s.World.Retrograde = new(true)
	s.World.TempOffsetC = new(0.0)
	s.World.MeshLevel.World = new(6)
	s.SetNode(spec.WorldPath, spec.Node{Name: "Aerth"})
	s.SetNode("c2", spec.Node{Name: "Ardenmark", Reroll: 1})
	s.SetNode("c2/r5", spec.Node{Reroll: 2, Settlements: []spec.Placed{
		{ID: "p1", Name: "Highgate", Lat: 41.2, Lon: -3.5, Kind: settlement.City},
		{ID: "p2", Lat: -40, Lon: 3, Population: 800},
	}})
	s.SetNode("c2/r5/s17", spec.Node{Removed: true})
	s.SetNode("c7", spec.Node{Name: "Gone"})
	s.SetNode("c7", spec.Node{})
	path := filepath.Join(t.TempDir(), "world"+spec.Extension)
	c.NoError(s.Save(path))
	data, err := os.ReadFile(path)
	c.NoError(err)
	c.Equal(savedSpec, string(data))
	var loaded *spec.Spec
	loaded, err = spec.Load(nil, path)
	c.NoError(err)
	c.Equal(s, loaded)
}

func TestLoadRefusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		rest string
		head string
	}{
		{name: "wrong file type", head: `"file_type": "sheet", "version": 1`},
		{name: "newer version", head: `"file_type": "world", "version": 2`},
		{name: "unknown member", rest: `, "sead": "x"`},
		{name: "unknown world member", rest: `, "world": {"ocean_fracton": 0.5}`},
		{name: "unknown node member", rest: `, "nodes": {"c1": {"nam": "x"}}`},
		{name: "negative gen version", rest: `, "gen_version": -1`},
		{name: "radius too small", rest: `, "world": {"radius_km": 10}`},
		{name: "ocean fraction too high", rest: `, "world": {"ocean_fraction": 1.5}`},
		{name: "no plates", rest: `, "world": {"plates": 0}`},
		{name: "tilt too high", rest: `, "world": {"axial_tilt_deg": 91}`},
		{name: "offset too low", rest: `, "world": {"temp_offset_c": -51}`},
		{name: "negative moisture", rest: `, "world": {"moisture": -1}`},
		{name: "world mesh too coarse", rest: `, "world": {"mesh_level": {"world": 3}}`},
		{name: "continent mesh no finer", rest: `, "world": {"mesh_level": {"continent": 7}}`},
		{name: "region mesh too fine", rest: `, "world": {"mesh_level": {"region": 15}}`},
		{name: "continent mesh too fine for any world", rest: `, "world": {"mesh_level": {"world": 9, "continent": 12}}`},
		{name: "region mesh too fine for any world", rest: `, "world": {"mesh_level": {"world": 8, "continent": 11, "region": 15}}`},
		{name: "continent mesh too fine for so little ocean", rest: `, "world": {"ocean_fraction": 0.59, "mesh_level": {"world": 8, "continent": 11}}`},
		{name: "bad path", rest: `, "nodes": {"x1": {"name": "x"}}`},
		{name: "negative reroll", rest: `, "nodes": {"c1": {"reroll": -1}}`},
		{name: "world reroll", rest: `, "nodes": {"": {"reroll": 1}}`},
		{name: "settlement reroll", rest: `, "nodes": {"c1/r1/s1": {"reroll": 3}}`},
		{name: "region removed", rest: `, "nodes": {"c1/r1": {"removed": true}}`},
		{name: "continent with settlements", rest: `, "nodes": {"c1": {"settlements": [{"id": "p1", "lat": 0, "lon": 0}]}}`},
		{name: "added with a generated ID", rest: `, "nodes": {"c1/r1": {"settlements": [{"id": "s1", "lat": 0, "lon": 0}]}}`},
		{name: "added twice", rest: `, "nodes": {"c1/r1": {"settlements": [{"id": "p1", "lat": 0, "lon": 0}, {"id": "p1", "lat": 1, "lon": 1}]}}`},
		{name: "added off the planet", rest: `, "nodes": {"c1/r1": {"settlements": [{"id": "p1", "lat": 91, "lon": 0}]}}`},
		{name: "added with no one", rest: `, "nodes": {"c1/r1": {"settlements": [{"id": "p1", "lat": 0, "lon": 0, "population": -1}]}}`},
		{name: "added of no kind", rest: `, "nodes": {"c1/r1": {"settlements": [{"id": "p1", "lat": 0, "lon": 0, "type": "hamlet"}]}}`},
		{name: "added and overridden", rest: `, "nodes": {"c1/r1/p1": {"name": "x"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head := tc.head
			if head == "" {
				head = `"file_type": "world", "version": 1`
			}
			files := fstest.MapFS{"w.genesis": {Data: []byte("{" + head + `, "seed": "s"` + tc.rest + "}")}}
			_, err := spec.Load(files, "w.genesis")
			check.New(t).HasError(err)
		})
	}
}

func TestParams(t *testing.T) {
	c := check.New(t)
	s := spec.New("demo", 1)
	c.Equal(spec.Params{
		RadiusKM:           6371,
		OceanFraction:      0.7,
		Plates:             17,
		AxialTiltDeg:       23.5,
		Moisture:           1,
		WorldMeshLevel:     7,
		ContinentMeshLevel: 10,
		RegionMeshLevel:    13,
	}, s.Params())

	// The default plate count comes from the seed and stays in its range.
	counts := make(map[int]bool)
	for _, text := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
		plates := spec.New(text, 1).Params().Plates
		c.True(plates >= spec.MinDefaultPlates && plates <= spec.MaxDefaultPlates, "%d plates", plates)
		counts[plates] = true
	}
	c.True(len(counts) > 1)

	s.World = spec.World{
		RadiusKM:      new(3000.0),
		OceanFraction: new(0.0),
		Plates:        new(40),
		AxialTiltDeg:  new(0.0),
		Retrograde:    new(true),
		TempOffsetC:   new(-5.0),
		Moisture:      new(2.0),
		MeshLevel:     spec.MeshLevel{World: new(5), Region: new(12)},
	}
	c.NoError(s.Validate())
	c.Equal(spec.Params{
		RadiusKM:           3000,
		Plates:             40,
		Retrograde:         true,
		TempOffsetC:        -5,
		Moisture:           2,
		WorldMeshLevel:     5,
		ContinentMeshLevel: 8,
		RegionMeshLevel:    12,
	}, s.Params())

	// The finest world leaves no room for the usual distances, so the levels below it stop at their limits.
	s.World = spec.World{MeshLevel: spec.MeshLevel{World: new(spec.MaxWorldMeshLevel)}}
	c.NoError(s.Validate())
	p := s.Params()
	c.Equal([]int{9, 11, 14}, []int{p.WorldMeshLevel, p.ContinentMeshLevel, p.RegionMeshLevel})

	// One with little ocean can have a continent that covers most of the planet, so its continents stop sooner.
	s.World.OceanFraction = new(spec.MinFinestContinentOcean)
	c.Equal(11, s.Params().ContinentMeshLevel)
	s.World.OceanFraction = new(0.0)
	c.NoError(s.Validate())
	p = s.Params()
	c.Equal([]int{9, 10, 13}, []int{p.WorldMeshLevel, p.ContinentMeshLevel, p.RegionMeshLevel})
}

func TestWorldMeshLevelRange(t *testing.T) {
	for _, tc := range []struct {
		name  string
		world spec.World
		low   int
		high  int
	}{
		{name: "no overrides", low: 4, high: 9},
		{name: "own override does not matter", world: spec.World{MeshLevel: spec.MeshLevel{World: new(5)}}, low: 4, high: 9},
		{name: "continent", world: spec.World{MeshLevel: spec.MeshLevel{Continent: new(10)}}, low: 6, high: 9},
		// The continent's level follows the world's, three levels finer.
		{name: "region", world: spec.World{MeshLevel: spec.MeshLevel{Region: new(11)}}, low: 4, high: 7},
		// With little ocean, the continents of the finest worlds stop at level 10, which leaves room for the regions.
		{
			name:  "region with little ocean",
			world: spec.World{OceanFraction: new(0.0), MeshLevel: spec.MeshLevel{Region: new(11)}},
			low:   4,
			high:  9,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			low, high := tc.world.WorldMeshLevelRange()
			c.Equal(tc.low, low)
			c.Equal(tc.high, high)
		})
	}
}

// TestNodeSeed checks that a node's seed changes when it or a node that holds it is re-rolled, and at no other time.
func TestNodeSeed(t *testing.T) {
	c := check.New(t)
	s := spec.New("demo", 1)
	paths := []spec.Path{spec.WorldPath, "c1", "c2", "c2/r1", "c2/r2", "c2/r2/s1"}
	seeds := func() map[spec.Path]uint64 {
		m := make(map[spec.Path]uint64, len(paths))
		for _, p := range paths {
			m[p] = uint64(s.NodeSeed(p))
		}
		return m
	}
	before := seeds()
	distinct := make(map[uint64]bool)
	for _, one := range before {
		distinct[one] = true
	}
	c.Equal(len(paths), len(distinct))

	s.SetNode("c2/r2", spec.Node{Name: "Renamed"})
	c.Equal(before, seeds())

	s.SetNode("c2/r2", spec.Node{Reroll: 1})
	after := seeds()
	for _, p := range paths {
		changed := p == "c2/r2" || p == "c2/r2/s1"
		c.Equal(changed, before[p] != after[p], string(p))
	}
}

func TestPath(t *testing.T) {
	for _, tc := range []struct {
		path   spec.Path
		parent spec.Path
		id     string
		level  level.Level
		bad    bool
		placed bool
	}{
		{path: "", level: level.World},
		{path: "c2", id: "c2", level: level.Continent},
		{path: "c12/r5", parent: "c12", id: "r5", level: level.Region},
		{path: "c2/r5/s17", parent: "c2/r5", id: "s17", level: level.Settlement},
		{path: "c2/r5/p3", parent: "c2/r5", id: "p3", level: level.Settlement, placed: true},
		{path: "c2/p3", bad: true},
		{path: "c0", id: "c0", level: level.Continent},
		{path: "c2/r5/s17/s1", bad: true},
		{path: "r5", bad: true},
		{path: "c2/c5", bad: true},
		{path: "c", bad: true},
		{path: "c02", bad: true},
		{path: "c2x", bad: true},
		{path: "c2/", bad: true},
		{path: "/c2", bad: true},
		{path: "C2", bad: true},
	} {
		c := check.New(t)
		if tc.bad {
			c.HasError(tc.path.Validate(), string(tc.path))
			continue
		}
		c.NoError(tc.path.Validate(), string(tc.path))
		c.Equal(tc.level, tc.path.Level(), string(tc.path))
		c.Equal(tc.parent, tc.path.Parent(), string(tc.path))
		c.Equal(tc.id, tc.path.ID(), string(tc.path))
		c.Equal(tc.placed, tc.path.Placed(), string(tc.path))
		if tc.path != spec.WorldPath {
			c.Equal(tc.path, tc.path.Parent().Child(tc.id))
		}
	}
}

// TestSettlementEdits pins how settlements are added to a region and taken out of it again.
func TestSettlementEdits(t *testing.T) {
	c := check.New(t)
	s := spec.New("demo", 1)
	first := s.AddSettlement("c1/r2", spec.Placed{Name: "First", Lat: 10})
	second := s.AddSettlement("c1/r2", spec.Placed{Name: "Second", Kind: settlement.Town})
	c.Equal(spec.Path("c1/r2/p1"), first)
	c.Equal(spec.Path("c1/r2/p2"), second)
	c.Equal(spec.Path("c1/r3/p1"), s.AddSettlement("c1/r3", spec.Placed{}), "each region numbers its own")
	c.NoError(s.Validate())
	c.Equal(spec.Placed{ID: "p2", Name: "Second", Kind: settlement.Town}, *s.PlacedAt(second))
	s.PlacedAt(first).Lat = 20
	c.Equal(20.0, s.Nodes["c1/r2"].Settlements[0].Lat)
	c.Nil(s.PlacedAt("c1/r2/p3"))
	c.Nil(s.PlacedAt("c1/r2/s1"))

	// A name is kept where the spec has the rest of what it says of the place.
	s.SetName(first, "Renamed")
	s.SetName("c1/r2/p9", "Nowhere")
	s.SetName("c1/r2/s1", "Generated")
	c.Equal("Renamed", s.Nodes["c1/r2"].Settlements[0].Name)
	c.Equal(spec.Node{Name: "Generated"}, s.Nodes["c1/r2/s1"])
	c.Equal("Renamed", s.Name(first))
	c.Equal("", s.Name("c1/r2/p9"))
	c.Equal("Generated", s.Name("c1/r2/s1"))
	s.SetName("c1/r2/s1", "")
	c.NoError(s.Validate())
	c.Equal(2, len(s.Nodes), "a node with no name left has an entry")

	// One that is taken out leaves the others with their IDs, and none that is added later takes the ID of another.
	s.RemoveSettlement(first)
	c.Equal([]spec.Placed{{ID: "p2", Name: "Second", Kind: settlement.Town}}, s.Nodes["c1/r2"].Settlements)
	c.Equal(spec.Path("c1/r2/p3"), s.AddSettlement("c1/r2", spec.Placed{}))
	last := spec.Placed{ID: "p" + strconv.Itoa(math.MaxInt)}
	s.SetNode("c1/r4", spec.Node{Settlements: []spec.Placed{{ID: "p1"}, {ID: "p" + strconv.Itoa(math.MaxInt-1)}, last}})
	c.Equal(spec.Path("c1/r4/p2"), s.AddSettlement("c1/r4", spec.Placed{}), "no number is left above the highest")
	s.SetNode("c1/r4", spec.Node{})
	s.RemoveSettlement("c1/r3/p1")
	_, exists := s.Nodes["c1/r3"]
	c.False(exists, "a region with nothing left to say has an entry")

	// One that is generated stays in the spec, as removed.
	s.SetNode("c1/r2/s4", spec.Node{Name: "Kept"})
	s.RemoveSettlement("c1/r2/s4")
	c.Equal(spec.Node{Name: "Kept", Removed: true}, s.Nodes["c1/r2/s4"])
	c.NoError(s.Validate())
}

// TestClone checks that a clone equals the original yet shares none of its pointers, its map or its lists, whichever
// fields the world parameters have.
func TestClone(t *testing.T) {
	c := check.New(t)
	s := spec.New("demo", 1)
	s.SetNode("c1", spec.Node{Name: "One"})
	s.SetNode("c1/r1", spec.Node{Settlements: []spec.Placed{{ID: "p1", Name: "Placed"}}})
	var pointers []reflect.Value
	var fill func(v reflect.Value)
	fill = func(v reflect.Value) {
		for _, field := range v.Fields() {
			switch field.Kind() {
			case reflect.Pointer:
				field.Set(reflect.New(field.Type().Elem()))
				pointers = append(pointers, field)
			case reflect.Struct:
				fill(field)
			default:
				t.Fatalf("Clone and this test need to learn about fields of kind %v", field.Kind())
			}
		}
	}
	fill(reflect.ValueOf(&s.World).Elem())
	clone := s.Clone()
	c.Equal(s, clone)
	var clonePointers []reflect.Value
	var collect func(v reflect.Value)
	collect = func(v reflect.Value) {
		for _, field := range v.Fields() {
			if field.Kind() == reflect.Pointer {
				clonePointers = append(clonePointers, field)
			} else {
				collect(field)
			}
		}
	}
	collect(reflect.ValueOf(&clone.World).Elem())
	for i, pointer := range pointers {
		c.True(pointer.Pointer() != clonePointers[i].Pointer(), "world parameter %d is shared", i)
	}
	clone.SetNode("c1", spec.Node{})
	c.Equal("One", s.Nodes["c1"].Name)
	clone.Nodes["c1/r1"].Settlements[0].Name = "Changed"
	c.Equal("Placed", s.Nodes["c1/r1"].Settlements[0].Name)
}
