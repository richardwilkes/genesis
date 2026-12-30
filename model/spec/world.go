// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package spec

import (
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// The defaults for the world parameters that are not drawn from the seed.
const (
	DefaultRadiusKM           = 6371.0
	DefaultOceanFraction      = 0.7
	DefaultAxialTiltDeg       = 23.5
	DefaultMoisture           = 1.0
	DefaultWorldMeshLevel     = 7
	DefaultContinentMeshLevel = 10
	DefaultRegionMeshLevel    = 13
)

// The limits of the world parameters.
const (
	MinRadiusKM       = 500.0
	MaxRadiusKM       = 50000.0
	MinPlates         = 1
	MaxPlates         = 100
	MinDefaultPlates  = 10
	MaxDefaultPlates  = 18
	MaxAxialTiltDeg   = 90.0
	MaxTempOffsetC    = 50.0
	MaxMoisture       = 5.0
	MinWorldMeshLevel = 4
	MaxWorldMeshLevel = 9
	// MaxContinentMeshLevel and MaxRegionMeshLevel bound the memory a map takes, which each level multiplies by four.
	// At these, the largest continent and region of an ordinary world have some 6 and 15 million cells, and generating
	// such a region takes about 8 GB.
	MaxContinentMeshLevel = 11
	MaxRegionMeshLevel    = 14
	// MaxMeshLevelStep is the most levels a continent's mesh may be finer than the world's, or a region's finer than
	// its continent's. Each must be at least one level finer.
	MaxMeshLevelStep = 4
)

// World holds the overrides of the world parameters. A nil field takes its default.
type World struct {
	RadiusKM      *float64  `json:"radius_km,omitzero"`
	OceanFraction *float64  `json:"ocean_fraction,omitzero"`
	Plates        *int      `json:"plates,omitzero"`
	AxialTiltDeg  *float64  `json:"axial_tilt_deg,omitzero"`
	Retrograde    *bool     `json:"retrograde,omitzero"`
	TempOffsetC   *float64  `json:"temp_offset_c,omitzero"`
	Moisture      *float64  `json:"moisture,omitzero"`
	MeshLevel     MeshLevel `json:"mesh_level,omitzero"`
}

// MeshLevel holds the overrides of the number of times the icosahedron is subdivided for the maps of each level.
type MeshLevel struct {
	World     *int `json:"world,omitzero"`
	Continent *int `json:"continent,omitzero"`
	Region    *int `json:"region,omitzero"`
}

// Params holds the world parameters generation runs with: each override, or its default where there is none.
type Params struct {
	// RadiusKM is the planet's radius.
	RadiusKM float64
	// OceanFraction is the share of the surface below sea level, from 0 to 1.
	OceanFraction float64
	// Plates is the number of tectonic plates.
	Plates int
	// AxialTiltDeg is the tilt of the planet's axis, which drives the seasons and the climate belts.
	AxialTiltDeg float64
	// Retrograde reverses the planet's spin, and with it the prevailing winds.
	Retrograde bool
	// TempOffsetC warms the planet, or cools it when negative.
	TempOffsetC float64
	// Moisture scales how wet the planet is.
	Moisture float64
	// WorldMeshLevel, ContinentMeshLevel and RegionMeshLevel are the subdivisions of the icosahedron for each level's
	// maps.
	WorldMeshLevel     int
	ContinentMeshLevel int
	RegionMeshLevel    int
}

// resolve returns the parameters for a world with the given seed. The default plate count is drawn from the seed.
func (w *World) resolve(worldSeed seed.Seed) Params {
	r := worldSeed.Derive("plates").Rand()
	p := Params{
		RadiusKM:      valueOr(w.RadiusKM, DefaultRadiusKM),
		OceanFraction: valueOr(w.OceanFraction, DefaultOceanFraction),
		Plates:        valueOr(w.Plates, MinDefaultPlates+r.Intn(MaxDefaultPlates-MinDefaultPlates+1)),
		AxialTiltDeg:  valueOr(w.AxialTiltDeg, DefaultAxialTiltDeg),
		Retrograde:    valueOr(w.Retrograde, false),
		TempOffsetC:   valueOr(w.TempOffsetC, 0),
		Moisture:      valueOr(w.Moisture, DefaultMoisture),
	}
	p.WorldMeshLevel, p.ContinentMeshLevel, p.RegionMeshLevel = w.MeshLevel.resolve()
	return p
}

// resolve returns the mesh level of each level's maps. A level that was not given keeps its default distance from the
// level above it, or as much of that as its limit allows.
func (m *MeshLevel) resolve() (world, continent, region int) {
	world = valueOr(m.World, DefaultWorldMeshLevel)
	continent = valueOr(m.Continent, min(world+DefaultContinentMeshLevel-DefaultWorldMeshLevel, MaxContinentMeshLevel))
	region = valueOr(m.Region, min(continent+DefaultRegionMeshLevel-DefaultContinentMeshLevel, MaxRegionMeshLevel))
	return world, continent, region
}

// WorldRange returns the lowest and highest levels the world's maps may be given with the other overrides as they are.
// Valid overrides always allow at least one level.
func (m *MeshLevel) WorldRange() (low, high int) {
	low, high = MaxWorldMeshLevel, MinWorldMeshLevel
	with := *m
	for level := MinWorldMeshLevel; level <= MaxWorldMeshLevel; level++ {
		with.World = &level
		if with.validate() == nil {
			low = min(low, level)
			high = max(high, level)
		}
	}
	return low, high
}

func valueOr[T any](value *T, fallback T) T {
	if value != nil {
		return *value
	}
	return fallback
}

// validate returns an error if a parameter is out of range.
func (w *World) validate() error {
	for _, one := range []struct {
		value *float64
		name  string
		low   float64
		high  float64
	}{
		{name: "radius_km", value: w.RadiusKM, low: MinRadiusKM, high: MaxRadiusKM},
		{name: "ocean_fraction", value: w.OceanFraction, low: 0, high: 1},
		{name: "axial_tilt_deg", value: w.AxialTiltDeg, low: 0, high: MaxAxialTiltDeg},
		{name: "temp_offset_c", value: w.TempOffsetC, low: -MaxTempOffsetC, high: MaxTempOffsetC},
		{name: "moisture", value: w.Moisture, low: 0, high: MaxMoisture},
	} {
		// Written so that NaN, which compares false with everything, is refused.
		if one.value != nil && !(*one.value >= one.low && *one.value <= one.high) {
			return errs.New(i18n.Text("%s must be from %v to %v", one.name, one.low, one.high))
		}
	}
	if w.Plates != nil && (*w.Plates < MinPlates || *w.Plates > MaxPlates) {
		return errs.New(i18n.Text("%s must be from %v to %v", "plates", MinPlates, MaxPlates))
	}
	return w.MeshLevel.validate()
}

// validate returns an error if a level is out of range. The levels are checked as resolved, since one that was not given
// depends on the one above it.
func (m *MeshLevel) validate() error {
	world, continent, region := m.resolve()
	if world < MinWorldMeshLevel || world > MaxWorldMeshLevel {
		return errs.New(i18n.Text("%s must be from %v to %v", "mesh_level.world", MinWorldMeshLevel, MaxWorldMeshLevel))
	}
	for _, one := range []struct {
		name  string
		level int
		above int
		limit int
	}{
		{name: "mesh_level.continent", level: continent, above: world, limit: MaxContinentMeshLevel},
		{name: "mesh_level.region", level: region, above: continent, limit: MaxRegionMeshLevel},
	} {
		high := min(one.above+MaxMeshLevelStep, one.limit)
		if one.level <= one.above || one.level > high {
			return errs.New(i18n.Text("%s must be from %v to %v", one.name, one.above+1, high))
		}
	}
	return nil
}
