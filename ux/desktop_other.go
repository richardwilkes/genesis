// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

//go:build !windows

package ux

// setRegistryValue is for Windows, which alone has a registry.
func setRegistryValue(_, _ string) (changed bool, err error) {
	return false, nil
}

// fileTypesChanged is for Windows.
func fileTypesChanged() {}
