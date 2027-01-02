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
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Progress is called as a node is generated, with the node's path, the stage that is running and how much of the node's
// generation is done, from 0 to 1. It is called on the goroutine that runs the stage and on the one that asked for the
// node, though never on both at once. It must not ask an atlas for a node.
type Progress func(path spec.Path, stage string, fraction float64)

// earlierKept is how many of the specs that a world had before the one it has now an atlas keeps the maps of, so that
// going back to one of them, as undoing a change does, generates nothing.
const earlierKept = 1

// Atlas generates the maps of a world's nodes on demand and keeps them in memory. It is safe for concurrent use.
type Atlas struct {
	spec      *spec.Spec
	pipelines map[level.Level][]Stage
	nodes     map[spec.Path]*atlasNode
	// overviews holds the overviews that the atlas has of its regions, which it keeps whatever becomes of their maps.
	overviews map[spec.Path]*overview
	// coarser holds the coarse map that the atlas has of each region that it was last asked for one of.
	coarser map[spec.Path]*coarse
	// cache keeps on disk what the atlas generates, and is where it looks before it generates anything. It may be nil.
	cache *Cache
	// holds is whether the seasons that a map sheds stay with its making, which HoldSeasons has them do.
	holds bool
	// lock guards the nodes, and what changes of a making other than its progress. The atlases that were revised from
	// this one share it, as do those that it was revised from, since they share their makings.
	lock *sync.Mutex
}

// tiers holds the making of each tier of a node's map, the last of which makes its finished map. Each is made from
// the one before it.
type tiers [tierCount]*making

// atlasNode is what an atlas has of one node.
type atlasNode struct {
	// above is what the atlas has of the node that holds this one, which is nil for the world. It is settled when the
	// node is made, so that every call at work on the node goes by the same maps above it, whatever is forgotten.
	above *atlasNode
	path  spec.Path
	// tiers holds the makings that the atlas has settled on for the node's map. The last of them may still be running.
	tiers tiers
	// earlier holds what the atlases that this one was revised from had settled on, latest first, which is where the
	// atlas looks for a making before it starts one.
	earlier []tiers
	// held holds the makings that the atlas keeps going for the node.
	held []*making
	// callers is how many calls to Node or to Overview are at work on the node or on one below it.
	callers int
	// asked is true once the node's map has been asked for through Node, and so is to be kept.
	asked bool
}

// making is one tier of a node's map, which a goroutine of its own makes by running the stages of the tier. It goes
// on for as long as a node of any atlas holds it, whichever asked for it first.
type making struct {
	// m is the map. Until done is closed, only the stages that are making it may look at it.
	m *Map
	// from is the making of the tier before, which is nil for the first tier, and parent the parent's map as its stages
	// of this tier left it, which is nil for the world.
	from   *making
	parent *Map
	// done is closed once the stages have run or one of them has failed.
	done chan struct{}
	// begin has the stages run. It is nil once that has been asked for.
	begin func()
	// cancel stops the stages.
	cancel context.CancelFunc
	// err is why the making failed, if it did. It is set before done is closed.
	err error
	// told holds what the stages have been told of the spec so far.
	told []told
	// key stands for all that the making is made from, other than what its stages are told of the spec as they run.
	// id stands for what it made, which is set once that is done, unless it failed.
	key string
	id  string
	// holds is how many nodes hold the making, and stopped is true once it was stopped for want of any.
	holds   int
	stopped bool
	// seasons holds the seasons that the map shed, from when the making is done until the cache has been given them,
	// or for as long as the making lasts if the atlas that made it holds them.
	seasons *Seasons
	// wanted is true once the map has been asked for other than to have something cut from it, which is when the
	// cache is to keep it. kept is true once the cache has been given it, or was where it came from, or there is
	// nothing of it to keep.
	wanted bool
	kept   bool
	// watch guards what follows, and is held while progress is passed on.
	watch    sync.Mutex
	watchers []*Progress
	// stage and fraction are the latest progress, if reported is true.
	stage    string
	fraction float64
	reported bool
}

// base returns the map of the tier before, which is nil if there is none.
func (m *making) base() *Map {
	if m.from == nil {
		return nil
	}
	return m.from.m
}

// finished returns whether the stages have run or one of them has failed.
func (m *making) finished() bool {
	select {
	case <-m.done:
		return true
	default:
		return false
	}
}

// agrees returns whether the spec says everything that the stages have been told so far. The caller holds the lock.
func (m *making) agrees(s *spec.Spec) bool {
	return agrees(m.told, s)
}

