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
	"strconv"

	"github.com/richardwilkes/genesis/model/naming"
	"github.com/richardwilkes/genesis/model/sphere"
)

// continentArea is the least area, in square kilometers, that a landmass must have to be a continent rather than an
// island. The largest landmass is a continent whatever its size.
const continentArea = 5e6

// Continent is a large landmass, together with the islands that lie nearer to it than to any other.
type Continent struct {
	// ID identifies the continent within its world. The largest is "c1", the next largest "c2" and so on.
	ID string
	// Name is the continent's name.
	Name string
	// Language is the language that names the continent and everything on it.
	Language *naming.Language
	// Cells holds the cells of the continent and its islands, in ascending order.
	Cells []int32
	// Area is the area of those cells, in steradians.
	Area float64
	// Center is the point of the unit sphere at the middle of the continent's mainland, and Radius the angle, in
	// radians, from there to the farthest of the mainland's cells. The islands are left out, since one far from the
	// mainland would make them describe much more than the continent.
	Center sphere.Vec3
	Radius float64
	// Islands holds, for each of the continent's islands, a cap that holds the whole of it, in the order of the
	// islands' lowest cells.
	Islands []sphere.Cap
	// Extent is a cap that holds the middle of every one of the continent's cells, those of its islands too: the one
	// that Center and Radius describe if that does, and otherwise one near to the smallest that does.
	Extent sphere.Cap
}

// island returns a cap that holds the whole of the given cells of a mesh, taking a cell to be round. Its middle is
// theirs.
func island(mesh *sphere.Mesh, cells []int32) sphere.Cap {
	var middle sphere.Vec3
	for _, cell := range cells {
		middle = middle.Add(mesh.Pos[cell].Scale(mesh.Area[cell]))
	}
	around := sphere.Cap{Center: mesh.Pos[cells[0]]}
	if middle.Length() >= 1e-12 {
		around.Center = middle.Normalize()
	}
	for _, cell := range cells {
		around.Radius = max(around.Radius, around.Center.AngleTo(mesh.Pos[cell])+math.Sqrt(mesh.Area[cell]/math.Pi))
	}
	return around
}

// extent returns a cap that holds the middle of each of the given cells of a mesh: the mainland's if that does, and
// otherwise one near to the smallest that does.
func extent(mesh *sphere.Mesh, cells []int32, mainland sphere.Cap) sphere.Cap {
	within := func(cell int32) bool { return mainland.Center.AngleTo(mesh.Pos[cell]) <= mainland.Radius }
	if !slices.ContainsFunc(cells, func(cell int32) bool { return !within(cell) }) {
		return mainland
	}
	points := make([]sphere.Vec3, len(cells))
	for i, cell := range cells {
		points[i] = mesh.Pos[cell]
	}
	return sphere.Enclose(points, mainland.Center)
}

// partition divides the land into continents. Each stretch of land that the sea surrounds is a landmass. The large
// ones are the continents, largest first, and each of the rest is an island of the continent it lies nearest to.
func partition(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	count := len(mesh.Pos)

	// Find the landmasses.
	mass := make([]int32, count)
	for i := range mass {
		mass[i] = None
	}
	var areas []float64
	var pending []int32
	for i := range int32(count) {
		if mass[i] != None || m.Elevation[i] < 0 {
			continue
		}
		id := int32(len(areas))
		areas = append(areas, 0)
		mass[i] = id
		pending = append(pending[:0], i)
		for len(pending) > 0 {
			last := len(pending) - 1
			cell := pending[last]
			pending = pending[:last]
			areas[id] += mesh.Area[cell]
			for _, neighbor := range mesh.Neighbors(cell) {
				if mass[neighbor] == None && m.Elevation[neighbor] >= 0 {
					mass[neighbor] = id
					pending = append(pending, neighbor)
				}
			}
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.4)

	// The large ones are the continents, in order of size. Landmasses were numbered in order of their lowest cell,
	// which settles the order of any that are the same size.
	order := make([]int32, len(areas))
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortStableFunc(order, func(a, b int32) int {
		switch {
		case areas[a] > areas[b]:
			return -1
		case areas[a] < areas[b]:
			return 1
		default:
			return 0
		}
	})
	owner := make([]int32, len(areas))
	for i := range owner {
		owner[i] = None
	}
	for i, id := range order {
		if i > 0 && areas[id]*kmPerRadian*kmPerRadian < continentArea {
			break
		}
		owner[id] = int32(len(m.Continents))
		m.Continents = append(m.Continents, Continent{ID: "c" + strconv.Itoa(i+1)})
	}

	// An island belongs to the continent that is the shortest way from any part of it.
	var mainland []int32
	for i := range int32(count) {
		if mass[i] != None && owner[mass[i]] != None {
			mainland = append(mainland, i)
		}
	}
	distance, nearest := distanceFrom(mesh, mainland, math.Inf(1), nil)
	closest := make([]int32, len(areas))
	for i := range closest {
		closest[i] = None
	}
	for i := range int32(count) {
		id := mass[i]
		if id == None || owner[id] != None {
			continue
		}
		if closest[id] == None || distance[i] < distance[closest[id]] {
			closest[id] = i
		}
	}
	for id, cell := range closest {
		if cell != None {
			owner[id] = owner[mass[nearest[cell]]]
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.8)

	m.Continent = make([]int32, count)
	islands := make([][]int32, len(areas))
	for i := range int32(count) {
		m.Continent[i] = None
		if mass[i] == None {
			continue
		}
		m.Continent[i] = owner[mass[i]]
		continent := &m.Continents[owner[mass[i]]]
		continent.Cells = append(continent.Cells, i)
		continent.Area += mesh.Area[i]
		if mass[i] == order[owner[mass[i]]] {
			continent.Center = continent.Center.Add(mesh.Pos[i].Scale(mesh.Area[i]))
		} else {
			islands[mass[i]] = append(islands[mass[i]], i)
		}
	}
	for id, cells := range islands {
		if len(cells) != 0 {
			continent := &m.Continents[owner[id]]
			continent.Islands = append(continent.Islands, island(mesh, cells))
		}
	}
	for i := range m.Continents {
		continent := &m.Continents[i]
		if continent.Center.Length() < 1e-9 {
			// Land spread evenly around the planet has no middle, so any part of it will do.
			continent.Center = mesh.Pos[continent.Cells[0]]
		}
		continent.Center = continent.Center.Normalize()
		for _, cell := range continent.Cells {
			if mass[cell] == order[i] {
				continent.Radius = max(continent.Radius, continent.Center.AngleTo(mesh.Pos[cell]))
			}
		}
	}
	parallel(len(m.Continents), func(start, end int) {
		for i := start; i < end; i++ {
			continent := &m.Continents[i]
			continent.Extent = extent(mesh, continent.Cells, sphere.Cap{Center: continent.Center, Radius: continent.Radius})
		}
	})
	return nil
}
