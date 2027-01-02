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
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/sphere"
)

// distanceBands is how many bands the queue of distanceFrom has to the distance between two neighboring cells.
const distanceBands = 16

// distanceFrom returns each cell's distance over the mesh, in radians, from the nearest of the source cells, and which
// source that is. The search goes no further than limit, and when group is not nil, stays among the cells that have
// the same group as the source it started from. Cells it does not reach get an infinite distance and sphere.NoVertex.
func distanceFrom(mesh *sphere.Mesh, sources []int32, limit float64, group []int32) (distance []float64, nearest []int32) {
	distance = make([]float64, len(mesh.Pos))
	nearest = make([]int32, len(mesh.Pos))
	for i := range distance {
		distance[i] = math.Inf(1)
		nearest[i] = sphere.NoVertex
	}
	// Until a cell is reached, its distance is the least that it is waiting in the queue with. A way to it that is
	// longer than that would be passed over when the queue came to it, so it is not put in the queue at all.
	var queue bandQueue
	queue.restart(0, distanceBands/sphere.Spacing(mesh.Level))
	for _, source := range sources {
		distance[source] = 0
		queue.push(0, source, source)
	}
	for queue.len() > 0 {
		item := queue.pop()
		if nearest[item.cell] != sphere.NoVertex {
			continue
		}
		nearest[item.cell] = item.tag
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if nearest[neighbor] != sphere.NoVertex || (len(group) != 0 && group[neighbor] != group[item.cell]) {
				continue
			}
			key := item.key + mesh.Pos[item.cell].Sub(mesh.Pos[neighbor]).Length()
			if key <= limit && key <= distance[neighbor] {
				distance[neighbor] = key
				queue.push(key, neighbor, item.tag)
			}
		}
	}
	return distance, nearest
}

// levelAbove returns the level that the given share of the mesh's area has a value above. Ties are broken by cell, so
// the result does not depend on how the values were computed.
func levelAbove(mesh *sphere.Mesh, values []float64, share float64) float64 {
	order := highestFirst(values)
	var total float64
	for _, area := range mesh.Area {
		total += area
	}
	target := share * total
	if target <= 0 {
		return math.Inf(1)
	}
	var above float64
	for i, cell := range order {
		above += mesh.Area[cell]
		if above >= target {
			if i+1 < len(order) {
				return (values[cell] + values[order[i+1]]) / 2
			}
			break
		}
	}
	return math.Inf(-1)
}

// highestFirst returns the indexes of the values, which must be numbers, from the highest value down. Those of equal
// values are in rising order.
func highestFirst(values []float64) []int32 {
	// A key is lower the higher its value, as a whole number, so that the indexes can be sorted by the digits of
	// their keys, the least digit first. Each pass leaves those with the same digit in the order that they were in.
	const digit = 16
	keys := make([]uint64, len(values))
	order := make([]int32, len(values))
	for i, value := range values {
		if value == 0 {
			// Zero may have either sign.
			value = 0
		}
		bits := math.Float64bits(value)
		if bits>>63 != 0 {
			bits = ^bits
		} else {
			bits |= 1 << 63
		}
		keys[i] = ^bits
		order[i] = int32(i)
	}
	if len(values) == 0 {
		return order
	}
	spare := make([]int32, len(values))
	counts := make([]int32, 1<<digit)
	for shift := 0; shift < 64; shift += digit {
		clear(counts)
		for _, key := range keys {
			counts[key>>shift&(1<<digit-1)]++
		}
		if int(counts[keys[0]>>shift&(1<<digit-1)]) == len(keys) {
			continue
		}
		var before int32
		for i, count := range counts {
			counts[i] = before
			before += count
		}
		for _, at := range order {
			to := &counts[keys[at]>>shift&(1<<digit-1)]
			spare[*to] = at
			*to++
		}
		order, spare = spare, order
	}
	return order
}

// smoothstep returns 0 for x <= 0, 1 for x >= 1 and a smooth transition between.
func smoothstep(x float64) float64 {
	x = min(max(x, 0), 1)
	return x * x * (3 - 2*x)
}

