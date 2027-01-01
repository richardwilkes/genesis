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

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// CurrentDataVersion is the version written into data files by this release. It is the same for every kind of file and
// is raised whenever a file format changes in a way older releases cannot read.
const CurrentDataVersion = 1

// Header holds the members every data file starts with: the kind of data the file holds and the data version it was
// written with.
type Header struct {
	FileType string `json:"file_type"`
	Version  int    `json:"version"`
}

// NewHeader returns the header to write for a file holding the given kind of data.
func NewHeader(fileType string) Header {
	return Header{FileType: fileType, Version: CurrentDataVersion}
}

// CheckHeader returns an error if the header describes data this release cannot load: data written by a newer release,
// data of another kind than expectedFileType, or data with no valid version. Data written by a newer release is
// reported as such whatever kind it claims, since that release may have renamed the kind.
func CheckHeader(h Header, expectedFileType string) error {
	if h.Version > CurrentDataVersion {
		return errs.New(i18n.Text("The data was written with a newer version of %[1]s and cannot be loaded. Please update %[1]s and try again.", xos.AppName))
	}
	if h.FileType != expectedFileType {
		return errs.New(i18n.Text("The file holds %q data, but %q data was expected.", h.FileType, expectedFileType))
	}
	if h.Version < 1 {
		return errs.New(i18n.Text("The file has no valid data version."))
	}
	return nil
}

// ReadHeader returns the header members found among the top-level members of the JSON object in data, wherever they
// appear in it. Nothing else is decoded: the other members are skipped, so a nested object's members are never taken
// for the header. A member of the wrong JSON type is ignored, leaving that part of the header at its zero value. Data
// that is not a JSON object is an error.
func ReadHeader(data []byte) (Header, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	tok, err := dec.ReadToken()
	if err != nil {
		return Header{}, errs.Wrap(err)
	}
	if tok.Kind() != '{' {
		return Header{}, errs.New(i18n.Text("the data is not a JSON object"))
	}
	var h Header
	var hasFileType, hasVersion bool
	for !hasFileType || !hasVersion {
		if tok, err = dec.ReadToken(); err != nil {
			return Header{}, errs.Wrap(err)
		}
		if tok.Kind() == '}' {
			break
		}
		switch name := tok.String(); {
		case name == "file_type" && dec.PeekKind() == '"':
			err = json.UnmarshalDecode(dec, &h.FileType)
			hasFileType = true
		case name == "version" && dec.PeekKind() == '0':
			err = json.UnmarshalDecode(dec, &h.Version)
			hasVersion = true
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return Header{}, errs.Wrap(err)
		}
	}
	return h, nil
}
