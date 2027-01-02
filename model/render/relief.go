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
	"image/color"
	"math"
	"runtime"
	"sync"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// reliefExaggeration is how much steeper slopes are made for shading. A world map covers so much ground that its
	// true slopes would hardly shade at all.
	reliefExaggeration = 45
	// reliefDetail is how much of the slope that a region's map adds to its continent's counts toward its shading. The
	// cells of a region are so small that what is added between them, shaded in full, looks like sandpaper beside the
	// continent around it.
	reliefDetail = 0.35
)

// seaStops colors the sea by depth and landStops the land by height, both in meters.
var (
	seaStops = []stop{
		{at: -8000, color: color.RGBA{R: 10, G: 24, B: 66, A: 255}},
		{at: -4500, color: color.RGBA{R: 18, G: 46, B: 110, A: 255}},
		{at: -2500, color: color.RGBA{R: 30, G: 76, B: 148, A: 255}},
		{at: -800, color: color.RGBA{R: 56, G: 118, B: 186, A: 255}},
		{at: -150, color: color.RGBA{R: 98, G: 164, B: 214, A: 255}},
		{at: 0, color: color.RGBA{R: 150, G: 204, B: 234, A: 255}},
	}
	landStops = []stop{
		{at: 0, color: color.RGBA{R: 78, G: 138, B: 84, A: 255}},
		{at: 250, color: color.RGBA{R: 122, G: 168, B: 100, A: 255}},
		{at: 700, color: color.RGBA{R: 190, G: 196, B: 126, A: 255}},
		{at: 1400, color: color.RGBA{R: 198, G: 168, B: 110, A: 255}},
		{at: 2400, color: color.RGBA{R: 160, G: 122, B: 88, A: 255}},
		{at: 3600, color: color.RGBA{R: 150, G: 138, B: 130, A: 255}},
		{at: 5000, color: color.RGBA{R: 236, G: 236, B: 240, A: 255}},
	}
)

// lakeColor is the color of a lake, whatever its depth.
var lakeColor = color.RGBA{R: 98, G: 164, B: 214, A: 255}

// elevationShader colors the sea by depth and the land by height, shaded as if lit from the northwest. The coast
// follows the line where the height interpolated between cells crosses sea level.
func elevationShader(m *gen.Map) shader {
	light := hillshade(m)
	lakes := lakeCover(m)
	return func(s *sample) color.RGBA {
		height := s.value(m.Elevation)
		if height < 0 {
			// The sea floor is shaded more faintly than the land.
			return lit(ramp(seaStops, height), 1+0.35*(s.value(light)-1))
		}
		if s.value(lakes) > 0.5 {
			return lakeColor
		}
		return lit(ramp(landStops, height), s.value(light))
	}
}

// shadeHills works out what hillshade returns.
func shadeHills(m *gen.Map) []float64 {
	mesh := m.Mesh
	light := make([]float64, len(mesh.Pos))
	// coarse holds, for the map of a region, the slope of the ground at each cell of its continent's map that its mesh
	// started with, which are the first of its own.
	var coarse []sphere.Vec3
	var lineage *sphere.Lineage
	if m.Parent != nil && m.Parent.Parent != nil {
		coarse = slopes(m.Parent, mesh.Source)
		lineage = mesh.Lineage()
	}
	spread(len(light), func(start, end int) {
		for i := start; i < end; i++ {
			east, north := mesh.Gradient(m.Elevation, int32(i))
			if coarse != nil {
				var around sphere.Vec3
				for k, corner := range lineage.Corners[i] {
					if corner != sphere.NoVertex {
						around = around.Add(coarse[corner].Scale(lineage.Weights[i][k]))
					}
				}
				eastward, northward := sphere.Tangent(mesh.Pos[i])
				aroundEast, aroundNorth := around.Dot(eastward), around.Dot(northward)
				east = aroundEast + reliefDetail*(east-aroundEast)
				north = aroundNorth + reliefDetail*(north-aroundNorth)
			}
			slopeEast := east * reliefExaggeration / 6371000
			slopeNorth := north * reliefExaggeration / 6371000
			// The dot product of the ground's normal with the direction of the sun, relative to that of level ground.
			facing := (slopeEast*0.5 - slopeNorth*0.5 + math.Sqrt2/2) /
				math.Sqrt(slopeEast*slopeEast+slopeNorth*slopeNorth+1) / (math.Sqrt2 / 2)
			light[i] = min(max(1+0.85*(facing-1), 0.4), 1.4)
		}
	})
	return light
}

// slopes returns how fast the ground rises at each of the given cells of a map, per radian of arc, as a vector that
// points uphill.
func slopes(m *gen.Map, cells []int32) []sphere.Vec3 {
	mesh := m.Mesh
	all := make([]sphere.Vec3, len(cells))
	spread(len(all), func(start, end int) {
		for i := start; i < end; i++ {
			cell := cells[i]
			east, north := mesh.Gradient(m.Elevation, cell)
			eastward, northward := sphere.Tangent(mesh.Pos[cell])
			all[i] = eastward.Scale(east).Add(northward.Scale(north))
		}
	})
	return all
}

// spread calls work with each of the parts that it divides count items into, at the same time.
func spread(count int, work func(start, end int)) {
	workers := max(min(runtime.GOMAXPROCS(0), count), 1)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { work(i*count/workers, (i+1)*count/workers) })
	}
	wg.Wait()
}
