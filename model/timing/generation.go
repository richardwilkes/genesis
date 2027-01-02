// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package timing

import (
	"bufio"
	"cmp"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// worldRuns is how many times the map of the world is generated, of which the report has the quickest. It is the
	// first thing that the program does, and so what differs the most from one run to the next.
	worldRuns = 3
	// storedRegions is the most regions whose own maps the cache is given, to tell what one takes to write and to
	// read.
	storedRegions = 10
	// worldSubject is the subject of the rows of the world's map, whose path is empty.
	worldSubject = "world"
)

// stageTime is how long a stage of a map's generation took, by the clock and by the processors.
type stageTime struct {
	name string
	wall time.Duration
	cpu  time.Duration
}

// mapTime is what a map took to generate.
type mapTime struct {
	path   spec.Path
	digest string
	stages []stageTime
	wall   time.Duration
	cpu    time.Duration
	memory int64
	cells  int
}

// subject returns what the rows of a map are about.
func subject(path spec.Path) string {
	if path == spec.WorldPath {
		return worldSubject
	}
	return string(path)
}

// stageClock works out how long each stage of one map took from the progress that its generation reports. The atlas
// reports from one goroutine at a time.
type stageClock struct {
	started time.Time
	path    spec.Path
	stage   string
	stages  []stageTime
	cpu     time.Duration
}

// note takes in a report that a stage of a node is running, or that the node is done if stage is empty.
func (c *stageClock) note(path spec.Path, stage string, _ float64) {
	if path != c.path || stage == c.stage {
		return
	}
	now, cpu := time.Now(), processorTime()
	if c.stage != "" {
		c.stages = append(c.stages, stageTime{name: c.stage, wall: now.Sub(c.started), cpu: cpu - c.cpu})
	}
	c.stage, c.started, c.cpu = stage, now, cpu
}

// meshTime is what the mesh of a region's map takes by itself.
type meshTime struct {
	read    time.Duration
	refined time.Duration
	bytes   int64
	cells   int
}

// pass is what the first pass over a world found: its maps generated one at a time, with no cache to read them from.
type pass struct {
	// kept holds what the cache took to keep the maps that it was given.
	kept map[spec.Path]gen.Kept
	// stored holds the regions whose own maps the cache was given, and taken those that were generated.
	stored []spec.Path
	taken  []spec.Path
	// levels holds the mesh levels of the coarse maps, the coarsest first.
	levels     []int
	continents []mapTime
	regions    []mapTime
	// overviews and coarse hold what the cache took to keep what is cut from the map of each region that was taken.
	overviews []gen.Kept
	coarse    [][]gen.Kept
	// parts holds the memory that each part of the maps of the regions takes, all of them together, and partCells how
	// many cells those maps have.
	parts     []gen.Part
	meshes    []meshTime
	world     mapTime
	partCells int
	// all is how many regions the world has.
	all int
}

// timed generates the map of a node and returns it with what it took.
func (t *timing) timed(atlas *gen.Atlas, path spec.Path) (*gen.Map, mapTime, error) {
	clock := stageClock{path: path}
	took := mapTime{path: path}
	start, cpu := time.Now(), processorTime()
	m, err := atlas.Node(t.ctx, path, clock.note)
	took.wall, took.cpu = time.Since(start), processorTime()-cpu
	if err != nil {
		return nil, took, err
	}
	clock.note(path, "", 1)
	took.stages = clock.stages
	took.cells = len(m.Mesh.Pos)
	took.memory = atlas.Size(path)
	if t.digests {
		took.digest = m.Digest()
	}
	return m, took, nil
}

// evenly returns the given number of the paths, spread evenly over them, or all of them if that is 0 or no fewer.
func evenly(paths []spec.Path, count int) []spec.Path {
	if count <= 0 || count >= len(paths) {
		return paths
	}
	some := make([]spec.Path, count)
	for i := range some {
		some[i] = paths[i*len(paths)/count]
	}
	return some
}

