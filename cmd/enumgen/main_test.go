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
	"bytes"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/richardwilkes/toolbox/v3/check"
)

// repoRoot is the repository root, relative to this package's directory, which is where the test runs.
const repoRoot = "../.."

// TestGeneratedFilesAreUpToDate regenerates each enum and compares it against the committed file. A failure means the
// template or the enum definitions changed without "./build.sh -G" being run.
func TestGeneratedFilesAreUpToDate(t *testing.T) {
	for _, one := range allEnums {
		relPath := path.Join(one.Pkg, one.Name+genSuffix)
		generated, err := generateEnumSource(one)
		if err != nil {
			t.Errorf("%s: %v", relPath, err)
			continue
		}
		var committed []byte
		if committed, err = os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(relPath))); err != nil {
			t.Errorf("%s: %v", relPath, err)
			continue
		}
		if !bytes.Equal(committed, generated) {
			t.Errorf("%s is out of date; run './build.sh -G'", relPath)
		}
	}
}

// TestNoOrphanedGeneratedFiles verifies that every committed *_gen.go file corresponds to an entry in allEnums. The
// generator removes all of them before regenerating, so one that no longer has a definition behind it would simply
// vanish on the next run.
func TestNoOrphanedGeneratedFiles(t *testing.T) {
	c := check.New(t)
	expected := make(map[string]bool, len(allEnums))
	for _, one := range allEnums {
		expected[path.Join(one.Pkg, one.Name+genSuffix)] = true
	}
	c.NoError(walkGenFiles(repoRoot, func(relPath string) error {
		c.True(expected[relPath], relPath+" has no matching entry in allEnums")
		return nil
	}))
}
