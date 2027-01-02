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

	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// worldPrecipitation is the precipitation averaged over the whole world, in millimeters a year, when the moisture
	// parameter is 1.
	worldPrecipitation = 1000
	// carrySteps is how many steps of the size of a cell of a level 7 mesh moisture is carried before the rain it
	// drops along the way is measured. It is enough to cross a continent.
	carrySteps = 120
	// measureSteps is how many further steps the rain is averaged over.
	measureSteps = 24
)

// The rates below are shares per step the size of a cell of a level 7 mesh, about 60 kilometers.
const (
	// evaporation is the moisture the sea gives perfectly dry air, as a share of what the air can hold. Moister air
	// takes up less, in proportion.
	evaporation = 0.025
	// recycling is the share of the rain that falls on warm land that goes back into the air. Cold land gives back
	// less, and frozen land nothing.
	recycling = 0.5
	// mixing is the share of a cell's moisture that is evened out with its neighbors by passing storms.
	mixing = 0.15
	// dryRate is the share of its moisture that air drops however dry the weather, tropicRate the further share where
	// the trade winds meet and rise, and frontRate the further share along the track of the storms that the westerlies
	// carry.
	dryRate    = 0.004
	tropicRate = 0.07
	frontRate  = 0.05
	// tropicWidth and frontWidth are how far those two belts of rain spread, polarWidth how far the second spreads
	// toward the pole, and frontLatitude where the storm track lies, in degrees of latitude relative to where the trade
	// winds meet.
	tropicWidth   = 11
	frontWidth    = 16
	polarWidth    = 30
	frontLatitude = 50
	// capacityDoubling is how many degrees warmer air must be to hold twice the moisture, and evaporationDoubling how
	// many degrees warmer the sea must be to give up twice as much.
	capacityDoubling    = 20
	evaporationDoubling = 28
	// landConvection is how much more readily air rises where the trade winds meet over land than over sea.
	landConvection = 1.4
	// heatRate is the further share air drops over land 10 degrees warmer than is usual for its latitude.
	heatRate = 0.03
	// climbRate is the further share air drops per meter it is made to climb per radian of arc it travels, and
	// climbLimit the most that can come to.
	climbRate  = 1.5e-6
	climbLimit = 0.5
	// sinkRate is how strongly sinking air holds on to its moisture, per meter it sinks per radian of arc.
	sinkRate = 1.2e-5
)

