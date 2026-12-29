// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"math"
	"strconv"
	"strings"

	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

// numberParam is a world parameter that is edited as a number.
type numberParam struct {
	title string
	tip   string
	// low and high are the limits, as shown.
	low  float64
	high float64
	// scale is what the parameter is multiplied by to get the number shown.
	scale float64
	// whole is true if only whole numbers will do.
	whole bool
	// drawn is true if the default is drawn from the seed.
	drawn bool
	value func(p *spec.Params) float64
	isSet func(w *spec.World) bool
	// set sets the override, or removes it when given nil.
	set func(w *spec.World, value *float64)
}

// numberParams returns the world parameters that are edited as numbers, in the order to show them in.
func numberParams() []*numberParam {
	const percent = 100
	float := func(field func(w *spec.World) **float64) *numberParam {
		return &numberParam{
			scale: 1,
			isSet: func(w *spec.World) bool { return *field(w) != nil },
			set:   func(w *spec.World, value *float64) { *field(w) = value },
		}
	}

	radius := float(func(w *spec.World) **float64 { return &w.RadiusKM })
	radius.title = i18n.Text("Radius (km)")
	radius.tip = i18n.Text("The planet's radius")
	radius.low, radius.high = spec.MinRadiusKM, spec.MaxRadiusKM
	radius.value = func(p *spec.Params) float64 { return p.RadiusKM }

	ocean := float(func(w *spec.World) **float64 { return &w.OceanFraction })
	ocean.title = i18n.Text("Ocean (percent)")
	ocean.tip = i18n.Text("How much of the surface is below sea level")
	ocean.high = percent
	ocean.scale = percent
	ocean.value = func(p *spec.Params) float64 { return p.OceanFraction }

	plates := &numberParam{
		title: i18n.Text("Plates"),
		tip:   i18n.Text("The number of tectonic plates, which is chosen by the seed unless given"),
		low:   spec.MinPlates,
		high:  spec.MaxPlates,
		scale: 1,
		whole: true,
		drawn: true,
		value: func(p *spec.Params) float64 { return float64(p.Plates) },
		isSet: func(w *spec.World) bool { return w.Plates != nil },
		set: func(w *spec.World, value *float64) {
			w.Plates = nil
			if value != nil {
				w.Plates = new(int(*value))
			}
		},
	}

	tilt := float(func(w *spec.World) **float64 { return &w.AxialTiltDeg })
	tilt.title = i18n.Text("Axial tilt (°)")
	tilt.tip = i18n.Text("The tilt of the planet's axis, which drives the seasons and the climate belts")
	tilt.high = spec.MaxAxialTiltDeg
	tilt.value = func(p *spec.Params) float64 { return p.AxialTiltDeg }

	temperature := float(func(w *spec.World) **float64 { return &w.TempOffsetC })
	temperature.title = i18n.Text("Warming (°C)")
	temperature.tip = i18n.Text("How much warmer the planet is than it would otherwise be, or cooler when negative")
	temperature.low, temperature.high = -spec.MaxTempOffsetC, spec.MaxTempOffsetC
	temperature.value = func(p *spec.Params) float64 { return p.TempOffsetC }

	moisture := float(func(w *spec.World) **float64 { return &w.Moisture })
	moisture.title = i18n.Text("Moisture (×)")
	moisture.tip = i18n.Text("How wet the planet is, where 1 is like the Earth")
	moisture.high = spec.MaxMoisture
	moisture.value = func(p *spec.Params) float64 { return p.Moisture }

	return []*numberParam{radius, ocean, plates, tilt, temperature, moisture}
}

// text returns the parameter as shown.
func (p *numberParam) text(params *spec.Params) string {
	return p.format(p.value(params) * p.scale)
}

func (p *numberParam) format(shown float64) string {
	// Rounded, since scaling a fraction can leave it a hair away from the number that was entered.
	return strconv.FormatFloat(math.Round(shown*1e9)/1e9, 'f', -1, 64)
}

// problem returns what is wrong with the text as a value for the parameter, or an empty string if nothing is.
func (p *numberParam) problem(text string) string {
	shown, ok := p.parse(text)
	switch {
	case !ok && p.whole:
		return i18n.Text("Must be a whole number")
	case !ok:
		return i18n.Text("Must be a number")
	case shown < p.low || shown > p.high:
		return i18n.Text("Must be from %s to %s", p.format(p.low), p.format(p.high))
	default:
		return ""
	}
}

func (p *numberParam) parse(text string) (shown float64, ok bool) {
	text = strings.TrimSpace(text)
	if p.whole {
		value, err := strconv.Atoi(text)
		return float64(value), err == nil
	}
	shown, err := strconv.ParseFloat(text, 64)
	return shown, err == nil && !math.IsNaN(shown)
}

// change gives the parameter the value the text stands for, brought within the limits. The spec is left alone if the
// text is not a number or is what is already shown.
func (p *numberParam) change(s *spec.Spec, text string) {
	shown, ok := p.parse(text)
	if !ok {
		return
	}
	shown = min(max(shown, p.low), p.high)
	params := s.Params()
	if p.format(shown) == p.text(&params) {
		return
	}
	value := shown / p.scale
	p.set(&s.World, nil)
	params = s.Params()
	// A default that is drawn from the seed is no substitute for the same value given explicitly, since it changes when
	// the seed does.
	if p.drawn || p.value(&params) != value {
		p.set(&s.World, &value)
	}
}

// setRetrograde sets which way the planet spins, which needs no override for the default.
func setRetrograde(s *spec.Spec, retrograde bool) {
	s.World.Retrograde = nil
	if retrograde {
		s.World.Retrograde = &retrograde
	}
}

// meshLevel is a choice for the level of detail of the world's map.
type meshLevel int

// String implements fmt.Stringer.
func (m meshLevel) String() string {
	return i18n.Text("%d (%s cells)", int(m), xstrings.CommaInt(10<<(2*int(m))+2))
}

// meshLevels returns the levels of detail the world's map can be given.
func meshLevels(s *spec.Spec) []meshLevel {
	low, high := s.World.MeshLevel.WorldRange()
	levels := make([]meshLevel, 0, high-low+1)
	for level := low; level <= high; level++ {
		levels = append(levels, meshLevel(level))
	}
	return levels
}

// setMeshLevel sets the level of detail of the world's map, which needs no override for the default.
func setMeshLevel(s *spec.Spec, level meshLevel) {
	s.World.MeshLevel.World = nil
	if level != spec.DefaultWorldMeshLevel {
		s.World.MeshLevel.World = new(int(level))
	}
}
