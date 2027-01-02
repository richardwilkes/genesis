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
	"crypto/sha256"
	"encoding/hex"
	"runtime"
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

// pinned holds, for each processor architecture, the digest of each mesh that TestSubdivisionIsPinned makes. The
// architectures may differ in the last bit of an area, such as where one of them fuses a multiply into an add.
var pinned = map[string]map[string]string{
	"arm64": {
		"icosahedron":                    "55ac4ce87d3ad64d",
		"whole sphere":                   "191660cba93bf178",
		"patch, not divided":             "0376bad6b1bee06c",
		"patch, one level":               "778e1dc26290c121",
		"patch, three levels":            "ba203ff1f8d6c63c",
		"cell in two parts, not divided": "861e892caa5fac6d",
		"cell in two parts, two levels":  "086456e1726e4c20",
	},
}

// TestSubdivisionIsPinned fails when a mesh comes out other than it did: a vertex or a triangle at another index, a
// cell's neighbors from another start, or its area summed in another order. All that is generated goes by those, so
// if the change is meant, record the new digests here and treat it as a change to what is generated.
func TestSubdivisionIsPinned(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(6)
	center := sphere.FromLatLon(50, -20)
	var patch []int32
	for i, pos := range whole.Pos {
		if pos.AngleTo(center) < 0.3 {
			patch = append(patch, int32(i))
		}
	}
	// Two cells on either side of a third, which is then on the rim with a part of its cell on each side.
	around := whole.Neighbors(2000)
	pair := []int32{around[0], around[3]}
	for _, one := range []struct {
		mesh func() *sphere.Mesh
		name string
	}{
		{name: "icosahedron", mesh: func() *sphere.Mesh { return sphere.NewIcosphere(0) }},
		{name: "whole sphere", mesh: func() *sphere.Mesh { return sphere.NewIcosphere(6) }},
		{name: "patch, not divided", mesh: func() *sphere.Mesh { return whole.Refine(patch, 1, 0) }},
		{name: "patch, one level", mesh: func() *sphere.Mesh { return whole.Refine(patch, 1, 1) }},
		{name: "patch, three levels", mesh: func() *sphere.Mesh { return whole.Refine(patch, 1, 3) }},
		{name: "cell in two parts, not divided", mesh: func() *sphere.Mesh { return whole.Refine(pair, 0, 0) }},
		{name: "cell in two parts, two levels", mesh: func() *sphere.Mesh { return whole.Refine(pair, 0, 2) }},
	} {
		digest := func() string {
			hash := sha256.New()
			c.NoError(one.mesh().WriteAll(hash))
			return hex.EncodeToString(hash.Sum(nil)[:8])
		}
		got := digest()
		if want, ok := pinned[runtime.GOARCH]; ok {
			c.Equal(want[one.name], got, one.name)
		}
		// How the work is shared out between goroutines makes no difference.
		previous := runtime.GOMAXPROCS(1)
		alone := digest()
		runtime.GOMAXPROCS(previous)
		c.Equal(got, alone, one.name)
	}
}

func TestJoined(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(4)
	for _, levels := range []int{0, 2} {
		patch := whole.Refine([]int32{0, 300, 301}, 1, levels)
		first, joined := patch.Joined()
		c.Equal(len(patch.Source)+1, len(first))
		complete := 0
		for i, source := range patch.Source {
			if !patch.Complete(int32(i)) {
				continue
			}
			complete++
			beside := slices.Clone(joined[first[i]:first[i+1]])
			for k, to := range beside {
				beside[k] = patch.Source[to]
			}
			slices.Sort(beside)
			c.Equal(slices.Sorted(slices.Values(whole.Neighbors(source))), beside, "vertex %d, %d levels", i, levels)
		}
		c.True(complete > 0)
	}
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
		// One vertex asked for by itself has the same.
		theirs, shares := patch.LineageOf(i)
		c.Equal(corners, theirs)
		c.Equal(weights, shares)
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
