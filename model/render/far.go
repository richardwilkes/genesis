// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"slices"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

// far is what the overviews of a scene have of the regions of one continent's map. Where a region has one, its
// cities, the rivers and the highways that leave its cells, and the biomes of those cells are drawn as the overview
// has them and not as the continent's map does. Its methods take a nil far as one with no overview.
type far struct {
	m *gen.Map
	// by holds the overview of each of the map's regions, or nil.
	by []*gen.Overview
	// lines holds what river has returned for each of the map's rivers, once it has been asked for.
	lines []*farLine
	once  []sync.Once
	// covers holds what biomes has returned, once it has been asked for.
	covers  []biome.Biome
	covered sync.Once
}

// farLine is one of a continent's rivers as the overviews have it.
type farLine struct {
	// points holds the points of the unit sphere that the river passes through, and steps the index in the river's
	// Cells of the cell that the river has last left at each of them.
	points []sphere.Vec3
	steps  []int32
	// caps holds what capsOf gives for the points.
	caps []sphere.Cap
}

func newFar(m *gen.Map) *far {
	return &far{
		m:     m,
		by:    make([]*gen.Overview, len(m.Regions)),
		lines: make([]*farLine, len(m.Rivers)),
		once:  make([]sync.Once, len(m.Rivers)),
	}
}

// of returns the overview of the region that a cell of the continent's map is one of, or nil.
func (f *far) of(cell int32) *gen.Overview {
	if f == nil {
		return nil
	}
	region := f.m.Region[cell]
	if region == gen.None {
		return nil
	}
	return f.by[region]
}

// owns reports whether a cell of the continent's map is one of a region that has an overview.
func (f *far) owns(cell int32) bool {
	return f.of(cell) != nil
}

// biomes returns what covers each cell of the continent's map, which is what an overview has for a cell where it has
// other than the map does.
func (f *far) biomes() []biome.Biome {
	f.covered.Do(func() {
		f.covers = f.m.Biome
		cloned := false
		for _, o := range f.by {
			if o == nil || len(o.Biomes) == 0 || len(f.m.Biome) == 0 {
				continue
			}
			if !cloned {
				f.covers = slices.Clone(f.m.Biome)
				cloned = true
			}
			for _, one := range o.Biomes {
				f.covers[one.Cell] = one.Biome
			}
		}
	})
	return f.covers
}

// site returns where the overviews have the city at an index in the continent's Cities stand. ok is false if none
// has it.
func (f *far) site(city int) (at sphere.Vec3, ok bool) {
	if f == nil {
		return at, false
	}
	if o := f.by[f.m.Cities[city].Region]; o != nil {
		for i := range o.Cities {
			if int(o.Cities[i].City) == city {
				return o.Cities[i].At, true
			}
		}
	}
	return at, false
}

// course returns the way that the overviews have a river take on from a cell of the continent's map, or nil.
func (f *far) course(cell int32) []sphere.Vec3 {
	if o := f.of(cell); o != nil {
		if i, found := slices.BinarySearchFunc(o.Rivers, cell, func(one gen.Course, cell int32) int {
			return int(one.Cell - cell)
		}); found {
			return o.Rivers[i].Points
		}
	}
	return nil
}

// stretch returns the way that the overviews have the highway at an index in the continent's Roads take from the cell
// at an index in its Cells, or nil.
func (f *far) stretch(road, from int) *gen.Stretch {
	if o := f.of(f.m.Roads[road].Cells[from]); o != nil {
		if i, found := slices.BinarySearchFunc(o.Highways, [2]int{road, from}, func(one gen.Stretch, at [2]int) int {
			if int(one.Road) != at[0] {
				return int(one.Road) - at[0]
			}
			return int(one.From) - at[1]
		}); found {
			return &o.Highways[i]
		}
	}
	return nil
}

// river returns the river at an index in the continent's Rivers as the overviews have it, or nil if they have no way
// for any step of it.
func (f *far) river(i int) *farLine {
	f.once[i].Do(func() {
		cells := f.m.Rivers[i].Cells
		pos := f.m.Mesh.Pos
		last := len(cells) - 1
		line := &farLine{}
		found := false
		ended := false
		for k, cell := range cells[:last] {
			way := f.course(cell)
			// A way that stops short of the next cell is where the river ends.
			if way != nil && k+1 != last && way[len(way)-1] != pos[cells[k+1]] {
				way = nil
			}
			if way == nil {
				line.points = append(line.points, pos[cell])
				line.steps = append(line.steps, int32(k))
				continue
			}
			found = true
			if ended = k+1 == last; !ended {
				way = way[:len(way)-1]
			}
			for range way {
				line.steps = append(line.steps, int32(k))
			}
			line.points = append(line.points, way...)
		}
		if !found {
			return
		}
		if !ended {
			line.points = append(line.points, pos[cells[last]])
			line.steps = append(line.steps, int32(last))
		}
		line.caps = capsOf(len(line.points), func(k int) sphere.Vec3 { return line.points[k] })
		f.lines[i] = line
	})
	return f.lines[i]
}
