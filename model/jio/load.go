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
	"encoding/json/v2"
	"io"
	"io/fs"
	"os"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xio"
)

// InvalidFileData returns a message indicating that the file contains invalid data.
func InvalidFileData() string {
	return i18n.Text("Invalid file data.")
}

// LoadFromFile reads the JSON file at path, checks its header with CheckHeader before anything else is decoded, then
// decodes it into result with any 'opts' applied. 'fileSystem' may be nil, in which case os.Open() is used instead. A
// failure to read or decode the file is reported as InvalidFileData(), while a header that CheckHeader refuses is
// reported with its own message.
func LoadFromFile(fileSystem fs.FS, path, expectedFileType string, result any, opts ...json.Options) error {
	data, err := readFile(fileSystem, path)
	if err != nil {
		return errs.NewWithCause(InvalidFileData(), err)
	}
	return Load(data, expectedFileType, result, opts...)
}

// Load is LoadFromFile for data already in memory.
func Load(data []byte, expectedFileType string, result any, opts ...json.Options) error {
	h, err := ReadHeader(data)
	if err != nil {
		return errs.NewWithCause(InvalidFileData(), err)
	}
	if err = CheckHeader(h, expectedFileType); err != nil {
		return err
	}
	if err = json.Unmarshal(data, result, opts...); err != nil {
		return errs.NewWithCause(InvalidFileData(), err)
	}
	return nil
}

// readFile returns the content of the file at path from fileSystem, or from the local disk when 'fileSystem' is nil,
// less any byte order mark.
func readFile(fileSystem fs.FS, path string) ([]byte, error) {
	var f fs.File
	var err error
	if fileSystem == nil {
		f, err = os.Open(path)
	} else {
		f, err = fileSystem.Open(path)
	}
	if err != nil {
		return nil, errs.NewWithCause(path, err)
	}
	defer xio.CloseIgnoringErrors(f)
	var r io.Reader
	if r, err = xio.NewBOMStripper(f); err != nil {
		return nil, err
	}
	var buf []byte
	if buf, err = io.ReadAll(r); err != nil {
		return nil, errs.NewWithCause(path, err)
	}
	return buf, nil
}
