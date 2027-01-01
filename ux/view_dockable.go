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
	"slices"

	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
)

var (
	_ closeObserver    = &ViewDockable{}
	_ MapDockable      = &ViewDockable{}
	_ unison.TabCloser = &ViewDockable{}
)

// ViewDockable is another view of a world, in a tab of its own. It belongs to the world's document, whose spec and
// maps it shows, and closes along with that. It is not put back when the workspace is restored.
type ViewDockable struct {
	unison.Panel
	worldView
}

// newViewDockable returns another view of a world, which starts out showing what from does.
func newViewDockable(world *WorldDockable, from *MapView) *ViewDockable {
	d := &ViewDockable{}
	d.Self = d
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.make(world, d, from)
	d.AddChild(newMapToolbar(d.mapView))
	d.AddChild(d.mapView)
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
	installSaveHandlers(d.AsPanel(), func() *WorldDockable { return world })
	if m := world.mapView.Map(); m != nil {
		d.mapView.SetMap(m)
	}
	if world.told != nil {
		world.told(d.status)
	}
	return d
}

// World implements MapDockable.
func (d *ViewDockable) World() *WorldDockable {
	return d.world
}

// MapView implements MapDockable.
func (d *ViewDockable) MapView() *MapView {
	return d.mapView
}

// Generating implements MapDockable.
func (d *ViewDockable) Generating() bool {
	return d.world.Generating()
}

// closing implements closeObserver.
func (d *ViewDockable) closing() {
	d.closed = true
	d.world.views = slices.DeleteFunc(d.world.views, func(one *ViewDockable) bool { return one == d })
}

// TitleIcon implements unison.Dockable.
func (d *ViewDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return d.world.TitleIcon(suggestedSize)
}

// Title implements unison.Dockable.
func (d *ViewDockable) Title() string {
	return d.title()
}

// Tooltip implements unison.Dockable.
func (d *ViewDockable) Tooltip() string {
	return d.world.Tooltip()
}

// Modified implements unison.Dockable. It is the world that is modified or not.
func (d *ViewDockable) Modified() bool {
	return d.world.Modified()
}

// MayAttemptClose implements unison.TabCloser.
func (d *ViewDockable) MayAttemptClose() bool {
	return true
}

// AttemptClose implements unison.TabCloser. Nothing is lost with a view, so there is nothing to ask.
func (d *ViewDockable) AttemptClose() bool {
	closeDockable(d)
	return true
}
