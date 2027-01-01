// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package jio_test

import (
	"path/filepath"
	"testing"

	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

type sample struct {
	jio.Header
	Name string `json:"name"`
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    string
		want    string
		wantErr bool
	}{
		{name: "current", data: `{"file_type": "sample", "version": 1, "name": "a"}`, want: "a"},
		{name: "header last", data: `{"name": "a", "version": 1, "file_type": "sample"}`, want: "a"},
		{name: "newer version", data: `{"file_type": "sample", "version": 2, "name": "a"}`, wantErr: true},
		{name: "wrong file type", data: `{"file_type": "other", "version": 1, "name": "a"}`, wantErr: true},
		{name: "no file type", data: `{"version": 1, "name": "a"}`, wantErr: true},
		{name: "no version", data: `{"file_type": "sample", "name": "a"}`, wantErr: true},
		{name: "nested header", data: `{"x": {"file_type": "sample", "version": 1}, "name": "a"}`, wantErr: true},
		{name: "not an object", data: `[1, 2]`, wantErr: true},
		{name: "bad member", data: `{"file_type": "sample", "version": 1, "name": 3}`, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			var got sample
			err := jio.Load([]byte(tc.data), "sample", &got)
			if tc.wantErr {
				c.HasError(err)
				return
			}
			c.NoError(err)
			c.Equal(tc.want, got.Name)
		})
	}

	// The reason data that is not an object is refused can be translated.
	const mark = "translated "
	i18n.SetLocalizer(func(text string) string { return mark + text })
	defer i18n.SetLocalizer(nil)
	_, err := jio.ReadHeader([]byte(`[]`))
	c := check.New(t)
	c.HasError(err)
	c.HasPrefix(err.Error(), mark)
}

func TestSaveToFileThenLoadFromFile(t *testing.T) {
	c := check.New(t)
	path := filepath.Join(t.TempDir(), "sub", "sample.json")
	saved := sample{Header: jio.NewHeader("sample"), Name: "a"}
	c.NoError(jio.SaveToFile(path, &saved))
	var loaded sample
	c.NoError(jio.LoadFromFile(nil, path, "sample", &loaded))
	c.Equal(saved, loaded)
	data, err := jio.Marshal(&saved)
	c.NoError(err)
	c.Equal("{\n\t\"file_type\": \"sample\",\n\t\"version\": 1,\n\t\"name\": \"a\"\n}\n", string(data))
}
