// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package settlement

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Village Kind = iota
	Town
	City
)

// DefaultKind is the default value.
const DefaultKind Kind = Village

// FirstKind is the first valid value.
const FirstKind Kind = Village

// LastKind is the last valid value.
const LastKind Kind = City

// Kinds holds all possible values.
var Kinds = []Kind{
	Village,
	Town,
	City,
}

// Kind identifies how large a place where people live is.
type Kind byte

// EnsureValid returns this value if it is valid and DefaultKind otherwise.
func (enum Kind) EnsureValid() Kind {
	if enum <= LastKind {
		return enum
	}
	return DefaultKind
}

// Key returns the key used in serialization.
func (enum Kind) Key() string {
	switch enum {
	case Village:
		return "village"
	case Town:
		return "town"
	case City:
		return "city"
	default:
		return DefaultKind.Key()
	}
}

// String implements fmt.Stringer.
func (enum Kind) String() string {
	switch enum {
	case Village:
		return i18n.Text(`Village`)
	case Town:
		return i18n.Text(`Town`)
	case City:
		return i18n.Text(`City`)
	default:
		return DefaultKind.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum Kind) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *Kind) UnmarshalText(text []byte) error {
	value, known := ExtractKind(string(text))
	if !known {
		return errs.New(i18n.Text("unknown kind %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractKind returns the value whose key matches str, ignoring case, and whether one did. DefaultKind is returned when
// none does.
func ExtractKind(str string) (value Kind, known bool) {
	for _, enum := range Kinds {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultKind, false
}
