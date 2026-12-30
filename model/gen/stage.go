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
	"runtime"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
)

// Version identifies the generation algorithms. It is raised whenever a change to them alters what a spec generates,
// and is stored in the spec so that a world made with another version can be recognized.
const Version = 1

// Stage is one step in generating a map.
type Stage struct {
	// Name identifies the stage in progress reports and names its random stream, so it must not change once worlds
	// have been generated with it.
	Name string
	// Run fills in the part of the map the stage is responsible for, using what earlier stages filled in.
	Run func(*StageCtx) error
}

// StageCtx is what a stage is given to work with.
type StageCtx struct {
	// Context is done when generation has been canceled. A stage should check Canceled between its long steps.
	Context context.Context
	// Spec is the spec of the world being generated. Stages must not change it.
	Spec *spec.Spec
	// Map is the map being generated.
	Map *Map
	// Parent is the map of the node that holds this one, or nil for the world.
	Parent *Map
	// Seed is the stage's own random stream for this node, shared with no other stage or node.
	Seed   seed.Seed
	report func(fraction float64)
}

// Progress reports how much of the stage's work is done, from 0 to 1.
func (c *StageCtx) Progress(fraction float64) {
	if c.report != nil {
		c.report(min(max(fraction, 0), 1))
	}
}

// Canceled returns a non-nil error once generation has been canceled.
func (c *StageCtx) Canceled() error {
	return c.Context.Err()
}

// namesStage is the name of the stage that names what a map shows, which the maps of every level end with.
const namesStage = "names"

// pipelines holds the stages that generate a map of each level, in the order they run.
var pipelines = map[level.Level][]Stage{
	level.World: {
		{Name: "tectonics", Run: tectonics},
		{Name: "elevation", Run: elevation},
		{Name: "temperature", Run: temperature},
		{Name: "winds", Run: winds},
		{Name: "precipitation", Run: precipitation},
		{Name: "hydrology", Run: hydrology},
		{Name: "biomes", Run: biomes},
		{Name: "partition", Run: partition},
		{Name: namesStage, Run: names},
	},
	level.Continent: append(refined(refineContinent),
		Stage{Name: "regions", Run: regions},
		Stage{Name: "cities", Run: cities},
		Stage{Name: "highways", Run: highways},
		Stage{Name: namesStage, Run: nameContinent},
	),
	level.Region: append(refined(refineRegion),
		Stage{Name: "settlements", Run: settlements},
		Stage{Name: "roads", Run: roads},
		Stage{Name: namesStage, Run: nameRegion},
	),
}

// refined returns the stages that the map of every node below the world starts with: the given one, which refines its
// mesh from its parent's, and those that fit the parent's climate, water and biomes to the finer land.
func refined(refine func(*StageCtx) error) []Stage {
	return []Stage{
		{Name: "refine", Run: refine},
		{Name: "climate", Run: downscale},
		{Name: "hydrology", Run: drainPinned},
		{Name: "biomes", Run: biomes},
	}
}

// pinning says how the maps of one level treat the water of their parents' maps and their own.
type pinning struct {
	// rivers is what counts as a river, which is less the finer the map.
	rivers riverLimits
	// course is the least flow, in cubic meters a second, that the parent's map must have in a cell for the way its
	// water runs on from there to be kept. Smaller flows find their own way over the finer relief.
	course float64
}

var pinnings = map[level.Level]pinning{
	level.Continent: {rivers: riverLimits{flow: 60, basin: 3000}, course: 150},
	level.Region:    {rivers: riverLimits{flow: 5, basin: 200}, course: 20},
}

// parallel splits the indexes [0, n) into contiguous ranges and calls fn with each range on a goroutine of its own,
// returning once all have finished. What fn computes for an index must not depend on what it computes for any other,
// so that the way the indexes are split cannot change the result.
func parallel(n int, fn func(start, end int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		fn(0, n)
		return
	}
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { fn(i*n/workers, (i+1)*n/workers) })
	}
	wg.Wait()
}
