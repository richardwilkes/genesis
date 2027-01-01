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

	"github.com/richardwilkes/genesis/model/gen"
)

// temperatureStops colors the average temperature over the year, in degrees Celsius.
var temperatureStops = []stop{
	{at: -45, color: color.RGBA{R: 226, G: 222, B: 250, A: 255}},
	{at: -30, color: color.RGBA{R: 150, G: 128, B: 218, A: 255}},
	{at: -15, color: color.RGBA{R: 72, G: 94, B: 204, A: 255}},
	{at: 0, color: color.RGBA{R: 96, G: 184, B: 232, A: 255}},
	{at: 8, color: color.RGBA{R: 112, G: 200, B: 152, A: 255}},
	{at: 16, color: color.RGBA{R: 192, G: 220, B: 110, A: 255}},
	{at: 23, color: color.RGBA{R: 246, G: 214, B: 88, A: 255}},
	{at: 28, color: color.RGBA{R: 240, G: 140, B: 60, A: 255}},
	{at: 34, color: color.RGBA{R: 200, G: 50, B: 40, A: 255}},
}

// precipitationStops colors the precipitation over the year, in millimeters.
var precipitationStops = []stop{
	{at: 0, color: color.RGBA{R: 226, G: 196, B: 150, A: 255}},
	{at: 250, color: color.RGBA{R: 236, G: 226, B: 170, A: 255}},
	{at: 500, color: color.RGBA{R: 192, G: 222, B: 150, A: 255}},
	{at: 1000, color: color.RGBA{R: 112, G: 192, B: 132, A: 255}},
	{at: 2000, color: color.RGBA{R: 50, G: 142, B: 160, A: 255}},
	{at: 3500, color: color.RGBA{R: 40, G: 72, B: 160, A: 255}},
	{at: 6000, color: color.RGBA{R: 62, G: 30, B: 120, A: 255}},
}

// precipitationShader colors each point by the rain and snow that falls on it over the year.
func precipitationShader(m *gen.Map) shader {
	return layerShader(m, m.AnnualPrecipitation, precipitationStops)
}

// temperatureShader colors each point by its average temperature over the year.
func temperatureShader(m *gen.Map) shader {
	return layerShader(m, m.MeanTemperature, temperatureStops)
}

// layerShader colors each point by its value in a layer, shading the land by its relief and dimming the sea and the
// lakes so that land and water can be told apart.
func layerShader(m *gen.Map, layer []float64, stops []stop) shader {
	light := hillshade(m)
	lakes := lakeCover(m)
	return func(s *sample) color.RGBA {
		c := ramp(stops, s.value(layer))
		if s.value(m.Elevation) < 0 || s.value(lakes) > 0.5 {
			return lit(c, 0.78)
		}
		return lit(c, s.value(light))
	}
}
