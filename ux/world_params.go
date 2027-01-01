// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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

	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

const (
	// shownPlaces is how many decimal places the number shown for a world parameter is rounded to, and milePlaces the
	// same for one shown in miles, which is not what it is held in.
	shownPlaces = 9
	milePlaces  = 3
	// heldDigits is how many digits a world parameter is rounded to when it is set from the number shown.
	heldDigits = 15
)

// numberParam is a world parameter that is edited as a number.
type numberParam struct {
	title string
	tip   string
	// low and high are the limits of the parameter.
	low  float64
	high float64
	// scale is what the parameter is multiplied by to get the number shown, and places how many decimal places that is
	// rounded to.
	scale  float64
	places int
	// whole is true if only whole numbers will do.
	whole bool
	// drawn is true if the default is drawn from the seed.
	drawn bool
	value func(p *spec.Params) float64
	isSet func(w *spec.World) bool
	// set sets the override, or removes it when given nil.
	set func(w *spec.World, value *float64)
}

// numberParams returns the world parameters that are edited as numbers, in the order to show them in, each shown in
// the units of a system.
func numberParams(system units.System) []*numberParam {
	const percent = 100
	float := func(field func(w *spec.World) **float64) *numberParam {
		return &numberParam{
			scale:  1,
			places: shownPlaces,
			isSet:  func(w *spec.World) bool { return *field(w) != nil },
			set:    func(w *spec.World, value *float64) { *field(w) = value },
		}
	}

	radius := float(func(w *spec.World) **float64 { return &w.RadiusKM })
	radius.title = i18n.Text("Radius (km)")
	radius.tip = i18n.Text("The planet's radius")
	radius.low, radius.high = spec.MinRadiusKM, spec.MaxRadiusKM
	radius.value = func(p *spec.Params) float64 { return p.RadiusKM }
	if system == units.USCustomary {
		radius.title = i18n.Text("Radius (mi)")
		radius.scale = 1 / units.KMPerMile
		radius.places = milePlaces
	}

	ocean := float(func(w *spec.World) **float64 { return &w.OceanFraction })
	ocean.title = i18n.Text("Ocean (percent)")
	ocean.tip = i18n.Text("How much of the surface is below sea level")
	ocean.high = 1
	ocean.scale = percent
	ocean.value = func(p *spec.Params) float64 { return p.OceanFraction }

	plates := &numberParam{
		title:  i18n.Text("Plates"),
		tip:    i18n.Text("The number of tectonic plates, which is chosen by the seed unless given"),
		low:    spec.MinPlates,
		high:   spec.MaxPlates,
		scale:  1,
		places: shownPlaces,
		whole:  true,
		drawn:  true,
		value:  func(p *spec.Params) float64 { return float64(p.Plates) },
		isSet:  func(w *spec.World) bool { return w.Plates != nil },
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
	if system == units.USCustomary {
		temperature.title = i18n.Text("Warming (°F)")
		temperature.scale = units.FahrenheitPerCelsius
	}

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

// round returns a number as it is shown. Scaling a parameter can leave it a hair away from the number that was
// entered, which this puts right.
func (p *numberParam) round(shown float64) float64 {
	unit := math.Pow10(p.places)
	return math.Round(shown*unit) / unit
}

func (p *numberParam) format(shown float64) string {
	return strconv.FormatFloat(p.round(shown), 'f', -1, 64)
}

// problem returns what is wrong with the text as a value for the parameter, or an empty string if nothing is.
func (p *numberParam) problem(text string) string {
	shown, ok := p.parse(text)
	// The limits are held to as they are shown, so that a parameter at one of them is not refused as it is shown.
	low, high := p.round(p.low*p.scale), p.round(p.high*p.scale)
	switch {
	case !ok && p.whole:
		return i18n.Text("Must be a whole number")
	case !ok:
		return i18n.Text("Must be a number")
	case shown < low || shown > high:
		return i18n.Text("Must be from %s to %s", p.format(low), p.format(high))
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
	value := shown / p.scale
	// Without the digits past those that were entered, which the scale may leave something in.
	if held, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', heldDigits, 64), 64); err == nil {
		value = held
	}
	value = min(max(value, p.low), p.high)
	params := s.Params()
	if p.format(value*p.scale) == p.text(&params) {
		return
	}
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
	low, high := s.World.WorldMeshLevelRange()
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
