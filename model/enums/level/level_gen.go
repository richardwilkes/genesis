// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package level

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	World Level = iota
	Continent
	Region
	Settlement
)

// DefaultLevel is the default value.
const DefaultLevel Level = World

// FirstLevel is the first valid value.
const FirstLevel Level = World

// LastLevel is the last valid value.
const LastLevel Level = Settlement

// Levels holds all possible values.
var Levels = []Level{
	World,
	Continent,
	Region,
	Settlement,
}

// Level identifies a level of the world → continent → region → settlement hierarchy.
type Level byte

// EnsureValid returns this value if it is valid and DefaultLevel otherwise.
func (enum Level) EnsureValid() Level {
	if enum <= LastLevel {
		return enum
	}
	return DefaultLevel
}

// Key returns the key used in serialization.
func (enum Level) Key() string {
	switch enum {
	case World:
		return "world"
	case Continent:
		return "continent"
	case Region:
		return "region"
	case Settlement:
		return "settlement"
	default:
		return DefaultLevel.Key()
	}
}

// String implements fmt.Stringer.
func (enum Level) String() string {
	switch enum {
	case World:
		return i18n.Text(`World`)
	case Continent:
		return i18n.Text(`Continent`)
	case Region:
		return i18n.Text(`Region`)
	case Settlement:
		return i18n.Text(`Settlement`)
	default:
		return DefaultLevel.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum Level) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *Level) UnmarshalText(text []byte) error {
	value, known := ExtractLevel(string(text))
	if !known {
		return errs.New(i18n.Text("unknown level %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractLevel returns the value whose key matches str, ignoring case, and whether one did. DefaultLevel is returned
// when none does.
func ExtractLevel(str string) (value Level, known bool) {
	for _, enum := range Levels {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultLevel, false
}
