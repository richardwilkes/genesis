// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package seed

const (
	golden    = 0x9e3779b97f4a7c15
	salt      = 0xd1b54a32d192ed03
	stringTag = 0x6a09e667f3bcc908
)

// Seed identifies one random stream. Changing how seeds are made or derived changes every generated world, which
// requires a new gen.Version.
type Seed uint64

// New returns the seed for the given text. Any text is valid, including none.
func New(text string) Seed {
	return Seed(0).Derive(text)
}

// Derive returns the seed of the sub-stream named by parts, which is independent of this one and of every sub-stream
// with other names. Derive("a", "b") is Derive("a").Derive("b"), and the order of the parts matters.
func (s Seed) Derive(parts ...string) Seed {
	for _, part := range parts {
		s = Seed(combine(uint64(s), hashString(part)))
	}
	return s
}

// DeriveN returns the seed of the sub-stream numbered n, which is independent of this one and of every sub-stream with
// another number or with a name.
func (s Seed) DeriveN(n uint64) Seed {
	return Seed(combine(uint64(s), n))
}

// Rand returns a generator positioned at the start of this seed's stream.
func (s Seed) Rand() Rand {
	return Rand{state: uint64(s)}
}

// mix is the SplitMix64 finalizer.
func mix(z uint64) uint64 {
	z ^= z >> 30
	z *= 0xbf58476d1ce4e5b9
	z ^= z >> 27
	z *= 0x94d049bb133111eb
	return z ^ z>>31
}

// combine folds v into s. It is not symmetric, so the order in which values are folded in matters.
func combine(s, v uint64) uint64 {
	return mix(mix(s+golden) ^ mix(v+salt))
}

// hashString hashes str eight bytes at a time. The length is folded in first, so that the zero padding of the final
// bytes cannot make two strings collide.
func hashString(str string) uint64 {
	h := stringTag ^ uint64(len(str))
	for str != "" {
		n := min(len(str), 8)
		var chunk uint64
		for i := range n {
			chunk |= uint64(str[i]) << (8 * i)
		}
		h = combine(h, chunk)
		str = str[n:]
	}
	return h
}
