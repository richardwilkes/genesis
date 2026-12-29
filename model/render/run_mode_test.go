// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

func TestRender(t *testing.T) {
	c := check.New(t)
	dir := t.TempDir()
	s := spec.New("render", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	s.World.Plates = new(5)
	file := filepath.Join(dir, "world"+spec.Extension)
	c.NoError(s.Save(file))

	// A spec file is drawn at the width asked for, and its overrides are honored.
	output := filepath.Join(dir, "out.png")
	var stats bytes.Buffer
	c.NoError(render.Render(&render.Options{Output: output, Style: "plates", Size: 128, Stats: true}, []string{file}, &stats))
	data, err := os.ReadFile(output)
	c.NoError(err)
	config, err := png.DecodeConfig(bytes.NewReader(data))
	c.NoError(err)
	c.Equal(128, config.Width)
	c.Equal(64, config.Height)
	c.Contains(stats.String(), "plates:      5\n")
	c.Contains(stats.String(), "tectonics:")

	// A continent or a region is drawn in a square image.
	for _, node := range []string{"c1", "c1/r1"} {
		c.NoError(render.Render(&render.Options{Output: output, Node: node, Style: "biome", Size: 96}, []string{file}, &stats))
		data, err = os.ReadFile(output)
		c.NoError(err)
		config, err = png.DecodeConfig(bytes.NewReader(data))
		c.NoError(err)
		c.Equal(96, config.Width, node)
		c.Equal(96, config.Height, node)
	}

	for _, tc := range []struct {
		name  string
		opts  render.Options
		files []string
	}{
		{name: "bad node", opts: render.Options{Style: "plates", Node: "x1", Size: 128}},
		{name: "unknown node", opts: render.Options{Style: "plates", Node: "c999", Size: 128}},
		{name: "unknown region", opts: render.Options{Style: "plates", Node: "c1/r999", Size: 128}},
		{name: "node too deep", opts: render.Options{Style: "plates", Node: "c1/r1/s1", Size: 128}},
		{name: "unknown style", opts: render.Options{Style: "nope", Size: 128}},
		{name: "unknown overlay", opts: render.Options{Style: "plates", Overlays: "rivers,nope", Size: 128}},
		{name: "too small", opts: render.Options{Style: "plates", Size: 8}},
		{name: "file and seed", opts: render.Options{Style: "plates", Size: 128, Seed: "x"}, files: []string{file}},
		{name: "two files", opts: render.Options{Style: "plates", Size: 128}, files: []string{file, file}},
		{name: "missing file", opts: render.Options{Style: "plates", Size: 128}, files: []string{file + "x"}},
	} {
		tc.opts.Output = filepath.Join(dir, "refused.png")
		c.HasError(render.Render(&tc.opts, tc.files, &stats), tc.name)
		_, err = os.Stat(tc.opts.Output)
		c.True(os.IsNotExist(err), tc.name)
	}
}
