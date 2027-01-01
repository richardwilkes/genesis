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

	"github.com/richardwilkes/genesis/model/enums/boundary"
	"github.com/richardwilkes/genesis/model/gen"
)

// platesShader gives each plate a hue of its own, lighter where its crust is continental, and draws the boundaries in
// a color for their kind: red where plates converge, blue where they diverge and yellow where they slide past.
func platesShader(m *gen.Map) shader {
	type shades struct {
		ocean color.RGBA
		land  color.RGBA
	}
	plates := make([]shades, len(m.Plates))
	for i := range plates {
		// Stepping the hue by the golden ratio keeps any run of plates well apart in color.
		hue := float64(i) * 0.6180339887498949
		plates[i] = shades{ocean: hsl(hue, 0.35, 0.32), land: hsl(hue, 0.45, 0.62)}
	}
	edges := map[boundary.Kind]color.RGBA{
		boundary.Convergent: {R: 200, G: 30, B: 30, A: 255},
		boundary.Divergent:  {R: 40, G: 90, B: 220, A: 255},
		boundary.Transform:  {R: 230, G: 200, B: 60, A: 255},
	}
	return func(s *sample) color.RGBA {
		cell := s.cells[0]
		if edge, ok := edges[m.Boundary[cell]]; ok {
			return edge
		}
		if s.value(m.Crust) > 0 {
			return plates[m.Plate[cell]].land
		}
		return plates[m.Plate[cell]].ocean
	}
}
