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
	"errors"
	"io"
	"unsafe"
)

// errTooLong is returned for a saved mesh that says it holds more than it may.
var errTooLong = errors.New("the saved mesh is longer than it may be")

// Save writes the mesh to w as LoadMesh reads it. What is written is the mesh as it is held in memory, so it is only
// of use to the program that wrote it, on the machine it was written on.
func (m *Mesh) Save(w io.Writer) error {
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

// LoadMesh reads a mesh that Save wrote from r, which must not take more than the given number of bytes.
func LoadMesh(r io.Reader, most int64) (*Mesh, error) {
	in := loader{r: r, left: most}
	m := &Mesh{
		IDs:    loadSlice[uint64](&in),
		Pos:    loadSlice[Vec3](&in),
		Edge:   loadSlice[[2]int32](&in),
		Tris:   loadSlice[[3]int32](&in),
		Area:   loadSlice[float64](&in),
		Source: loadSlice[int32](&in),
	}
	if levels := loadSlice[int64](&in); len(levels) == 2 {
		m.Level, m.baseLevel = int(levels[0]), int(levels[1])
	} else if in.err == nil {
		in.err = io.ErrUnexpectedEOF
	}
	m.ends = loadSlice[int32](&in)
	m.neighbors = loadSlice[[6]int32](&in)
	m.degree = loadSlice[uint8](&in)
	m.complete = loadSlice[bool](&in)
	if in.err != nil {
		return nil, in.err
	}
	return m, nil
}

// saver writes to w until an error, which it keeps.
type saver struct {
	w   io.Writer
	err error
}

// loader reads from r until an error, which it keeps, or until it would have read more than the bytes that are left.
type loader struct {
	r    io.Reader
	err  error
	left int64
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

func loadSlice[T any](in *loader) []T {
	var header [8]byte
	if in.err != nil {
		return nil
	}
	if _, in.err = io.ReadFull(in.r, header[:]); in.err != nil {
		return nil
	}
	in.left -= int64(len(header))
	count := binary.LittleEndian.Uint64(header[:])
	if count == 0 {
		return nil
	}
	count--
	var one T
	if size := uint64(unsafe.Sizeof(one)); in.left < 0 || count > uint64(in.left)/size {
		in.err = errTooLong
		return nil
	}
	s := make([]T, count)
	if count != 0 {
		held := raw(s)
		if _, in.err = io.ReadFull(in.r, held); in.err != nil {
			return nil
		}
		in.left -= int64(len(held))
	}
	return s
}
