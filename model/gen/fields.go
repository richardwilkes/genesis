// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
