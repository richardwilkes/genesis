// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

const (
	// reliefRain is how much more rain and snow falls on ground for each meter that it stands above the ground around
	// it, as a share of what would fall there otherwise, and the same less for each meter it lies below. reliefRainLow
	// and reliefRainHigh are the least and the most that can change it to.
	reliefRain     = 1.0 / 1500
	reliefRainLow  = 0.5
	reliefRainHigh = 1.6
)

// downscale gives a map the climate of its parent's, fitted to its own finer relief. The weather is not worked out
// again. Temperatures are brought down as they would be at sea level and then cooled by each cell's own height, and
// precipitation is brought down and then shifted from the hollows that the parent's map could not show to the heights
// around them. A cell carried over from the parent keeps the climate it has there. The winds are left to the parent.
func downscale(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	count := len(mesh.Pos)

	// The land as the parent's map has it, which is what its temperatures are for.
	ground := make([]float64, len(parent.Elevation))
	for i, height := range parent.Elevation {
		ground[i] = max(height, 0)
	}
	layers := make([][]float64, 0, 1+2*SeasonCount)
	layers = append(layers, ground)
	for season := range SeasonCount {
		seaLevel := make([]float64, len(ground))
		for i, t := range parent.Temperature[season] {
			seaLevel[i] = t + lapsePerMeter*ground[i]
		}
		layers = append(layers, seaLevel, parent.Precipitation[season])
	}
	brought := newDescent(parent.Mesh, mesh).bring(layers...)
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.7)

	m.MeanTemperature = make([]float64, count)
	m.AnnualPrecipitation = make([]float64, count)
	for season := range SeasonCount {
		m.Temperature[season] = brought[1+2*season]
		m.Precipitation[season] = brought[2+2*season]
	}
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			carried := i < len(mesh.Source)
			height := max(m.Elevation[i], 0)
			share := min(max(1+reliefRain*(height-brought[0][i]), reliefRainLow), reliefRainHigh)
			for season := range SeasonCount {
				if carried {
					m.Temperature[season][i] = parent.Temperature[season][mesh.Source[i]]
					m.Precipitation[season][i] = parent.Precipitation[season][mesh.Source[i]]
				} else {
					m.Temperature[season][i] -= lapsePerMeter * height
					m.Precipitation[season][i] = max(m.Precipitation[season][i], 0) * share
				}
				m.MeanTemperature[i] += m.Temperature[season][i]
				m.AnnualPrecipitation[i] += m.Precipitation[season][i]
			}
			m.MeanTemperature[i] /= SeasonCount
			if carried {
				m.MeanTemperature[i] = parent.MeanTemperature[mesh.Source[i]]
				m.AnnualPrecipitation[i] = parent.AnnualPrecipitation[mesh.Source[i]]
			}
		}
	})
	return ctx.Canceled()
}
