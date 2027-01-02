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
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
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
	// tier is the tier the stage is of. The stages of a pipeline are in the order of their tiers.
	tier tier
}

// tier groups the stages of a pipeline by what a change to the spec has run again. When one stage of a tier has to
// run again, all of that tier and of the tiers after it do, on a copy of the map as it stood before them, and the
// stages of the tiers before it do not. Two rules make that sound. A stage sees the parent's map as it stood once the
// parent's stages of its own tier had run, so it cannot depend on what a later tier put there. And a stage must not
// change a layer that a stage of an earlier tier filled in, though it may change what the map says of its features,
// of which each tier has lists of its own.
type tier uint8

const (
	// terrainTier is for the stages that make the land, its climate and its water, and divide it up. They go by the
	// seeds and the world parameters alone.
	terrainTier tier = iota
	// placesTier is for the stages that put people on the land, which the spec adds places to and removes them from.
	placesTier
	// namesTier is for the stage that names what a map shows, which the spec gives names of its own.
	namesTier
	tierCount
)

// StageCtx is what a stage is given to work with. Its methods are for the goroutine that the stage is run on.
type StageCtx struct {
	// Context is done when generation has been canceled. A stage should check Canceled between its long steps.
	Context context.Context
	// Map is the map being generated.
	Map *Map
	// Parent is the map of the node that holds this one, as it stood once its stages of this stage's tier had run. It
	// is nil for the world.
	Parent *Map
	// Seed is the stage's own random stream for this node, shared with no other stage or node.
	Seed seed.Seed
	// spec is the spec of the world being generated. A stage reads it through the methods that note what it was told.
	spec *spec.Spec
	// note is called with each thing a stage is told of the spec. It may be nil.
	note   func(told)
	report func(fraction float64)
	// kept is what the stages of the map's tier share of what they work out. It is made when it is first wanted.
	kept *workings
}

// workings is what a stage of a map works out that a later stage of the same tier wants as well. It is let go once
// the tier is done.
type workings struct {
	lineage *sphere.Lineage
	descent *descent
}

// lineage returns the lineage of the map's mesh, which the stages of a tier work out once between them.
func (c *StageCtx) lineage() *sphere.Lineage {
	if c.kept == nil {
		c.kept = &workings{}
	}
	if c.kept.lineage == nil {
		c.kept.lineage = c.Map.Mesh.Lineage()
	}
	return c.kept.lineage
}

// descent returns what brings the layers of the parent's map down to the map's mesh, which the stages of a tier work
// out once between them.
func (c *StageCtx) descent() *descent {
	lineage := c.lineage()
	if c.kept.descent == nil {
		c.kept.descent = newDescent(c.Parent.Mesh, c.Map.Mesh, lineage)
	}
	return c.kept.descent
}

// letGo has the tier keep nothing of what its stages have worked out so far, so that a stage which wants it after
// that works it out again. It is for a stage that wants no more of it and has work ahead that takes much memory.
func (c *StageCtx) letGo() {
	if c.kept != nil {
		*c.kept = workings{}
	}
}

// question is a kind of thing that the spec says of a node.
type question uint8

const (
	nameQuestion question = iota
	removedQuestion
	addedQuestion
	citiesQuestion
	seedQuestion
	paramsQuestion
)

// told is one thing that the stages of a tier were told of the spec: what was asked of the node at path, and the
// answer as text, which is what is compared with the answer that another spec gives and what a cache keeps.
type told struct {
	answer string
	path   spec.Path
	asked  question
}

// tell returns what the spec says in answer to a question about the node at path.
func tell(s *spec.Spec, asked question, path spec.Path) told {
	one := told{path: path, asked: asked}
	switch asked {
	case nameQuestion:
		one.answer = s.Name(path)
	case removedQuestion:
		one.answer = strconv.FormatBool(s.Nodes[path].Removed)
	case addedQuestion, citiesQuestion:
		one.answer = fmt.Sprintf("%#v", addedTo(s, path, asked == citiesQuestion))
	case seedQuestion:
		one.answer = strconv.FormatUint(uint64(s.NodeSeed(path)), 16)
	case paramsQuestion:
		one.answer = fmt.Sprintf("%#v", s.Params())
	}
	return one
}

// holds returns whether the spec says the same.
func (t *told) holds(s *spec.Spec) bool {
	return tell(s, t.asked, t.path) == *t
}

