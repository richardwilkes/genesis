// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package early

import "github.com/richardwilkes/toolbox/v3/xos"

// Configure sets the app-wide identity data.
func Configure() {
	xos.AppName = "Genesis"
	xos.AppCmdName = "genesis"
	xos.License = "Mozilla Public License, version 2.0"
	xos.CopyrightStartYear = "2026"
	xos.CopyrightHolder = "Richard A. Wilkes"
	xos.AppIdentifier = "com.trollworks.genesis"
}
