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
	"maps"
	"slices"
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
	// prior holds what there is of the maps of the nodes that have no entry: what the atlas this one was revised from
	// had of them, and what a generation that failed here had finished.
	prior map[spec.Path]*tiers
	lock  sync.Mutex
}

// tiers holds a node's map as it stood once the stages of each tier had run, the last of which is its finished map.
// One is nil until those stages have run. Each was made from the one before it.
type tiers [tierCount]*checkpoint

// checkpoint is a node's map as it stood once the stages of a tier had run. Its parent is the map that the parent's
// stages of the same tier left.
type checkpoint struct {
	m *Map
	// same holds a check for each thing that those stages were told of the spec, which returns whether another spec
	// says the same.
	same []func(*spec.Spec) bool
}

// stands returns whether the checkpoint is what the stages of its tier would make of the spec and the parent's map,
// given that the checkpoint it was made from stands.
func (c *checkpoint) stands(s *spec.Spec, parent *Map) bool {
	if c.m.Parent != parent {
		return false
	}
	for _, same := range c.same {
		if !same(s) {
			return false
		}
	}
	return true
}

// atlasEntry holds a node's map once done is closed, or the error that kept it from being generated.
type atlasEntry struct {
	done chan struct{}
	// start holds what there was of the node's map before, until it is known how much of that still stands. The atlas's
	// lock guards it and tiers until done is closed.
	start *tiers
	tiers tiers
	err   error
}

// had returns what there is of the entry's map for another generation of it to start from, or nil if there is nothing.
// The caller holds the atlas's lock.
func (e *atlasEntry) had() *tiers {
	if e.start != nil || e.tiers[terrainTier] == nil {
		return e.start
	}
	had := e.tiers
	return &had
}

// NewAtlas returns an atlas for the world the spec describes. The atlas keeps a copy of the spec, so later changes to
// it need another atlas, which Revise returns.
func NewAtlas(s *spec.Spec) *Atlas {
	return newAtlas(s, pipelines)
}

func newAtlas(s *spec.Spec, stages map[level.Level][]Stage) *Atlas {
	return &Atlas{
		spec:      s.Clone(),
		pipelines: stages,
		entries:   make(map[spec.Path]*atlasEntry),
		prior:     make(map[spec.Path]*tiers),
	}
}

// Revise returns an atlas for the world as the spec describes it now, which keeps a copy of the spec. It starts from
// what this atlas has generated, and generates again only what the changes to the spec bear on: a map is the one that
// this atlas has if they bear on nothing of it, and otherwise shares with that one the layers that they leave as they
// were. What it starts from stays in memory until the node is generated or forgotten. This atlas is left as it is.
func (a *Atlas) Revise(s *spec.Spec) *Atlas {
	revised := newAtlas(s, a.pipelines)
	a.lock.Lock()
	defer a.lock.Unlock()
	maps.Copy(revised.prior, a.prior)
	for path, entry := range a.entries {
		if had := entry.had(); had != nil {
			revised.prior[path] = had
		}
	}
	return revised
}

// Node returns the map of the node at path, generating it and any of the nodes that hold it that have not been
// generated yet. When several callers ask for the same node at once, one generates it and the rest wait. progress may
// be nil. Canceling ctx abandons the generation and returns its error. The stages of a tier that had not all run are
// run again the next time the node is asked for.
func (a *Atlas) Node(ctx context.Context, path spec.Path, progress Progress) (*Map, error) {
	if err := path.Validate(); err != nil {
		return nil, err
	}
	entry, err := a.node(ctx, path, progress)
	if err != nil {
		return nil, err
	}
	return entry.tiers[namesTier].m, nil
}

// node returns the entry of the node at path once its map is there.
func (a *Atlas) node(ctx context.Context, path spec.Path, progress Progress) (*atlasEntry, error) {
	for {
		a.lock.Lock()
		entry := a.entries[path]
		if entry == nil {
			entry = &atlasEntry{done: make(chan struct{}), start: a.prior[path]}
			a.entries[path] = entry
			delete(a.prior, path)
			a.lock.Unlock()
			err := a.generate(ctx, path, progress, entry)
			a.lock.Lock()
			if entry.err = err; err != nil && a.entries[path] == entry {
				delete(a.entries, path)
				// What there is of the map serves the next attempt.
				if had := entry.had(); had != nil {
					a.prior[path] = had
				}
			}
			a.lock.Unlock()
			close(entry.done)
			if err != nil {
				return nil, err
			}
			return entry, nil
		}
		a.lock.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-entry.done:
		}
		if entry.err == nil {
			return entry, nil
		}
		// Another caller's cancellation is no reason for this one to give up, so only its other failures are passed on.
		if !isCancellation(entry.err) {
			return nil, entry.err
		}
	}
}

