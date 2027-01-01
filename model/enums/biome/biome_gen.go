// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package biome

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Ocean Biome = iota
	SeaIce
	Lake
	Ice
	Tundra
	Alpine
	Taiga
	TemperateForest
	TemperateRainforest
	Grassland
	Shrubland
	ColdDesert
	Desert
	Savanna
	TropicalSeasonalForest
	TropicalRainforest
	Wetland
)

// DefaultBiome is the default value.
const DefaultBiome Biome = Ocean

// FirstBiome is the first valid value.
const FirstBiome Biome = Ocean

// LastBiome is the last valid value.
const LastBiome Biome = Wetland

// Biomes holds all possible values.
var Biomes = []Biome{
	Ocean,
	SeaIce,
	Lake,
	Ice,
	Tundra,
	Alpine,
	Taiga,
	TemperateForest,
	TemperateRainforest,
	Grassland,
	Shrubland,
	ColdDesert,
	Desert,
	Savanna,
	TropicalSeasonalForest,
	TropicalRainforest,
	Wetland,
}

// Biome identifies what covers a part of the world's surface.
type Biome byte

// EnsureValid returns this value if it is valid and DefaultBiome otherwise.
func (enum Biome) EnsureValid() Biome {
	if enum <= LastBiome {
		return enum
	}
	return DefaultBiome
}

// Key returns the key used in serialization.
func (enum Biome) Key() string {
	switch enum {
	case Ocean:
		return "ocean"
	case SeaIce:
		return "sea_ice"
	case Lake:
		return "lake"
	case Ice:
		return "ice"
	case Tundra:
		return "tundra"
	case Alpine:
		return "alpine"
	case Taiga:
		return "taiga"
	case TemperateForest:
		return "temperate_forest"
	case TemperateRainforest:
		return "temperate_rainforest"
	case Grassland:
		return "grassland"
	case Shrubland:
		return "shrubland"
	case ColdDesert:
		return "cold_desert"
	case Desert:
		return "desert"
	case Savanna:
		return "savanna"
	case TropicalSeasonalForest:
		return "tropical_seasonal_forest"
	case TropicalRainforest:
		return "tropical_rainforest"
	case Wetland:
		return "wetland"
	default:
		return DefaultBiome.Key()
	}
}

// String implements fmt.Stringer.
func (enum Biome) String() string {
	switch enum {
	case Ocean:
		return i18n.Text(`Ocean`)
	case SeaIce:
		return i18n.Text(`Sea Ice`)
	case Lake:
		return i18n.Text(`Lake`)
	case Ice:
		return i18n.Text(`Ice`)
	case Tundra:
		return i18n.Text(`Tundra`)
	case Alpine:
		return i18n.Text(`Alpine`)
	case Taiga:
		return i18n.Text(`Taiga`)
	case TemperateForest:
		return i18n.Text(`Temperate Forest`)
	case TemperateRainforest:
		return i18n.Text(`Temperate Rainforest`)
	case Grassland:
		return i18n.Text(`Grassland`)
	case Shrubland:
		return i18n.Text(`Shrubland`)
	case ColdDesert:
		return i18n.Text(`Cold Desert`)
	case Desert:
		return i18n.Text(`Desert`)
	case Savanna:
		return i18n.Text(`Savanna`)
	case TropicalSeasonalForest:
		return i18n.Text(`Tropical Seasonal Forest`)
	case TropicalRainforest:
		return i18n.Text(`Tropical Rainforest`)
	case Wetland:
		return i18n.Text(`Wetland`)
	default:
		return DefaultBiome.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum Biome) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *Biome) UnmarshalText(text []byte) error {
	value, known := ExtractBiome(string(text))
	if !known {
		return errs.New(i18n.Text("unknown biome %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractBiome returns the value whose key matches str, ignoring case, and whether one did. DefaultBiome is returned
// when none does.
func ExtractBiome(str string) (value Biome, known bool) {
	for _, enum := range Biomes {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultBiome, false
}
