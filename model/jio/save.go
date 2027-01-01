// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package jio

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"os"
	"path/filepath"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// SaveToFile writes the data as JSON to the given path. Parent directories will be created automatically, if needed.
func SaveToFile(path string, data any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return errs.Wrap(err)
	}
	if err := xos.WriteSafeFile(path, func(w io.Writer) error { return Save(w, data) }); err != nil {
		return errs.NewWithCause(path, err)
	}
	return nil
}

// Save writes the data to w as tab-indented, deterministic JSON followed by a newline.
func Save(w io.Writer, data any) error {
	if err := json.MarshalWrite(w, data, jsontext.WithIndent("\t"), json.Deterministic(true)); err != nil {
		return errs.Wrap(err)
	}
	_, err := w.Write([]byte{'\n'})
	return errs.Wrap(err)
}

// Marshal returns the data in the form Save writes it.
func Marshal(data any) ([]byte, error) {
	var buffer bytes.Buffer
	if err := Save(&buffer, data); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
