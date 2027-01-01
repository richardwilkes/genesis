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
	_ "embed"
	"sync"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

// appIconBytes holds the icon of the application, which cmd/genpkg writes, at twice the size that it is shown at.
//
//go:embed images/app-256.png
var appIconBytes []byte

// appIcon returns the icon of the application, or nil if it cannot be read.
var appIcon = sync.OnceValue(func() *unison.Image {
	icon, err := unison.NewImageFromBytes(appIconBytes, geom.NewPoint(0.5, 0.5))
	if err != nil {
		errs.Log(errs.NewWithCause("unable to read the icon of the application", err))
		return nil
	}
	return icon
})

// StartOptions returns the options to pass to unison.Start for starting the Genesis UI and opening the files.
func StartOptions(files []string) []unison.StartupOption {
	settings.Global() // Loads the settings now, so that any problem with them is logged at startup
	return []unison.StartupOption{
		unison.StartupFinishedCallback(func() {
			if icon := appIcon(); icon != nil {
				unison.DefaultTitleIcons = []*unison.Image{icon}
			}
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