// smooth replaces each value with a blend of itself and the average of its neighbors, the given number of times, which
// spreads sharp local differences out over a wider area.
func smooth(mesh *sphere.Mesh, values []float64, passes int) []float64 {
	next := make([]float64, len(values))
	for range passes {
		parallel(len(values), func(start, end int) {
			for i := start; i < end; i++ {
				neighbors := mesh.Neighbors(int32(i))
				var sum float64
				for _, neighbor := range neighbors {
					sum += values[neighbor]
				}
				next[i] = (values[i] + sum/float64(len(neighbors))) / 2
			}
		})
		values, next = next, values
	}
	return values
}

// smoothCarried returns what smooth gives, at the cells that a map's mesh carried over from its parent's, for a layer
// of the parent's map that has the given values at those cells, in the order that the mesh has them, and nothing at
// any other. A pass spreads a value no further than to the cells beside it, so only the cells within a pass of those
// carried over for each pass but the last are worked on, and not the whole of the parent's map.
func smoothCarried(parent, mesh *sphere.Mesh, values []float64, passes int) []float64 {
	// at holds where each of the parent's cells that is worked on is among them, and the place of a cell that holds
	// nothing for the rest.
	cells := slices.Clone(mesh.Source)
	at := make([]int32, len(parent.Pos))
	for i := range at {
		at[i] = None
	}
	for i, source := range mesh.Source {
		at[source] = int32(i)
	}
	from := 0
	for range passes - 1 {
		end := len(cells)
		for _, cell := range cells[from:end] {
			for _, neighbor := range parent.Neighbors(cell) {
				if at[neighbor] == None {
					at[neighbor] = int32(len(cells))
					cells = append(cells, neighbor)
				}
			}
		}
		from = end
	}
	nothing := int32(len(cells))
	beside := make([][6]int32, len(cells))
	parallel(len(cells), func(start, end int) {
		for i := start; i < end; i++ {
			for k, neighbor := range parent.Neighbors(cells[i]) {
				if beside[i][k] = at[neighbor]; beside[i][k] == None {
					beside[i][k] = nothing
				}
			}
		}
	})
	held := make([]float64, len(cells)+1)
	copy(held, values)
	next := make([]float64, len(held))
	for range passes {
		parallel(len(cells), func(start, end int) {
			for i := start; i < end; i++ {
				count := len(parent.Neighbors(cells[i]))
				var sum float64
				for _, neighbor := range beside[i][:count] {
					sum += held[neighbor]
				}
				next[i] = (held[i] + sum/float64(count)) / 2
			}
		})
		held, next = next, held
	}
	return held[:len(values)]
}

// latitudeBands is the number of bands of latitude that zonalMean averages over.
const latitudeBands = 36

// zonalMean returns a function that gives the average of a layer of values around the world at the latitude whose
// sine is given, blending between bands of latitude so that it changes smoothly from pole to pole.
func zonalMean(mesh *sphere.Mesh, values []float64) func(sinLatitude float64) float64 {
	var sums, areas [latitudeBands]float64
	position := func(sinLatitude float64) float64 {
		return (math.Asin(min(max(sinLatitude, -1), 1))/math.Pi + 0.5) * latitudeBands
	}
	for i, p := range mesh.Pos {
		band := min(int(position(p.Z)), latitudeBands-1)
		sums[band] += values[i] * mesh.Area[i]
		areas[band] += mesh.Area[i]
	}
	var means [latitudeBands]float64
	for band := range means {
		if areas[band] > 0 {
			means[band] = sums[band] / areas[band]
		} else if band > 0 {
			means[band] = means[band-1]
		}
	}
	return func(sinLatitude float64) float64 {
		// Bands are centered half a band in from their edges.
		at := min(max(position(sinLatitude)-0.5, 0), latitudeBands-1)
		low := min(int(at), latitudeBands-2)
		share := at - float64(low)
		return means[low]*(1-share) + means[low+1]*share
	}
}