// Name returns the name that the spec gives the node at path in place of the one generated for it, which is empty if
// it gives none.
func (c *StageCtx) Name(path spec.Path) string {
	c.noted(nameQuestion, path)
	return c.spec.Name(path)
}

// Removed returns whether the spec removes the settlement at path.
func (c *StageCtx) Removed(path spec.Path) bool {
	c.noted(removedQuestion, path)
	return c.spec.Nodes[path].Removed
}

// Added returns the settlements that the spec adds to the region at path, or only the cities among them. They come
// without the names that the spec gives them, which Name returns, so that a stage that places them does not depend on
// what they are called.
func (c *StageCtx) Added(region spec.Path, citiesOnly bool) []spec.Placed {
	if citiesOnly {
		c.noted(citiesQuestion, region)
	} else {
		c.noted(addedQuestion, region)
	}
	return addedTo(c.spec, region, citiesOnly)
}

func addedTo(s *spec.Spec, region spec.Path, citiesOnly bool) []spec.Placed {
	var added []spec.Placed
	for _, one := range s.Nodes[region].Settlements {
		if !citiesOnly || one.Kind == settlement.City {
			one.Name = ""
			added = append(added, one)
		}
	}
	return added
}

// NodeSeed returns the seed of the node at path.
func (c *StageCtx) NodeSeed(path spec.Path) seed.Seed {
	c.noted(seedQuestion, path)
	return c.spec.NodeSeed(path)
}

func (c *StageCtx) noted(asked question, path spec.Path) {
	if c.note != nil {
		c.note(tell(c.spec, asked, path))
	}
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
		{Name: namesStage, Run: names, tier: namesTier},
	},
	level.Continent: append(refined(refineContinent),
		Stage{Name: "regions", Run: regions},
		Stage{Name: "cities", Run: cities, tier: placesTier},
		Stage{Name: "highways", Run: highways, tier: placesTier},
		Stage{Name: namesStage, Run: nameContinent, tier: namesTier},
	),
	level.Region: append(refined(refineRegion),
		Stage{Name: "settlements", Run: settlements, tier: placesTier},
		Stage{Name: "roads", Run: roads, tier: placesTier},
		Stage{Name: namesStage, Run: nameRegion, tier: namesTier},
	),
}

// refined returns the stages that the map of every node below the world starts with: the given one, which refines its
// mesh from its parent's, and those that fit the parent's climate, water and biomes to the finer land.
func refined(refine func(*StageCtx) error) []Stage {
	return []Stage{
		{Name: refineStage, Run: refine},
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
	// edge is whether water runs off the edge of the map only from the land beside it: from the cells nearest to
	// the cell of the parent's that a cell at the edge is nearest to, or to one beside that. The rest then drains
	// to what the map shows, so it is only for a map that keeps every course.
	edge bool
	// carry is whether what a course carries is taken from the parent's map, whatever the map itself gathers along it:
	// what leaves the cell that the course starts from there, and more by the end of the course by its share of what
	// the cell that it ends at adds to the water that reaches it. A river is then as large in the maps of siblings
	// where they overlap as it is in the parent's. A stream that the map finds for itself then carries no more than
	// the course that it runs into does where they meet.
	carry bool
}

// A region keeps the way on from every cell of its continent's, only the land beside its edge drains off it, and
// what its courses carry is taken from the continent's map, so that the maps of regions that meet drain alike where
// they do and have rivers of the same size. Continents meet only at sea.
var pinnings = map[level.Level]pinning{
	level.Continent: {rivers: riverLimits{flow: 60, basin: 3000}, course: 150},
	level.Region:    {rivers: riverLimits{flow: 5, basin: 200}, course: 0, edge: true, carry: true},
}

// parallelTurns is how many ranges parallel splits the indexes into for each goroutine that takes them.
const parallelTurns = 8

// parallel splits the indexes [0, n) into contiguous ranges and calls fn with each range, on as many goroutines as
// there are cores, returning once all have finished. A goroutine takes the next range that is left once it is done
// with one, so that a core which is slower than the others, or busy with something else, holds up no more than a
// range. What fn computes for an index must not depend on what it computes for any other, so that the way the indexes
// are split cannot change the result.
func parallel(n int, fn func(start, end int)) {
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers <= 1 {
		fn(0, n)
		return
	}
	size := max(n/(workers*parallelTurns), 1)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				start := int(next.Add(int64(size))) - size
				if start >= n {
					return
				}
				fn(start, min(start+size, n))
			}
		})
	}
	wg.Wait()
}
