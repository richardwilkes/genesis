// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package noise_test

import (
	"testing"

	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/toolbox/v3/check"
)

var testFractal = noise.Fractal{Octaves: 5, Frequency: 2, Lacunarity: 2, Gain: 0.5}

// TestNoiseIsStable pins the noise at fixed points. The values must match exactly on every architecture, and a changed
// kernel would silently change every world.
func TestNoiseIsStable(t *testing.T) {
	c := check.New(t)
	n := noise.New(seed.New("demo"))
	c.Equal(-0.18967792639999906, n.At(0.3, -1.7, 2.9))
	c.Equal(0.4680707554758293, n.At(-104.25, 33.5, 0.125))
	c.Equal(-0.21298329599999938, noise.New(seed.New("other")).At(0.3, -1.7, 2.9))
	c.Equal(-0.19796027788387058, n.FBM(testFractal, 0.3, -1.7, 2.9))
	c.Equal(0.3639140428417719, n.Ridged(testFractal, 0.3, -1.7, 2.9))
	x, y, z := n.Warp(testFractal, 0.25, 0.3, -1.7, 2.9)
	c.Equal([]float64{0.2365267596387093, -1.7145893735225806, 2.9438592371612904}, []float64{x, y, z})
}

// TestNoiseRange checks that each kind of noise stays within its documented range and uses most of it.
func TestNoiseRange(t *testing.T) {
	c := check.New(t)
	n := noise.New(seed.New("range"))
	r := seed.New("points").Rand()
	atLow, atHigh := 0.0, 0.0
	fbmLow, fbmHigh := 0.0, 0.0
	ridgedLow, ridgedHigh := 1.0, 0.0
	for range 500000 {
		x := r.Float64()*200 - 100
		y := r.Float64()*200 - 100
		z := r.Float64()*200 - 100
		v := n.At(x, y, z)
		atLow, atHigh = min(atLow, v), max(atHigh, v)
		v = n.FBM(testFractal, x, y, z)
		fbmLow, fbmHigh = min(fbmLow, v), max(fbmHigh, v)
		v = n.Ridged(testFractal, x, y, z)
		ridgedLow, ridgedHigh = min(ridgedLow, v), max(ridgedHigh, v)
	}
	c.True(atLow >= -1 && atLow < -0.95, "At low %v", atLow)
	c.True(atHigh <= 1 && atHigh > 0.95, "At high %v", atHigh)
	c.True(fbmLow >= -1 && fbmLow < -0.6, "FBM low %v", fbmLow)
	c.True(fbmHigh <= 1 && fbmHigh > 0.6, "FBM high %v", fbmHigh)
	c.True(ridgedLow >= 0 && ridgedLow < 0.05, "Ridged low %v", ridgedLow)
	c.True(ridgedHigh <= 1 && ridgedHigh > 0.9, "Ridged high %v", ridgedHigh)
}
