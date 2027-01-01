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

	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/spec"
)

const (
	// lapsePerMeter is how much colder the air gets with each meter of height, in degrees Celsius.
	lapsePerMeter = 0.0065
	// equatorTemperature is the average temperature at sea level on the equator, in degrees Celsius.
	equatorTemperature = 28
	// inlandReach is how far from the sea the climate goes on getting more continental, in kilometers.
	inlandReach = 1800
)

// sunSeason is where the sun stands in each season, as a share of the planet's axial tilt: overhead in the south in
// the northern winter and in the north in the northern summer. The air lags behind the sun, which is why spring is a
// little cooler than autumn.
var sunSeason = [SeasonCount]float64{-0.9, -0.1, 0.9, 0.1}

// temperature works out how warm each cell is in each season. It is warmest at the equator and colder toward the poles
// and with height, and the seasons swing further the higher the latitude and the further from the sea.
func temperature(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	tilt := m.Params.AxialTiltDeg / spec.DefaultAxialTiltDeg
	// The more the axis tilts, the more sun the poles get over the year and the less the equator does.
	contrast := min(max(42-12*(tilt-1), 18), 56)
	inland := continentality(m)
	wobble := noise.New(ctx.Seed)
	fractal := noise.Fractal{Octaves: 3, Frequency: 3, Lacunarity: 2, Gain: 0.5}
	for season := range m.Temperature {
		m.Temperature[season] = make([]float64, len(mesh.Pos))
	}
	m.MeanTemperature = make([]float64, len(mesh.Pos))
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			mean := equatorTemperature - contrast*math.Pow(math.Abs(p.Z), 2.4) -
				lapsePerMeter*max(m.Elevation[i], 0) + m.Params.TempOffsetC + 1.5*wobble.FBM(fractal, p.X, p.Y, p.Z)
			swing := 27 * tilt * p.Z * inland[i]
			var total float64
			for season, sun := range sunSeason {
				m.Temperature[season][i] = mean + sun*swing
				total += m.Temperature[season][i]
			}
			m.MeanTemperature[i] = total / SeasonCount
		}
	})
	return ctx.Canceled()
}

// continentality returns how far each cell's seasons swing, as a share of the widest swing: least over the open sea,
// which warms and cools slowly, and most deep inside a continent.
func continentality(m *Map) []float64 {
	mesh := m.Mesh
	var coast []int32
	for i := range int32(len(mesh.Pos)) {
		if m.Elevation[i] >= 0 {
			continue
		}
		for _, neighbor := range mesh.Neighbors(i) {
			if m.Elevation[neighbor] >= 0 {
				coast = append(coast, i)
				break
			}
		}
	}
	fromSea, _ := distanceFrom(mesh, coast, math.Inf(1), nil)
	inland := make([]float64, len(mesh.Pos))
	for i := range inland {
		switch {
		case m.Elevation[i] < 0:
			inland[i] = 0.22
		case math.IsInf(fromSea[i], 1):
			// A world with no sea.
			inland[i] = 1
		default:
			inland[i] = 0.4 + 0.6*smoothstep(fromSea[i]*kmPerRadian/inlandReach)
		}
	}
	return inland
}
