// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere_test

import (
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// requireMatchesWhole fails the test unless every vertex of the patch has the position its ID has in the whole sphere
// and, where its cell is complete, the same neighbors in the same order and the same area. It returns the number of
// complete cells.
func requireMatchesWhole(t *testing.T, patch, whole *sphere.Mesh) int {
	t.Helper()
	c := check.New(t)
	c.Equal(whole.Level, patch.Level)
	indexes := make(map[uint64]int32, len(whole.IDs))
	for i, id := range whole.IDs {
		indexes[id] = int32(i)
	}
	ids := func(m *sphere.Mesh, cells []int32) []uint64 {
		list := make([]uint64, len(cells))
		for i, cell := range cells {
			list[i] = m.IDs[cell]
		}
		return list
	}
	complete := 0
	for i, id := range patch.IDs {
		in, ok := indexes[id]
		if !ok {
			t.Fatalf("vertex %d of the patch is not in the whole sphere", i)
		}
		c.Equal(whole.Pos[in], patch.Pos[i], "position of vertex %d", i)
		if !patch.Complete(int32(i)) {
			continue
		}
		complete++
		c.Equal(ids(whole, whole.Neighbors(in)), ids(patch, patch.Neighbors(int32(i))), "neighbors of vertex %d", i)
		c.Equal(whole.Area[in], patch.Area[i], "area of vertex %d", i)
	}
	return complete
}

func TestRefine(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(2)
	// A pole, which is a pentagon, two cells elsewhere and a repeat.
	cells := []int32{0, 57, 58, 57}
	patch := whole.Refine(cells, 1, 2)
	complete := requireMatchesWhole(t, patch, sphere.NewIcosphere(4))
	c.True(complete > 0 && complete < len(patch.Pos))

	// The carried-over vertices come first, in order, and are whole exactly when they are a given cell or in its halo.
	start, end := patch.Added(2)
	c.Equal(int32(0), start)
	c.Equal(int32(len(patch.Source)), end)
	c.True(slices.IsSorted(patch.Source))
	wanted := make(map[int32]bool)
	for _, cell := range cells {
		wanted[cell] = true
		for _, neighbor := range whole.Neighbors(cell) {
			wanted[neighbor] = true
		}
	}
	for i, source := range patch.Source {
		c.Equal(whole.IDs[source], patch.IDs[i])
		c.Equal(wanted[source], patch.Complete(int32(i)), "cell %d", source)
		delete(wanted, source)
	}
	c.Equal(0, len(wanted))
	start, end = patch.Added(4)
	c.Equal(int32(len(patch.Pos)), end)
	c.True(start > int32(len(patch.Source)) && start < end)

	// A patch of a patch still matches the whole sphere.
	var inner []int32
	for i := range int32(len(patch.Pos)) {
		if patch.Complete(i) && len(inner) < 40 {
			inner = append(inner, i)
		}
	}
	finer := patch.Refine(inner, 0, 1)
	c.True(requireMatchesWhole(t, finer, sphere.NewIcosphere(5)) >= len(inner))
}

func TestLineage(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(4)
	const levels = 3
	patch := whole.Refine([]int32{0, 300, 301}, 1, levels)
	lineage := patch.Lineage()
	adjacent := func(a, b int32) bool {
		return slices.Contains(whole.Neighbors(patch.Source[a]), patch.Source[b])
	}
	var inside, carried int
	for i := range int32(len(patch.Pos)) {
		corners := lineage.Corners[i]
		weights := lineage.Weights[i]
		var at sphere.Vec3
		var total float64
		used := 0
		for k, corner := range corners {
			if corner == sphere.NoVertex {
				c.Equal(0.0, weights[k])
				continue
			}
			// Every weight is a whole number of the steps that three levels of subdivision divide an edge into.
			steps := weights[k] * (1 << levels)
			c.True(steps >= 1 && steps == float64(int(steps)), "weight %v of vertex %d", weights[k], i)
			c.True(k == 0 || corners[k-1] < corner, "corners %v of vertex %d", corners, i)
			c.True(k == 0 || adjacent(corners[k-1], corner) && adjacent(corners[0], corner))
			at = at.Add(patch.Pos[corner].Scale(weights[k]))
			total += weights[k]
			used++
		}
		c.Equal(1.0, total, "weights of vertex %d", i)
		c.True(at.Normalize().AngleTo(patch.Pos[i]) < 1e-4, "vertex %d is not where its weights put it", i)
		switch used {
		case 1:
			c.Equal(i, corners[0])
			c.Equal(i, patch.Carried(patch.Source[i]))
			carried++
		case 3:
			inside++
		}
	}
	c.Equal(len(patch.Source), carried)
	// Three levels of subdivision put 21 vertices inside each triangle.
	c.Equal(21*len(patch.Tris)/(1<<(2*levels)), inside)
	c.Equal(int32(sphere.NoVertex), patch.Carried(int32(len(whole.Pos)-1)))

	// The triangles that the patch started with are triangles of the whole sphere's, and each of the patch's triangles
	// lies in the one that its place among them gives it.
	roots, each := patch.Roots()
	c.Equal(len(patch.Tris), len(roots)*each)
	for i, tri := range patch.Tris {
		root := roots[i/each]
		if slices.ContainsFunc(root[:], func(vertex int32) bool { return int(vertex) >= len(patch.Source) }) ||
			!adjacent(root[0], root[1]) || !adjacent(root[1], root[2]) || !adjacent(root[2], root[0]) {
			t.Fatalf("%v is not a triangle that the patch started with", root)
		}
		for _, vertex := range tri {
			for _, corner := range lineage.Corners[vertex] {
				if corner != sphere.NoVertex && !slices.Contains(root[:], corner) {
					t.Fatalf("triangle %d is not in %v, which it is given as being part of", i, root)
				}
			}
		}
	}
	// A patch that is not subdivided started with the triangles it has.
	plain := whole.Refine([]int32{0}, 1, 0)
	roots, each = plain.Roots()
	c.Equal(plain.Tris, roots)
	c.Equal(1, each)
}
