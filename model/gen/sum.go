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
	"encoding/binary"
	"hash/crc32"
)

// sumPart is how many bytes of a file each part of its checksum is of.
const sumPart = 1 << 20

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// partSum is the checksum of a file of a cache, which is of all that is written to it. The bytes are cut every
// sumPart, each part has a CRC of its own, and the checksum is the CRC of those in order. The parts that lie whole
// within what one call writes are therefore shared among the cores, which a CRC of all the bytes in turn cannot be,
// and the checksum is the same however the bytes are split between calls.
type partSum struct {
	// sums holds the CRC of each part that is whole.
	sums []uint32
	// current is the CRC of the part that is not yet whole, and filled how many bytes there are of it.
	current uint32
	filled  int
}

// Write implements io.Writer.
func (s *partSum) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) != 0 {
		if s.filled == 0 && len(p) >= sumPart {
			count := len(p) / sumPart
			first := len(s.sums)
			s.sums = append(s.sums, make([]uint32, count)...)
			parallel(count, func(start, end int) {
				for i := start; i < end; i++ {
					s.sums[first+i] = crc32.Checksum(p[i*sumPart:(i+1)*sumPart], castagnoli)
				}
			})
			p = p[count*sumPart:]
			continue
		}
		take := min(len(p), sumPart-s.filled)
		s.current = crc32.Update(s.current, castagnoli, p[:take])
		s.filled += take
		p = p[take:]
		if s.filled == sumPart {
			s.sums = append(s.sums, s.current)
			s.current, s.filled = 0, 0
		}
	}
	return n, nil
}

// Sum32 returns the checksum of what has been written so far.
func (s *partSum) Sum32() uint32 {
	held := make([]byte, 0, 4*(len(s.sums)+1))
	for _, sum := range s.sums {
		held = binary.LittleEndian.AppendUint32(held, sum)
	}
	return crc32.Checksum(binary.LittleEndian.AppendUint32(held, s.current), castagnoli)
}
