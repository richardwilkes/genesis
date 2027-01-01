// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package units has the systems of units that measures are shown in, and the sizes of the units that are not metric.
package units

// How much of a metric unit, which is what a world is held in, there is to the US customary unit that is shown in its
// place.
const (
	KMPerMile     = 1.609344
	MetersPerFoot = 0.3048
	MMPerInch     = 25.4
)

// A degree Celsius is FahrenheitPerCelsius degrees Fahrenheit, and water freezes at FreezingFahrenheit of those.
const (
	FahrenheitPerCelsius = 1.8
	FreezingFahrenheit   = 32
)
