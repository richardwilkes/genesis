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
	"cmp"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// memoryEvery is how often the memory that the program holds is looked at while a pass runs.
const memoryEvery = 10 * time.Millisecond

// The measures of the memory that the program holds: all that the system has given it and not had back, and what
// of that its values take, those that are no longer in use and have yet to be cleared away among them.
const (
	heldMetric     = "/memory/classes/total:bytes"
	releasedMetric = "/memory/classes/heap/released:bytes"
	valuesMetric   = "/memory/classes/heap/objects:bytes"
)

// held returns how much memory the program holds, and how much of that its values take.
func held() (all, values int64) {
	samples := []metrics.Sample{{Name: heldMetric}, {Name: releasedMetric}, {Name: valuesMetric}}
	metrics.Read(samples)
	return int64(samples[0].Value.Uint64() - samples[1].Value.Uint64()), int64(samples[2].Value.Uint64())
}

// passTime is what one pass over the regions of a world took.
type passTime struct {
	stages []stageTime
	wall   time.Duration
	cpu    time.Duration
	// before is the memory that the program held when the pass began, and most the most that it held during it.
	// The same follow for what its values took.
	before       int64
	most         int64
	valuesBefore int64
	valuesMost   int64
	// together is how many regions were generated at once.
	together int
}

// togetherOf returns the numbers of regions to generate at once that a list names, which is one if it names none.
func togetherOf(list string) ([]int, error) {
	if strings.TrimSpace(list) == "" {
		return []int{1}, nil
	}
	var all []int
	for text := range strings.SplitSeq(list, ",") {
		count, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || count < 1 {
			return nil, errs.New(i18n.Text("%q is not a number of regions to generate at once", strings.TrimSpace(text)))
		}
		all = append(all, count)
	}
	return all, nil
}

// passes times the pass that the app makes over the regions of a world, once for each number of regions to generate
// at once, and writes what each took.
func (t *timing) passes(together []int) error {
	all := make([]passTime, 0, len(together))
	regions := 0
	for _, count := range together {
		t.log(i18n.Text("Passing over the regions, %d at once...", count))
		one, taken, err := t.pass(count)
		if err != nil {
			return err
		}
		regions = taken
		all = append(all, one)
	}
	r := &t.report
	r.line(i18n.Text("The pass over %d regions that cuts the overview of each, as the app makes it", regions))
	r.line("")
	shown := table{}
	shown.add(i18n.Text("At once"), i18n.Text("Time"), i18n.Text("Times as fast"), i18n.Text("Cores"),
		i18n.Text("Most memory"), i18n.Text("Over the start"), i18n.Text("Most in values"), i18n.Text("Over the start"))
	for i := range all {
		one := &all[i]
		about := "regions, " + strconv.Itoa(one.together) + " at once"
		r.time(partPass, about, "time", one.wall)
		r.figure(partPass, about, "memory: most", float64(one.most), unitBytes)
		r.figure(partPass, about, "memory: over the start", float64(one.most-one.before), unitBytes)
		r.figure(partPass, about, "values: most", float64(one.valuesMost), unitBytes)
		r.figure(partPass, about, "values: over the start", float64(one.valuesMost-one.valuesBefore), unitBytes)
		busy := ""
		if one.cpu > 0 {
			r.figure(partPass, about, "cores", cores(stageTime{wall: one.wall, cpu: one.cpu}), unitCores)
			busy = formatted(cores(stageTime{wall: one.wall, cpu: one.cpu}), unitCores)
		}
		for _, stage := range one.stages {
			r.time(partPass, about+": "+stage.name, "time", stage.wall)
		}
		faster := ""
		if one.wall > 0 {
			faster = strconv.FormatFloat(all[0].wall.Seconds()/one.wall.Seconds(), 'f', 2, 64)
		}
		shown.add(strconv.Itoa(one.together), seconds(one.wall), faster, busy, byteCount(one.most),
			byteCount(one.most-one.before), byteCount(one.valuesMost), byteCount(one.valuesMost-one.valuesBefore))
	}
	shown.write(r.out)

	// How long the stages took, all of the regions together, which is more the more that they wait for a core.
	r.line("")
	shown = table{}
	header := []string{i18n.Text("Stage, by the clock")}
	for i := range all {
		header = append(header, i18n.Text("%d at once", all[i].together))
	}
	shown.add(header...)
	if len(all) != 0 {
		for _, stage := range all[0].stages {
			cells := []string{stage.name}
			for i := range all {
				at := slices.IndexFunc(all[i].stages, func(other stageTime) bool { return other.name == stage.name })
				if at < 0 {
					cells = append(cells, "")
				} else {
					cells = append(cells, seconds(all[i].stages[at].wall))
				}
			}
			shown.add(cells...)
		}
	}
	shown.write(r.out)
	r.line("")
	return nil
}

