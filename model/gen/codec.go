// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"reflect"
	"unsafe"

	"github.com/richardwilkes/genesis/model/naming"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// A map is kept in a file as what its stages were told of the spec, then its fields in order, less the map of the node
// that holds it. A slice of values that refer to nothing is kept as the bytes that hold it in memory, which is what
// makes a map of hundreds of megabytes quick to write and to read, and is why a file is only of use to the program
// that wrote it. Where a map shares a layer or a mesh with the map of the tier before it, the file only says so. Of
// a mesh of the map's own it says no more than that there is one, which is made again from the parent's map when the
// file is read: that takes no longer than reading it would, and the mesh would be half of the file.

var (
	mapType      = reflect.TypeFor[*Map]()
	meshType     = reflect.TypeFor[*sphere.Mesh]()
	languageType = reflect.TypeFor[*naming.Language]()

	errDamaged = errors.New("the file is not a map as it was written")
)

// mapWriter writes a map to out until an error, which it keeps.
type mapWriter struct {
	out io.Writer
	err error
	// sum takes in all that is written, if it is not nil.
	sum *partSum
	// exact has all that a map holds written, and nothing else, so that what is written is the same for any two maps
	// that hold the same and for no others: its mesh, which a file leaves out, and a value a field at a time wherever
	// the bytes that hold it in memory include some that are no part of it.
	exact bool
}

// write writes bytes that stay as they are until the checksum has been taken.
func (w *mapWriter) write(p []byte) {
	if w.err == nil {
		if w.sum != nil {
			w.sum.add(p)
		}
		_, w.err = w.out.Write(p)
	}
}

func (w *mapWriter) number(n uint64) {
	var held [8]byte
	binary.LittleEndian.PutUint64(held[:], n)
	w.write(held[:])
}

func (w *mapWriter) text(s string) {
	w.number(uint64(len(s)))
	w.write([]byte(s))
}

func (w *mapWriter) told(list []told) {
	w.number(uint64(len(list)))
	for i := range list {
		w.number(uint64(list[i].asked))
		w.text(string(list[i].path))
		w.text(list[i].answer)
	}
}

// fields writes the fields of a map, given the map of the tier before it, which is nil if there is none.
func (w *mapWriter) fields(m, base *Map) {
	v := reflect.ValueOf(m).Elem()
	var from reflect.Value
	if base != nil {
		from = reflect.ValueOf(base).Elem()
	}
	for i := range v.NumField() {
		if field := v.Field(i); field.Type() != mapType {
			var was reflect.Value
			if base != nil {
				was = from.Field(i)
			}
			w.shared(field, was)
		}
	}
}

// overview writes what an overview holds, less its path and the map of its continent.
func (w *mapWriter) overview(o *Overview) {
	w.value(reflect.ValueOf(o.Cities))
	w.value(reflect.ValueOf(o.Rivers))
	w.value(reflect.ValueOf(o.Highways))
	w.value(reflect.ValueOf(o.Biomes))
}

// seasons writes the seasons of a map.
func (w *mapWriter) seasons(s *Seasons) {
	w.value(reflect.ValueOf(s.Temperature))
	w.value(reflect.ValueOf(s.Precipitation))
}

// land writes what landOf gives of a map.
func (w *mapWriter) land(m *Map) {
	w.value(reflect.ValueOf(m.Elevation))
	w.value(reflect.ValueOf(m.MeanTemperature))
	w.value(reflect.ValueOf(m.AnnualPrecipitation))
	w.value(reflect.ValueOf(m.Biome))
	w.value(reflect.ValueOf(m.Lake))
	w.value(reflect.ValueOf(m.Lakes))
}

// shared writes a field of a map, or only that it is what the map of the tier before has, if that is so of a slice
// or a mesh.
func (w *mapWriter) shared(v, was reflect.Value) {
	switch {
	case v.Kind() == reflect.Array && v.Type().Elem().Kind() == reflect.Slice:
		for i := range v.Len() {
			var one reflect.Value
			if was.IsValid() {
				one = was.Index(i)
			}
			w.shared(v.Index(i), one)
		}
	case v.Kind() == reflect.Slice || v.Type() == meshType:
		if was.IsValid() && v.Pointer() == was.Pointer() && (v.Kind() != reflect.Slice || v.Len() == was.Len()) {
			w.number(0)
		} else {
			w.number(1)
			w.value(v)
		}
	default:
		w.value(v)
	}
}

