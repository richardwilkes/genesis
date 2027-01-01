// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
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
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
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

	// All of the report but the keys of the stages can be translated.
	const mark = "translated "
	i18n.SetLocalizer(func(text string) string { return mark + text })
	defer i18n.SetLocalizer(nil)
	stats.Reset()
	c.NoError(render.Render(&render.Options{Output: output, Node: "c1", Style: "biome", Size: 96, Stats: true},
		[]string{file}, &stats))
	i18n.SetLocalizer(nil)
	inStages := false
	for line := range strings.Lines(stats.String()) {
		inStages = inStages && strings.HasPrefix(line, "  ")
		c.True(inStages || strings.HasPrefix(line, mark), "%q is not translated", line)
		inStages = inStages || strings.Contains(line, "generated:")
	}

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

	// Asked to, it draws by the overviews of the regions in the picture, which have the land around a region otherwise
	// than the continent's map does.
	opts := render.Options{Output: output, Node: "c1/r1", Style: "biome", Overlays: render.DefaultOverlays, Size: 512}
	c.NoError(render.Render(&opts, []string{file}, &stats))
	plain, err := os.ReadFile(output)
	c.NoError(err)
	opts.Refined = true
	c.NoError(render.Render(&opts, []string{file}, &stats))
	data, err = os.ReadFile(output)
	c.NoError(err)
	c.False(bytes.Equal(plain, data), "the picture is the same with the overviews as without")

	// The scene of such a picture has the coarse map that its view calls for of each region in it but its own.
	atlas := gen.NewAtlas(s)
	m, err := atlas.Node(t.Context(), "c1/r1", nil)
	c.NoError(err)
	world := m.Parent.Parent
	view := render.Frame(m.Parent.Regions[0].Center, m.Parent.Regions[0].Radius, 512)
	scene, err := render.SceneFromFar(atlas, m, world, &view)
	c.NoError(err)
	var continents []*gen.Map
	coarse := make(map[spec.Path]int)
	for _, one := range scene.Maps() {
		switch {
		case one.Coarse():
			coarse[one.Path] = one.Mesh.Level
		case one.Path.Level() == level.Continent:
			continents = append(continents, one)
		}
	}
	called := make(map[spec.Path]int)
	for _, call := range render.CoarseCalls(&view, world, continents) {
		if call.Path != m.Path {
			called[call.Path] = call.Level
		}
	}
	c.True(len(called) > 0, "the view calls for no coarse map")
	c.Equal(called, coarse)

	// So is a continent of one cell, whose radius is 0: the picture shows it with the sea around it.
	s.World.OceanFraction = new(0.999999)
	speck := filepath.Join(dir, "speck"+spec.Extension)
	c.NoError(s.Save(speck))
	c.NoError(render.Render(&render.Options{Output: output, Node: "c1", Style: "biome", Size: 96}, []string{speck}, &stats))
	data, err = os.ReadFile(output)
	c.NoError(err)
	img, err := png.Decode(bytes.NewReader(data))
	c.NoError(err)
	c.NotEqual(img.At(48, 48), img.At(0, 0))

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

func TestStageTimes(t *testing.T) {
	// The world is generated on the way to its continent, and each reports that it is done with an empty stage.
	check.New(t).Equal(map[string]time.Duration{
		"plates":   2 * time.Second,
		"names":    2 * time.Second,
		"c1 names": 2 * time.Second,
	}, render.StageTimes([][2]string{
		{"", "plates"},
		{"", "names"},
		{"", "names"},
		{"", ""},
		{"c1", "names"},
		{"c1", ""},
	}))
}

func TestPlainMessage(t *testing.T) {
	for _, tc := range []struct {
		err  error
		name string
		want string
	}{
		{
			name: "causes",
			err:  errs.NewWithCause("outer", errs.NewWithCause("middle", errors.New("inner"))),
			want: "outer\n  middle\n  inner",
		},
		{
			name: "wrapped cause",
			err:  errs.NewWithCause("outer", errs.Wrap(errors.New("inner"))),
			want: "outer\n  inner",
		},
		{
			name: "cause that wraps another",
			err:  errs.NewWithCause("outer", fmt.Errorf("middle: %w", errs.NewWithCause("inner", errors.New("last")))),
			want: "outer\n  middle: inner\n  last",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check.New(t).Equal(tc.want, render.PlainMessage(tc.err))
		})
	}
}
