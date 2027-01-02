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
	"errors"
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
)

// PlainMessage returns the message of err and of each error that caused it, one to a line. It leaves out the stack
// traces an errs.Error carries, which are of no use to someone at a command line.
func PlainMessage(err error) string {
	var lines []string
	for err != nil {
		text := err.Error()
		var cause error
		if detailed, ok := errors.AsType[*errs.Error](err); ok {
			// The text of an error that wraps an errs.Error usually includes that one's, stack trace and all.
			text = strings.Replace(text, detailed.Error(), detailed.Message(), 1)
			if strings.Contains(text, detailed.Message()) {
				cause = detailed.Unwrap()
			} else {
				cause = detailed
			}
		}
		// The message of an error made by errs.Wrap is that of its cause.
		if len(lines) == 0 || lines[len(lines)-1] != text {
			lines = append(lines, text)
		}
		err = cause
	}
	return strings.Join(lines, "\n  ")
}
