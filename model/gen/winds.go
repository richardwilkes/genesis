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
	// convergenceShift is how far the belt where the trade winds meet follows the sun north and south of the equator,
	// as a share of the latitude the sun is overhead at.
	convergenceShift = 0.45
	// thermalPull is how strong a wind a difference in temperature raises, per degree Celsius per radian of arc.
	thermalPull = 0.006
	// thermalLimit is the strongest wind that differences in temperature alone can raise.
	thermalLimit = 0.6
)

// winds works out the prevailing wind over each cell in each season. The planet's spin and the sun's heat set up three
// belts of wind in each hemisphere: trade winds that blow toward the equator and against the spin, westerlies that
// blow toward the poles and with the spin, and polar winds like the trades. The belts follow the sun north and south
// with the seasons. On top of that, air is drawn toward land that is warmer than the sea at its latitude and pushed
// away from land that is colder, which is what makes a monsoon.
func winds(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	for season := range m.Wind {
		if err := ctx.Canceled(); err != nil {
			return err
		}
		warmth := seasonWarmth(m, season)
		convergence := convergenceShift * sunSeason[season] * m.Params.AxialTiltDeg
		wind := make([]sphere.Vec3, len(mesh.Pos))
		parallel(len(mesh.Pos), func(start, end int) {
			for i := start; i < end; i++ {
				p := mesh.Pos[i]
				east, north := sphere.Tangent(p)
				eastward, northward := beltWind(math.Asin(p.Z)*180/math.Pi, convergence)
				if m.Params.Retrograde {
					eastward = -eastward
				}

				// Air moves toward warmth, turned aside by the planet's spin: to the right of its path in the
				// northern hemisphere and to the left in the southern, or the other way about on a retrograde planet.
				warmEast, warmNorth := mesh.Gradient(warmth, int32(i))
				warmEast *= thermalPull
				warmNorth *= thermalPull
				if strength := math.Hypot(warmEast, warmNorth); strength > thermalLimit {
					warmEast *= thermalLimit / strength
					warmNorth *= thermalLimit / strength
				}
				turn := 55 * math.Pi / 180 * min(max(3*p.Z, -1), 1)
				if m.Params.Retrograde {
					turn = -turn
				}
				sin, cos := math.Sincos(turn)
				eastward += warmEast*cos + warmNorth*sin
				northward += warmNorth*cos - warmEast*sin
				wind[i] = east.Scale(eastward).Add(north.Scale(northward))
			}
		})
		m.Wind[season] = wind
		ctx.Progress(float64(season+1) / SeasonCount)
	}
	return nil
}

// seasonWarmth returns how much warmer each cell is in a season than is usual for its latitude, in degrees Celsius,
// evened out over the country around it. The cooling of height is left out, since it does not move air the way a warm
// or cold stretch of the surface does.
func seasonWarmth(m *Map, season int) []float64 {
	mesh := m.Mesh
	seaLevel := make([]float64, len(mesh.Pos))
	for i, t := range m.Temperature[season] {
		seaLevel[i] = t + lapsePerMeter*max(m.Elevation[i], 0)
	}
	usual := zonalMean(mesh, seaLevel)
	warmth := make([]float64, len(mesh.Pos))
	for i, p := range mesh.Pos {
		warmth[i] = seaLevel[i] - usual(p.Z)
	}
	return smooth(mesh, warmth, 6)
}

// beltLatitude returns a latitude, in degrees, relative to the belts of wind when the trade winds meet at the
// latitude given by convergence. The belts shift with that meeting near the equator, and less and less toward the
// poles.
func beltLatitude(latitude, convergence float64) float64 {
	return latitude - convergence*(1-math.Abs(latitude)/90)
}

// beltWind returns the wind the belts give at a latitude, in degrees, when the trade winds meet at the latitude
// given by convergence. Each belt is 30 degrees wide, calm at its edges and strongest in the middle.
func beltWind(latitude, convergence float64) (eastward, northward float64) {
	relative := beltLatitude(latitude, convergence)
	away := math.Abs(relative)
	strength := (1 - 0.45*smoothstep((away-55)/10)) * math.Sin(math.Pi*away/30)
	// strength is positive in the trades and the polar winds, which blow against the spin and toward the equator, and
	// negative in the westerlies, which blow with the spin and toward the pole.
	eastward = -strength
	northward = -0.45 * strength
	if relative < 0 {
		northward = -northward
	}
	return eastward, northward
}
