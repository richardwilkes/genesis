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
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

// cacheWorld is a small world for the tests of the cache, with the paths of its world, of a continent and of the
// smallest of the continent's regions that has a village.
type cacheWorld struct {
	t     *testing.T
	spec  *spec.Spec
	paths []spec.Path
	// ran holds the stages that the last call to generate ran.
	ran []string
}

func newCacheWorld(t *testing.T) *cacheWorld {
	t.Helper()
	w := &cacheWorld{t: t, spec: smallWorld("hydrology"), paths: []spec.Path{spec.WorldPath, "c1"}}
	w.spec.World.MeshLevel.Continent = new(6)
	w.spec.World.MeshLevel.Region = new(9)
	a := NewAtlas(w.spec)
	continent, err := a.Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := len(continent.Regions) - 1; i >= 0 && len(w.paths) == 2; i-- {
		path := spec.Path("c1").Child(continent.Regions[i].ID)
		var region *Map
		if region, err = a.Node(t.Context(), path, nil); err != nil {
			t.Fatal(err)
		}
		if last := len(region.Settlements) - 1; last >= 0 && region.Settlements[last].City == None {
			w.paths = append(w.paths, path, path.Child(region.Settlements[last].ID))
		}
	}
	if len(w.paths) == 2 {
		t.Fatal("no region has a village")
	}
	return w
}

// generate has a new atlas for a spec generate the maps of the first so many of the paths, with a cache if one is
// given, and returns the atlas and the maps once the cache has all of them that it is going to keep.
func (w *cacheWorld) generate(s *spec.Spec, cache *Cache, count int) (*Atlas, []*Map) {
	w.t.Helper()
	w.ran = nil
	a := newAtlas(s, watched(&w.ran))
	a.SetCache(cache)
	all := make([]*Map, count)
	for i := range all {
		var err error
		if all[i], err = a.Node(w.t.Context(), w.paths[i], nil); err != nil {
			w.t.Fatal(err)
		}
	}
	if cache != nil {
		cache.Wait()
	}
	return a, all
}

// stages returns the stages that generate the maps of the paths from the given one on.
func (w *cacheWorld) stages(from int) []string {
	var all []string
	for _, path := range w.paths[from:3] {
		for _, stage := range pipelines[path.Level()] {
			all = append(all, string(path)+" "+stage.Name)
		}
	}
	return all
}

