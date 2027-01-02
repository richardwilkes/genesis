// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

import (
	"encoding/binary"
	"io"
	"unsafe"
)

// WriteAll writes all that the mesh holds to w, as it is held in memory, which is what a digest of a mesh is taken of.
func (m *Mesh) WriteAll(w io.Writer) error {
	out := saver{w: w}
	saveSlice(&out, m.IDs)
	saveSlice(&out, m.Pos)
	saveSlice(&out, m.Edge)
	saveSlice(&out, m.Tris)
	saveSlice(&out, m.Area)
	saveSlice(&out, m.Source)
	saveSlice(&out, []int64{int64(m.Level), int64(m.baseLevel)})
	saveSlice(&out, m.ends)
	saveSlice(&out, m.neighbors)
	saveSlice(&out, m.degree)
	saveSlice(&out, m.complete)
	return out.err
}

// saver writes to w until an error, which it keeps.
type saver struct {
	w   io.Writer
	err error
}

// saveSlice writes one more than the length of the slice, or 0 if it is nil, and then what it holds.
func saveSlice[T any](out *saver, s []T) {
	if out.err != nil {
		return
	}
	var header [8]byte
	if s != nil {
		binary.LittleEndian.PutUint64(header[:], uint64(len(s))+1)
	}
	if _, out.err = out.w.Write(header[:]); out.err == nil && len(s) != 0 {
		_, out.err = out.w.Write(raw(s))
	}
}

// raw returns the bytes that hold what is in a slice.
func raw[T any](s []T) []byte {
	var one T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*int(unsafe.Sizeof(one)))
}