// stands returns whether the making is what the stages of its tier make of the spec, the making of the tier before
// and the parent's map of its tier, or may yet be if it is still running. The caller holds the lock.
func (m *making) stands(s *spec.Spec, from *making, parent *Map) bool {
	return m.from == from && m.parent == parent && !m.stopped && (!m.finished() || m.err == nil) && m.agrees(s)
}

// tell passes progress on to whoever is watching the making.
func (m *making) tell(stage string, fraction float64) {
	m.watch.Lock()
	defer m.watch.Unlock()
	m.stage, m.fraction, m.reported = stage, fraction, true
	for _, watcher := range m.watchers {
		(*watcher)(m.m.Path, stage, fraction)
	}
}

// watched has the making's progress passed on from now on, starting with the latest there has been, and returns what
// stops that.
func (m *making) watched(progress Progress) (stop func()) {
	if progress == nil {
		return func() {}
	}
	m.watch.Lock()
	defer m.watch.Unlock()
	watcher := &progress
	m.watchers = append(m.watchers, watcher)
	if m.reported {
		progress(m.m.Path, m.stage, m.fraction)
	}
	return func() {
		m.watch.Lock()
		defer m.watch.Unlock()
		m.watchers = slices.DeleteFunc(m.watchers, func(one *Progress) bool { return one == watcher })
	}
}

// hold has the node keep a making going, if it is still running. The caller holds the lock.
func (n *atlasNode) hold(one *making) {
	if !one.finished() && !slices.Contains(n.held, one) {
		n.held = append(n.held, one)
		one.holds++
	}
}

// release has the node no longer keep a making going, which stops it if no other node holds it. The caller holds the
// lock.
func (n *atlasNode) release(one *making) {
	i := slices.Index(n.held, one)
	if i < 0 {
		return
	}
	n.held = slices.Delete(n.held, i, i+1)
	one.holds--
	if one.holds == 0 && !one.finished() {
		one.stopped = true
		one.cancel()
	}
}

// releaseAll has the node keep none of its makings going. The caller holds the lock.
func (n *atlasNode) releaseAll() {
	for len(n.held) != 0 {
		n.release(n.held[0])
	}
}

// carried returns what an atlas revised from the node's own looks for the node's makings in: what this atlas settled
// on, then what it looked in itself, less whatever failed or was stopped and what was made from that. Only the latest
// few are carried, and beyond them the latest with every tier done. The caller holds the lock.
func (n *atlasNode) carried() []tiers {
	whole := func(set tiers) bool { return set[namesTier] != nil && set[namesTier].finished() }
	// within returns whether every making of a is one of b's.
	within := func(a, b tiers) bool {
		for at, one := range a {
			if one != nil && one != b[at] {
				return false
			}
		}
		return true
	}
	var all []tiers
	for _, set := range append([]tiers{n.tiers}, n.earlier...) {
		for at, one := range set {
			if one == nil || one.stopped || (one.finished() && one.err != nil) {
				clear(set[at:])
				break
			}
		}
		if set[terrainTier] == nil || slices.ContainsFunc(all, func(other tiers) bool { return within(set, other) }) {
			continue
		}
		// One that only goes further than a later one takes its place.
		further := func(other tiers) bool { return within(other, set) }
		if i := slices.IndexFunc(all, further); i >= 0 {
			all[i] = set
			all = append(all[:i+1], slices.DeleteFunc(all[i+1:], further)...)
		} else {
			all = append(all, set)
		}
	}
	if len(all) <= earlierKept+1 {
		return all
	}
	carried := slices.Clip(all[:earlierKept+1])
	if !slices.ContainsFunc(carried, whole) {
		if i := slices.IndexFunc(all, whole); i >= 0 {
			carried = append(carried, all[i])
		}
	}
	return carried
}

// NewAtlas returns an atlas for the world the spec describes. The atlas keeps a copy of the spec, so later changes to
// it need another atlas, which Revise returns.
func NewAtlas(s *spec.Spec) *Atlas {
	return newAtlas(s, pipelines)
}

// SetCache has the atlas keep what it generates in a cache, and look there before it generates anything. The atlases
// that are revised from it do the same. Of a map that is generated only for Overview or Coarse to cut from, the cache
// is given what was cut and not the map. Call it before the atlas is first asked for a node.
func (a *Atlas) SetCache(cache *Cache) {
	a.cache = cache
}

