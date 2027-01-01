// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package units

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Metric System = iota
	USCustomary
)

// DefaultSystem is the default value.
const DefaultSystem System = Metric

// FirstSystem is the first valid value.
const FirstSystem System = Metric

// LastSystem is the last valid value.
const LastSystem System = USCustomary

// Systems holds all possible values.
var Systems = []System{
	Metric,
	USCustomary,
}

// System identifies the units that measures are shown in.
type System byte

// EnsureValid returns this value if it is valid and DefaultSystem otherwise.
func (enum System) EnsureValid() System {
	if enum <= LastSystem {
		return enum
	}
	return DefaultSystem
}

// Key returns the key used in serialization.
func (enum System) Key() string {
	switch enum {
	case Metric:
		return "metric"
	case USCustomary:
		return "us_customary"
	default:
		return DefaultSystem.Key()
	}
}

// String implements fmt.Stringer.
func (enum System) String() string {
	switch enum {
	case Metric:
		return i18n.Text(`Metric`)
	case USCustomary:
		return i18n.Text(`US Customary`)
	default:
		return DefaultSystem.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum System) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *System) UnmarshalText(text []byte) error {
	value, known := ExtractSystem(string(text))
	if !known {
		return errs.New(i18n.Text("unknown system %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractSystem returns the value whose key matches str, ignoring case, and whether one did. DefaultSystem is returned
// when none does.
func ExtractSystem(str string) (value System, known bool) {
	for _, enum := range Systems {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultSystem, false
}
