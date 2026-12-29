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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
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

// TestAtlasCancellation checks that a canceled generation keeps nothing, so that the node is generated afresh the next
// time it is asked for.
func TestAtlasCancellation(t *testing.T) {
	c := check.New(t)
	var runs int
	a := newAtlas(testSpec(), map[level.Level][]Stage{
		level.World: {{Name: "a", Run: func(ctx *StageCtx) error {
			runs++
			return ctx.Canceled()
		}}},
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(0, runs)

	ctx, cancel = context.WithCancel(t.Context())
	a.pipelines[level.World] = append([]Stage{{Name: "cancel", Run: func(*StageCtx) error {
		cancel()
		return nil
	}}}, a.pipelines[level.World]...)
	_, err = a.Node(ctx, spec.WorldPath, nil)
	c.True(isCancellation(err))
	c.Equal(0, runs)

	a.pipelines[level.World] = a.pipelines[level.World][1:]
	var m *Map
	m, err = a.Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	c.NotNil(m)
	c.Equal(1, runs)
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
