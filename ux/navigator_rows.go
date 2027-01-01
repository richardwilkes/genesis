// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"cmp"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/tid"
	"github.com/richardwilkes/toolbox/v3/xstrings"
	"github.com/richardwilkes/unison"
)

var _ unison.TableRowData[*navigatorRow] = &navigatorRow{}

const (
	navigatorNameColumn = iota
	navigatorIDColumn
	navigatorColumnCount
)

// navigatorRowKind is the kind of ID a navigatorRow has.
const navigatorRowKind = 'n'

// navigatorKey says which node of which open world a row of the navigator is for.
type navigatorKey struct {
	world *WorldDockable
	path  spec.Path
}

// navigatorRow is a row of the navigator.
type navigatorRow struct {
	navigatorKey
	id       tid.TID
	title    string
	tip      string
	parent   *navigatorRow
	children []*navigatorRow
	open     bool
}

// navigatorRows works out the rows of the navigator. A node that is still there after an update keeps its row, and so
// whether that is open and selected.
type navigatorRows struct {
	rows map[navigatorKey]*navigatorRow
}

// update returns the rows for the worlds, in order of their titles, each holding those for its continents, if it has
// been generated. A continent whose own map has been generated holds the rows for its regions, and each of those the
// rows for its settlements.
func (n *navigatorRows) update(worlds []*WorldDockable) []*navigatorRow {
	previous := n.rows
	n.rows = make(map[navigatorKey]*navigatorRow)
	row := func(world *WorldDockable, path spec.Path, title string, parent *navigatorRow) *navigatorRow {
		key := navigatorKey{world: world, path: path}
		r := previous[key]
		if r == nil {
			r = &navigatorRow{
				navigatorKey: key,
				id:           tid.MustNewTID(navigatorRowKind),
				// A continent has too many settlements to show them all before any have been asked for.
				open: path.Level() < level.Region,
			}
		}
		r.title = title
		r.parent = parent
		r.children = nil
		n.rows[key] = r
		return r
	}
	roots := make([]*navigatorRow, 0, len(worlds))
	for _, world := range worlds {
		root := row(world, spec.WorldPath, world.Name(), nil)
		root.tip = world.Tooltip()
		if m := world.mapView.Map(); m != nil {
			for i := range m.Continents {
				continent := &m.Continents[i]
				path := spec.WorldPath.Child(continent.ID)
				node := row(world, path, continent.Name, root)
				root.children = append(root.children, node)
				own := world.nodeMap(path)
				if own == nil {
					continue
				}
				for k := range own.Regions {
					region := &own.Regions[k]
					part := row(world, path.Child(region.ID), region.Name, node)
					node.children = append(node.children, part)
					for _, one := range world.settlements(part.path) {
						part.children = append(part.children, row(world, part.path.Child(one.id), one.title(), part))
					}
				}
			}
		}
		roots = append(roots, root)
	}
	slices.SortStableFunc(roots, func(a, b *navigatorRow) int {
		return cmp.Or(xstrings.NaturalCmp(a.title, b.title, true), cmp.Compare(a.tip, b.tip))
	})
	return roots
}

// CloneForTarget implements unison.TableRowData. Rows cannot be dragged, so it is never called.
func (r *navigatorRow) CloneForTarget(_ unison.Paneler, _ *navigatorRow) *navigatorRow {
	return r
}

// ID implements unison.TableRowData.
func (r *navigatorRow) ID() tid.TID {
	return r.id
}

// Parent implements unison.TableRowData.
func (r *navigatorRow) Parent() *navigatorRow {
	return r.parent
}

// SetParent implements unison.TableRowData.
func (r *navigatorRow) SetParent(_ *navigatorRow) {
}

// CanHaveChildren implements unison.TableRowData.
func (r *navigatorRow) CanHaveChildren() bool {
	return r.path == spec.WorldPath || len(r.children) != 0
}

// Children implements unison.TableRowData.
func (r *navigatorRow) Children() []*navigatorRow {
	return r.children
}

// SetChildren implements unison.TableRowData.
func (r *navigatorRow) SetChildren(_ []*navigatorRow) {
}

// CellDataForSort implements unison.TableRowData.
func (r *navigatorRow) CellDataForSort(col int) string {
	if col == navigatorIDColumn {
		return r.path.ID()
	}
	return r.title
}

// ColumnCell implements unison.TableRowData.
func (r *navigatorRow) ColumnCell(_, col int, foreground, _ unison.Ink, _, _, _ bool) unison.Paneler {
	label := unison.NewLabel()
	label.OnBackgroundInk = foreground
	label.SetTitle(r.CellDataForSort(col))
	if col == navigatorNameColumn && r.path == spec.WorldPath {
		size := label.Font.Baseline()
		label.Drawable = &unison.DrawableSVG{
			SVG:  unison.DocumentSVG,
			Size: geom.NewSize(size, size).Ceil(),
		}
		if r.tip != "" {
			label.Tooltip = unison.NewTooltipWithText(r.tip)
		}
	}
	return label
}

// IsOpen implements unison.TableRowData.
func (r *navigatorRow) IsOpen() bool {
	return r.open && r.CanHaveChildren()
}

// SetOpen implements unison.TableRowData.
func (r *navigatorRow) SetOpen(open bool) {
	r.open = open
}
