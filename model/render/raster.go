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
	"image"
	"image/color"
	"runtime"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
)

// sample is a point of a map to be colored: the triangle of cells around it and the weight of each at the point. The
// first cell is the one that holds the point.
type sample struct {
	m       *gen.Map
	cells   [3]int32
	weights [3]float64
}

// value returns the layer's value at the point, interpolated from the cells around it.
func (s *sample) value(layer []float64) float64 {
	return s.weights[0]*layer[s.cells[0]] + s.weights[1]*layer[s.cells[1]] + s.weights[2]*layer[s.cells[2]]
}

// shader returns the color of a point of a map.
type shader func(s *sample) color.RGBA

// Raster returns an image of the part of the map the view shows, colored in the given style. Pixels that show nothing
// of the map are left transparent. The map must hold the layers the style draws on.
func Raster(m *gen.Map, look style.Style, view *View) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, view.Width, view.Height))
	shade := shaderFor(m, look)
	rows := func(start, end int) {
		s := sample{m: m}
		for py := start; py < end; py++ {
			// Every row starts its search from the same cell, so that no pixel depends on how the rows were shared out.
			hint := int32(0)
			for px := range view.Width {
				x, y := view.Plane(float64(px)+0.5, float64(py)+0.5)
				p, ok := view.Projection.Inverse(x, y)
				if !ok {
					continue
				}
				if s.cells, s.weights, ok = m.Mesh.Locate(p, hint); !ok {
					continue
				}
				hint = s.cells[0]
				img.SetRGBA(px, py, shade(&s))
			}
		}
	}
	workers := min(runtime.GOMAXPROCS(0), view.Height)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { rows(i*view.Height/workers, (i+1)*view.Height/workers) })
	}
	wg.Wait()
	return img
}

// shaders holds the function that makes the shader for a map in each style.
var shaders = map[style.Style]func(m *gen.Map) shader{
	style.Biome:         biomeShader,
	style.Elevation:     elevationShader,
	style.Temperature:   temperatureShader,
	style.Precipitation: precipitationShader,
	style.Plates:        platesShader,
}

func shaderFor(m *gen.Map, look style.Style) shader {
	return shaders[look.EnsureValid()](m)
}