// generate makes the first pass over the world: its map, that of each continent and that of each region that is
// taken, one at a time on an atlas with no cache. From the map of each region it has the cache given what the app
// cuts from it, as the pass that the app makes over the regions of a world does. If the cache part is wanted, it also
// gives the cache the maps that the part reads back and measures the maps of the regions.
func (t *timing) generate(which parts) (*pass, error) {
	p := &pass{kept: make(map[spec.Path]gen.Kept)}
	// The maps above the regions are read back by what follows the pass.
	keeping := which.cache || which.drawing
	keep := func(atlas *gen.Atlas, path spec.Path) error {
		kept, err := atlas.Keep(t.cache, path)
		p.kept[path] = kept
		return err
	}

	t.log(i18n.Text("Generating the world..."))
	var atlas *gen.Atlas
	var world *gen.Map
	for i := range worldRuns {
		one := gen.NewAtlas(t.spec)
		m, took, err := t.timed(one, spec.WorldPath)
		if err != nil {
			return nil, err
		}
		if i == 0 || took.wall < p.world.wall {
			p.world = took
		}
		atlas, world = one, m
	}
	if keeping {
		if err := keep(atlas, spec.WorldPath); err != nil {
			return nil, err
		}
	}

	t.log(i18n.Text("Generating %d continents...", len(world.Continents)))
	var regions []spec.Path
	for i := range world.Continents {
		path := spec.WorldPath.Child(world.Continents[i].ID)
		m, took, err := t.timed(atlas, path)
		if err != nil {
			return nil, err
		}
		p.continents = append(p.continents, took)
		if keeping {
			if err = keep(atlas, path); err != nil {
				return nil, err
			}
		}
		for k := range m.Regions {
			regions = append(regions, path.Child(m.Regions[k].ID))
		}
	}

	p.all = len(regions)
	p.taken = evenly(regions, t.opts.Regions)
	params := t.spec.Params()
	p.levels = gen.CoarseLevels(&params)
	var stored []spec.Path
	if which.cache {
		stored = evenly(p.taken, storedRegions)
	}
	parts := make(map[string]int)
	for i, path := range p.taken {
		if i%max(len(p.taken)/10, 1) == 0 {
			t.log(i18n.Text("Generating regions: %d of %d...", i, len(p.taken)))
		}
		m, took, err := t.timed(atlas, path)
		if err != nil {
			return nil, err
		}
		p.regions = append(p.regions, took)
		overview, coarse, err := atlas.KeepCuts(t.cache, path)
		if err != nil {
			return nil, err
		}
		p.overviews = append(p.overviews, overview)
		p.coarse = append(p.coarse, coarse)
		if which.cache {
			p.partCells += took.cells
			for _, part := range m.Parts() {
				at, ok := parts[part.Name]
				if !ok {
					at = len(p.parts)
					parts[part.Name] = at
					p.parts = append(p.parts, gen.Part{Name: part.Name})
				}
				p.parts[at].Bytes += part.Bytes
			}
			var mesh meshTime
			if mesh, err = t.mesh(m); err != nil {
				return nil, err
			}
			p.meshes = append(p.meshes, mesh)
			if slices.Contains(stored, path) {
				if err = keep(atlas, path); err != nil {
					return nil, err
				}
				p.stored = append(p.stored, path)
			}
		}
		atlas.Forget(path)
	}
	return p, nil
}

// mesh measures the mesh of a region's map by itself: what it takes in a file as a cache keeps it, how long that
// takes to read, and how long the mesh takes to make again from the continent's.
func (t *timing) mesh(m *gen.Map) (one meshTime, err error) {
	one.cells = len(m.Mesh.Pos)
	name := filepath.Join(t.dir, "mesh")
	defer func() { err = errors.Join(err, os.Remove(name)) }()
	f, err := os.Create(name)
	if err != nil {
		return one, errs.Wrap(err)
	}
	buffered := bufio.NewWriter(f)
	err = m.Mesh.Save(buffered)
	if err == nil {
		err = buffered.Flush()
	}
	if err == nil {
		one.bytes, err = f.Seek(0, io.SeekCurrent)
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return one, errs.Wrap(err)
	}
	start := time.Now()
	if f, err = os.Open(name); err != nil {
		return one, errs.Wrap(err)
	}
	_, err = sphere.LoadMesh(bufio.NewReader(f), one.bytes)
	if err = errors.Join(err, f.Close()); err != nil {
		return one, errs.Wrap(err)
	}
	one.read = time.Since(start)
	start = time.Now()
	if m.Refined() == nil {
		return one, errs.New(i18n.Text("unable to make the mesh of %q again", string(m.Path)))
	}
	one.refined = time.Since(start)
	return one, nil
}

