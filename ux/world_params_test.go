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
	"testing"

	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestNumberParamChange(t *testing.T) {
	const radius, ocean, plates, warming = 0, 1, 2, 4
	seededPlates := spec.New("demo", 1).Params().Plates
	for _, tc := range []struct {
		name  string
		units units.System
		param int
		start spec.World
		text  string
		want  spec.World
		shown string
	}{
		{name: "value", param: radius, text: " 3000.5 ", want: spec.World{RadiusKM: new(3000.5)}, shown: "3000.5"},
		{name: "above the limit", param: radius, text: "1e9", want: spec.World{RadiusKM: new(50000.0)}, shown: "50000"},
		{name: "below the limit", param: warming, text: "-51", want: spec.World{TempOffsetC: new(-50.0)}, shown: "-50"},
		{name: "percentage", param: ocean, text: "7", want: spec.World{OceanFraction: new(0.07)}, shown: "7"},
		{name: "whole number", param: plates, text: "25", want: spec.World{Plates: new(25)}, shown: "25"},
		{
			name:  "fraction for a whole number",
			param: plates,
			start: spec.World{Plates: new(25)},
			text:  "2.5",
			want:  spec.World{Plates: new(25)},
			shown: "25",
		},
		{name: "not a number", param: radius, text: "NaN", shown: "6371"},
		{name: "what is shown", param: radius, text: "6371.0", shown: "6371"},
		{name: "back to the default", param: ocean, start: spec.World{OceanFraction: new(0.5)}, text: "70", shown: "70"},
		{
			name:  "back to a default drawn from the seed",
			param: plates,
			start: spec.World{Plates: new(25)},
			text:  "17",
			want:  spec.World{Plates: &seededPlates},
			shown: "17",
		},
		{
			name:  "more digits than are shown",
			param: ocean,
			start: spec.World{OceanFraction: new(0.123456789012)},
			text:  "12.345678901",
			want:  spec.World{OceanFraction: new(0.123456789012)},
			shown: "12.345678901",
		},
		{
			name:  "miles",
			units: units.USCustomary,
			param: radius,
			text:  "1234.5",
			want:  spec.World{RadiusKM: new(1986.735168)},
			shown: "1234.5",
		},
		{
			name:  "above the limit as it is shown in miles",
			units: units.USCustomary,
			param: radius,
			text:  "31068.56",
			want:  spec.World{RadiusKM: new(50000.0)},
			shown: "31068.56",
		},
		{name: "what is shown in miles", units: units.USCustomary, param: radius, text: "3958.756", shown: "3958.756"},
		{
			name:  "degrees Fahrenheit",
			units: units.USCustomary,
			param: warming,
			text:  "-9",
			want:  spec.World{TempOffsetC: new(-5.0)},
			shown: "-9",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			s := spec.New("demo", 1)
			s.World = tc.start
			p := numberParams(tc.units)[tc.param]
			c.Equal("", p.problem(tc.shown))
			p.change(s, tc.text)
			c.Equal(tc.want, s.World)
			c.NoError(s.Validate())
			params := s.Params()
			c.Equal(tc.shown, p.text(&params))
		})
	}
}

// TestNumberParamLimits verifies that the limits of each parameter are the ones a spec is held to.
func TestNumberParamLimits(t *testing.T) {
	for _, p := range numberParams(units.Metric) {
		t.Run(p.title, func(t *testing.T) {
			c := check.New(t)
			for _, limit := range []struct {
				value  float64
				beyond float64
			}{{value: p.low, beyond: -1}, {value: p.high, beyond: 1}} {
				s := spec.New("demo", 1)
				value := limit.value
				p.set(&s.World, &value)
				c.True(p.isSet(&s.World))
				c.NoError(s.Validate())
				value += limit.beyond
				p.set(&s.World, &value)
				c.HasError(s.Validate())
			}
		})
	}
}
