// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package road

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Track Kind = iota
	Road
	Highway
)

// DefaultKind is the default value.
const DefaultKind Kind = Track

// FirstKind is the first valid value.
const FirstKind Kind = Track

// LastKind is the last valid value.
const LastKind Kind = Highway

// Kinds holds all possible values.
var Kinds = []Kind{
	Track,
	Road,
	Highway,
}

// Kind identifies how much of a road a way between two settlements is.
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
	case Track:
		return "track"
	case Road:
		return "road"
	case Highway:
		return "highway"
	default:
		return DefaultKind.Key()
	}
}

// String implements fmt.Stringer.
func (enum Kind) String() string {
	switch enum {
	case Track:
		return i18n.Text(`Track`)
	case Road:
		return i18n.Text(`Road`)
	case Highway:
		return i18n.Text(`Highway`)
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
