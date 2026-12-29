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
	"errors"
	"strings"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Progress is called as a node is generated, with the node's path, the stage that is running and how much of the node's
// generation is done, from 0 to 1. It is called on the goroutine doing the generating.
type Progress func(path spec.Path, stage string, fraction float64)

// Atlas generates the maps of a world's nodes on demand and keeps them in memory. It is safe for concurrent use.
type Atlas struct {
	spec      *spec.Spec
	pipelines map[level.Level][]Stage
	entries   map[spec.Path]*atlasEntry
	lock      sync.Mutex
}

// atlasEntry holds a node's map once done is closed, or the error that kept it from being generated.
type atlasEntry struct {
	done chan struct{}
	m    *Map
	err  error
}

// NewAtlas returns an atlas for the world the spec describes. The atlas keeps a copy of the spec, so later changes to
// it need a new atlas.
func NewAtlas(s *spec.Spec) *Atlas {
	return newAtlas(s, pipelines)
}

func newAtlas(s *spec.Spec, stages map[level.Level][]Stage) *Atlas {
	return &Atlas{
		spec:      s.Clone(),
		pipelines: stages,
		entries:   make(map[spec.Path]*atlasEntry),
	}
}

// Node returns the map of the node at path, generating it and any of the nodes that hold it that have not been
// generated yet. When several callers ask for the same node at once, one generates it and the rest wait. progress may
// be nil. Canceling ctx abandons the generation and returns its error; nothing partial is kept.
func (a *Atlas) Node(ctx context.Context, path spec.Path, progress Progress) (*Map, error) {
	if err := path.Validate(); err != nil {
		return nil, err
	}
	for {
		a.lock.Lock()
		entry := a.entries[path]
		if entry == nil {
			entry = &atlasEntry{done: make(chan struct{})}
			a.entries[path] = entry
			a.lock.Unlock()
			entry.m, entry.err = a.generate(ctx, path, progress)
			if entry.err != nil {
				a.lock.Lock()
				if a.entries[path] == entry {
					delete(a.entries, path)
				}
				a.lock.Unlock()
			}
			close(entry.done)
			return entry.m, entry.err
		}
		a.lock.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-entry.done:
		}
		// Another caller's cancellation is no reason for this one to give up, so only its other failures are passed on.
		if entry.err == nil || !isCancellation(entry.err) {
			return entry.m, entry.err
		}
	}
}

// Forget lets go of the map of the node at path and of those of the nodes below it, so that each is generated afresh
// the next time it is asked for. Whoever is waiting for one that is being generated still gets it.
func (a *Atlas) Forget(path spec.Path) {
	a.lock.Lock()
	defer a.lock.Unlock()
	below := string(path) + "/"
	for one := range a.entries {
		if one == path || path == spec.WorldPath || strings.HasPrefix(string(one), below) {
			delete(a.entries, one)
		}
	}
}

func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// generate runs the pipeline for the node at path.
func (a *Atlas) generate(ctx context.Context, path spec.Path, progress Progress) (*Map, error) {
	stages := a.pipelines[path.Level()]
	if len(stages) == 0 {
		return nil, errs.New(i18n.Text("%s maps cannot be generated yet", path.Level().String()))
	}
	m := &Map{
		Path:   path,
		Params: a.spec.Params(),
		Seed:   a.spec.NodeSeed(path),
	}
	var parent *Map
	if path == spec.WorldPath {
		m.Mesh = sphere.NewIcosphere(m.Params.WorldMeshLevel)
	} else {
		var err error
		if parent, err = a.Node(ctx, path.Parent(), progress); err != nil {
			return nil, err
		}
		m.Parent = parent
	}
	for i, stage := range stages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		stageCtx := &StageCtx{
			Context: ctx,
			Spec:    a.spec,
			Map:     m,
			Parent:  parent,
			Seed:    m.Seed.Derive(stage.Name),
		}
		if progress != nil {
			stageCtx.report = func(fraction float64) {
				progress(path, stage.Name, (float64(i)+fraction)/float64(len(stages)))
			}
		}
		stageCtx.Progress(0)
		if err := stage.Run(stageCtx); err != nil {
			return nil, err
		}
	}
	if progress != nil {
		progress(path, "", 1)
	}
	return m, nil
}
