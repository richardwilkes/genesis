// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package timing_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/timing"
	"github.com/richardwilkes/toolbox/v3/check"
)

// rowsOf returns the rows of a file that the run mode wrote, less its first line: the values by part, subject and
// measure, with tabs between those.
func rowsOf(t *testing.T, file string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]string)
	for line := range strings.Lines(string(data)) {
		fields := strings.Split(strings.TrimRight(line, "\n"), "\t")
		if len(fields) != 5 {
			t.Fatalf("%q is not a row", line)
		}
		rows[strings.Join(fields[:3], "\t")] = fields[3]
	}
	return rows
}

// TestTiming checks that the report of a small world has a row for each stage of each level, for each kind of thing
// that the cache keeps, for each view and for a pass with each number of regions at once, that a second run has the
// maps and the pictures of the first, and that a comparison names a map whose digest is another.
func TestTiming(t *testing.T) {
	c := check.New(t)
	dir := t.TempDir()
	s := spec.New("timing", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	s.World.MeshLevel.Continent = new(spec.MinWorldMeshLevel + 1)
	s.World.MeshLevel.Region = new(spec.MinWorldMeshLevel + 3)
	s.World.OceanFraction = new(0.9)
	file := filepath.Join(dir, "world"+spec.Extension)
	c.NoError(s.Save(file))
	first := filepath.Join(dir, "first.tsv")
	pictures := filepath.Join(dir, "pictures")
	opts := timing.Options{
		Parts: "all,pass", Together: "1,2", Rows: first, Pictures: pictures, Regions: 3, Width: 220, Height: 140, Repeats: 1,
	}
	var out bytes.Buffer
	c.NoError(timing.Run(t.Context(), &opts, []string{file}, &out))
	rows := rowsOf(t, first)

	// The stages are those that an atlas reports as it generates a map of each level.
	atlas := gen.NewAtlas(s)
	world, err := atlas.Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	c.NotEqual(0, len(world.Continents))
	continent, err := atlas.Node(t.Context(), "c1", nil)
	c.NoError(err)
	c.NotEqual(0, len(continent.Regions))
	c.NotEqual(0, len(continent.Cities))
	for path, key := range map[spec.Path]string{spec.WorldPath: "world", "c1": "continents", "c1/r1": "regions"} {
		stages := make(map[string]bool)
		_, err = gen.NewAtlas(s).Node(t.Context(), path, func(of spec.Path, stage string, _ float64) {
			if of == path && stage != "" {
				stages[stage] = true
			}
		})
		c.NoError(err)
		c.NotEqual(0, len(stages), key)
		for stage := range stages {
			c.NotEqual("", rows["generation\t"+key+": "+stage+"\ttime"], "%s: %s", key, stage)
		}
	}

	params := s.Params()
	levels := gen.CoarseLevels(&params)
	c.NotEqual(0, len(levels))
	for _, kind := range []string{
		"world's map", "continent's map", "region's map", "region's seasons", "overview",
		"coarse map of level " + strconv.Itoa(levels[0]),
	} {
		c.NotEqual("", rows["cache\t"+kind+"\tread: mean"], kind)
		c.NotEqual("", rows["cache\t"+kind+"\tdisk"], kind)
	}

	views := []string{
		"world flat", "world globe", "continent", "12 km", "9.9 km", "7 km", "4.9 km", "3.5 km", "2.6 km", "2.4 km",
		"1.2 km", "0.6 km", "0.3 km",
	}
	for _, view := range views {
		for _, measure := range []string{"first", "again", "land", "coast", "rivers", "regions", "roads", "cities", "picture"} {
			c.NotEqual("", rows["drawing\t"+view+"\t"+measure], "%s: %s", view, measure)
		}
	}
	for _, together := range []string{"1", "2"} {
		c.NotEqual("", rows["pass\tregions, "+together+" at once\ttime"], together)
		c.NotEqual("", rows["pass\tregions, "+together+" at once\tmemory: most"], together)
	}
	written, err := os.ReadDir(pictures)
	c.NoError(err)
	c.Equal(len(views), len(written))

	// A second run generates and draws the same.
	second := filepath.Join(dir, "second.tsv")
	opts.Rows = second
	opts.Against = first
	opts.Pictures = ""
	out.Reset()
	c.NoError(timing.Run(t.Context(), &opts, []string{file}, &out))
	c.Contains(out.String(), "Maps: all ")
	c.Contains(out.String(), "Pictures: all ")
	c.NotContains(out.String(), " differ")
	c.Contains(out.String(), "generation  regions: refine")

	// A map that is another is named.
	data, err := os.ReadFile(first)
	c.NoError(err)
	old := "generation\tc1\tmap\t" + rows["generation\tc1\tmap"]
	c.Contains(string(data), old)
	other := filepath.Join(dir, "other.tsv")
	altered := strings.Replace(string(data), old, "generation\tc1\tmap\t0", 1)
	c.NoError(os.WriteFile(other, []byte(altered), 0o600)) //nolint:gosec // The file is in the test's own directory
	opts.Against = other
	opts.Parts = "generation"
	opts.Rows = ""
	out.Reset()
	c.NoError(timing.Run(t.Context(), &opts, []string{file}, &out))
	c.Contains(out.String(), " differ: c1\n")
}