func (w *mapWriter) value(v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			w.number(1)
		} else {
			w.number(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.number(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		w.number(v.Uint())
	case reflect.Float32, reflect.Float64:
		w.number(math.Float64bits(v.Float()))
	case reflect.String:
		w.text(v.String())
	case reflect.Slice:
		// One more than the length, so that 0 is left for a slice that is nil.
		switch elem := v.Type().Elem(); {
		case v.IsNil():
			w.number(0)
		case refers(elem) || w.exact && padded(elem):
			w.number(uint64(v.Len()) + 1)
			for i := range v.Len() {
				w.value(v.Index(i))
			}
		default:
			w.number(uint64(v.Len()) + 1)
			if v.Len() != 0 {
				w.write(unsafe.Slice((*byte)(v.UnsafePointer()), v.Len()*int(elem.Size())))
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			w.value(v.Index(i))
		}
	case reflect.Struct:
		for _, field := range v.Fields() {
			w.value(field)
		}
	case reflect.Pointer:
		switch {
		case v.IsNil():
			w.number(0)
		case v.Type() == meshType:
			w.number(1)
			if mesh, ok := reflect.TypeAssert[*sphere.Mesh](v); ok && w.exact && w.err == nil {
				w.err = mesh.WriteAll(w.out)
			}
		case v.Type() == languageType:
			// A language is the one that its seed gives.
			w.number(1)
			if language, ok := reflect.TypeAssert[*naming.Language](v); ok {
				w.number(uint64(language.Seed()))
			}
		default:
			w.err = errors.New("a map cannot be kept that refers to a " + v.Type().Elem().String())
		}
	default:
		w.err = errors.New("a map cannot be kept that holds a " + v.Type().String())
	}
}

// padded returns whether the bytes that hold a value of the type in memory include some that are no part of it, which
// is so of a struct whose fields do not fill it.
func padded(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Array:
		return padded(t.Elem())
	case reflect.Struct:
		var end uintptr
		for field := range t.Fields() {
			if field.Offset != end || padded(field.Type) {
				return true
			}
			end += field.Type.Size()
		}
		return end != t.Size()
	default:
		return false
	}
}

// mapReader reads a map from in until an error, which it keeps. It does not read past the bytes that are left.
type mapReader struct {
	in  io.Reader
	err error
	// sum takes in all that is read.
	sum *partSum
	// m is the map whose fields are being read, and mesh gives the mesh that is being made again for it, if it has
	// one of its own.
	m    *Map
	mesh chan *sphere.Mesh
	left int64
}

// read fills p, which is to stay as it is read until the checksum has been taken.
func (r *mapReader) read(p []byte) {
	if r.err == nil && !r.has(uint64(len(p)), 1) {
		r.err = errDamaged
	}
	if r.err == nil {
		var n int
		n, r.err = io.ReadFull(r.in, p)
		r.left -= int64(n)
		r.sum.add(p[:n])
	}
}

// has returns whether as many values of the given size as the count are left to read.
func (r *mapReader) has(count uint64, size uintptr) bool {
	return r.left >= 0 && count <= uint64(r.left)/uint64(size)
}

func (r *mapReader) number() uint64 {
	var held [8]byte
	r.read(held[:])
	if r.err != nil {
		return 0
	}
	return binary.LittleEndian.Uint64(held[:])
}

func (r *mapReader) text() string {
	n := r.number()
	if r.err == nil && !r.has(n, 1) {
		r.err = errDamaged
	}
	if r.err != nil {
		return ""
	}
	held := make([]byte, n)
	r.read(held)
	return string(held)
}

func (r *mapReader) told() []told {
	// Each takes three numbers at the least.
	n := r.number()
	if r.err == nil && !r.has(n, 24) {
		r.err = errDamaged
	}
	if r.err != nil {
		return nil
	}
	list := make([]told, n)
	for i := range list {
		list[i].asked = question(r.number())
		list[i].path = spec.Path(r.text())
		list[i].answer = r.text()
	}
	return list
}

// fields reads the fields of a map into m, given the map of the tier before it, which is nil if there is none. A mesh
// of the map's own is made again from the map of the node that holds it, which m must already have, while the fields
// that follow it are read. It gives up once ctx is done.
func (r *mapReader) fields(ctx context.Context, m, base *Map) {
	r.m = m
	v := reflect.ValueOf(m).Elem()
	var from reflect.Value
	if base != nil {
		from = reflect.ValueOf(base).Elem()
	}
	for i := range v.NumField() {
		if r.err == nil {
			r.err = ctx.Err()
		}
		if field := v.Field(i); field.Type() != mapType {
			var was reflect.Value
			if base != nil {
				was = from.Field(i)
			}
			r.shared(field, was)
		}
	}
	if r.mesh != nil {
		// A mesh of other cells than the layers are of is not the one that the map was kept with.
		if m.Mesh = <-r.mesh; r.err == nil && (m.Mesh == nil || len(m.Elevation) != len(m.Mesh.Pos)) {
			r.err = errDamaged
		}
	}
}

// overview reads what an overview holds, less its path and the map of its continent.
func (r *mapReader) overview(o *Overview) {
	r.value(reflect.ValueOf(&o.Cities).Elem())
	r.value(reflect.ValueOf(&o.Rivers).Elem())
	r.value(reflect.ValueOf(&o.Highways).Elem())
	r.value(reflect.ValueOf(&o.Biomes).Elem())
}

// seasons reads the seasons of a map into s.
func (r *mapReader) seasons(s *Seasons) {
	r.value(reflect.ValueOf(&s.Temperature).Elem())
	r.value(reflect.ValueOf(&s.Precipitation).Elem())
}

// land reads what landOf gave of a map into m.
func (r *mapReader) land(m *Map) {
	r.value(reflect.ValueOf(&m.Elevation).Elem())
	r.value(reflect.ValueOf(&m.MeanTemperature).Elem())
	r.value(reflect.ValueOf(&m.AnnualPrecipitation).Elem())
	r.value(reflect.ValueOf(&m.Biome).Elem())
	r.value(reflect.ValueOf(&m.Lake).Elem())
	r.value(reflect.ValueOf(&m.Lakes).Elem())
}

func (r *mapReader) shared(v, was reflect.Value) {
	switch {
	case v.Kind() == reflect.Array && v.Type().Elem().Kind() == reflect.Slice:
		for i := range v.Len() {
			var one reflect.Value
			if was.IsValid() {
				one = was.Index(i)
			}
			r.shared(v.Index(i), one)
		}
	case v.Kind() == reflect.Slice || v.Type() == meshType:
		switch own := r.number(); {
		case r.err != nil:
		case own == 1:
			r.value(v)
		case own == 0 && was.IsValid():
			v.Set(was)
		default:
			r.err = errDamaged
		}
	default:
		r.value(v)
	}
}

func (r *mapReader) value(v reflect.Value) {
	if r.err == nil && !v.CanSet() {
		r.err = errors.New("a map cannot be read that holds a " + v.Type().String() + " out of reach")
	}
	if r.err != nil {
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(r.number() != 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(r.number()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(r.number())
	case reflect.Float32, reflect.Float64:
		v.SetFloat(math.Float64frombits(r.number()))
	case reflect.String:
		v.SetString(r.text())
	case reflect.Slice:
		n := r.number()
		if n == 0 || r.err != nil {
			v.SetZero()
			return
		}
		n--
		// A value that refers to nothing is kept as it is held in memory, and any other takes a number at the least.
		elem := v.Type().Elem()
		least := max(elem.Size(), 1)
		if refers(elem) {
			least = 8
		}
		if !r.has(n, least) {
			r.err = errDamaged
			return
		}
		s := reflect.MakeSlice(v.Type(), int(n), int(n))
		switch {
		case refers(elem):
			for i := range s.Len() {
				r.value(s.Index(i))
			}
		case n != 0:
			r.read(unsafe.Slice((*byte)(s.UnsafePointer()), s.Len()*int(elem.Size())))
		}
		v.Set(s)
	case reflect.Array:
		for i := range v.Len() {
			r.value(v.Index(i))
		}
	case reflect.Struct:
		for _, field := range v.Fields() {
			r.value(field)
		}
	case reflect.Pointer:
		switch {
		case r.number() == 0 || r.err != nil:
			v.SetZero()
		case v.Type() == meshType && r.m != nil && r.mesh == nil:
			// The fields that a mesh is made from come before it.
			parent, path, params := r.m.Parent, r.m.Path, r.m.Params
			r.mesh = make(chan *sphere.Mesh, 1)
			go func() { r.mesh <- remade(parent, path, &params) }()
		case v.Type() == languageType:
			v.Set(reflect.ValueOf(naming.New(seed.Seed(r.number()))))
		default:
			r.err = errDamaged
		}
	default:
		r.err = errDamaged
	}
}