// Ready returns the map of the node at path if nothing of it is left to generate: the atlas has it, or the atlas it
// was revised from had it and no change to the spec bears on it or on the maps of the nodes that hold it. Otherwise it
// returns nil.
func (a *Atlas) Ready(path spec.Path) *Map {
	a.lock.Lock()
	defer a.lock.Unlock()
	if entry := a.ready(path); entry != nil {
		return entry.tiers[namesTier].m
	}
	return nil
}

// ready returns the entry of the node at path if nothing of its map is left to generate, and nil otherwise. The caller
// holds the lock.
func (a *Atlas) ready(path spec.Path) *atlasEntry {
	if entry := a.entries[path]; entry != nil {
		select {
		case <-entry.done:
			// One that failed is no longer among the entries.
			return entry
		default:
			return nil
		}
	}
	start := a.prior[path]
	if start == nil {
		return nil
	}
	var above *tiers
	if path != spec.WorldPath {
		parent := a.ready(path.Parent())
		if parent == nil {
			return nil
		}
		above = &parent.tiers
	}
	standing := a.standing(start, above)
	if standing[namesTier] == nil {
		return nil
	}
	entry := &atlasEntry{done: make(chan struct{}), tiers: standing}
	close(entry.done)
	a.entries[path] = entry
	delete(a.prior, path)
	return entry
}

// standing returns the first of the tiers that there were of a node's map before, up to the one that the atlas's spec
// or the tiers of the node's parent, which are nil for the world, would have made otherwise.
func (a *Atlas) standing(start, above *tiers) tiers {
	var standing tiers
	if start != nil {
		for at, one := range start {
			var parent *Map
			if above != nil {
				parent = above[at].m
			}
			if one == nil || !one.stands(a.spec, parent) {
				break
			}
			standing[at] = one
		}
	}
	return standing
}

// Forget lets go of the map of the node at path and of those of the nodes below it, so that each is generated afresh
// the next time it is asked for. Whoever is waiting for one that is being generated still gets it.
func (a *Atlas) Forget(path spec.Path) {
	a.lock.Lock()
	defer a.lock.Unlock()
	below := string(path) + "/"
	forgotten := func(one spec.Path) bool {
		return one == path || path == spec.WorldPath || strings.HasPrefix(string(one), below)
	}
	maps.DeleteFunc(a.entries, func(one spec.Path, _ *atlasEntry) bool { return forgotten(one) })
	maps.DeleteFunc(a.prior, func(one spec.Path, _ *tiers) bool { return forgotten(one) })
}

func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// generate fills in the tiers of the entry of the node at path, running the stages of each tier that does not stand
// from before.
func (a *Atlas) generate(ctx context.Context, path spec.Path, progress Progress, entry *atlasEntry) error {
	stages := a.pipelines[path.Level()]
	if len(stages) == 0 {
		return errs.New(i18n.Text("%s maps cannot be generated yet", path.Level().String()))
	}
	var above *tiers
	if path != spec.WorldPath {
		parent, err := a.node(ctx, path.Parent(), progress)
		if err != nil {
			return err
		}
		above = &parent.tiers
	}
	a.lock.Lock()
	entry.tiers = a.standing(entry.start, above)
	entry.start = nil
	standing := entry.tiers
	a.lock.Unlock()

	var m *Map
	for at := range tierCount {
		if one := standing[at]; one != nil {
			m = one.m
			continue
		}
		var parent *Map
		if above != nil {
			parent = above[at].m
		}
		ran := slices.ContainsFunc(stages, func(stage Stage) bool { return stage.tier == at })
		one := &checkpoint{}
		switch {
		case at == terrainTier:
			params := a.spec.Params()
			nodeSeed := a.spec.NodeSeed(path)
			one.m = &Map{Parent: parent, Path: path, Params: params, Seed: nodeSeed}
			one.same = []func(*spec.Spec) bool{
				func(s *spec.Spec) bool { return s.Params() == params },
				func(s *spec.Spec) bool { return s.NodeSeed(path) == nodeSeed },
			}
			if parent == nil {
				one.m.Mesh = sphere.NewIcosphere(params.WorldMeshLevel)
			}
		case ran || m.Parent != parent:
			one.m = m.next(parent)
		default:
			// Nothing about the map would differ.
			one.m = m
		}
		m = one.m
		for i, stage := range stages {
			if stage.tier != at {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			stageCtx := &StageCtx{
				Context: ctx,
				Map:     m,
				Parent:  parent,
				Seed:    m.Seed.Derive(stage.Name),
				spec:    a.spec,
				note:    func(same func(*spec.Spec) bool) { one.same = append(one.same, same) },
			}
			if progress != nil {
				stageCtx.report = func(fraction float64) {
					progress(path, stage.Name, (float64(i)+fraction)/float64(len(stages)))
				}
			}
			stageCtx.Progress(0)
			if err := stage.Run(stageCtx); err != nil {
				return err
			}
		}
		a.lock.Lock()
		entry.tiers[at] = one
		a.lock.Unlock()
	}
	if progress != nil {
		progress(path, "", 1)
	}
	return nil
}
