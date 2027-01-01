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
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/richardwilkes/genesis/early"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/xyaml"
	"github.com/richardwilkes/unison/cmd/upack/packager"
)

func TestMain(m *testing.M) {
	early.Configure()
	os.Exit(m.Run())
}

// smallWorld returns the map of a world of the least mesh level.
func smallWorld(t *testing.T) *gen.Map {
	t.Helper()
	s := spec.New("icon", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	world, err := gen.NewAtlas(s).Node(t.Context(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return world
}

// TestWriteIcons checks that the icons written are the ones that the packaging configuration names and the two that
// the application holds, each a square picture of the size it is to be.
func TestWriteIcons(t *testing.T) {
	c := check.New(t)
	cfg := buildConfig()
	dir := t.TempDir()
	c.NoError(writeIcons(dir, cfg, smallWorld(t)))
	want := map[string]int{cfg.AppIcon: iconSize, windowIconPath: smallIconSize, fileIconPath: smallIconSize}
	for _, one := range cfg.FileInfo {
		c.NotEqual("", one.Icon, "%s has no icon", one.Name)
		want[one.Icon] = iconSize
	}
	c.Equal(3+len(cfg.FileInfo), len(want), "two of the icons are written to one file")
	var got []string
	c.NoError(fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			got = append(got, name)
		}
		return err
	}))
	slices.Sort(got)
	names := make([]string, 0, len(want))
	for name, size := range want {
		names = append(names, name)
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		c.NoError(err, name)
		pic, err := png.DecodeConfig(bytes.NewReader(data))
		c.NoError(err, name)
		c.Equal(image.Pt(size, size), image.Pt(pic.Width, pic.Height), name)
	}
	slices.Sort(names)
	c.Equal(names, got)
}

// TestAppIcon checks that the app icon is a globe on a black field whose corners are cut away, and that it is still
// that when it is made smaller.
func TestAppIcon(t *testing.T) {
	c := check.New(t)
	const size = 128
	icon := appIcon(smallWorld(t), sphere.FromLatLon(iconLatitude, iconLongitude), size)
	for _, img := range []*image.NRGBA{icon, shrunk(icon, 4)} {
		side := img.Rect.Dx()
		c.Equal(side, img.Rect.Dy())
		last := side - 1
		for _, corner := range []image.Point{{}, {X: last}, {Y: last}, {X: last, Y: last}} {
			c.Equal(color.NRGBA{}, img.NRGBAAt(corner.X, corner.Y), "%d: corner %v", side, corner)
		}
		// The field is black but for a little of the air's light, which reaches the middle of a side least.
		for at, most := range map[image.Point]uint8{
			{X: side / 2}:               2,
			{Y: side / 2}:               2,
			{X: last, Y: side / 2}:      2,
			{X: side / 2, Y: last}:      2,
			{X: side / 16, Y: side / 2}: 32,
		} {
			field := img.NRGBAAt(at.X, at.Y)
			c.Equal(uint8(255), field.A, "%d: the field at %v", side, at)
			c.True(field.R <= most && field.G <= most && field.B <= most, "%d: the field at %v is %v", side, at, field)
		}
		// The globe is lit from one side, so its middle is neither dark nor as bright as the air is.
		middle := img.NRGBAAt(side/2, side/2)
		c.Equal(uint8(255), middle.A, "%d: the middle", side)
		c.True(int(middle.R)+int(middle.G)+int(middle.B) > 96 && max(middle.R, middle.G, middle.B) < 224,
			"%d: the middle is %v, where the globe is", side, middle)
	}
	c.Equal(size/4, shrunk(icon, 4).Rect.Dx())
}

// TestDocIcon checks that a document icon is the page with the globe on it: clear where the page is, the page's own
// color away from the globe, and something else in the middle.
func TestDocIcon(t *testing.T) {
	c := check.New(t)
	const size = 64
	paper := color.NRGBA{R: 200, G: 180, B: 140, A: 255}
	page := image.NewNRGBA(image.Rect(10, 20, 10+size, 20+size))
	for y := 4; y < size-4; y++ {
		for x := 8; x < size-8; x++ {
			page.SetNRGBA(10+x, 20+y, paper)
		}
	}
	icon := docIcon(page, smallWorld(t), sphere.FromLatLon(iconLatitude, iconLongitude))
	c.Equal(image.Rect(0, 0, size, size), icon.Rect)
	c.Equal(color.NRGBA{}, icon.NRGBAAt(2, 2), "off the page")
	c.Equal(color.NRGBA{}, icon.NRGBAAt(size/2, 1), "above the page")
	c.Equal(paper, icon.NRGBAAt(10, 6), "a corner of the page")
	c.Equal(paper, icon.NRGBAAt(size-10, size-6), "the far corner of the page")
	middle := icon.NRGBAAt(size/2, size/2)
	c.Equal(uint8(255), middle.A)
	c.NotEqual(paper, middle, "the middle of the page, where the globe is")
	c.True(int(middle.R)+int(middle.G)+int(middle.B) > 96, "the middle of the page is %v, where the globe is", middle)
}

// TestPackagingFileIsCurrent checks that packaging.yml, which tells the system what the application is and which files
// are its own, says what the application now does. The years of the copyright are left out, since they move on with
// the calendar.
func TestPackagingFileIsCurrent(t *testing.T) {
	c := check.New(t)
	var onDisk packager.Config
	c.NoError(xyaml.Load(filepath.Join("..", "..", configPath), &onDisk))
	want := buildConfig()
	want.CopyrightYears = onDisk.CopyrightYears
	c.Equal(want, &onDisk, "run ./build.sh -p")
}
