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
	var queue cellQueue
	for _, source := range sources {
		queue.push(0, source, source)
	}
	for queue.len() > 0 {
		item := queue.pop()
		if nearest[item.cell] != sphere.NoVertex {
			continue
		}
		distance[item.cell] = item.key
		nearest[item.cell] = item.tag
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if nearest[neighbor] != sphere.NoVertex || (len(group) != 0 && group[neighbor] != group[item.cell]) {
				continue
			}
			if key := item.key + mesh.Pos[item.cell].Sub(mesh.Pos[neighbor]).Length(); key <= limit {
				queue.push(key, neighbor, item.tag)
			}
		}
	}
	return distance, nearest
}

// levelAbove returns the level that the given share of the mesh's area has a value above. Ties are broken by cell, so
// the result does not depend on how the values were computed.
func levelAbove(mesh *sphere.Mesh, values []float64, share float64) float64 {
	order := make([]int32, len(values))
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortFunc(order, func(a, b int32) int {
		switch {
		case values[a] > values[b]:
			return -1
		case values[a] < values[b]:
			return 1
		default:
			return int(a - b)
		}
	})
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