func newAtlas(s *spec.Spec, stages map[level.Level][]Stage) *Atlas {
	return &Atlas{
		spec:      s.Clone(),
		pipelines: stages,
		nodes:     make(map[spec.Path]*atlasNode),
		overviews: make(map[spec.Path]*overview),
		coarser:   make(map[spec.Path]*coarse),
		lock:      &sync.Mutex{},
	}
}

// Revise returns an atlas for the world as the spec describes it now, which keeps a copy of the spec. It starts from
// what this atlas has generated, and generates again only what the changes to the spec bear on: a map is the one that
// this atlas has if they bear on nothing of it, and otherwise shares with that one the layers that they leave as they
// were. A stage that this atlas is running goes on for the other one if the changes bear neither on what it has been
// told so far nor on what its map is made from, and this atlas no longer keeps it going unless a call to Node is
// waiting for it. The other atlas also keeps what this one started from, so that it generates nothing for the spec
// that this atlas was revised from, and the overviews and the coarse maps that the changes do not bear on.
func (a *Atlas) Revise(s *spec.Spec) *Atlas {
	revised := newAtlas(s, a.pipelines)
	revised.lock = a.lock
	revised.cache = a.cache
	revised.holds = a.holds
	a.lock.Lock()
	defer a.lock.Unlock()
	// A making may serve the revised atlas if the spec says what its stages were told, and if what it was made from
	// may serve too: the making of the tier before, and the parent's map, which is why the nodes are taken from the
	// world down. The revised atlas keeps going the ones that are still running.
	serving := make(map[*Map]bool)
	paths := slices.SortedFunc(maps.Keys(a.nodes), func(one, other spec.Path) int {
		return cmp.Compare(one.Level(), other.Level())
	})
	for _, path := range paths {
		earlier := a.nodes[path].carried()
		if len(earlier) == 0 {
			continue
		}
		next := revised.at(path)
		next.earlier = earlier
		for _, set := range earlier {
			for _, one := range set {
				if one == nil || !one.agrees(revised.spec) || (one.parent != nil && !serving[one.parent]) {
					break
				}
				if one.finished() {
					serving[one.m] = true
				} else {
					next.hold(one)
				}
			}
		}
	}
	for _, node := range a.nodes {
		if node.callers == 0 {
			node.releaseAll()
		}
	}
	for path, one := range a.overviews {
		if agrees(one.told, revised.spec) {
			// A map of its continent that no longer serves is one that the overview must not keep.
			if !serving[one.o.Parent] {
				one = one.bare()
			}
			revised.overviews[path] = one
		}
	}
	for path, one := range a.coarser {
		if agrees(one.told, revised.spec) {
			if !serving[one.m.Parent] {
				one = one.bare()
			}
			revised.coarser[path] = one
		}
	}
	return revised
}

// Node returns the map of the node at path, generating it and any of the nodes that hold it that have not been
// generated yet. When several callers ask for the same node at once, its stages run once. progress may be nil.
// Canceling ctx returns its error at once, and stops the stages that are running unless another call is waiting for
// them or an atlas revised from this one keeps them going. The stages of a tier that had not all run are run again
// the next time the node is asked for.
func (a *Atlas) Node(ctx context.Context, path spec.Path, progress Progress) (*Map, error) {
	if err := path.Validate(); err != nil {
		return nil, err
	}
	if len(a.pipelines[path.Level()]) == 0 {
		return nil, errs.New(i18n.Text("%s maps cannot be generated yet", path.Level().String()))
	}
	// The call counts as at work on the nodes above from the start, so that none of them lets go in the meantime of
	// what the call is about to wait for.
	a.lock.Lock()
	node := a.at(path)
	node.asked = true
	for one := node; one != nil; one = one.above {
		one.callers++
	}
	a.lock.Unlock()
	got, err := a.resolve(ctx, node, progress, false)
	a.lock.Lock()
	for one := node; one != nil; one = one.above {
		one.callers--
		if one.callers == 0 {
			one.releaseAll()
		}
	}
	a.lock.Unlock()
	if err != nil {
		return nil, err
	}
	return got[namesTier].m, nil
}

// at returns what the atlas has of the node at path, first making it and what it lacks of the nodes that hold it. The
// caller holds the lock.
func (a *Atlas) at(path spec.Path) *atlasNode {
	node := a.nodes[path]
	if node == nil {
		node = &atlasNode{path: path}
		if path != spec.WorldPath {
			node.above = a.at(path.Parent())
		}
		a.nodes[path] = node
	}
	return node
}