// pass makes the pass that the app makes over the regions of a world, with the given number of them at once: it has
// an atlas with a cache of its own give the overview of each region that is taken, for which the atlas generates the
// region's map, cuts what the cache is to keep of it and lets it go. It returns what that took and how many regions
// it was.
func (t *timing) pass(together int) (took passTime, regions int, err error) {
	took.together = together
	dir := filepath.Join(t.dir, "pass")
	if err = os.RemoveAll(dir); err != nil {
		return took, 0, errs.Wrap(err)
	}
	cache := gen.OpenSharedCache(dir, math.MaxInt64)
	defer func() {
		cache.Wait()
		err = errors.Join(err, os.RemoveAll(dir))
	}()
	atlas := gen.NewAtlas(t.spec)
	atlas.SetCache(cache)
	world, err := atlas.Node(t.ctx, spec.WorldPath, nil)
	if err != nil {
		return took, 0, err
	}
	var all []spec.Path
	for i := range world.Continents {
		path := spec.WorldPath.Child(world.Continents[i].ID)
		var m *gen.Map
		if m, err = atlas.Node(t.ctx, path, nil); err != nil {
			return took, 0, err
		}
		for k := range m.Regions {
			all = append(all, path.Child(m.Regions[k].ID))
		}
	}
	taken := evenly(all, t.opts.Regions)
	// The pass starts with nothing being written and nothing left over from what came before it.
	cache.Wait()
	runtime.GC()
	debug.FreeOSMemory()

	took.before, took.valuesBefore = held()
	took.most, took.valuesMost = took.before, took.valuesBefore
	stop := make(chan struct{})
	var watching sync.WaitGroup
	watching.Go(func() {
		ticker := time.NewTicker(memoryEvery)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				all, values := held()
				took.most = max(took.most, all)
				took.valuesMost = max(took.valuesMost, values)
			}
		}
	})

	var lock sync.Mutex
	stages := make(map[string]time.Duration)
	var order []string
	var failed error
	next := 0
	start, cpu := time.Now(), processorTime()
	var working sync.WaitGroup
	for range min(together, len(taken)) {
		working.Go(func() {
			for {
				lock.Lock()
				if failed != nil || next == len(taken) {
					lock.Unlock()
					return
				}
				path := taken[next]
				next++
				lock.Unlock()
				clock := stageClock{path: path}
				_, cutErr := atlas.Overview(t.ctx, path, clock.note)
				clock.note(path, "", 1)
				lock.Lock()
				if cutErr != nil && failed == nil {
					failed = cutErr
				}
				for _, stage := range clock.stages {
					if _, ok := stages[stage.name]; !ok {
						order = append(order, stage.name)
					}
					stages[stage.name] += stage.wall
				}
				lock.Unlock()
			}
		})
	}
	working.Wait()
	took.wall, took.cpu = time.Since(start), processorTime()-cpu
	close(stop)
	watching.Wait()
	if failed != nil {
		return took, 0, failed
	}
	for _, name := range order {
		took.stages = append(took.stages, stageTime{name: name, wall: stages[name]})
	}
	slices.SortStableFunc(took.stages, func(a, b stageTime) int { return cmp.Compare(a.name, b.name) })
	return took, len(taken), nil
}
