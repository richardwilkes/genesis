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

const (
	skew    = 1.0 / 3.0
	unskew  = 1.0 / 6.0
	unskew2 = 2.0 / 6.0
	// simplexScale brings the sum of the corner contributions, whose extremes were found by search to be just over
	// ±0.013, into [-1, 1].
	simplexScale = 76.8
)

// Noise is a source of 3D simplex noise. Sources made from different seeds are unrelated.
type Noise struct {
	key uint64
}

// New returns the noise source for the seed.
func New(s seed.Seed) Noise {
	return Noise{key: uint64(s)}
}

// At returns the noise at a point, in [-1, 1]. Features are about one unit across.
func (n Noise) At(x, y, z float64) float64 {
	return simplex(n.key, x, y, z)
}

func simplex(key uint64, x, y, z float64) float64 {
	// Skew the point into the lattice of cubes to find the cube that holds it.
	s := float64((x + y + z) * skew)
	fi := math.Floor(x + s)
	fj := math.Floor(y + s)
	fk := math.Floor(z + s)
	t := float64((fi + fj + fk) * unskew)
	x0 := x - (fi - t)
	y0 := y - (fj - t)
	z0 := z - (fk - t)

	// The cube is split into six tetrahedra. The order of the offsets says which one holds the point, and so which two
	// of the cube's corners are the tetrahedron's second and third.
	var i1, j1, k1, i2, j2, k2 int64
	switch {
	case x0 >= y0 && y0 >= z0:
		i1, i2, j2 = 1, 1, 1
	case x0 >= z0 && z0 > y0:
		i1, i2, k2 = 1, 1, 1
	case z0 > x0 && x0 >= y0:
		k1, i2, k2 = 1, 1, 1
	case z0 > y0 && y0 > x0:
		k1, j2, k2 = 1, 1, 1
	case y0 >= z0 && z0 > x0:
		j1, j2, k2 = 1, 1, 1
	default:
		j1, i2, j2 = 1, 1, 1
	}

	i := int64(fi)
	j := int64(fj)
	k := int64(fk)
	sum := corner(key, i, j, k, x0, y0, z0)
	sum += corner(key, i+i1, j+j1, k+k1, x0-float64(i1)+unskew, y0-float64(j1)+unskew, z0-float64(k1)+unskew)
	sum += corner(key, i+i2, j+j2, k+k2, x0-float64(i2)+unskew2, y0-float64(j2)+unskew2, z0-float64(k2)+unskew2)
	sum += corner(key, i+1, j+1, k+1, x0-0.5, y0-0.5, z0-0.5)
	return sum * simplexScale
}

// corner returns the contribution of the lattice corner (i, j, k) to a point offset from it by (x, y, z).
func corner(key uint64, i, j, k int64, x, y, z float64) float64 {
	t := 0.5 - float64(x*x) - float64(y*y) - float64(z*z)
	if t <= 0 {
		return 0
	}
	t *= t
	return float64(t * t * gradient(key, i, j, k, x, y, z))
}

// gradient returns the dot product of (x, y, z) with the gradient of the lattice corner (i, j, k), which is one of the
// twelve vectors from the center of a cube to the middle of an edge.
func gradient(key uint64, i, j, k int64, x, y, z float64) float64 {
	h := key + uint64(i)*0x9e3779b97f4a7c15
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h += uint64(j) * 0xc2b2ae3d27d4eb4f
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h += uint64(k) * 0x165667b19e3779f9
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h ^= h >> 32
	switch (h >> 32) * 12 >> 32 {
	case 0:
		return x + y
	case 1:
		return y - x
	case 2:
		return x - y
	case 3:
		return -x - y
	case 4:
		return x + z
	case 5:
		return z - x
	case 6:
		return x - z
	case 7:
		return -x - z
	case 8:
		return y + z
	case 9:
		return z - y
	case 10:
		return y - z
	default:
		return -y - z
	}
}
