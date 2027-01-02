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
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// What follows is for measuring what generation and the cache take, which the timing run mode does. Nothing else
// calls it.

// Digest returns what stands for all that the map holds other than the map of the node that holds it: its mesh, its
// layers and its features, as a cache keeps them. A map that is generated again has the digest that it had if
// nothing of it differs in the last bit.
func (m *Map) Digest() string {
	hash := sha256.New()
	w := mapWriter{out: hash, exact: true}
	w.fields(m, nil)
	if w.err != nil {
		return ""
	}
	return hex.EncodeToString(hash.Sum(nil)[:8])
}

// Part is a part of a map and the memory that it takes.
type Part struct {
	// Name is the name of the field of Map that holds the part, or of the field of the map's mesh after "Mesh.".
	Name string
	// Bytes is how many bytes of memory the part takes.
	Bytes int64
}

// Parts returns how much memory each field of the map takes, and each field of its mesh, in their order there. Those
// that take none are left out, as is the map of the node that holds this one. What two fields share is counted for
// the first.
func (m *Map) Parts() []Part {
	var parts []Part
	seen := make(map[uintptr]bool)
	add := func(prefix string, v reflect.Value) {
		for i := range v.NumField() {
			if field := v.Field(i); field.Type() != mapType && field.Type() != meshType {
				if size := reached(field, seen); size != 0 {
					parts = append(parts, Part{Name: prefix + v.Type().Field(i).Name, Bytes: int64(size)})
				}
			}
		}
	}
	if m.Mesh != nil {
		add("Mesh.", reflect.ValueOf(m.Mesh).Elem())
	}
	add("", reflect.ValueOf(m).Elem())
	return parts
}

// Size returns roughly how many bytes of memory the overview takes, leaving out the map of its continent.
func (o *Overview) Size() int64 {
	held := *o
	held.Parent = nil
	return int64(reached(reflect.ValueOf(&held), make(map[uintptr]bool)))
}

// Refined returns the mesh of the map made again from that of its parent's map, as the stage that refines it makes
// it, or as Atlas.Coarse does for a coarse map. It returns nil for the map of a world, and for one whose parent's map
// no longer has its node.
func (m *Map) Refined() *sphere.Mesh {
	if m.Parent == nil {
		return nil
	}
	return m.Parent.patch(m.Path, m.Mesh.Level)
}

// HoldSeasons has the atlas keep the seasons of each region's map that it generates for as long as it has the map,
// so that Seasons gives them without generating them again, which is for a digest of all that is generated. They
// are no part of what Size says the atlas holds. Call it before the atlas is first asked for a node.
func (a *Atlas) HoldSeasons() {
	a.holds = true
}

// Kept is what it took to have a cache keep something.
type Kept struct {
	// Bytes is how many bytes the files that hold it take.
	Bytes int64
	// Cut is how long it took to cut from the map of its region, which is nothing for a map.
	Cut time.Duration
	// Wrote is how long the files took to write.
	Wrote time.Duration
}

// OpenSharedCache returns a cache as OpenCache does, whose files are read by any program that holds a map in the form
// that the one which wrote them does, and not by that build alone. Nothing says that two such programs generate the
// same maps, so whoever names the directory answers for that.
func OpenSharedCache(dir string, limit int64) *Cache {
	return newCache(dir, limit, formTag)
}

// formTag returns what stands for the form in which the program holds a map and an overview and keeps them in a file.
var formTag = sync.OnceValue(func() string {
	var form strings.Builder
	fmt.Fprint(&form, cacheMagic, overviewMagic, coarseMagic, runtime.GOARCH, " ", Version)
	seen := make(map[reflect.Type]bool)
	describe(&form, reflect.TypeFor[Map](), seen)
	describe(&form, reflect.TypeFor[Overview](), seen)
	return "shared " + digestOf(form.String())
})

// describe writes the layout of a type, and of the types that it is made of, the first time that it comes to each.
func describe(form *strings.Builder, t reflect.Type, seen map[reflect.Type]bool) {
	fmt.Fprint(form, t.String(), " ", t.Size())
	if seen[t] {
		return
	}
	seen[t] = true
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		form.WriteString("[")
		describe(form, t.Elem(), seen)
		form.WriteString("]")
	case reflect.Struct:
		form.WriteString("{")
		for field := range t.Fields() {
			fmt.Fprint(form, field.Name, " ", field.Offset, " ")
			describe(form, field.Type, seen)
			form.WriteString(";")
		}
		form.WriteString("}")
	default:
	}
}