// files returns the path and the size of each file under a directory.
func files(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	all := make(map[string]int64)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			var info fs.FileInfo
			if info, err = d.Info(); err == nil {
				all[path] = info.Size()
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// TestCache checks that an atlas takes from a cache the maps that another one generated for a spec which says the
// same of them, that they are the maps it would generate and take about the memory, that the seasons which the map of
// a region goes without are had from the cache as they are generated, that a map from the cache serves to generate
// those of the nodes below it, that a change to the spec has only what it bears on generated again, that neither a map
// kept by another program nor a damaged one is taken, and that one whose texts take less room in its file than in
// memory is.
func TestCache(t *testing.T) {
	c := check.New(t)
	w := newCacheWorld(t)
	const room = 1 << 30
	same := func(want, got []*Map) {
		t.Helper()
		for i, m := range got {
			c.Equal(digest(want[i]), digest(m), "the map of %q", m.Path)
			c.True(reflect.DeepEqual(want[i].Mesh, m.Mesh), "the mesh of %q", m.Path)
			c.True(i == 0 || m.Parent == got[i-1], "the map of %q is not on that of its parent", m.Path)
		}
	}
	plain, want := w.generate(w.spec, nil, 3)

	cache := newCache(t.TempDir(), room, func() string { return "one" })
	_, got := w.generate(w.spec, cache, 3)
	c.Equal(w.stages(0), w.ran)
	same(want, got)
	kept, got := w.generate(w.spec, cache, 3)
	c.Equal(0, len(w.ran), "%v ran though the cache has their maps", w.ran)
	same(want, got)
	// The lists of cells of the lakes and rivers that a later tier names are held again, which is little.
	for _, path := range w.paths[:3] {
		c.True(float64(kept.Size(path)) <= 1.03*float64(plain.Size(path)),
			"the map of %q takes %d bytes from the cache and %d generated", path, kept.Size(path), plain.Size(path))
	}

	// A region's map comes without its seasons, which the cache has for an atlas that reads the map and one with no
	// cache generates again.
	region := w.paths[2]
	c.True(want[1].Temperature[Winter] != nil && want[2].Temperature[Winter] == nil && got[2].Precipitation[Summer] == nil,
		"a continent's map is to hold its seasons and a region's is not")
	seasonsOf := func(a *Atlas, path spec.Path) *Seasons {
		t.Helper()
		seasons, err := a.Seasons(t.Context(), path, nil)
		c.NoError(err)
		return seasons
	}
	wanted := seasonsOf(plain, region)
	c.Equal(len(want[2].Mesh.Pos), len(wanted.Temperature[Winter]))
	w.ran = nil
	seasons := seasonsOf(kept, region)
	c.Equal(0, len(w.ran), "%v ran though the cache has the seasons", w.ran)
	c.True(reflect.DeepEqual(wanted, seasons), "the seasons of %q from the cache are not those that are generated", region)
	held := seasonsOf(plain, "c1")
	c.True(&held.Temperature[Winter][0] == &want[1].Temperature[Winter][0], "the seasons of a continent are its map's own")

	// With only the world's map in a cache, the others are generated from it.
	only := newCache(t.TempDir(), room, func() string { return "one" })
	w.generate(w.spec, only, 1)
	_, got = w.generate(w.spec, only, 3)
	c.Equal(w.stages(1), w.ran)
	same(want, got)

	// Naming a village bears on the names of its region alone.
	named := w.spec.Clone()
	named.SetName(w.paths[3], "Highgate")
	_, want = w.generate(named, nil, 3)
	_, got = w.generate(named, cache, 3)
	c.Equal([]string{string(w.paths[2]) + " " + namesStage}, w.ran)
	same(want, got)

	_, want = w.generate(w.spec, nil, 3)
	_, got = w.generate(w.spec, newCache(cache.dir, room, func() string { return "two" }), 3)
	c.Equal(w.stages(0), w.ran, "the maps that another program kept were taken")
	same(want, got)

	for path, size := range files(t, cache.dir) {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		c.NoError(err)
		held := []byte{0}
		_, err = f.ReadAt(held, size/2)
		c.NoError(err)
		held[0] ^= 1
		_, err = f.WriteAt(held, size/2)
		c.NoError(err)
		c.NoError(f.Close())
	}
	_, got = w.generate(w.spec, cache, 3)
	c.Equal(w.stages(0), w.ran, "damaged maps were taken")
	same(want, got)

	short := &Map{Taken: slices.Repeat([]string{"a"}, 10000)}
	cache.store("short", identify("short", nil), nil, short, nil)
	var back Map
	_, _, found := cache.load(t.Context(), w.spec, "short", &back, nil)
	c.True(found, "a map of short names was not taken")
	c.True(slices.Equal(short.Taken, back.Taken), "the short names are not those that were kept")
}

// TestCacheOfLentMaps pins that a cache is not given the map of a region that is generated only for an overview or a
// coarse map to be cut from, though it is given the maps above it, and that it is given every tier of one that is
// asked for while it is generated so.
func TestCacheOfLentMaps(t *testing.T) {
	c := check.New(t)
	w := newCacheWorld(t)
	path := w.paths[2]
	params := w.spec.Params()
	const room = 1 << 30
	tag := func() string { return "one" }
	for _, cut := range []struct {
		from func(a *Atlas) error
		what string
	}{
		{what: "an overview", from: func(a *Atlas) error {
			_, err := a.Overview(t.Context(), path, nil)
			return err
		}},
		{what: "a coarse map", from: func(a *Atlas) error {
			_, err := a.Coarse(t.Context(), path, CoarseLevels(&params)[0], nil)
			return err
		}},
	} {
		cache := newCache(t.TempDir(), room, tag)
		a := NewAtlas(w.spec)
		a.SetCache(cache)
		c.NoError(cut.from(a))
		cache.Wait()
		w.generate(w.spec, cache, 3)
		c.Equal(w.stages(2), w.ran, "with the cache of an atlas that cut %s", cut.what)
	}

	// The first tier of the region's map is done, and the cache was not given it, by the time that the map is asked
	// for, which is while the first stage of the next tier is held up.
	cache := newCache(t.TempDir(), room, tag)
	stages := watched(&w.ran)
	reached, seen, held := make(chan struct{}), make(chan struct{}), make(chan struct{})
	at := slices.IndexFunc(stages[level.Region], func(stage Stage) bool { return stage.tier == placesTier })
	run := stages[level.Region][at].Run
	stages[level.Region][at].Run = func(ctx *StageCtx) error {
		close(reached)
		<-held
		return run(ctx)
	}
	a := newAtlas(w.spec, stages)
	a.SetCache(cache)
	failed := make(chan error, 2)
	go func() {
		_, err := a.Overview(t.Context(), path, nil)
		failed <- err
	}()
	<-reached
	go func() {
		var once sync.Once
		_, err := a.Node(t.Context(), path, func(of spec.Path, _ string, _ float64) {
			if of == path {
				once.Do(func() { close(seen) })
			}
		})
		failed <- err
	}()
	<-seen
	close(held)
	c.NoError(<-failed)
	c.NoError(<-failed)
	cache.Wait()
	w.generate(w.spec, cache, 3)
	c.Equal(0, len(w.ran), "%v ran though the map was asked for while an overview was cut from it", w.ran)
}

// TestTagOf checks that the tag of a program is that of what its file holds, and that there is none for a file that
// has changed since the program was started.
func TestTagOf(t *testing.T) {
	c := check.New(t)
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		c.NoError(os.WriteFile(path, []byte(text), 0o600))
		return path
	}
	soon := time.Now().Add(time.Hour)
	one, err := tagOf(write("one", "a build"), soon)
	c.NoError(err)
	c.True(cacheName(one[:cacheNameLength]), "%q is not a hash", one)
	same, err := tagOf(write("same", "a build"), soon)
	c.NoError(err)
	c.Equal(one, same)
	other, err := tagOf(write("other", "another build"), soon)
	c.NoError(err)
	c.NotEqual(one, other)
	_, err = tagOf(write("one", "a build"), time.Now().Add(-time.Hour))
	c.HasError(err)
}

// TestCacheLimit checks that a cache deletes the maps that were used the longest ago once its maps take more room
// than they may, that a map which is taken from it counts as used, that what another program kept and then the maps
// of regions go before the rest however lately they were used, that a limit of 0 has it keep nothing, and that it
// leaves alone what is not its own.
func TestCacheLimit(t *testing.T) {
	c := check.New(t)
	w := newCacheWorld(t)
	dir := t.TempDir()
	other := filepath.Join(dir, "other", "notes.txt")
	c.NoError(os.Mkdir(filepath.Dir(other), 0o755))
	c.NoError(os.WriteFile(other, []byte("not a map"), 0o600))
	cache := newCache(dir, 1<<30, func() string { return "one" })
	w.generate(w.spec, cache, 3)
	all := files(t, dir)
	delete(all, other)
	long := time.Now().Add(-time.Hour)
	for path := range all {
		c.NoError(os.Chtimes(path, long, long))
	}

	// Taking the world's map from the cache leaves its files the ones last used, which are those kept when there is
	// only room for as much as they take.
	w.generate(w.spec, cache, 1)
	c.Equal(0, len(w.ran))
	var room int64
	used := make(map[string]int64)
	for path, size := range all {
		info, err := os.Stat(path)
		c.NoError(err)
		if info.ModTime().After(long.Add(time.Minute)) {
			used[path] = size
			room += size
		}
	}
	c.True(len(used) != 0 && len(used) < len(all), "%d of the %d files count as used", len(used), len(all))
	cache.SetLimit(room)
	cache.Wait()
	left := files(t, dir)
	delete(left, other)
	c.Equal(used, left)
	w.generate(w.spec, cache, 1)
	c.Equal(0, len(w.ran))

	cache.SetLimit(0)
	cache.Wait()
	w.generate(w.spec, cache, 3)
	c.Equal(w.stages(0), w.ran)
	c.Equal(map[string]int64{other: int64(len("not a map"))}, files(t, dir))

	// The maps of the world and of the continent are the ones used the longest ago, and the only ones left once there
	// is room for no more than them: what another program kept, under either form of name, and the region's map go.
	shared := t.TempDir()
	cache = newCache(shared, 1<<30, func() string { return "one" })
	w.generate(w.spec, cache, 3)
	w.generate(w.spec, newCache(shared, 1<<30, func() string { return "two" }), 1)
	unmarked := filepath.Join(shared, digestOf("a folder"), digestOf("a file"))
	c.NoError(os.Mkdir(filepath.Dir(unmarked), 0o755))
	c.NoError(os.WriteFile(unmarked, []byte("a map"), 0o600))
	lasting := make(map[string]int64)
	room = 0
	all = files(t, shared)
	for path, size := range all {
		used := time.Now()
		if _, mark, spare, _ := cacheFile(filepath.Base(path)); mark == cache.mark() {
			used = long.Add(time.Minute)
			if !spare {
				used = long
				lasting[path] = size
				room += size
			}
		}
		c.NoError(os.Chtimes(path, used, used))
	}
	c.True(len(lasting) != 0 && len(lasting) < len(all)-2, "%d of the %d files are to be left", len(lasting), len(all))
	cache.SetLimit(room)
	cache.Wait()
	c.Equal(lasting, files(t, shared))
}

// TestPartSum checks that the checksum of a file goes by its bytes alone, however they are split between the calls
// that write them, and that it is another once any byte is, in a part that the cores share as in one that they do
// not.
func TestPartSum(t *testing.T) {
	c := check.New(t)
	data := make([]byte, 3*sumPart+sumPart/3)
	state := uint64(1)
	for i := range data {
		state = state*6364136223846793005 + 1442695040888963407
		data[i] = byte(state >> 56)
	}
	sumOf := func(data []byte, sizes ...int) uint32 {
		var sum partSum
		for at := 0; len(data) != 0; at++ {
			take := len(data)
			if len(sizes) != 0 {
				take = min(take, sizes[at%len(sizes)])
			}
			sum.add(data[:take])
			data = data[take:]
		}
		return sum.sum()
	}
	for _, length := range []int{0, 1, sumPart - 1, sumPart, sumPart + 1, 2 * sumPart, len(data)} {
		whole := sumOf(data[:length])
		for _, sizes := range [][]int{{1 << 12}, {3, sumPart + 5}, {sumPart/2 + 1, 2*sumPart + 7}, {sumPart}} {
			c.Equal(whole, sumOf(data[:length], sizes...), "%d bytes written %v at a time", length, sizes)
		}
		if length != 0 {
			c.NotEqual(whole, sumOf(data[:length-1]), "%d bytes and one fewer", length)
		}
		for _, at := range []int{0, sumPart - 1, sumPart, 2*sumPart + sumPart/2, length - 1} {
			if at >= 0 && at < length {
				data[at] ^= 0x10
				c.NotEqual(whole, sumOf(data[:length]), "%d bytes with the one at %d changed", length, at)
				c.NotEqual(whole, sumOf(data[:length], sumPart/2+1, 2*sumPart+7), "the same, written in pieces")
				data[at] ^= 0x10
			}
		}
	}
}
