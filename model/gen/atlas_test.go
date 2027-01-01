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
	"context"
	"errors"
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

// TestAtlasCancellation checks that a call whose context is canceled starts nothing if it was canceled already, and
// otherwise returns without waiting for the stage that is running, which is stopped unless another call is waiting
// for it. What the tiers whose stages had all run made is kept, so that only the rest is generated the next time the
// node is asked for. A stage that nothing stopped is not run again, whatever error it returns.
func TestAtlasCancellation(t *testing.T) {
	c := check.New(t)
	var early, late atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	stopped := make(chan struct{}, 1)
	a := newAtlas(testSpec(), map[level.Level][]Stage{
		level.World: {
			{Name: "early", Run: func(*StageCtx) error {
				early.Add(1)
				return nil
			}},
			{Name: "late", tier: placesTier, Run: func(ctx *StageCtx) error {
				late.Add(1)
				entered <- struct{}{}
				select {
				case <-release:
					return nil
				case <-ctx.Context.Done():
					stopped <- struct{}{}
					return ctx.Canceled()
				}
			}},
		},
	})
	// start asks for the world on another goroutine, and returns what waits for the answer.
	start := func(ctx context.Context, progress Progress) (wait func() (*Map, error)) {
		var m *Map
		var err error
		var wg sync.WaitGroup
		wg.Go(func() { m, err = a.Node(ctx, spec.WorldPath, progress) })
		return func() (*Map, error) {
			wg.Wait()
			return m, err
		}
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(int32(0), early.Load())

	// The only call that is waiting for a stage is canceled, which stops the stage.
	ctx, cancel = context.WithCancel(t.Context())
	wait := start(ctx, nil)
	<-entered
	cancel()
	_, err = wait()
	c.True(isCancellation(err))
	<-stopped
	c.Nil(a.Ready(spec.WorldPath))

	// The first tier is not generated again. Of two calls that are waiting for the stage of the second, one is
	// canceled, which leaves the stage running for the other.
	ctx, cancel = context.WithCancel(t.Context())
	wait = start(ctx, nil)
	<-entered
	watching := make(chan struct{}, 1)
	other := start(t.Context(), func(spec.Path, string, float64) {
		select {
		case watching <- struct{}{}:
		default:
		}
	})
	<-watching
	cancel()
	_, err = wait()
	c.True(isCancellation(err))
	release <- struct{}{}
	m, err := other()
	c.NoError(err)
	c.NotNil(m)
	c.Equal(int32(1), early.Load())
	c.Equal(int32(2), late.Load())
	c.Equal(0, len(stopped))
	c.True(a.Ready(spec.WorldPath) == m)

	// A stage that gives up of its own accord fails the call, since nothing stopped it.
	var gaveUp atomic.Int32
	own := newAtlas(testSpec(), map[level.Level][]Stage{
		level.World: {{Name: "early", Run: func(*StageCtx) error {
			if gaveUp.Add(1) == 1 {
				return context.Canceled
			}
			return nil
		}}},
	})
	_, err = own.Node(t.Context(), spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(int32(1), gaveUp.Load())
}

func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// TestReviseWhileGenerating checks that a stage that is running when an atlas is revised goes on for the revised atlas,
// even if that is revised again before anything is asked of it, unless the change to the spec bears on what the stage
// was told or on what its map is made from, in which case it is stopped once nothing is waiting for it. Forgetting a
// node lets go of what a revised atlas has to start it from.
func TestReviseWhileGenerating(t *testing.T) {
	c := check.New(t)
	var lock sync.Mutex
	ran := make(map[string]int)
	count := func(key string) int {
		lock.Lock()
		defer lock.Unlock()
		return ran[key]
	}
	var holdAt atomic.Pointer[string]
	entered := make(chan struct{})
	release := make(chan struct{})
	stopped := make(chan struct{}, 1)
	// stage returns a stage that counts its runs, and waits to be released or stopped if it is the continent's stage
	// to hold at.
	stage := func(name string, at tier, run func(ctx *StageCtx)) Stage {
		return Stage{Name: name, tier: at, Run: func(ctx *StageCtx) error {
			lock.Lock()
			ran[string(ctx.Map.Path)+" "+name]++
			lock.Unlock()
			if run != nil {
				run(ctx)
			}
			if hold := holdAt.Load(); ctx.Map.Path == spec.WorldPath || hold == nil || *hold != name {
				return nil
			}
			entered <- struct{}{}
			select {
			case <-release:
				return nil
			case <-ctx.Context.Done():
				stopped <- struct{}{}
				return ctx.Canceled()
			}
		}}
	}
	stages := []Stage{
		stage("land", terrainTier, nil),
		stage("towns", placesTier, nil),
		stage(namesStage, namesTier, func(ctx *StageCtx) { ctx.Map.Name = ctx.Name(ctx.Map.Path) }),
	}
	for _, one := range []struct {
		change func(s *spec.Spec)
		name   string
		at     string
		goesOn bool
	}{
		{
			name:   "the world's name, which the continent's towns are not made from",
			at:     "towns",
			change: func(s *spec.Spec) { s.SetName(spec.WorldPath, "Renamed") },
			goesOn: true,
		},
		{
			name:   "the continent's seed, which the land under its towns is made from",
			at:     "towns",
			change: func(s *spec.Spec) { s.SetNode("c1", spec.Node{Reroll: 1}) },
		},
		{
			name:   "the world's name, which is on the map that the continent's names are made from",
			at:     namesStage,
			change: func(s *spec.Spec) { s.SetName(spec.WorldPath, "Renamed") },
		},
		{
			name:   "the continent's name, which its names stage was told",
			at:     namesStage,
			change: func(s *spec.Spec) { s.SetName("c1", "Renamed") },
		},
	} {
		s := testSpec()
		a := newAtlas(s, map[level.Level][]Stage{level.World: stages, level.Continent: stages})
		lock.Lock()
		clear(ran)
		lock.Unlock()
		ctx, cancel := context.WithCancel(t.Context())
		var wg sync.WaitGroup
		holdAt.Store(&one.at)
		wg.Go(func() {
			_, err := a.Node(ctx, "c1", nil)
			c.True(isCancellation(err), one.name)
		})
		<-entered
		holdAt.Store(nil)
		one.change(s)
		a = a.Revise(s).Revise(s)
		a.lock.Lock()
		kept := len(a.nodes["c1"].held)
		a.lock.Unlock()
		cancel()
		wg.Wait()
		want := 1
		if one.goesOn {
			if kept != 1 {
				t.Fatalf("the revised atlas keeps %d makings going after a change to %s", kept, one.name)
			}
			release <- struct{}{}
		} else {
			if kept != 0 {
				t.Fatalf("the revised atlas keeps %d makings going after a change to %s", kept, one.name)
			}
			<-stopped
			want = 2
		}
		m, err := a.Node(t.Context(), "c1", nil)
		c.NoError(err, one.name)
		c.Equal(s.Name("c1"), m.Name, one.name)
		c.Equal(s.Name(spec.WorldPath), m.Parent.Name, one.name)
		c.Equal(want, count("c1 "+one.at), one.name)
		c.Equal(1, count(" land"), one.name)
		c.Equal(0, len(stopped), one.name)
	}

	s := testSpec()
	a := newAtlas(s, map[level.Level][]Stage{level.World: stages, level.Continent: stages})
	m, err := a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	a = a.Revise(s)
	a.Forget("c1")
	again, err := a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	c.True(again != m)
	c.True(again.Parent == m.Parent)
}

// TestAtlasSize checks that an atlas counts once what the tiers of a node's map share with each other and with the map
// it had before the spec was last changed, and counts both maps where the change left them nothing to share.
func TestAtlasSize(t *testing.T) {
	c := check.New(t)
	const land = 8 << 20
	s := testSpec()
	a := newAtlas(s, map[level.Level][]Stage{level.World: {
		{Name: "land", Run: func(ctx *StageCtx) error {
			ctx.Map.Elevation = make([]float64, land/8)
			return nil
		}},
		{Name: namesStage, tier: namesTier, Run: func(ctx *StageCtx) error {
			ctx.Map.Name = ctx.Name(ctx.Map.Path)
			return nil
		}},
	}})
	c.Equal(int64(0), a.Size(spec.WorldPath))
	generated := func() int64 {
		_, err := a.Node(t.Context(), spec.WorldPath, nil)
		c.NoError(err)
		return a.Size(spec.WorldPath)
	}
	first := generated()
	c.True(first >= land && first < 2*land, "a map with %d bytes of land is said to take %d", land, first)
	s.SetName(spec.WorldPath, "Renamed")
	a = a.Revise(s)
	named := generated()
	c.True(named < first+land/8, "a map and the same one by another name are said to take %d bytes", named)
	s.Seed = "other"
	a = a.Revise(s)
	other := generated()
	c.True(other >= 2*land && other < 3*land, "two maps with %d bytes of land each are said to take %d", land, other)
}

// TestChildSizes checks that a map says about how much memory the maps of its continents or its regions take before
// there are any, and that it says no less than they do.
func TestChildSizes(t *testing.T) {
	c := check.New(t)
	a := NewAtlas(smallWorld("sizes"))
	world, err := a.Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	continent, err := a.Node(t.Context(), "c1", nil)
	c.NoError(err)
	if len(continent.Regions) < 3 {
		t.Fatalf("the continent has %d regions", len(continent.Regions))
	}
	near := func(path spec.Path, said int64) {
		_, err = a.Node(t.Context(), path, nil)
		c.NoError(err)
		takes := a.Size(path)
		c.True(said >= takes && said < takes+takes/4, "the map of %q is said to take %d bytes and takes %d", path, said, takes)
	}
	sizes := world.ChildSizes()
	c.Equal(len(world.Continents), len(sizes))
	near("c1", sizes[0])
	sizes = continent.ChildSizes()
	c.Equal(len(continent.Regions), len(sizes))
	// The largest region and the smallest are the first and the last.
	for _, i := range []int{0, len(sizes) - 1} {
		near(spec.Path("c1").Child(continent.Regions[i].ID), sizes[i])
	}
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
	// The seed of a node bears on the map of another if any of its cells has a say in that map. That is so of the
	// region beside and of the continent beside, and not of the region apart.
	beside, apart, _ := sayOf(continent, own)
	neighbor, _, _ := sayOf(world, "c1")
	if beside == "" || apart == "" || neighbor == "" {
		t.Fatalf("the region has %q beside it and %q apart from it, and the continent has %q beside it", beside, apart,
			neighbor)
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
		{name: "generating a region beside it afresh", change: reroll(beside), again: [3]tier{kept, kept, terrainTier}},
		{name: "generating a region apart from it afresh", change: reroll(apart), again: [3]tier{kept, kept, kept}},
		{
			name:   "generating the continent afresh",
			change: reroll("c1"),
			again:  [3]tier{namesTier, terrainTier, terrainTier},
		},
		{
			name:   "generating a continent beside it afresh",
			change: reroll(neighbor),
			again:  [3]tier{namesTier, terrainTier, terrainTier},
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
			before := s.Clone()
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

			// Going back to the spec as it was generates nothing: the maps are the ones there were.
			back := revised.Revise(before)
			for i, path := range paths {
				c.True(back.Ready(path) == had[i], "the map of %q as it was is not ready", path)
			}
		})
	}

	// Only the maps of the spec as it was before the last change are kept, not those of the spec before that.
	once, twice := base.Clone(), base.Clone()
	once.SetName(village, "Highgate")
	twice.SetName(village, "Lowgate")
	second := first.Revise(once)
	generate(t, second)
	third := second.Revise(twice)
	generate(t, third)
	check.New(t).Nil(third.Revise(base).Ready(own), "the map of two changes ago was kept")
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