// made returns the makings of the map of the node at path and of its parent's, and what the stages of each tier of
// the first were told, if nothing of that map is left to generate.
func (a *Atlas) made(path spec.Path) (above, got *tiers, lists [tierCount][]told, err error) {
	a.lock.Lock()
	defer a.lock.Unlock()
	node := a.nodes[path]
	if node != nil {
		got = a.ready(node)
	}
	if got == nil {
		return nil, nil, lists, errs.New(i18n.Text("the map of %q has yet to be generated", string(path)))
	}
	if node.above != nil {
		above = a.ready(node.above)
	}
	for at, one := range got {
		lists[at] = slices.Clone(one.told)
	}
	return above, got, lists, nil
}

// Keep has a cache keep the map of the node at path as it does for an atlas that is given it, whether or not it has
// the map already, and returns what that took. The atlas must have nothing of the map left to generate.
func (a *Atlas) Keep(cache *Cache, path spec.Path) (Kept, error) {
	var kept Kept
	_, got, lists, err := a.made(path)
	if err != nil {
		return kept, err
	}
	for at, one := range got {
		// One that no stage made has nothing of its own to keep.
		if one.cancel == nil {
			continue
		}
		folder := cache.folder(one.key)
		if folder == "" {
			return kept, errs.New(i18n.Text("the cache keeps nothing"))
		}
		file := filepath.Join(folder, cache.fileName(one.id, path.Level() > level.Continent))
		start := time.Now()
		var size int64
		if size, err = writeMap(folder, file, lists[at], one.m, one.base()); err != nil {
			return kept, errs.Wrap(err)
		}
		kept.Wrote += time.Since(start)
		kept.Bytes += size
		cache.used.Add(size)
	}
	return kept, nil
}

// Size returns how many bytes of memory the seasons take.
func (s *Seasons) Size() int64 {
	return int64(reached(reflect.ValueOf(s), make(map[uintptr]bool)))
}

// KeepSeasons has a cache keep the seasons of the map of the region at path as it does for an atlas that is given it
// when the map is generated, and returns what that took. The atlas must hold the seasons, as HoldSeasons has it do,
// and have nothing of the map left to generate.
func (a *Atlas) KeepSeasons(cache *Cache, path spec.Path) (Kept, error) {
	var kept Kept
	_, got, lists, err := a.made(path)
	if err != nil {
		return kept, err
	}
	a.lock.Lock()
	seasons := got[terrainTier].seasons
	a.lock.Unlock()
	if seasons == nil {
		return kept, errs.New(i18n.Text("the atlas does not hold the seasons of %q", string(path)))
	}
	key := seasonsKey(got[terrainTier].key)
	folder := cache.folder(key)
	if folder == "" {
		return kept, errs.New(i18n.Text("the cache keeps nothing"))
	}
	file := filepath.Join(folder, cache.fileName(identify(key, lists[terrainTier]), true))
	start := time.Now()
	kept.Bytes, err = writeKept(folder, file, seasonsMagic, lists[terrainTier], func(w *mapWriter) { w.seasons(seasons) })
	if err != nil {
		return kept, errs.Wrap(err)
	}
	kept.Wrote = time.Since(start)
	cache.used.Add(kept.Bytes)
	return kept, nil
}

// KeepCuts has a cache keep what an atlas that is given it cuts from the map of the region at path when it lets go of
// the map, whether or not it has them already: the region's overview and its coarse maps, the coarsest first. It
// returns what each took. The atlas must have nothing of the region's map left to generate.
func (a *Atlas) KeepCuts(cache *Cache, path spec.Path) (overview Kept, coarse []Kept, err error) {
	if path.Level() != level.Region {
		return overview, nil, errs.New(i18n.Text("only the map of a region is cut from"))
	}
	above, got, lists, err := a.made(path)
	if err != nil {
		return overview, nil, err
	}
	from := got[placesTier].m
	list := slices.Concat(lists[terrainTier], lists[placesTier])
	keep := func(kept *Kept, key, magic string, fields func(w *mapWriter)) error {
		folder := cache.folder(key)
		if folder == "" {
			return errs.New(i18n.Text("the cache keeps nothing"))
		}
		start := time.Now()
		size, writeErr := writeKept(folder, filepath.Join(folder, cache.fileName(identify(key, list), false)), magic, list, fields)
		if writeErr != nil {
			return errs.Wrap(writeErr)
		}
		kept.Wrote = time.Since(start)
		kept.Bytes = size
		cache.used.Add(size)
		return nil
	}
	start := time.Now()
	o := cut(from)
	overview.Cut = time.Since(start)
	if err = keep(&overview, a.overviewKey(path, above), overviewMagic, func(w *mapWriter) { w.overview(o) }); err != nil {
		return overview, nil, err
	}
	for _, meshLevel := range CoarseLevels(&from.Params) {
		start = time.Now()
		land := landOf(from, meshLevel, false)
		one := Kept{Cut: time.Since(start)}
		if err = keep(&one, a.coarseKey(path, meshLevel, above), coarseMagic, func(w *mapWriter) { w.land(land) }); err != nil {
			return overview, nil, err
		}
		coarse = append(coarse, one)
	}
	return overview, coarse, nil
}
