// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package runmode_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/richardwilkes/genesis/runmode"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/errs"
)

func TestPlainMessage(t *testing.T) {
	for _, tc := range []struct {
		err  error
		name string
		want string
	}{
		{
			name: "causes",
			err:  errs.NewWithCause("outer", errs.NewWithCause("middle", errors.New("inner"))),
			want: "outer\n  middle\n  inner",
		},
		{
			name: "wrapped cause",
			err:  errs.NewWithCause("outer", errs.Wrap(errors.New("inner"))),
			want: "outer\n  inner",
		},
		{
			name: "cause that wraps another",
			err:  errs.NewWithCause("outer", fmt.Errorf("middle: %w", errs.NewWithCause("inner", errors.New("last")))),
			want: "outer\n  middle: inner\n  last",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check.New(t).Equal(tc.want, runmode.PlainMessage(tc.err))
		})
	}
}
