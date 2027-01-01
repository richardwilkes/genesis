// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestSaveAndLoadMesh checks that a mesh that is saved is loaded as it was, and that one that is cut short, or that
// is longer than it may be, is refused.
func TestSaveAndLoadMesh(t *testing.T) {
	c := check.New(t)
	whole := sphere.NewIcosphere(2)
	for _, mesh := range []*sphere.Mesh{whole, whole.Refine([]int32{0, 57, 58}, 1, 2)} {
		var saved bytes.Buffer
		c.NoError(mesh.Save(&saved))
		data := saved.Bytes()
		loaded, err := sphere.LoadMesh(bytes.NewReader(data), int64(len(data)))
		c.NoError(err)
		c.True(reflect.DeepEqual(mesh, loaded))
		_, err = sphere.LoadMesh(bytes.NewReader(data[:len(data)-1]), int64(len(data)))
		c.HasError(err)
		_, err = sphere.LoadMesh(bytes.NewReader(data), int64(len(data))-1)
		c.HasError(err)
	}
}
