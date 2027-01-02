// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package main

import (
	"flag"
	"io"
	"testing"

	"github.com/richardwilkes/genesis/runmode"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestExclusiveModeMsg(t *testing.T) {
	c := check.New(t)
	for _, tc := range []struct {
		name         string
		modes        []string
		wantContains []string
	}{
		{name: "none specified"},
		{name: "one mode", modes: []string{"render"}},
		{name: "two modes", modes: []string{"render", "other"}, wantContains: []string{"-render", "-other"}},
	} {
		msg := exclusiveModeMsg(tc.modes)
		if len(tc.wantContains) == 0 {
			c.Equal("", msg, tc.name)
			continue
		}
		for _, want := range tc.wantContains {
			c.Contains(msg, want, tc.name)
		}
	}
}

// TestRunModeFactories verifies that each registered runmode.Factory registers a flag named after the Mode it returns,
// along with the Mode's hidden flags, that the Mode reports being requested only after that flag is parsed, and that
// the factories can all register their flags on one flag set. Each factory gets its own flag set for the rest, and
// flag.CommandLine is left undisturbed.
func TestRunModeFactories(t *testing.T) {
	c := check.New(t)
	c.NotEqual(0, len(runmode.Factories))
	seen := make(map[string]bool, len(runmode.Factories))
	for _, factory := range runmode.Factories {
		flagSet := flag.NewFlagSet("genesis", flag.ContinueOnError)
		flagSet.SetOutput(io.Discard)
		m := factory(flagSet)
		c.NotEqual("", m.Name)
		c.False(seen[m.Name], m.Name)
		seen[m.Name] = true
		c.NotNil(m.Requested, m.Name)
		c.NotNil(m.Start, m.Name)
		f := flagSet.Lookup(m.Name)
		c.NotNil(f, m.Name)
		if f == nil {
			continue
		}
		for _, hidden := range m.HiddenFlagNames {
			c.NotNil(flagSet.Lookup(hidden), m.Name+": "+hidden)
		}
		c.False(m.Requested(), m.Name)
		c.NoError(flagSet.Parse([]string{"-" + m.Name + "=" + requestValueFor(f)}), m.Name)
		c.True(m.Requested(), m.Name)
	}

	// main gives them all the one flag set, which panics if two of them register a flag of the same name.
	shared := flag.NewFlagSet("genesis", flag.ContinueOnError)
	for _, factory := range runmode.Factories {
		factory(shared)
	}
}

// requestValueFor returns a value for f that asks for the run mode it belongs to: bool flags are simply turned on,
// while the rest, which name a file, are considered requested when they are non-empty.
func requestValueFor(f *flag.Flag) string {
	if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
		return "true"
	}
	return "requested"
}
