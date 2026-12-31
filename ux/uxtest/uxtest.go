// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package uxtest starts the Genesis workspace in a headless unison session, for the tests of behavior that needs the
// real UI. A session owns most of unison's mutable globals while it runs, so a test that starts one must not call
// t.Parallel.
package uxtest

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/ux"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// CaptureDirEnv names the environment variable that holds the directory Capture writes its images to.
const CaptureDirEnv = "GENESIS_HEADLESS_CAPTURE_DIR"

// Main is what the TestMain of a package that uses this one runs. It has every test use the modifier keys of a
// headless session, whose menu command key is Control on every host, whether or not the test starts one. Without that,
// the key bindings would depend on which test ran first.
func Main(m *testing.M) {
	mod.SetPlatformNeutral(true)
	os.Exit(m.Run())
}

// settingsOwner is the test whose settings are in place, if any.
var settingsOwner testing.TB

// Start starts a headless session that runs the workspace as the application does at startup, opening the files, and
// returns the screen that drives it. The settings of a test's first session start out as the defaults, other than that
// a view does not show its neighbors, whose maps a test would otherwise have generated whatever it is about. For the
// same reason the tab of a world shows the map of the world alone, until a test sets ux.FinerMaps. The settings are
// kept in a temporary directory. A later session of the same test, started once the one before it has quit, loads what
// that one saved there, as the application does when it is run again. The session is stopped when the test ends, and
// anything it recorded as an error fails the test.
func Start(t testing.TB, files ...string) *unison.HeadlessScreen {
	t.Helper()
	return StartScaled(t, 1, files...)
}

// StartScaled is Start for a screen that has the given number of device pixels to a point.
func StartScaled(t testing.TB, scale float32, files ...string) *unison.HeadlessScreen {
	t.Helper()
	first := settingsOwner != t
	if first {
		Swap(t, &settingsOwner, t)
		Swap(t, &settings.Path, filepath.Join(t.TempDir(), "settings.json"))
	}
	loaded := settings.Load(settings.Path)
	if first {
		loaded.MapNeighbors = false
	}
	Swap(t, &settings.Global, func() *settings.Settings { return loaded })
	Swap(t, &ux.FinerMaps, false)
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1200, Height: 800, Scale: scale},
		ux.StartOptions(files)...)
	if err != nil {
		t.Fatalf("unable to start the headless session: %v", err)
	}
	// Registered ahead of Stop so that it runs after the session has ended and recorded all it is going to.
	t.Cleanup(func() {
		for _, one := range screen.Errors() {
			t.Errorf("the headless session recorded an error: %v", one)
		}
	})
	t.Cleanup(screen.Stop)
	screen.Sync()
	return screen
}

// waitTimeout is how long WaitFor waits. It only has to be longer than anything takes under the race detector on a busy
// machine, since a test that passes never waits for all of it.
const waitTimeout = time.Minute

// WaitFor waits for the condition, which is checked on the UI thread, to become true, and for the application to go
// quiet after that. This is what to use for work done by other goroutines, which the screen's own methods do not wait
// for. The test fails if that takes too long, in which case the message says what was being waited for.
func WaitFor(t testing.TB, screen *unison.HeadlessScreen, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitTimeout); ; time.Sleep(time.Millisecond) {
		var met bool
		if !screen.Do(func() { met = condition() }) {
			t.Fatalf("the session ended while waiting for %s", what)
		}
		if met {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("gave up waiting for %s after %v", what, waitTimeout)
		}
	}
}

// Swap sets the variable target points at to value for the rest of the test, and puts back what it held when the test
// ends.
func Swap[T any](t testing.TB, target *T, value T) {
	t.Helper()
	saved := *target
	t.Cleanup(func() { *target = saved })
	*target = value
}

// Capture writes what the screen shows to name.png in the directory that the environment variable CaptureDirEnv names,
// for whoever runs the test to look at. It does nothing when the variable is not set.
func Capture(t testing.TB, screen *unison.HeadlessScreen, name string) {
	t.Helper()
	dir := os.Getenv(CaptureDirEnv)
	if dir == "" {
		return
	}
	img := screen.Capture()
	if img == nil {
		t.Fatal("the screen could not be captured")
	}
	f, err := os.Create(filepath.Join(dir, name+".png")) //nolint:gosec // Writing where the environment says is the point
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}

// PanelsOfType returns every panel of the given type at or beneath root, parents before their children.
func PanelsOfType[T any](root unison.Paneler) []T {
	var found []T
	root.AsPanel().HasInSelfOrDescendants(func(p *unison.Panel) bool {
		if match, ok := p.Self.(T); ok {
			found = append(found, match)
		}
		return false
	})
	return found
}
