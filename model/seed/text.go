// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package seed

import "github.com/richardwilkes/toolbox/v3/xrand"

const (
	randomTextLength = 10
	// randomTextChars leaves out the characters that are easily mistaken for one another.
	randomTextChars = "abcdefghjkmnpqrstuvwxyz23456789"
)

// RandomText returns a new seed text that is different each time, for a world the user has not chosen a seed for.
func RandomText() string {
	r := xrand.New()
	text := make([]byte, randomTextLength)
	for i := range text {
		text[i] = randomTextChars[r.Intn(len(randomTextChars))]
	}
	return string(text)
}
