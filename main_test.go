// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package main

import (
	"testing"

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
