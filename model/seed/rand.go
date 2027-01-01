// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package seed

import (
	"math"
	"math/bits"

	"github.com/richardwilkes/toolbox/v3/xrand"
)

var _ xrand.Randomizer = &Rand{}

// Rand is a SplitMix64 generator. Obtain one from Seed.Rand; the zero value is the stream of Seed(0). It is not safe
// for concurrent use: give each goroutine a generator from a seed of its own.
type Rand struct {
	state uint64
}

// Uint64 returns the next 64 random bits.
func (r *Rand) Uint64() uint64 {
	r.state += golden
	return mix(r.state)
}

// Float64 returns a random number in [0, 1).
func (r *Rand) Float64() float64 {
	return float64(r.Uint64()>>11) / (1 << 53)
}

// Uint64n returns a random number in [0, n), or 0 if n is 0.
func (r *Rand) Uint64n(n uint64) uint64 {
	if n == 0 {
		return 0
	}
	// Lemire's method: the high word of a 128-bit product is unbiased once the few low words that would make some
	// results more likely than others are rejected.
	hi, lo := bits.Mul64(r.Uint64(), n)
	if lo < n {
		threshold := -n % n
		for lo < threshold {
			hi, lo = bits.Mul64(r.Uint64(), n)
		}
	}
	return hi
}

// Intn returns a random number in [0, n), or 0 if n <= 0.
func (r *Rand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.Uint64n(uint64(n)))
}

// NormFloat64 returns a normally distributed random number with a mean of 0 and a standard deviation of 1.
func (r *Rand) NormFloat64() float64 {
	// Marsaglia's polar method. The conversions keep the compiler from fusing a multiply into an add or subtract, which
	// would change the result on architectures that have a fused multiply-add.
	for {
		u := float64(float64(r.Uint64()>>11)/(1<<52)) - 1
		v := float64(float64(r.Uint64()>>11)/(1<<52)) - 1
		s := float64(u*u) + float64(v*v)
		if s > 0 && s < 1 {
			return u * math.Sqrt(-2*math.Log(s)/s)
		}
	}
}

// Shuffle randomizes the order of n elements, calling swap to exchange the elements at indexes i and j.
func (r *Rand) Shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, r.Intn(i+1))
	}
}