// resolve settles on a making for each tier of a node's map in turn, once those of the nodes above are done, waits for
// it to be done, and returns them all. If lent is true, the map is wanted only for what is cut from it, and the cache
// is not given it unless a call that wants the map itself has come for it. The maps above it are wanted either way.
func (a *Atlas) resolve(ctx context.Context, node *atlasNode, progress Progress, lent bool) (tiers, error) {
	var above *tiers
	if node.above != nil {
		parent, err := a.resolve(ctx, node.above, progress, false)
		if err != nil {
			return tiers{}, err
		}
		above = &parent
	}
	var got tiers
	waited := false
	for at := terrainTier; at < tierCount; {
		if err := ctx.Err(); err != nil {
			return tiers{}, err
		}
		var from *making
		if at != terrainTier {
			from = got[at-1]
		}
		a.lock.Lock()
		one := a.settle(node, at, from, above, true)
		one.wanted = one.wanted || !lent
		begin := one.begin
		one.begin = nil
		a.lock.Unlock()
		if !one.finished() {
			waited = true
			stop := one.watched(progress)
			if begin != nil {
				begin()
			}
			select {
			case <-ctx.Done():
				stop()
				return tiers{}, ctx.Err()
			case <-one.done:
				stop()
			}
		}
		// One that was stopped is no use, and neither is one whose stages were told something of the spec they ran for
		// that this atlas's does not say, whether it failed for that or not. Another is settled on in its place.
		a.lock.Lock()
		failed := one.err != nil && !one.stopped && one.agrees(a.spec)
		keep := false
		if !failed && a.settle(node, at, from, above, false) == one {
			got[at] = one
			at++
			// One that was done before it was wanted has yet to be kept.
			keep = a.cache != nil && one.wanted && !one.kept
			one.kept = one.kept || keep
		}
		list := one.told
		a.lock.Unlock()
		if failed {
			return tiers{}, one.err
		}
		if keep {
			a.cache.pending.Go(func() { a.cache.store(one.key, one.id, list, one.m, one.base()) })
		}
	}
	a.lock.Lock()
	node.settled()
	a.lock.Unlock()
	if waited && progress != nil {
		progress(node.path, "", 1)
	}
	return got, nil
}

// settled lets go of what the node no longer needs to look in, now that the atlas has all of its map: all but what
// the latest of the atlases that this one was revised from had. The caller holds the lock.
func (n *atlasNode) settled() {
	if len(n.earlier) > earlierKept {
		n.earlier = slices.Clone(n.earlier[:earlierKept])
	}
}

// Ready returns the map of the node at path if nothing of it is left to generate: the atlas has it, or an atlas it
// was revised from had it and nothing in the spec that bears on it, or on the maps of the nodes that hold it, differs.
// Otherwise it returns nil.
func (a *Atlas) Ready(path spec.Path) *Map {
	a.lock.Lock()
	defer a.lock.Unlock()
	if node := a.nodes[path]; node != nil {
		if got := a.ready(node); got != nil {
			return got[namesTier].m
		}
	}
	return nil
}

// ready returns the makings of a node's map if all of them are done, and nil otherwise. The caller holds the lock.
func (a *Atlas) ready(node *atlasNode) *tiers {
	var above *tiers
	if node.above != nil {
		if above = a.ready(node.above); above == nil {
			return nil
		}
	}
	var from *making
	for at := range tierCount {
		if from = a.settle(node, at, from, above, false); from == nil || !from.finished() {
			return nil
		}
	}
	node.settled()
	got := node.tiers
	return &got
}

// Size returns roughly how many bytes of memory the atlas holds for the node at path alone: its map as far as that has
// been generated, and what the atlas keeps of the map it had before the spec was last changed, counting once what the
// two share.
func (a *Atlas) Size(path spec.Path) int64 {
	var held []*Map
	a.lock.Lock()
	if node := a.nodes[path]; node != nil {
		for _, set := range append([]tiers{node.tiers}, node.earlier...) {
			for _, one := range set {
				if one != nil && one.finished() {
					held = append(held, one.m)
				}
			}
		}
	}
	a.lock.Unlock()
	return measure(held)
}

