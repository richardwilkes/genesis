// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

// cellQueue is a priority queue of cells, lowest key first. Entries with equal keys come out in order of cell and then
// tag, so the order never depends on the order they were pushed in.
type cellQueue struct {
	items []queuedCell
}

type queuedCell struct {
	key  float64
	cell int32
	tag  int32
}

func (a queuedCell) before(b queuedCell) bool {
	if a.key != b.key {
		return a.key < b.key
	}
	if a.cell != b.cell {
		return a.cell < b.cell
	}
	return a.tag < b.tag
}

func (q *cellQueue) len() int {
	return len(q.items)
}

func (q *cellQueue) push(key float64, cell, tag int32) {
	item := queuedCell{key: key, cell: cell, tag: tag}
	q.items = append(q.items, item)
	i := len(q.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !item.before(q.items[parent]) {
			break
		}
		q.items[i] = q.items[parent]
		i = parent
	}
	q.items[i] = item
}

func (q *cellQueue) pop() queuedCell {
	top := q.items[0]
	last := len(q.items) - 1
	item := q.items[last]
	q.items = q.items[:last]
	i := 0
	for {
		child := 2*i + 1
		if child >= last {
			break
		}
		if child+1 < last && q.items[child+1].before(q.items[child]) {
			child++
		}
		if !q.items[child].before(item) {
			break
		}
		q.items[i] = q.items[child]
		i = child
	}
	if last > 0 {
		q.items[i] = item
	}
	return top
}

// heapify puts the items, which may be in any order, in the order that pop needs them in.
func (q *cellQueue) heapify() {
	count := len(q.items)
	for start := count/2 - 1; start >= 0; start-- {
		item := q.items[start]
		i := start
		for {
			child := 2*i + 1
			if child >= count {
				break
			}
			if child+1 < count && q.items[child+1].before(q.items[child]) {
				child++
			}
			if !q.items[child].before(item) {
				break
			}
			q.items[i] = q.items[child]
			i = child
		}
		q.items[i] = item
	}
}

// bandLimit is the most bands that a bandQueue sorts its cells into.
const bandLimit = 1 << 16

// bandQueue is a cellQueue for keys that mostly rise, as those of a flood or of a search for a way do. It gives up the
// same cells in the same order as a cellQueue would, and sooner when it holds many: the keys are sorted into bands, and
// only the cells of the lowest band that has any are kept in order. The rest wait in their own bands until the queue
// comes to them.
type bandQueue struct {
	// near holds the cells of the band that the queue has come to, and far those of each band above it.
	near cellQueue
	far  [][]queuedCell
	// spare holds the slices of the bands that have been emptied, for the bands yet to be filled.
	spare [][]queuedCell
	// base is the key that the first band starts at, and perKey how many bands there are to one of key. at is the band
	// that near holds, top the highest band that has been given a cell, and count how many cells the queue holds.
	base   float64
	perKey float64
	at     int
	top    int
	count  int
}

// newFloodQueue returns a queue for floods of land that is no higher than highest, in meters.
func newFloodQueue(highest float64) *bandQueue {
	q := &bandQueue{far: make([][]queuedCell, bandLimit)}
	q.restart(0, bandLimit/max(highest, 1))
	return q
}

// restart empties the queue, and has it sort the keys it is given next into bands from base up, with perKey bands to
// one of key. A key may still be anything: one below base goes into the first band, and one past the last band into
// the last.
func (q *bandQueue) restart(base, perKey float64) {
	q.near.items = q.near.items[:0]
	for band := q.at + 1; band <= q.top; band++ {
		if q.far[band] != nil {
			q.spare = append(q.spare, q.far[band][:0])
			q.far[band] = nil
		}
	}
	q.base, q.perKey, q.at, q.top, q.count = base, perKey, -1, -1, 0
}

func (q *bandQueue) len() int {
	return q.count
}

func (q *bandQueue) push(key float64, cell, tag int32) {
	band := 0
	if scaled := (key - q.base) * q.perKey; scaled >= bandLimit-1 {
		band = bandLimit - 1
	} else if scaled > 0 {
		band = int(scaled)
	}
	q.count++
	if band <= q.at {
		q.near.push(key, cell, tag)
		return
	}
	if band >= len(q.far) {
		q.far = append(q.far, make([][]queuedCell, band+1-len(q.far))...)
	}
	if q.far[band] == nil {
		if last := len(q.spare) - 1; last >= 0 {
			q.far[band] = q.spare[last]
			q.spare = q.spare[:last]
		}
	}
	q.far[band] = append(q.far[band], queuedCell{key: key, cell: cell, tag: tag})
	q.top = max(q.top, band)
}

func (q *bandQueue) pop() queuedCell {
	if q.near.len() == 0 {
		if q.near.items != nil {
			q.spare = append(q.spare, q.near.items)
		}
		for q.at++; len(q.far[q.at]) == 0; q.at++ {
		}
		q.near.items = q.far[q.at]
		q.far[q.at] = nil
		q.near.heapify()
	}
	item := q.near.pop()
	q.count--
	if q.count == 0 {
		// The next cells may have any keys.
		q.at = -1
	}
	return item
}
