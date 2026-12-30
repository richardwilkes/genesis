// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/errs"
)

func testSpec() *spec.Spec {
	s := spec.New("atlas", Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	return s
}

func TestAtlasNode(t *testing.T) {
	c := check.New(t)
	var runs atomic.Int32
	seeds := make(map[string]seed.Seed)
	record := func(name string) Stage {
		return Stage{Name: name, Run: func(ctx *StageCtx) error {
			runs.Add(1)
			seeds[string(ctx.Map.Path)+":"+name] = ctx.Seed
			ctx.Progress(0.5)
			if (ctx.Map.Path == spec.WorldPath) != (ctx.Parent == nil) {
				return errs.New("only the world has no parent")
			}
			return nil
		}}
	}
	s := testSpec()
	a := newAtlas(s, map[level.Level][]Stage{
		level.World:     {record("a"), record("b")},
		level.Continent: {record("a")},
	})
	type report struct {
		path     spec.Path
		stage    string
		fraction float64
	}
	var reports []report
	progress := func(path spec.Path, stage string, fraction float64) {
		reports = append(reports, report{path: path, stage: stage, fraction: fraction})
	}

	// Asking for a continent generates the world first, and each stage of each node gets a seed of its own.
	continent, err := a.Node(t.Context(), "c1", progress)
	c.NoError(err)
	c.Equal(int32(3), runs.Load())
	c.Equal(spec.Path("c1"), continent.Path)
	c.Equal(s.NodeSeed("c1"), continent.Seed)
	c.Equal(map[string]seed.Seed{
		":a":   s.NodeSeed(spec.WorldPath).Derive("a"),
		":b":   s.NodeSeed(spec.WorldPath).Derive("b"),
		"c1:a": s.NodeSeed("c1").Derive("a"),
	}, seeds)
	c.Equal([]report{
		{path: "", stage: "a", fraction: 0},
		{path: "", stage: "a", fraction: 0.25},
		{path: "", stage: "b", fraction: 0.5},
		{path: "", stage: "b", fraction: 0.75},
		{path: "", stage: "", fraction: 1},
		{path: "c1", stage: "a", fraction: 0},
		{path: "c1", stage: "a", fraction: 0.5},
		{path: "c1", stage: "", fraction: 1},
	}, reports)

	// Both maps are kept.
	var again, world *Map
	again, err = a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	c.True(again == continent)
	world, err = a.Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	c.Equal(10*(1<<(2*spec.MinWorldMeshLevel))+2, len(world.Mesh.Pos))
	c.Equal(int32(3), runs.Load())

	// A map that the atlas is told to forget is generated afresh, as are those below it, and the maps above it are not.
	a.Forget("c1")
	again, err = a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	c.True(again != continent)
	c.True(again.Parent == world)
	c.Equal(int32(4), runs.Load())
	a.Forget(spec.WorldPath)
	again, err = a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	c.True(again.Parent != world, "the map of a continent outlived that of its world")
	c.Equal(int32(7), runs.Load())

	// The atlas works from its own copy of the spec.
	s.Seed = "changed"
	c.Equal(world.Seed, a.spec.NodeSeed(spec.WorldPath))

	_, err = a.Node(t.Context(), "c1/r1", nil)
	c.HasError(err)
	_, err = a.Node(t.Context(), "bad", nil)
	c.HasError(err)
}

// TestAtlasCancellation checks that a canceled generation keeps what the tiers whose stages had all run made of the
// map and nothing else, so that only the rest is generated the next time the node is asked for.
func TestAtlasCancellation(t *testing.T) {
	c := check.New(t)
	var early, late int
	stop := func() {}
	a := newAtlas(testSpec(), map[level.Level][]Stage{
		level.World: {
			{Name: "early", Run: func(ctx *StageCtx) error {
				early++
				return ctx.Canceled()
			}},
			{Name: "late", tier: placesTier, Run: func(ctx *StageCtx) error {
				late++
				stop()
				return ctx.Canceled()
			}},
		},
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(0, early)

	ctx, cancel = context.WithCancel(t.Context())
	a.pipelines[level.World] = append([]Stage{{Name: "cancel", Run: func(*StageCtx) error {
		cancel()
		return nil
	}}}, a.pipelines[level.World]...)
	_, err = a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(0, early)

	// Canceled in a later tier, the first is not generated again.
	a.pipelines[level.World] = a.pipelines[level.World][1:]
	ctx, stop = context.WithCancel(t.Context())
	_, err = a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(1, early)
	c.Equal(1, late)
	c.Nil(a.Ready(spec.WorldPath))
	stop = func() {}
	var m *Map
	m, err = a.Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	c.NotNil(m)
	c.Equal(1, early)
	c.Equal(2, late)
	c.True(a.Ready(spec.WorldPath) == m)
}

// TestReviseWhileGenerating checks that an atlas revised from one that is still generating starts from what that one
// had finished of each map, and from what it had yet to look at, and that forgetting a node lets go of both.
func TestReviseWhileGenerating(t *testing.T) {
	c := check.New(t)
	var worldLands, continentLands atomic.Int32
	var hold atomic.Bool
	entered := make(chan struct{})
	stages := []Stage{
		{Name: "land", Run: func(ctx *StageCtx) error {
			if ctx.Map.Path == spec.WorldPath {
				worldLands.Add(1)
			} else {
				continentLands.Add(1)
			}
			return nil
		}},
		{Name: namesStage, tier: namesTier, Run: func(ctx *StageCtx) error {
			ctx.Map.Name = ctx.Name(ctx.Map.Path)
			if ctx.Map.Path == spec.WorldPath && hold.Load() {
				entered <- struct{}{}
				<-ctx.Context.Done()
			}
			return ctx.Canceled()
		}},
	}
	// interrupted has the atlas generate the continent, waits for it to get as far as naming the world, and returns
	// the atlas that it is revised to for the spec then, having canceled the generation.
	interrupted := func(a *Atlas, s *spec.Spec) *Atlas {
		ctx, cancel := context.WithCancel(t.Context())
		var wg sync.WaitGroup
		hold.Store(true)
		wg.Go(func() {
			_, err := a.Node(ctx, "c1", nil)
			c.True(isCancellation(err))
		})
		<-entered
		revised := a.Revise(s)
		cancel()
		wg.Wait()
		hold.Store(false)
		return revised
	}
	generate := func(a *Atlas) *Map {
		m, err := a.Node(t.Context(), "c1", nil)
		c.NoError(err)
		return m
	}
	s := testSpec()

	// The world's land was there when the atlas was revised, though its map was not.
	a := interrupted(newAtlas(s, map[level.Level][]Stage{level.World: stages, level.Continent: stages}), s)
	generate(a)
	c.Equal(int32(1), worldLands.Load())
	c.Equal(int32(1), continentLands.Load())

	// The continent's map was waiting for the world's when the atlas was revised a second time, so that no one had
	// looked at what the first revision had to start it from.
	s.SetName(spec.WorldPath, "Renamed")
	a = interrupted(a.Revise(s), s)
	m := generate(a)
	c.Equal("Renamed", m.Parent.Name)
	c.Equal(int32(1), worldLands.Load())
	c.Equal(int32(1), continentLands.Load())

	a = a.Revise(s)
	a.Forget("c1")
	c.True(generate(a) != m)
	c.Equal(int32(1), worldLands.Load())
	c.Equal(int32(2), continentLands.Load())
}

// watched returns the pipelines with each stage made to add the path of its node and its name to ran when it is run.
func watched(ran *[]string) map[level.Level][]Stage {
	all := make(map[level.Level][]Stage, len(pipelines))
	for at, stages := range pipelines {
		stages = slices.Clone(stages)
		for i := range stages {
			stage := stages[i]
			stages[i].Run = func(ctx *StageCtx) error {
				*ran = append(*ran, string(ctx.Map.Path)+" "+stage.Name)
				return stage.Run(ctx)
			}
		}
		all[at] = stages
	}
	return all
}

// TestRevise checks that an atlas revised for a change to the spec runs only the stages that the change bears on, that
// its maps are those that a new atlas generates for the spec, and that the maps it was revised from are left as they
// were.
func TestRevise(t *testing.T) {
	// kept is for a map that none of the stages run again for.
	const kept = tierCount
	// The maps are those of the world, of a continent and of the smallest of its regions with a city. All three are
	// coarse, which keeps the test quick.
	var ran []string
	base := smallWorld("hydrology")
	base.World.MeshLevel.Continent = new(6)
	base.World.MeshLevel.Region = new(9)
	first := newAtlas(base, watched(&ran))
	paths := []spec.Path{spec.WorldPath, "c1", ""}
	generate := func(t *testing.T, a *Atlas) []*Map {
		t.Helper()
		all := make([]*Map, len(paths))
		for i, path := range paths {
			var err error
			if all[i], err = a.Node(t.Context(), path, nil); err != nil {
				t.Fatal(err)
			}
			if i == 1 && paths[2] == "" {
				regions := all[i].Regions
				at := len(regions) - 1
				for at >= 0 && len(regions[at].Cities) == 0 {
					at--
				}
				if at < 0 {
					t.Fatal("no region has a city")
				}
				paths[2] = path.Child(regions[at].ID)
			}
		}
		return all
	}
	digests := func(all []*Map) []string {
		list := make([]string, len(all))
		for i, m := range all {
			list[i] = digest(m)
		}
		return list
	}
	before := generate(t, first)
	was := digests(before)
	world, continent, region := before[0], before[1], before[2]
	if len(world.Continents) < 2 || len(continent.Regions) < 2 || len(region.Settlements) < 3 {
		t.Fatalf("the world has %d continents, the first of them %d regions and the region %d settlements",
			len(world.Continents), len(continent.Regions), len(region.Settlements))
	}
	own := paths[2]
	city := own.Child(region.Settlements[0].ID)
	village := own.Child(region.Settlements[len(region.Settlements)-1].ID)
	other := spec.Path("c1").Child(continent.Regions[0].ID)
	if other == own {
		other = spec.Path("c1").Child(continent.Regions[1].ID)
	}
	lat, lon := region.Mesh.Pos[region.Settlements[len(region.Settlements)-2].Cell].LatLon()
	name := func(path spec.Path) func(s *spec.Spec) {
		return func(s *spec.Spec) { s.SetName(path, "Highgate") }
	}
	remove := func(path spec.Path) func(s *spec.Spec) {
		return func(s *spec.Spec) { s.RemoveSettlement(path) }
	}
	reroll := func(path spec.Path) func(s *spec.Spec) {
		return func(s *spec.Spec) { s.SetNode(path, spec.Node{Reroll: 1}) }
	}
	add := func(to spec.Path, kind settlement.Kind) func(s *spec.Spec) {
		return func(s *spec.Spec) { s.AddSettlement(to, spec.Placed{Lat: lat, Lon: lon, Kind: kind}) }
	}
	for _, one := range []struct {
		name string
		// given is what the spec has before the change, if anything.
		given  func(s *spec.Spec)
		change func(s *spec.Spec)
		// again holds the first tier whose stages run again for each of the maps, or kept.
		again [3]tier
	}{
		{
			name:   "saving with another version",
			change: func(s *spec.Spec) { s.GenVersion++ },
			again:  [3]tier{kept, kept, kept},
		},
		{name: "naming a village", change: name(village), again: [3]tier{kept, kept, namesTier}},
		{
			name:   "naming a village of another region",
			change: name(other.Child("s999")),
			again:  [3]tier{kept, kept, kept},
		},
		{name: "naming a city", change: name(city), again: [3]tier{kept, namesTier, namesTier}},
		{name: "naming the region", change: name(own), again: [3]tier{kept, namesTier, namesTier}},
		{name: "naming another region", change: name(other), again: [3]tier{kept, namesTier, namesTier}},
		{name: "naming the continent", change: name("c1"), again: [3]tier{namesTier, namesTier, namesTier}},
		{name: "naming another continent", change: name("c2"), again: [3]tier{namesTier, namesTier, namesTier}},
		{name: "naming the world", change: name(spec.WorldPath), again: [3]tier{namesTier, namesTier, namesTier}},
		{name: "removing a village", change: remove(village), again: [3]tier{kept, kept, placesTier}},
		{name: "removing a city", change: remove(city), again: [3]tier{kept, placesTier, placesTier}},
		{name: "adding a village", change: add(own, settlement.Village), again: [3]tier{kept, kept, placesTier}},
		{
			name:   "adding a village to another region",
			change: add(other, settlement.Village),
			again:  [3]tier{kept, kept, kept},
		},
		{name: "adding a city", change: add(own, settlement.City), again: [3]tier{kept, placesTier, placesTier}},
		{
			name:   "adding a city to another region",
			change: add(other, settlement.City),
			again:  [3]tier{kept, placesTier, placesTier},
		},
		{
			name:   "naming a village that was added",
			given:  add(own, settlement.Village),
			change: name(own.Child("p1")),
			again:  [3]tier{kept, kept, namesTier},
		},
		{
			name:   "naming a city that was added",
			given:  add(own, settlement.City),
			change: name(own.Child("p1")),
			again:  [3]tier{kept, namesTier, namesTier},
		},
		{name: "generating the region afresh", change: reroll(own), again: [3]tier{kept, kept, terrainTier}},
		{name: "generating another region afresh", change: reroll(other), again: [3]tier{kept, kept, kept}},
		{
			name:   "generating the continent afresh",
			change: reroll("c1"),
			again:  [3]tier{namesTier, terrainTier, terrainTier},
		},
		{
			name:   "generating another continent afresh",
			change: reroll("c2"),
			again:  [3]tier{namesTier, namesTier, namesTier},
		},
		{
			name:   "changing a world parameter",
			change: func(s *spec.Spec) { s.World.Moisture = new(1.1) },
			again:  [3]tier{terrainTier, terrainTier, terrainTier},
		},
	} {
		t.Run(one.name, func(t *testing.T) {
			c := check.New(t)
			from, had, digested := first, before, was
			s := base.Clone()
			if one.given != nil {
				one.given(s)
				from = first.Revise(s)
				had = generate(t, from)
				digested = digests(had)
			}
			one.change(s)
			revised := from.Revise(s)

			// A map is ready if neither it nor a map above it has anything to generate.
			ready := true
			for i, path := range paths {
				if ready = ready && one.again[i] == kept; ready {
					c.True(revised.Ready(path) == had[i], "the map of %q is not ready", path)
				} else {
					c.Nil(revised.Ready(path), "the map of %q is ready", path)
				}
			}

			ran = nil
			after := generate(t, revised)
			var want []string
			for i, path := range paths {
				for _, stage := range pipelines[path.Level()] {
					if stage.tier >= one.again[i] {
						want = append(want, string(path)+" "+stage.Name)
					}
				}
				c.Equal(one.again[i] == kept, after[i] == had[i], "the map of %q", path)
				c.True(i == 0 || after[i].Parent == after[i-1], "the map of %q is not on that of its parent", path)
			}
			c.Equal(want, ran)
			c.Equal(digests(generate(t, NewAtlas(s))), digests(after))
			c.Equal(digested, digests(had))
		})
	}
}

// TestAtlasConcurrentCallers checks that callers asking for the same node at once share one generation.
func TestAtlasConcurrentCallers(t *testing.T) {
	c := check.New(t)
	var runs atomic.Int32
	release := make(chan struct{})
	a := newAtlas(testSpec(), map[level.Level][]Stage{
		level.World: {{Name: "a", Run: func(*StageCtx) error {
			runs.Add(1)
			<-release
			return nil
		}}},
	})
	const callers = 8
	maps := make([]*Map, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			m, err := a.Node(t.Context(), spec.WorldPath, nil)
			if err == nil {
				maps[i] = m
			}
		})
	}
	close(release)
	wg.Wait()
	c.Equal(int32(1), runs.Load())
	for _, m := range maps {
		c.True(m != nil && m == maps[0])
	}
}
