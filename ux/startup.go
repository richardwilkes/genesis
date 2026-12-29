// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

// StartOptions returns the options to pass to unison.Start for starting the Genesis UI and opening the files.
func StartOptions(files []string) []unison.StartupOption {
	settings.Global() // Loads the settings now, so that any problem with them is logged at startup
	return []unison.StartupOption{
		unison.StartupFinishedCallback(func() {
			wnd, err := unison.NewWindow(xos.AppName)
			xos.ExitIfErr(err)
			SetupMenuBar(wnd)
			InitWorkspace(wnd)
			OpenFiles(files)
		}),
		unison.OpenFilesCallback(OpenFiles),
		unison.AllowQuitCallback(func() bool {
			for _, wnd := range unison.Windows() {
				if !wnd.AttemptClose() || wnd.IsValid() {
					return false
				}
			}
			return true
		}),
	}
}

// AppDescription returns a description of the software.
func AppDescription() string {
	return i18n.Text("Genesis procedurally generates a world and lets you drill down into its continents, regions and population centers.")
}