// settle returns the making that the atlas has for a tier of a node's map, given the making of the tier before, which
// is done, and the makings of the node's parent, either of which is nil if there is none. That is the one it settled
// on before, if it still stands, or the first that stands of those that the atlases it was revised from had, or
// nil. If asked is true, which is for a call that wants the map, a new one that has yet to begin takes the place of
// nil, and the node keeps going the one returned. It no longer keeps going the others it held for the tier. The
// caller holds the lock.
func (a *Atlas) settle(node *atlasNode, at tier, from *making, above *tiers, asked bool) *making {
	var over *making
	var parent *Map
	if above != nil {
		over = above[at]
		parent = over.m
	}
	was := node.tiers[at]
	one := was
	if one != nil && !one.stands(a.spec, from, parent) {
		one = nil
	}
	if one == nil {
		for _, set := range node.earlier {
			if other := set[at]; other != nil && other.stands(a.spec, from, parent) {
				one = other
				break
			}
		}
	}
	if one == nil && asked {
		one = a.make(node.path, at, from, over)
	}
	node.tiers[at] = one
	if was != nil && was != one {
		node.release(was)
	}
	for _, set := range node.earlier {
		if other := set[at]; other != nil && other != one {
			node.release(other)
		}
	}
	if one != nil && asked {
		node.hold(one)
	}
	return one
}

// make returns a new making of a tier of the map of the node at path, from the making of the tier before and the
// parent's making of the tier, either of which may be nil. The caller holds the lock.
func (a *Atlas) make(path spec.Path, at tier, from, over *making) *making {
	stages := a.pipelines[path.Level()]
	one := &making{from: from, done: make(chan struct{})}
	made := []string{string(path)}
	for _, other := range []*making{from, over} {
		if other == nil {
			made = append(made, "")
		} else {
			made = append(made, other.id)
		}
	}
	if over != nil {
		one.parent = over.m
	}
	runs := false
	for _, stage := range stages {
		if stage.tier == at {
			runs = true
			made = append(made, stage.Name)
		}
	}
	switch {
	case at == terrainTier:
		one.m = &Map{Parent: one.parent, Path: path, Params: a.spec.Params(), Seed: a.spec.NodeSeed(path)}
		one.told = []told{tell(a.spec, paramsQuestion, spec.WorldPath), tell(a.spec, seedQuestion, path)}
		// The world's mesh has to be made, even if no stage were to follow.
		runs = runs || over == nil
	case runs || from.m.Parent != one.parent:
		one.m = from.m.next(one.parent)
	default:
		// Nothing about the map would differ.
		one.m = from.m
	}
	one.key = identify(digestOf(made...), one.told)
	if !runs {
		one.id = identify(one.key, one.told)
		one.kept = true
		close(one.done)
		return one
	}
	var ctx context.Context
	ctx, one.cancel = context.WithCancel(context.Background())
	one.begin = func() { go a.run(ctx, one, stages, at) }
	return one
}

// identify returns what stands for the map that is made from what a key stands for when its stages are told the
// given.
func identify(key string, list []told) string {
	parts := make([]string, 1, 1+3*len(list))
	parts[0] = key
	for i := range list {
		parts = append(parts, strconv.Itoa(int(list[i].asked)), string(list[i].path), list[i].answer)
	}
	return digestOf(parts...)
}

// run has a making done, by taking its map from the cache, if it is there, and otherwise by having the stages of its
// tier make it, after which it is kept in the cache if it is wanted by then.
func (a *Atlas) run(ctx context.Context, one *making, stages []Stage, at tier) {
	base := one.base()
	list, id, found := a.cache.load(ctx, a.spec, one.key, one.m, base)
	var seasons *Seasons
	if !found {
		a.generate(ctx, one, stages, at)
		// Nothing reads the seasons of such a map but through Seasons, and they are two fifths of what is left of it.
		if one.err == nil && at == terrainTier && shedsSeasons(one.m.Path) {
			seasons = one.m.shed()
		}
	}
	a.lock.Lock()
	if found {
		one.told, one.id = list, id
	} else if one.err == nil {
		one.id = identify(one.key, one.told)
	}
	list = one.told
	keep := !found && one.err == nil && a.cache != nil && one.wanted
	one.kept = found || keep
	if keep || a.holds {
		one.seasons = seasons
	}
	a.lock.Unlock()
	if keep {
		a.cache.pending.Add(1)
		defer a.cache.pending.Done()
	}
	one.cancel()
	close(one.done)
	// The map is written once nothing is waiting for it.
	if keep {
		a.cache.store(one.key, one.id, list, one.m, base)
		if seasons != nil {
			a.cache.storeSeasons(seasonsKey(one.key), list, seasons)
			if !a.holds {
				a.lock.Lock()
				one.seasons = nil
				a.lock.Unlock()
			}
		}
	}
}

