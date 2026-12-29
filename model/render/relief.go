// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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

// reliefExaggeration is how much steeper slopes are made for shading. A world map covers so much ground that its true
// slopes would hardly shade at all.
const reliefExaggeration = 45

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

// elevationShader colors the sea by depth and the land by height, shaded as if lit from the northwest. The coast
// follows the line where the height interpolated between cells crosses sea level.
func elevationShader(m *gen.Map) shader {
	light := hillshade(m)
	return func(s *sample) color.RGBA {
		height := s.value(m.Elevation)
		if height < 0 {
			// The sea floor is shaded more faintly than the land.
			return lit(ramp(seaStops, height), 1+0.35*(s.value(light)-1))
		}
		return lit(ramp(landStops, height), s.value(light))
	}
}

// hillshade returns how brightly each cell is lit by a sun in the northwest, halfway up the sky: 1 for level ground,
// more for slopes that face the sun and less for those that face away.
func hillshade(m *gen.Map) []float64 {
	mesh := m.Mesh
	light := make([]float64, len(mesh.Pos))
	cells := func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			east := sphere.Vec3{Z: 1}.Cross(p)
			if east.Length() < 1e-9 {
				east = sphere.Vec3{Y: 1}
			}
			east = east.Normalize()
			north := p.Cross(east)
			// Fit a plane to the heights of the neighbors to find how steeply the ground rises to the east and north.
			var ee, en, nn, eh, nh float64
			for _, neighbor := range mesh.Neighbors(int32(i)) {
				offset := mesh.Pos[neighbor].Sub(p)
				e := offset.Dot(east)
				n := offset.Dot(north)
				rise := m.Elevation[neighbor] - m.Elevation[i]
				ee += e * e
				en += e * n
				nn += n * n
				eh += e * rise
				nh += n * rise
			}
			det := ee*nn - en*en
			if det == 0 {
				light[i] = 1
				continue
			}
			scale := reliefExaggeration / (6371000 * det)
			slopeEast := (eh*nn - nh*en) * scale
			slopeNorth := (nh*ee - eh*en) * scale
			// The dot product of the ground's normal with the direction of the sun, relative to that of level ground.
			facing := (slopeEast*0.5 - slopeNorth*0.5 + math.Sqrt2/2) /
				math.Sqrt(slopeEast*slopeEast+slopeNorth*slopeNorth+1) / (math.Sqrt2 / 2)
			light[i] = min(max(1+0.85*(facing-1), 0.4), 1.4)
		}
	}
	workers := min(runtime.GOMAXPROCS(0), len(light))
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { cells(i*len(light)/workers, (i+1)*len(light)/workers) })
	}
	wg.Wait()
	return light
}