// precipitation works out how much rain and snow falls on each cell in each season by carrying moisture on the wind.
// Air picks moisture up over the sea, more of it the warmer the water, and drops it wherever it rises: where winds
// meet, over land heated by the summer sun, and above all where it is forced up a slope. Air that has crossed a range
// has little left and holds on to that as it sinks, which is the rain shadow. Cold air can hold little, so whatever it
// is carrying beyond that falls too.
func precipitation(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	count := len(mesh.Pos)
	// Everything is worked out in steps of one cell, so on a coarser or finer mesh there are fewer or more steps, each
	// of which does more or less.
	stride := math.Pow(2, float64(7-mesh.Level))
	perStep := func(rate float64) float64 { return 1 - math.Pow(1-min(rate, 0.99), stride) }
	carry := max(int(math.Ceil(carrySteps/stride)), 6)
	measure := max(int(math.Ceil(measureSteps/stride)), 3)

	// The wind blows over the land where there is land and over a level sea elsewhere, whatever the sea floor does.
	surface := make([]float64, count)
	for i, height := range m.Elevation {
		surface[i] = max(height, 0)
	}
	slopeEast := make([]float64, count)
	slopeNorth := make([]float64, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			slopeEast[i], slopeNorth[i] = mesh.Gradient(surface, int32(i))
		}
	})

	// The seasons have nothing to do with one another, so each step is taken for all of them at once, which gives the
	// cores more to do between one step and the next.
	type air struct {
		warmth      []float64
		wind        []sphere.Vec3
		capacity    []float64
		drop        []float64
		returned    []float64
		given       []float64
		upwind      [][6]float64
		carried     []float64
		moisture    []float64
		next        []float64
		rain        []float64
		fallen      []float64
		convergence float64
	}
	var raw [SeasonCount][]float64
	var seasons [SeasonCount]air
	parallel(SeasonCount, func(start, end int) {
		for season := start; season < end; season++ {
			seasons[season] = air{
				warmth:      seasonWarmth(m, season),
				wind:        m.Wind[season],
				capacity:    make([]float64, count),
				drop:        make([]float64, count),
				returned:    make([]float64, count),
				given:       make([]float64, count),
				upwind:      make([][6]float64, count),
				carried:     make([]float64, count),
				moisture:    make([]float64, count),
				next:        make([]float64, count),
				rain:        make([]float64, count),
				fallen:      make([]float64, count),
				convergence: convergenceShift * sunSeason[season] * m.Params.AxialTiltDeg,
			}
			raw[season] = make([]float64, count)
		}
	})
	if err := ctx.Canceled(); err != nil {
		return err
	}
	parallel(count, func(start, end int) {
		for season := range seasons {
			one := &seasons[season]
			wind := one.wind
			for i := start; i < end; i++ {
				p := mesh.Pos[i]
				t := m.Temperature[season][i]
				// Warm air can hold more moisture than cold. In still air that is twice as much for every 10 degrees,
				// but storms carry warm, moist air into cold places, which evens the difference out.
				one.capacity[i] = math.Exp2(t / capacityDoubling)
				if m.Elevation[i] >= 0 {
					one.returned[i] = recycling * smoothstep((t+5)/15)
				}

				relative := math.Abs(beltLatitude(math.Asin(p.Z)*180/math.Pi, one.convergence))
				tropic := tropicRate * math.Exp(-relative*relative/(tropicWidth*tropicWidth))
				front := relative - frontLatitude
				if front > 0 {
					front /= polarWidth
				} else {
					front /= frontWidth
				}
				rate := dryRate + frontRate*math.Exp(-front*front)
				if m.Elevation[i] > 0 {
					rate += landConvection*tropic + heatRate*min(max(one.warmth[i]/10, 0), 1.5)
				} else {
					rate += tropic
					// The sea gives up moisture less readily than the air's capacity for it grows with warmth.
					one.given[i] = math.Exp2(t/evaporationDoubling) / one.capacity[i]
				}
				east, north := sphere.Tangent(p)
				climb := wind[i].Dot(east)*slopeEast[i] + wind[i].Dot(north)*slopeNorth[i]
				if climb > 0 {
					rate += min(climbRate*climb, climbLimit)
				} else {
					rate /= 1 - sinkRate*climb
				}
				one.drop[i] = perStep(rate)

				// Air arrives from the neighbors that lie upwind, in proportion to how directly upwind they are.
				speed := wind[i].Length()
				var total float64
				for k, neighbor := range mesh.Neighbors(int32(i)) {
					toward := mesh.Pos[neighbor].Sub(p)
					if from := -wind[i].Dot(toward.Normalize()); from > 0 {
						one.upwind[i][k] = from
						total += from
					}
				}
				if total > 0 {
					// Even a light wind brings air from somewhere else.
					one.carried[i] = min(0.3+1.5*speed, 1)
					for k := range one.upwind[i] {
						one.upwind[i][k] /= total
					}
				}
			}
		}
	})

	gain := perStep(evaporation)
	blend := perStep(mixing)
	for step := range carry + measure {
		if err := ctx.Canceled(); err != nil {
			return err
		}
		measured := step >= carry
		parallel(count, func(start, end int) {
			for season := range seasons {
				one := &seasons[season]
				moisture := one.moisture
				for i := start; i < end; i++ {
					neighbors := mesh.Neighbors(int32(i))
					var arriving, around float64
					for k, neighbor := range neighbors {
						arriving += one.upwind[i][k] * moisture[neighbor]
						around += moisture[neighbor]
					}
					held := moisture[i] + one.carried[i]*(arriving-moisture[i])
					held += blend * (around/float64(len(neighbors)) - held)
					if m.Elevation[i] < 0 {
						// Sea ice keeps most of the water from the air.
						taken := gain * one.given[i] * (one.capacity[i] - held)
						if m.Temperature[season][i] < -2 {
							taken *= 0.2
						}
						held += max(taken, 0)
					} else {
						held += one.returned[i] * one.rain[i]
					}
					falling := one.drop[i] * held
					held -= falling
					if held > one.capacity[i] {
						falling += held - one.capacity[i]
						held = one.capacity[i]
					}
					one.next[i] = held
					one.fallen[i] = falling
					if measured {
						raw[season][i] += falling
					}
				}
			}
		})
		for season := range seasons {
			one := &seasons[season]
			one.moisture, one.next = one.next, one.moisture
			one.rain, one.fallen = one.fallen, one.rain
		}
		ctx.Progress(float64(step+1) / float64(carry+measure))
	}

	// The model's units are arbitrary, so the result is scaled to give the world the precipitation it should have.
	var total, area float64
	for i := range count {
		for season := range raw {
			total += raw[season][i] * mesh.Area[i]
		}
		area += mesh.Area[i]
	}
	scale := 0.0
	if total > 0 {
		scale = worldPrecipitation * m.Params.Moisture * area / total
	}
	m.AnnualPrecipitation = make([]float64, count)
	for season := range raw {
		m.Precipitation[season] = raw[season]
		for i := range raw[season] {
			raw[season][i] *= scale
			m.AnnualPrecipitation[i] += raw[season][i]
		}
	}
	return nil
}
