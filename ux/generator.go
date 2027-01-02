// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"context"
	"sync"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
)

// generator generates maps, or what is cut from them, on another goroutine, one at a time. Its methods may only be
// called on the UI thread, which is also where it calls progress and done. Neither is called for a generation that has
// been canceled or that another has taken the place of, even if it had already finished.
type generator[T any] struct {
	// post has a function called on the UI thread.
	post func(func())
	// progress is called with the name of the stage that is running and how much of the generation is done, from 0 to 1.
	progress func(stage string, fraction float64)
	// done is called with the result.
	done    func(result T, err error)
	current *generation // nil when nothing is being generated
}

// generating counts the goroutines that generators have running, which go on after a generation is canceled, so that
// a test can wait for them to return.
var generating sync.WaitGroup

// generation is one run of a generator.
type generation struct {
	cancel   context.CancelFunc
	stage    string
	fraction float64
	lock     sync.Mutex // Guards stage, fraction and posted
	posted   bool       // True while the latest progress is waiting to be passed on
}

// start cancels the generation that is running, if there is one, and starts one that generates by calling work.
func (g *generator[T]) start(work func(ctx context.Context, progress gen.Progress) (T, error)) {
	g.cancel()
	ctx, cancel := context.WithCancel(context.Background())
	run := &generation{cancel: cancel}
	g.current = run
	generating.Go(func() {
		result, err := work(ctx, func(_ spec.Path, stage string, fraction float64) { g.report(run, stage, fraction) })
		g.post(func() {
			cancel()
			if g.current == run {
				g.current = nil
				g.done(result, err)
			}
		})
	})
}

// cancel cancels the generation that is running, if there is one.
func (g *generator[T]) cancel() {
	if g.current != nil {
		g.current.cancel()
		g.current = nil
	}
}

// report passes progress on to the UI thread, skipping what it has not kept up with. It is called on the goroutine that
// is doing the generating.
func (g *generator[T]) report(run *generation, stage string, fraction float64) {
	run.lock.Lock()
	defer run.lock.Unlock()
	run.stage = stage
	run.fraction = fraction
	if run.posted {
		return
	}
	run.posted = true
	g.post(func() {
		run.lock.Lock()
		latestStage, latestFraction := run.stage, run.fraction
		run.posted = false
		run.lock.Unlock()
		if g.current == run {
			g.progress(latestStage, latestFraction)
		}
	})
}
