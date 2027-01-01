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
