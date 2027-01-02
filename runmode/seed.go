// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package runmode

import (
	"flag"

	"github.com/richardwilkes/toolbox/v3/i18n"
)

// seedFlagName is the name of the flag that gives the seed of the world that a run mode generates.
const seedFlagName = "seed"

// SeedFlag registers the flag that gives the seed of a world on flagSet, unless another run mode has done so
// already, and returns what gives the flag's value once the flags have been parsed. Every run mode that generates a
// world from a seed calls it, since a flag set takes a flag of a name only once.
func SeedFlag(flagSet *flag.FlagSet) func() string {
	f := flagSet.Lookup(seedFlagName)
	if f == nil {
		flagSet.String(seedFlagName, "", i18n.Text("The seed `text` of the world that a run mode generates when no file is named"))
		f = flagSet.Lookup(seedFlagName)
	}
	return f.Value.String
}
