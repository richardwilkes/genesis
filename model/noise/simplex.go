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

// tetrahedron says which two corners of a cube are the second and third corners of one of the six tetrahedra that
// the cube is split into, as the steps along each axis to them from the cube's first corner. The steps are held as
// whole numbers and as floating-point ones.
type tetrahedron struct {
	i1, j1, k1, i2, j2, k2 int64
	x1, y1, z1, x2, y2, z2 float64
}

// tetrahedra holds the tetrahedron that holds a point, by the order of the point's offsets from the first corner of
// its cube: 1 if x is at least y, plus 2 if y is at least z, plus 4 if x is at least z. No point gives 3 or 4. It is a
// table so that nothing branches on the order, which is as good as random.
var tetrahedra = [8]tetrahedron{
	{k1: 1, j2: 1, k2: 1, z1: 1, y2: 1, z2: 1},
	{k1: 1, i2: 1, k2: 1, z1: 1, x2: 1, z2: 1},
	{j1: 1, j2: 1, k2: 1, y1: 1, y2: 1, z2: 1},
	{i1: 1, i2: 1, j2: 1, x1: 1, x2: 1, y2: 1},
	{i1: 1, i2: 1, k2: 1, x1: 1, x2: 1, z2: 1},
	{i1: 1, i2: 1, k2: 1, x1: 1, x2: 1, z2: 1},
	{j1: 1, i2: 1, j2: 1, y1: 1, x2: 1, y2: 1},
	{i1: 1, i2: 1, j2: 1, x1: 1, x2: 1, y2: 1},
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

	var order int
	if x0 >= y0 {
		order = 1
	}
	if y0 >= z0 {
		order |= 2
	}
	if x0 >= z0 {
		order |= 4
	}
	in := &tetrahedra[order]

	i := int64(fi)
	j := int64(fj)
	k := int64(fk)
	sum := corner(key, i, j, k, x0, y0, z0)
	sum += corner(key, i+in.i1, j+in.j1, k+in.k1, x0-in.x1+unskew, y0-in.y1+unskew, z0-in.z1+unskew)
	sum += corner(key, i+in.i2, j+in.j2, k+in.k2, x0-in.x2+unskew2, y0-in.y2+unskew2, z0-in.z2+unskew2)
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

// signBit is the bit of a floating-point number that makes it negative.
const signBit = 1 << 63

// gradients holds the twelve gradients, which are the vectors from the center of a cube to the middle of each edge.
// The dot product of (x, y, z) with one of them is the sum of two of the three, each as it is or negated: first and
// second say which two, and the other two hold the sign bit for each that is negated.
var gradients = [12]struct {
	first, second             uint8
	negateFirst, negateSecond uint64
}{
	{first: 0, second: 1},
	{first: 1, second: 0, negateSecond: signBit},
	{first: 0, second: 1, negateSecond: signBit},
	{first: 0, second: 1, negateFirst: signBit, negateSecond: signBit},
	{first: 0, second: 2},
	{first: 2, second: 0, negateSecond: signBit},
	{first: 0, second: 2, negateSecond: signBit},
	{first: 0, second: 2, negateFirst: signBit, negateSecond: signBit},
	{first: 1, second: 2},
	{first: 2, second: 1, negateSecond: signBit},
	{first: 1, second: 2, negateSecond: signBit},
	{first: 1, second: 2, negateFirst: signBit, negateSecond: signBit},
}

// gradient returns the dot product of (x, y, z) with the gradient of the lattice corner (i, j, k), which a hash of
// the corner picks. It is worked out from a table so that nothing branches on the hash.
func gradient(key uint64, i, j, k int64, x, y, z float64) float64 {
	h := key + uint64(i)*0x9e3779b97f4a7c15
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h += uint64(j) * 0xc2b2ae3d27d4eb4f
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h += uint64(k) * 0x165667b19e3779f9
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h = (h ^ h>>32) * 0xd6e8feb86659fd93
	h ^= h >> 32
	picked := &gradients[(h>>32)*12>>32]
	at := [3]float64{x, y, z}
	return math.Float64frombits(math.Float64bits(at[picked.first])^picked.negateFirst) +
		math.Float64frombits(math.Float64bits(at[picked.second])^picked.negateSecond)
}
