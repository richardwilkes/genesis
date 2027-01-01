// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Package fmatest lets a package's tests verify that its floating-point results cannot depend on whether the CPU has a
// fused multiply-add.
package fmatest

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

var fused = regexp.MustCompile(`\((.+:\d+)\)\s+FN?M(?:ADD|SUB)[SD]\b`)

// Check compiles the package under test for arm64, where Go fuses a multiply into an add or subtract whenever the
// source lets it, and fails the test if any such instruction was emitted. The cure is to round the product with an
// explicit float64 conversion, as in float64(a*b) + c.
func Check(t *testing.T) {
	t.Helper()
	cmd := exec.Command("go", "build", "-gcflags=-S", ".")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0", "GOFLAGS=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("unable to compile: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "TEXT") {
		t.Fatal("the compiler produced no assembly listing")
	}
	seen := make(map[string]bool)
	for _, match := range fused.FindAllStringSubmatch(string(out), -1) {
		if !seen[match[1]] {
			seen[match[1]] = true
			t.Errorf("%s: a multiply was fused into an add or subtract", match[1])
		}
	}
}
