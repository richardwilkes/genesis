// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package seed_test

import (
	"math"
	"testing"

	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestSeedsAreStable pins the seeds made from fixed inputs. A changed mixer would silently change every world.
func TestSeedsAreStable(t *testing.T) {
	c := check.New(t)
	demo := seed.New("demo")
	for _, tc := range []struct {
		name string
		got  seed.Seed
		want seed.Seed
	}{
		{name: "empty text", got: seed.New(""), want: 0x7854dafb9e3db343},
		{name: "short text", got: demo, want: 0x0c133237963a860f},
		{name: "text longer than a chunk", got: seed.New("my-campaign-long-seed"), want: 0x5274f264de0317f7},
		{name: "named", got: demo.Derive("tectonics"), want: 0xaa42c349d57cc476},
		{name: "named twice", got: demo.Derive("c2", "r5"), want: 0x151bcf4527ab0c93},
		{name: "named in steps", got: demo.Derive("c2").Derive("r5"), want: 0x151bcf4527ab0c93},
		{name: "numbered zero", got: demo.DeriveN(0), want: 0x2732ad791287f27a},
		{name: "numbered", got: demo.DeriveN(17), want: 0x09a1fa0938d5a171},
	} {
		c.Equal(tc.want, tc.got, tc.name)
	}
	c.NotEqual(demo.Derive("c2", "r5"), demo.Derive("r5", "c2"), "the order of the parts must matter")
}

// TestRandIsStable pins what each distribution draws from a fixed seed.
func TestRandIsStable(t *testing.T) {
	c := check.New(t)
	r := seed.New("demo").Rand()
	c.Equal(uint64(0x195a02c1ed9aa84a), r.Uint64())
	c.Equal(uint64(0x37d05490983ce6b4), r.Uint64())
	c.Equal(0.3996578643316483, r.Float64())
	c.Equal(0.079330666790564, r.Float64())
	c.Equal(3, r.Intn(10))
	c.Equal(64, r.Intn(1000))
	c.Equal(uint64(910813617112), r.Uint64n(1<<40))
	// math.Log may differ in its last bit between architectures, so the normal draws are compared with a tolerance.
	for _, want := range []float64{0.08823013122093999, -0.6138455396026844} {
		c.True(math.Abs(r.NormFloat64()-want) < 1e-12)
	}
	order := []int{0, 1, 2, 3, 4, 5, 6, 7}
	r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	c.Equal([]int{2, 3, 4, 1, 7, 0, 5, 6}, order)
}

func TestBoundedDrawsOfNothing(t *testing.T) {
	c := check.New(t)
	r := seed.New("demo").Rand()
	c.Equal(0, r.Intn(0))
	c.Equal(0, r.Intn(-3))
	c.Equal(uint64(0), r.Uint64n(0))
}

// TestDistributions checks that bounded draws are uniform and normal draws have the documented mean and deviation.
func TestDistributions(t *testing.T) {
	c := check.New(t)
	r := seed.New("distributions").Rand()
	const perBucket = 100000
	counts := make([]int, 6)
	for range perBucket * len(counts) {
		counts[r.Intn(len(counts))]++
	}
	for i, count := range counts {
		c.True(math.Abs(float64(count-perBucket)) < perBucket/50, "bucket %d holds %d", i, count)
	}
	const draws = 200000
	var sum, sumSq float64
	for range draws {
		v := r.NormFloat64()
		sum += v
		sumSq += v * v
	}
	c.True(math.Abs(sum/draws) < 0.01, "mean %v", sum/draws)
	c.True(math.Abs(sumSq/draws-1) < 0.02, "variance %v", sumSq/draws)
}
