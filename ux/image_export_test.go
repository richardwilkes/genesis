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
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestWritePNG verifies that an exported image holds what the view shows, in the style and with the overlays it is
// drawn with, and that failing to write it is reported.
func TestWritePNG(t *testing.T) {
	c := check.New(t)
	s := spec.New("export", gen.Version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	m, err := gen.NewAtlas(s).Node(t.Context(), spec.WorldPath, nil)
	c.NoError(err)
	view := render.Fit(render.Equirectangular{}, 200, 100)
	view.Scale *= 1.5
	view.X = 0.4
	view.Width = 150
	p := picturing{scene: render.NewScene(m), view: view, look: style.Elevation}

	filePath := filepath.Join(t.TempDir(), "map.png")
	export := func() *image.RGBA {
		c.NoError(writePNG(filePath, &p))
		f, openErr := os.Open(filePath)
		c.NoError(openErr)
		defer func() { c.NoError(f.Close()) }()
		img, decodeErr := png.Decode(f)
		c.NoError(decodeErr)
		rgba := image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)
		return rgba
	}
	base := render.Raster(render.NewScene(m), style.Elevation, &view)
	got := export()
	c.Equal(base.Bounds(), got.Bounds())
	c.True(bytes.Equal(base.Pix, got.Pix), "the image differs from the map in the style and view asked for")

	p.overlays = render.NewOverlays(overlay.Graticule)
	c.False(bytes.Equal(base.Pix, export().Pix), "the overlay is missing")

	c.HasError(writePNG(filepath.Join(filePath, "map.png"), &p))
}
