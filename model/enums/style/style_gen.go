// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package style

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Biome Style = iota
	Elevation
	Temperature
	Precipitation
	Plates
)

// DefaultStyle is the default value.
const DefaultStyle Style = Biome

// FirstStyle is the first valid value.
const FirstStyle Style = Biome

// LastStyle is the last valid value.
const LastStyle Style = Plates

// Styles holds all possible values.
var Styles = []Style{
	Biome,
	Elevation,
	Temperature,
	Precipitation,
	Plates,
}

// Style identifies what a rendered map shows.
type Style byte

// EnsureValid returns this value if it is valid and DefaultStyle otherwise.
func (enum Style) EnsureValid() Style {
	if enum <= LastStyle {
		return enum
	}
	return DefaultStyle
}

// Key returns the key used in serialization.
func (enum Style) Key() string {
	switch enum {
	case Biome:
		return "biome"
	case Elevation:
		return "elevation"
	case Temperature:
		return "temperature"
	case Precipitation:
		return "precipitation"
	case Plates:
		return "plates"
	default:
		return DefaultStyle.Key()
	}
}

// String implements fmt.Stringer.
func (enum Style) String() string {
	switch enum {
	case Biome:
		return i18n.Text(`Biome`)
	case Elevation:
		return i18n.Text(`Elevation`)
	case Temperature:
		return i18n.Text(`Temperature`)
	case Precipitation:
		return i18n.Text(`Precipitation`)
	case Plates:
		return i18n.Text(`Plates`)
	default:
		return DefaultStyle.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum Style) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *Style) UnmarshalText(text []byte) error {
	value, known := ExtractStyle(string(text))
	if !known {
		return errs.New(i18n.Text("unknown style %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractStyle returns the value whose key matches str, ignoring case, and whether one did. DefaultStyle is returned
// when none does.
func ExtractStyle(str string) (value Style, known bool) {
	for _, enum := range Styles {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultStyle, false
}
