// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package fmatest_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/richardwilkes/genesis/model/fmatest"
)

// TestCheckReportsFusion runs itself in a child process, since a failure of Check can only be observed from outside.
// The folder name holds a space, which the compiler does not escape in its listing.
func TestCheckReportsFusion(t *testing.T) {
	const childEnv = "FMATEST_CHILD"
	if os.Getenv(childEnv) != "" {
		fmatest.Check(t)
		return
	}
	dir := filepath.Join(t.TempDir(), "my code")
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"go.mod":   "module example.com/fused\n",
		"fused.go": "package fused\n\nfunc F(a, b, c float64) float64 {\n\treturn a*b + c\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCheckReportsFusion$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), childEnv+"=1")
	out, err := cmd.CombinedOutput()
	want := filepath.Join(dir, "fused.go") + ":4: a multiply was fused"
	if err == nil || !strings.Contains(string(out), want) {
		t.Errorf("Check did not report %q (child error: %v):\n%s", want, err, out)
	}
}
