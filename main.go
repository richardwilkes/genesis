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
	"strings"

	"github.com/richardwilkes/genesis/early"
	_ "github.com/richardwilkes/genesis/model/render" // Registers the render run mode
	"github.com/richardwilkes/genesis/model/settings"
	_ "github.com/richardwilkes/genesis/model/timing" // Registers the timing run mode
	"github.com/richardwilkes/genesis/runmode"
	"github.com/richardwilkes/genesis/ux"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xflag"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/toolbox/v3/xslog"
	"github.com/richardwilkes/unison"
)

func main() {
	early.Configure()
	unison.AttachConsole()
	// Call each runmode.Factory before flag parsing, since each registers its own flags as a side effect.
	runModes := make([]runmode.Mode, len(runmode.Factories))
	var hiddenFlags []string
	for i, newRunMode := range runmode.Factories {
		runModes[i] = newRunMode(flag.CommandLine)
		hiddenFlags = append(hiddenFlags, runModes[i].HiddenFlagNames...)
	}
	xflag.SetUsage(nil, ux.AppDescription(), i18n.Text("[file]..."), hiddenFlags...)

	flag.StringVar(&settings.Path, "settings", settings.DefaultPath(), i18n.Text("The `file` to load settings from and store them into"))
	flag.StringVar(&ux.MapCacheDir, "cache", ux.DefaultMapCacheDir(), i18n.Text("The `directory` to keep generated maps in, so that they need not be generated again"))

	var logCfg xslog.Config
	logCfg.AddFlags()

	xflag.AddVersionFlags()

	xos.ExitIfErr(xflag.Parse())
	fileList := flag.Args()

	xslog.CaptureCrashOutput(logCfg.RotatorCfg)

	var requestedRunMode *runmode.Mode
	var requestedRunModeNames []string
	for i := range runModes {
		if runModes[i].Requested() {
			requestedRunMode = &runModes[i]
			requestedRunModeNames = append(requestedRunModeNames, runModes[i].Name)
		}
	}
	if msg := exclusiveModeMsg(requestedRunModeNames); msg != "" {
		xos.ExitWithMsg(msg)
	}

	if requestedRunMode != nil {
		requestedRunMode.Start(fileList) // Never returns
	}
	// This needs nothing of the UI, so it does not hold up the application's start.
	go ux.UpdateDesktop()
	unison.Start(ux.StartOptions(fileList)...) // Never returns
}

// exclusiveModeMsg returns a non-empty error message if more than one of the requested run mode names was specified.
// Each run mode takes over the process and exits, so only one may be requested at a time.
func exclusiveModeMsg(requestedModeNames []string) string {
	if len(requestedModeNames) > 1 {
		return i18n.Text("Cannot specify more than one of -%s", strings.Join(requestedModeNames, ", -"))
	}
	return ""
}
