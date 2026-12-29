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
	"strings"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestMapReadout(t *testing.T) {
	mesh := sphere.NewIcosphere(3)
	at := func(lat, lon float64) int32 { return mesh.Nearest(sphere.FromLatLon(lat, lon), 0) }
	count := len(mesh.Pos)
	m := &gen.Map{
		Mesh:                mesh,
		Elevation:           make([]float64, count),
		MeanTemperature:     make([]float64, count),
		AnnualPrecipitation: make([]float64, count),
		Biome:               make([]biome.Biome, count),
		Lake:                make([]int32, count),
		Continent:           make([]int32, count),
		Lakes:               []gen.Lake{{Name: "Mere", Level: 310}},
		Continents:          []gen.Continent{{ID: "c1", Name: "Terra"}},
	}
	// The northern hemisphere is land and the southern sea.
	for i, p := range mesh.Pos {
		m.MeanTemperature[i] = 12.34
		m.AnnualPrecipitation[i] = 1234.4
		m.Lake[i] = gen.None
		if p.Z > 0 {
			m.Elevation[i] = 250
			m.Biome[i] = biome.Grassland
		} else {
			m.Elevation[i] = -4000
			m.Biome[i] = biome.Ocean
			m.Continent[i] = gen.None
		}
	}
	lake := at(50, 60)
	m.Lake[lake] = 0
	m.Biome[lake] = biome.Lake
	confluence := at(50, -60)
	mouth := at(-20, -60)
	m.Rivers = []gen.River{
		{Name: "Great", Cells: []int32{confluence, mouth}, Flow: 500, Into: gen.None},
		{Name: "Small", Cells: []int32{at(70, -60), confluence}, Flow: 50},
	}
	// The place on the way from a cell of the land to one of the sea that is a fifth of the way there.
	north := at(8, 20)
	south := north
	for _, neighbor := range mesh.Neighbors(north) {
		if mesh.Pos[neighbor].Z < mesh.Pos[south].Z {
			south = neighbor
		}
	}
	offshore := mesh.Pos[north].Scale(0.8).Add(mesh.Pos[south].Scale(0.2)).Normalize()

	const climate = "  •  12.3 °C  •  Rainfall 1,234 mm/year  •  "
	r := newMapReadout(m)
	for _, tc := range []struct {
		name string
		at   sphere.Vec3
		want string
	}{
		{name: "land", at: sphere.Vec3{Z: 1}, want: "Elevation 250 m" + climate + "Grassland  •  Terra"},
		{name: "sea", at: sphere.Vec3{Z: -1}, want: "Elevation -4,000 m" + climate + "Ocean"},
		{name: "lake", at: mesh.Pos[lake], want: "Elevation 310 m" + climate + "Lake  •  Mere  •  Terra"},
		{
			name: "larger river where two meet",
			at:   mesh.Pos[confluence],
			want: "Elevation 250 m" + climate + "Grassland  •  Great (river)  •  Terra",
		},
		{name: "sea at a river's mouth", at: mesh.Pos[mouth], want: "Elevation -4,000 m" + climate + "Ocean"},
		{name: "offshore within a cell of the land", at: offshore, want: "Elevation -600 m" + climate + "Ocean"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			c.Equal(latLonText(tc.at)+"  •  "+tc.want, r.text(tc.at))
			// Double-clicking opens the continent that the readout names.
			continent := r.continentAt(tc.at)
			c.Equal(strings.HasSuffix(tc.want, "Terra"), continent != nil)
			if continent != nil {
				c.Equal("c1", continent.ID)
			}
		})
	}
}

func TestLatLonText(t *testing.T) {
	c := check.New(t)
	c.Equal("12.5° N, 45.3° E", latLonText(sphere.FromLatLon(12.5, 45.3)))
	c.Equal("12.5° S, 45.3° W", latLonText(sphere.FromLatLon(-12.5, -45.3)))
}
