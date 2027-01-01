// Code generated from "enum.go.tmpl" - DO NOT EDIT.

// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package overlay

import (
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// Possible values.
const (
	Rivers Overlay = iota
	Coastline
	Graticule
	Regions
	Cities
	Roads
)

// DefaultOverlay is the default value.
const DefaultOverlay Overlay = Rivers

// FirstOverlay is the first valid value.
const FirstOverlay Overlay = Rivers

// LastOverlay is the last valid value.
const LastOverlay Overlay = Roads

// Overlays holds all possible values.
var Overlays = []Overlay{
	Rivers,
	Coastline,
	Graticule,
	Regions,
	Cities,
	Roads,
}

// Overlay identifies something that can be drawn over a rendered map.
type Overlay byte

// EnsureValid returns this value if it is valid and DefaultOverlay otherwise.
func (enum Overlay) EnsureValid() Overlay {
	if enum <= LastOverlay {
		return enum
	}
	return DefaultOverlay
}

// Key returns the key used in serialization.
func (enum Overlay) Key() string {
	switch enum {
	case Rivers:
		return "rivers"
	case Coastline:
		return "coastline"
	case Graticule:
		return "graticule"
	case Regions:
		return "regions"
	case Cities:
		return "cities"
	case Roads:
		return "roads"
	default:
		return DefaultOverlay.Key()
	}
}

// String implements fmt.Stringer.
func (enum Overlay) String() string {
	switch enum {
	case Rivers:
		return i18n.Text(`Rivers`)
	case Coastline:
		return i18n.Text(`Coastline`)
	case Graticule:
		return i18n.Text(`Graticule`)
	case Regions:
		return i18n.Text(`Regions`)
	case Cities:
		return i18n.Text(`Cities`)
	case Roads:
		return i18n.Text(`Roads`)
	default:
		return DefaultOverlay.String()
	}
}

// MarshalText implements encoding.TextMarshaler.
func (enum Overlay) MarshalText() (text []byte, err error) {
	return []byte(enum.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. A key that matches no value is an error.
func (enum *Overlay) UnmarshalText(text []byte) error {
	value, known := ExtractOverlay(string(text))
	if !known {
		return errs.New(i18n.Text("unknown overlay %q", string(text)))
	}
	*enum = value
	return nil
}

// ExtractOverlay returns the value whose key matches str, ignoring case, and whether one did. DefaultOverlay is
// returned when none does.
func ExtractOverlay(str string) (value Overlay, known bool) {
	for _, enum := range Overlays {
		if strings.EqualFold(enum.Key(), str) {
			return enum, true
		}
	}
	return DefaultOverlay, false
}