// level is the maps of one level of a world and what they took between them.
type levelTimes struct {
	// key starts the subjects of the level's rows, and name is what the tables call the level.
	key   string
	name  string
	maps  []mapTime
	walls spread
	cells []int
}

func newLevelTimes(key, name string, maps []mapTime) *levelTimes {
	l := &levelTimes{key: key, name: name, maps: maps}
	for i := range maps {
		l.walls = append(l.walls, maps[i].wall)
		l.cells = append(l.cells, maps[i].cells)
	}
	return l
}

// reportGeneration writes what the first pass found of how long the maps take to generate.
func (t *timing) reportGeneration(p *pass) {
	r := &t.report
	params := t.spec.Params()
	r.line(i18n.Text("Generation of the world of the seed %q, at mesh levels %d, %d and %d", t.spec.Seed, params.WorldMeshLevel,
		params.ContinentMeshLevel, params.RegionMeshLevel))
	if len(p.taken) != p.all {
		r.line(i18n.Text("%d of its %d regions were taken.", len(p.taken), p.all))
	}
	r.line("")
	levels := []*levelTimes{
		newLevelTimes(worldSubject, i18n.Text("World"), []mapTime{p.world}),
		newLevelTimes("continents", i18n.Text("Continents"), p.continents),
		newLevelTimes("regions", i18n.Text("Regions"), p.regions),
	}
	all := table{}
	all.add(i18n.Text("Level"), i18n.Text("Maps"), i18n.Text("Fewest cells"), i18n.Text("Mean"), i18n.Text("Most"),
		i18n.Text("Least time"), i18n.Text("Mean"), i18n.Text("Nine in ten"), i18n.Text("Most"), i18n.Text("All"))
	for _, l := range levels {
		if len(l.maps) == 0 {
			continue
		}
		var cells int
		for _, one := range l.cells {
			cells += one
		}
		mean := float64(cells) / float64(len(l.cells))
		r.figure(partGeneration, l.key, "maps", float64(len(l.maps)), unitCount)
		r.figure(partGeneration, l.key, "cells: mean", mean, unitCells)
		r.time(partGeneration, l.key, "time", l.walls.sum())
		if len(l.maps) == 1 {
			all.add(l.name, "1", "", cellCount(mean), "", "", seconds(l.walls.sum()), "", "", seconds(l.walls.sum()))
			continue
		}
		r.figure(partGeneration, l.key, "cells: fewest", float64(slices.Min(l.cells)), unitCells)
		r.figure(partGeneration, l.key, "cells: most", float64(slices.Max(l.cells)), unitCells)
		r.time(partGeneration, l.key, "time: least", l.walls.least())
		r.time(partGeneration, l.key, "time: mean", l.walls.mean())
		r.time(partGeneration, l.key, "time: nine in ten", l.walls.under(0.9))
		r.time(partGeneration, l.key, "time: most", l.walls.most())
		all.add(l.name, strconv.Itoa(len(l.maps)), cellCount(float64(slices.Min(l.cells))), cellCount(mean),
			cellCount(float64(slices.Max(l.cells))), seconds(l.walls.least()), seconds(l.walls.mean()),
			seconds(l.walls.under(0.9)), seconds(l.walls.most()), seconds(l.walls.sum()))
	}
	all.write(r.out)

	for _, l := range levels {
		if len(l.maps) != 0 {
			t.reportStages(l)
		}
	}

	if len(p.regions) != 0 {
		cut := make(spread, 0, len(p.overviews))
		wrote := make(spread, 0, len(p.overviews))
		for i := range p.overviews {
			one := p.overviews[i]
			for _, coarse := range p.coarse[i] {
				one.Cut += coarse.Cut
				one.Wrote += coarse.Wrote
			}
			cut = append(cut, one.Cut)
			wrote = append(wrote, one.Wrote)
		}
		r.time(partGeneration, "regions: cut from", "time: mean", cut.mean())
		r.time(partGeneration, "regions: cuts written", "time: mean", wrote.mean())
		r.line("")
		r.line(i18n.Text("The overview and the coarse maps of a region take %s to cut from its map and %s to write, on average.",
			seconds(cut.mean()), seconds(wrote.mean())))
	}
	r.line("")

	for _, l := range levels {
		for i := range l.maps {
			one := &l.maps[i]
			about := subject(one.path)
			// The world's own rows say as much of its one map.
			if l.key != worldSubject {
				r.detail(partGeneration, about, "cells", float64(one.cells), unitCells)
				r.detail(partGeneration, about, "time", one.wall.Seconds(), unitSeconds)
				for k := range one.stages {
					r.detail(partGeneration, about, "time: "+one.stages[k].name, one.stages[k].wall.Seconds(), unitSeconds)
				}
			}
			r.detail(partGeneration, about, "memory", float64(one.memory), unitBytes)
			r.digest(partGeneration, about, measureMap, one.digest)
		}
	}
}