// seasonsKey returns what stands for all that the seasons of a map are made from, given the key of the making of its
// first tier.
func seasonsKey(key string) string {
	return digestOf("seasons", key)
}

// Seasons returns the climate of each season of the map of the node at path, whose map is generated if need be, along
// with those of the nodes that hold it, and kept by the cache as Node has it kept. The maps of the world and of a
// continent hold their seasons, which are returned as they are there and are to be left so. That of a region does
// not: they are read from the cache, which has them if it was given the region's map when that was generated, and are
// otherwise generated again, which takes as long as the region's land does, and given to the cache. The region's map
// is let go again unless it has been asked for through Node and not forgotten since. progress may be nil. Canceling
// ctx returns its error at once.
func (a *Atlas) Seasons(ctx context.Context, path spec.Path, progress Progress) (*Seasons, error) {
	if !shedsSeasons(path) {
		m, err := a.Node(ctx, path, progress)
		if err != nil {
			return nil, err
		}
		return &Seasons{Temperature: m.Temperature, Precipitation: m.Precipitation}, nil
	}
	if err := path.Validate(); err != nil {
		return nil, err
	}
	if len(a.pipelines[path.Level()]) == 0 {
		return nil, errs.New(i18n.Text("%s maps cannot be generated yet", path.Level().String()))
	}
	node := a.working(path)
	got, err := a.resolve(ctx, node, progress, false)
	a.worked(node)
	if err != nil {
		return nil, err
	}
	land := got[terrainTier]
	m := land.m
	a.lock.Lock()
	list := slices.Clone(land.told)
	seasons := land.seasons
	a.lock.Unlock()
	if seasons != nil {
		return seasons, nil
	}
	key := seasonsKey(land.key)
	if kept, found := a.cache.loadSeasons(ctx, a.spec, key); found {
		return kept, nil
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	again := &making{m: &Map{Parent: land.parent, Path: path, Params: m.Params, Seed: m.Seed}, parent: land.parent}
	stop := again.watched(progress)
	a.generate(ctx, again, a.pipelines[path.Level()], terrainTier)
	stop()
	if again.err != nil {
		return nil, again.err
	}
	seasons = again.m.shed()
	if a.cache != nil {
		a.cache.pending.Go(func() { a.cache.storeSeasons(key, list, seasons) })
	}
	return seasons, nil
}

// generate has the stages of a making's tier make its map.
func (a *Atlas) generate(ctx context.Context, one *making, stages []Stage, at tier) {
	m := one.m
	if at == terrainTier && one.parent == nil {
		m.Mesh = sphere.NewIcosphere(m.Params.WorldMeshLevel)
	}
	kept := &workings{}
	for i, stage := range stages {
		if stage.tier != at {
			continue
		}
		if one.err = ctx.Err(); one.err != nil {
			return
		}
		stageCtx := &StageCtx{
			Context: ctx,
			Map:     m,
			Parent:  one.parent,
			Seed:    m.Seed.Derive(stage.Name),
			spec:    a.spec,
			note: func(heard told) {
				a.lock.Lock()
				one.told = append(one.told, heard)
				a.lock.Unlock()
			},
			report: func(fraction float64) {
				one.tell(stage.Name, (float64(i)+fraction)/float64(len(stages)))
			},
			kept: kept,
		}
		stageCtx.Progress(0)
		if one.err = stage.Run(stageCtx); one.err != nil {
			return
		}
	}
}

// Forget lets go of the map of the node at path and of those of the nodes below it, so that each is generated afresh
// the next time it is asked for. Whoever is waiting for one that is being generated still gets it. The overviews of
// regions are kept, less any hold on the map of a continent that is let go, and so is the coarse map of a region
// whose own map is let go, but not those of the regions of a continent that is.
func (a *Atlas) Forget(path spec.Path) {
	a.lock.Lock()
	defer a.lock.Unlock()
	below := string(path) + "/"
	for one, node := range a.nodes {
		if one == path || path == spec.WorldPath || strings.HasPrefix(string(one), below) {
			// The calls that are at work on the node keep its makings going until they return.
			if node.callers == 0 {
				node.releaseAll()
			}
			delete(a.nodes, one)
		}
	}
	for one, held := range a.overviews {
		if path == spec.WorldPath || one.Parent() == path {
			a.overviews[one] = held.bare()
		}
	}
	for one := range a.coarser {
		if path == spec.WorldPath || one.Parent() == path {
			delete(a.coarser, one)
		}
	}
}
