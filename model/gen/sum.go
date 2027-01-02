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
	"runtime"
	"sync"
	"sync/atomic"
)

// sumPart is how many bytes of a file each part of its checksum is of.
const sumPart = 1 << 20

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// partSum is the checksum of a file of a cache, which is of all the bytes that it is given. The bytes are cut every
// sumPart, each part has a CRC of its own, and the checksum is the CRC of those in order. The parts that lie whole
// within what one call gives are therefore summed by the cores between them while the file is read or written
// further, which a CRC of all the bytes in turn cannot be, and the checksum is the same however the bytes are split
// between calls.
type partSum struct {
	// pending is the parts that are still being summed.
	pending sync.WaitGroup
	// sums holds the CRC of each part that is whole, those that one call gave together.
	sums [][]uint32
	// current is the CRC of the part that is not yet whole, and filled how many bytes there are of it.
	current uint32
	filled  int
}

// add takes in the bytes that follow those it has been given. They must stay as they are until sum is called.
func (s *partSum) add(p []byte) {
	for len(p) != 0 {
		if s.filled == 0 && len(p) >= sumPart {
			count := len(p) / sumPart
			sums := make([]uint32, count)
			s.sums = append(s.sums, sums)
			whole := p
			var next atomic.Int64
			for range min(runtime.GOMAXPROCS(0), count) {
				s.pending.Go(func() {
					for i := int(next.Add(1)) - 1; i < count; i = int(next.Add(1)) - 1 {
						sums[i] = crc32.Checksum(whole[i*sumPart:(i+1)*sumPart], castagnoli)
					}
				})
			}
			p = p[count*sumPart:]
			continue
		}
		take := min(len(p), sumPart-s.filled)
		s.current = crc32.Update(s.current, castagnoli, p[:take])
		s.filled += take
		p = p[take:]
		if s.filled == sumPart {
			s.sums = append(s.sums, []uint32{s.current})
			s.current, s.filled = 0, 0
		}
	}
}

// sum returns the checksum of what has been given so far, once all of it has been summed.
func (s *partSum) sum() uint32 {
	s.pending.Wait()
	var held []byte
	for _, sums := range s.sums {
		for _, one := range sums {
			held = binary.LittleEndian.AppendUint32(held, one)
		}
	}
	return crc32.Checksum(binary.LittleEndian.AppendUint32(held, s.current), castagnoli)
}
