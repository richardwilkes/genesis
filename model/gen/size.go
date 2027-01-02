// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import "reflect"

// continentCellBytes and regionCellBytes are roughly how many bytes of memory the map of a continent and that of a
// region take for each of their cells. A region's is without its seasons.
const (
	continentCellBytes = 216
	regionCellBytes    = 148
)

// ChildSizes returns roughly how many bytes of memory the map of each node that the map divides into takes once it
// has been generated: the continents of the map of a world, or the regions of that of a continent, in their order
// there. It goes by how many of the map's cells each node has with its halo and the rim around that, of which its
// map has only a part, so it errs on the side of too many.
func (m *Map) ChildSizes() []int64 {
	var own [][]int32
	levels := m.Params.ContinentMeshLevel
	cellBytes := int64(continentCellBytes)
	if len(m.Continents) != 0 {
		own = make([][]int32, len(m.Continents))
		for i := range m.Continents {
			own[i] = m.Continents[i].Cells
		}
	} else {
		levels = m.Params.RegionMeshLevel
		cellBytes = regionCellBytes
		own = make([][]int32, len(m.Regions))
		for i := range m.Regions {
			own[i] = m.Regions[i].Cells
		}
	}
	levels -= m.Mesh.Level
	// reached holds one more than the index of the last node whose cells and halo have a cell.
	reached := make([]int32, len(m.Mesh.Pos))
	sizes := make([]int64, len(own))
	for i, cells := range own {
		mark := int32(i + 1)
		count := 0
		frontier := make([]int32, 0, len(cells))
		for _, cell := range cells {
			if reached[cell] != mark {
				reached[cell] = mark
				frontier = append(frontier, cell)
				count++
			}
		}
		for range patchHalo + 1 {
			var next []int32
			for _, cell := range frontier {
				for _, neighbor := range m.Mesh.Neighbors(cell) {
					if reached[neighbor] != mark {
						reached[neighbor] = mark
						next = append(next, neighbor)
						count++
					}
				}
			}
			frontier = next
		}
		// Each level has four times the cells of the one before.
		sizes[i] = int64(count) << (2 * levels) * cellBytes
	}
	return sizes
}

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