// reportStages writes how long each stage of the maps of a level took, all of those maps together, with the share of
// the whole that is and how many processors the stage kept busy, the longest first.
func (t *timing) reportStages(l *levelTimes) {
	r := &t.report
	var stages []stageTime
	at := make(map[string]int)
	var wall, cpu time.Duration
	for i := range l.maps {
		wall += l.maps[i].wall
		cpu += l.maps[i].cpu
		for _, stage := range l.maps[i].stages {
			k, ok := at[stage.name]
			if !ok {
				k = len(stages)
				at[stage.name] = k
				stages = append(stages, stageTime{name: stage.name})
			}
			stages[k].wall += stage.wall
			stages[k].cpu += stage.cpu
		}
	}
	rest := stageTime{name: i18n.Text("the rest"), wall: wall, cpu: cpu}
	for i := range stages {
		rest.wall -= stages[i].wall
		rest.cpu -= stages[i].cpu
		r.time(partGeneration, l.key+": "+stages[i].name, "time", stages[i].wall)
		if stages[i].cpu != 0 {
			r.figure(partGeneration, l.key+": "+stages[i].name, "cores", cores(stages[i]), unitCores)
		}
	}
	if cpu != 0 {
		r.figure(partGeneration, l.key, "cores", cores(stageTime{wall: wall, cpu: cpu}), unitCores)
	}
	slices.SortStableFunc(stages, func(a, b stageTime) int { return cmp.Compare(b.wall, a.wall) })
	stages = append(stages, rest, stageTime{name: i18n.Text("all"), wall: wall, cpu: cpu})
	r.line("")
	shown := table{}
	shown.add(i18n.Text("%s: stage", l.name), i18n.Text("Time"), i18n.Text("Share"), i18n.Text("Cores"))
	for i := range stages {
		busy := ""
		// What is left over is too short for its share of the processors to mean anything.
		if stages[i].cpu > 0 && i != len(stages)-2 {
			busy = formatted(cores(stages[i]), unitCores)
		}
		share := ""
		if wall > 0 {
			share = strconv.FormatFloat(100*stages[i].wall.Seconds()/wall.Seconds(), 'f', 0, 64) + "%"
		}
		shown.add(stages[i].name, seconds(stages[i].wall), share, busy)
	}
	shown.write(r.out)
}

// cores returns how many processors a stage kept busy: the time that they ran for over the time that it took.
func cores(stage stageTime) float64 {
	if stage.wall <= 0 {
		return 0
	}
	return stage.cpu.Seconds() / stage.wall.Seconds()
}
