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
	"io"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xfilepath"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/unison"
)

const (
	pngExtension = ".png"
	// pngCompression is the zlib level the PNG files are compressed at.
	pngCompression = 6
)

// exportSource returns the active document if it has a map to export, or nil.
func exportSource() MapDockable {
	if d, ok := ActiveDocument().(MapDockable); ok && d.MapView().Map() != nil {
		return d
	}
	return nil
}

// exportImage asks for a file and writes what the active document shows of its map to it.
func exportImage() {
	d := exportSource()
	if d == nil {
		return
	}
	shown := d.MapView().shown() // What was there when asked for, in case the map is replaced while the dialog is up
	filePath, ok := chooseFileToSave("", xfilepath.SanitizeName(d.Title())+pngExtension, pngExtension,
		settings.ImagesLastDirKey)
	if !ok {
		return
	}
	if err := writePNG(filePath, &shown); err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to export\n%s", filePath), err)
	}
}

// writePNG draws the picture and writes it to a PNG file.
func writePNG(filePath string, p *picturing) error {
	img, err := p.draw()
	if err != nil {
		return err
	}
	data, err := img.ToPNG(pngCompression)
	if err != nil {
		return err
	}
	if err = xos.WriteSafeFile(filePath, func(w io.Writer) error {
		_, writeErr := w.Write(data)
		return writeErr
	}); err != nil {
		return errs.NewWithCause(filePath, err)
	}
	return nil
}
