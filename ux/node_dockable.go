// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

var (
	_ MapDockable      = &NodeDockable{}
	_ unison.TabCloser = &NodeDockable{}
)

// nodeFrameMargin is how much wider than a node the part of the map framed for it is.
const nodeFrameMargin = 1.08

// NodeDockable is a tab for one node of a world, other than the world itself. It belongs to the world's document, which
// closes it when it is itself closed. For now only continents can be shown, using the world's map.
type NodeDockable struct {
	unison.Panel
	world   *WorldDockable
	path    spec.Path
	mapView *MapView
	title   string
	center  sphere.Vec3 // The middle and radius of what the map view frames
	radius  float64
}

// newNodeDockable creates a NodeDockable, or returns nil if the world's map has no such node.
func newNodeDockable(world *WorldDockable, path spec.Path) *NodeDockable {
	continent := findContinent(world.mapView.Map(), path)
	if continent == nil {
		return nil
	}
	d := &NodeDockable{
		world: world,
		path:  path,
		mapView: NewMapView(nodeFrames(continent), world.mapView.Globe(), world.mapView.Style(),
			world.mapView.Overlays()),
		center: continent.Center,
		radius: continent.Radius,
	}
	d.Self = d
	d.update()
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.AddChild(newMapToolbar(d.mapView))
	d.AddChild(d.mapView)
	d.AddChild(newReadoutRow(d.mapView, unison.NewPanel(), world.status.height()))
	installSaveHandlers(d.AsPanel(), d.World)
	return d
}

func nodeFrames(continent *gen.Continent) *MapFrames {
	radius := continent.Radius * nodeFrameMargin
	return &MapFrames{
		Flat:  render.Frame(continent.Center, radius, 1024),
		Globe: render.Globe(continent.Center, radius, 1024),
	}
}

// update shows the world's map as it is now, framed afresh if the node has moved or changed size. Returns false if the
// map no longer has the node.
func (d *NodeDockable) update() bool {
	m := d.world.mapView.Map()
	continent := findContinent(m, d.path)
	if continent == nil {
		return false
	}
	d.title = continent.Name
	d.mapView.SetMap(m)
	if continent.Center != d.center || continent.Radius != d.radius {
		d.center = continent.Center
		d.radius = continent.Radius
		d.mapView.SetFrames(nodeFrames(continent))
	}
	return true
}

// World implements MapDockable.
func (d *NodeDockable) World() *WorldDockable {
	return d.world
}

// NodePath implements MapDockable.
func (d *NodeDockable) NodePath() spec.Path {
	return d.path
}

// MapView implements MapDockable.
func (d *NodeDockable) MapView() *MapView {
	return d.mapView
}

// TitleIcon implements unison.Dockable.
func (d *NodeDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return d.world.TitleIcon(suggestedSize)
}

// Title implements unison.Dockable.
func (d *NodeDockable) Title() string {
	return d.title
}

// Tooltip implements unison.Dockable.
func (d *NodeDockable) Tooltip() string {
	return i18n.Text("%s %s of %s", d.path.Level().String(), d.path.ID(), d.world.Title())
}

// Modified implements unison.Dockable. Changes to the node are changes to its world.
func (d *NodeDockable) Modified() bool {
	return false
}

// MayAttemptClose implements unison.TabCloser.
func (d *NodeDockable) MayAttemptClose() bool {
	return true
}

// AttemptClose implements unison.TabCloser.
func (d *NodeDockable) AttemptClose() bool {
	Workspace.Inspector.commit()
	closeDockable(d)
	return true
}
