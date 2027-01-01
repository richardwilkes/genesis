// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package noise

import (
	"math"

	"github.com/richardwilkes/genesis/model/seed"
)

// warpBase numbers the sub-streams Warp uses for its three axes, clear of the octave numbers.
const warpBase = 1 << 32

// Fractal describes a sum of noise octaves, each finer and usually fainter than the one before.
type Fractal struct {
	// Octaves is the number of octaves summed. Values below 1 are treated as 1.
	Octaves int
	// Frequency scales the point for the first octave, whose features are about 1/Frequency across.
	Frequency float64
	// Lacunarity multiplies the frequency from one octave to the next. 2 is typical.
	Lacunarity float64
	// Gain multiplies the amplitude from one octave to the next. 0.5 is typical.
	Gain float64
}

// octave returns the source for the numbered octave or sub-stream, so that no two share a lattice.
func (n Noise) octave(number uint64) Noise {
	return New(seed.Seed(n.key).DeriveN(number))
}

// FBM returns fractional Brownian motion at a point, in [-1, 1].
func (n Noise) FBM(f Fractal, x, y, z float64) float64 {
	var sum, norm float64
	freq := f.Frequency
	amp := 1.0
	for i := range max(f.Octaves, 1) {
		v := simplex(n.octave(uint64(i)).key, float64(x*freq), float64(y*freq), float64(z*freq))
		sum += float64(amp * v)
		norm += amp
		freq *= f.Lacunarity
		amp *= f.Gain
	}
	return sum / norm
}

// Ridged returns ridged multifractal noise at a point, in [0, 1]. Values near 1 form sharp, branching ridge lines, and
// the finer octaves only add detail where the coarser ones are already high.
func (n Noise) Ridged(f Fractal, x, y, z float64) float64 {
	var sum, norm float64
	freq := f.Frequency
	amp := 1.0
	weight := 1.0
	for i := range max(f.Octaves, 1) {
		v := 1 - math.Abs(simplex(n.octave(uint64(i)).key, float64(x*freq), float64(y*freq), float64(z*freq)))
		v = float64(v * v * weight)
		weight = min(v*2, 1)
		sum += float64(amp * v)
		norm += amp
		freq *= f.Lacunarity
		amp *= f.Gain
	}
	return sum / norm
}

// Warp returns the point moved along each axis by FBM noise of up to the given strength. Sampling something at the
// result rather than at the point bends its features.
func (n Noise) Warp(f Fractal, strength, x, y, z float64) (wx, wy, wz float64) {
	wx = x + float64(strength*n.octave(warpBase).FBM(f, x, y, z))
	wy = y + float64(strength*n.octave(warpBase+1).FBM(f, x, y, z))
	wz = z + float64(strength*n.octave(warpBase+2).FBM(f, x, y, z))
	return wx, wy, wz
}
