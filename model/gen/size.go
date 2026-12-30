// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import "reflect"

// measure returns roughly how many bytes of memory the maps take between them, counting once what they share. The
// maps of the nodes that hold them are left out.
func measure(all []*Map) int64 {
	seen := make(map[uintptr]bool)
	for _, m := range all {
		if m.Parent != nil {
			seen[reflect.ValueOf(m.Parent).Pointer()] = true
		}
	}
	var total uintptr
	for _, m := range all {
		total += reached(reflect.ValueOf(m), seen)
	}
	return int64(total)
}

// reached returns how many bytes of memory v refers to, not counting v itself or anything that has been seen.
func reached(v reflect.Value, seen map[uintptr]bool) uintptr {
	var total uintptr
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() && !seen[v.Pointer()] {
			seen[v.Pointer()] = true
			total = v.Type().Elem().Size() + reached(v.Elem(), seen)
		}
	case reflect.Slice:
		if v.Cap() != 0 && !seen[v.Pointer()] {
			seen[v.Pointer()] = true
			total = uintptr(v.Cap()) * v.Type().Elem().Size()
			if refers(v.Type().Elem()) {
				for i := range v.Len() {
					total += reached(v.Index(i), seen)
				}
			}
		}
	case reflect.String:
		total = uintptr(v.Len())
	case reflect.Array:
		if refers(v.Type().Elem()) {
			for i := range v.Len() {
				total += reached(v.Index(i), seen)
			}
		}
	case reflect.Struct:
		for _, field := range v.Fields() {
			total += reached(field, seen)
		}
	default:
	}
	return total
}

// refers returns whether a value of the type may refer to memory beyond its own.
func refers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.String, reflect.Map, reflect.Interface, reflect.Chan, reflect.Func,
		reflect.UnsafePointer:
		return true
	case reflect.Array:
		return refers(t.Elem())
	case reflect.Struct:
		for field := range t.Fields() {
			if refers(field.Type) {
				return true
			}
		}
	default:
	}
	return false
}
