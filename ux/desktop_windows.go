// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"syscall"

	"github.com/richardwilkes/toolbox/v3/errs"
	"golang.org/x/sys/windows/registry"
)

const (
	shcneAssocChanged = 0x08000000
	shcnfIDList       = 0
)

var shChangeNotifyProc = syscall.NewLazyDLL("shell32.dll").NewProc("SHChangeNotify")

// setRegistryValue gives a key of the user's registry its value, making the key and those above it as needed.
// Returns whether that changed it.
func setRegistryValue(key, value string) (changed bool, err error) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, errs.Wrap(err)
	}
	defer func() {
		if closeErr := k.Close(); closeErr != nil && err == nil {
			err = errs.Wrap(closeErr)
		}
	}()
	if held, _, getErr := k.GetStringValue(""); getErr == nil && held == value {
		return false, nil
	}
	if err = k.SetStringValue("", value); err != nil {
		return false, errs.Wrap(err)
	}
	return true, nil
}

// fileTypesChanged tells Windows that what its types of file are opened with has changed, for it to show them so.
func fileTypesChanged() {
	shChangeNotifyProc.Call(shcneAssocChanged, shcnfIDList, 0, 0) //nolint:errcheck // Nothing to be done about it
}
