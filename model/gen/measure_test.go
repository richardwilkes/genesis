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
	"testing"
	"unsafe"

	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestKeep checks that an atlas which is given a cache reads from it what Keep and KeepCuts had it keep for another
// atlas, in place of generating any of it, and that a map has the digest that it had before it was kept, which a map
// of another node does not.
func TestKeep(t *testing.T) {
	c := check.New(t)
	w := newCacheWorld(t)
	region := w.paths[2]
	cache := newCache(t.TempDir(), 1<<30, func() string { return "one" })
	a, generated := w.generate(w.spec, nil, 3)
	for _, path := range w.paths[:3] {
		kept, err := a.Keep(cache, path)
		c.NoError(err)
		c.True(kept.Bytes > 0, "no file holds the map of %q", path)
	}
	_, coarse, err := a.KeepCuts(cache, region)
	c.NoError(err)
	params := w.spec.Params()
	levels := CoarseLevels(&params)
	c.Equal(len(levels), len(coarse))

	_, read := w.generate(w.spec, cache, 3)
	c.Equal(0, len(w.ran), "%v ran though the cache was given the maps", w.ran)
	for i := range read {
		c.Equal(generated[i].Digest(), read[i].Digest(), "the map of %q", w.paths[i])
	}
	c.NotEqual(generated[1].Digest(), generated[2].Digest())

	// An atlas that has the continent's map and not the region's reads what was cut from that.
	w.ran = nil
	b := newAtlas(w.spec, watched(&w.ran))
	b.SetCache(cache)
	_, err = b.Overview(t.Context(), region, nil)
	c.NoError(err)
	for _, meshLevel := range levels {
		_, err = b.Coarse(t.Context(), region, meshLevel, nil)
		c.NoError(err)
	}
	c.Equal(0, len(w.ran), "%v ran though the cache was given what is cut from the map", w.ran)
}

// TestParts checks that the parts of a map take all of the memory that the map does but for the map and the mesh
// themselves.
func TestParts(t *testing.T) {
	m, err := NewAtlas(smallWorld("hydrology")).Node(t.Context(), "c1", nil)
	if err != nil {
		t.Fatal(err)
	}
	var all int64
	for _, part := range m.Parts() {
		all += part.Bytes
	}
	check.New(t).Equal(measure([]*Map{m}), all+int64(unsafe.Sizeof(Map{})+unsafe.Sizeof(sphere.Mesh{})))
}
