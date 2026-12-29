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
	"github.com/richardwilkes/genesis/model/enums/level"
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
	_ closeObserver    = &NodeDockable{}
	_ unison.TabCloser = &NodeDockable{}
)

// nodeFrameMargin is how much wider than a node the part of the map framed for it is.
const nodeFrameMargin = 1.08

// nodePlace is what the map of the node that holds a node says of it: its name, and the point of the unit sphere at
// its middle and the angle from there to its edge, in radians.
type nodePlace struct {
	name   string
	center sphere.Vec3
	radius float64
}

// NodeDockable is a tab for a continent of a world or a region of one. It belongs to the world's document, which
// generates the map it shows and closes it when it is itself closed. A continent's tab shows the continent's map, and
// the world's until that is ready. A region's tab shows the region's map, and its continent's until that is ready.
type NodeDockable struct {
	unison.Panel
	world   *WorldDockable
	path    spec.Path
	mapView *MapView
	status  *generationPanel
	place   nodePlace // What the map view frames
}

// newNodeDockable creates a NodeDockable, or returns nil if the maps the world has generated have no such node.
func newNodeDockable(world *WorldDockable, path spec.Path) *NodeDockable {
	place, ok := world.place(path)
	if !ok || path.Level() > level.Region {
		return nil
	}
	d := &NodeDockable{
		world:   world,
		path:    path,
		mapView: NewMapView(nodeFrames(&place), world.mapView.Globe(), world.mapView.Style(), world.mapView.Overlays()),
		place:   place,
	}
	d.Self = d
	d.mapView.OpenCallback = world.OpenNode
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.AddChild(newMapToolbar(d.mapView))
	d.AddChild(d.mapView)
	d.status = newGenerationPanel(func() {
		world.cancelNode(path, i18n.Text("Generation was canceled"))
	}, func() { world.regenerateNode(path) }, d.mapView)
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
	installSaveHandlers(d.AsPanel(), d.World)
	world.wantNode(continentPath(path))
	world.wantNode(path)
	d.update()
	world.showNodeStatus(d)
	return d
}

func nodeFrames(place *nodePlace) *MapFrames {
	radius := place.radius * nodeFrameMargin
	return &MapFrames{
		Flat:  render.Frame(place.center, radius, 1024),
		Globe: render.Globe(place.center, radius, 1024),
	}
}

// continentPath returns the path of the continent that the node at path is, or is part of.
func continentPath(path spec.Path) spec.Path {
	for path.Level() > level.Continent {
		path = path.Parent()
	}
	return path
}

// update brings the tab up to date with the maps the world has generated: its title, the part of the map it frames,
// if the node has moved or changed size, and the map it shows, which until there is one of its own is that of the
// node that holds it. Returns false if those maps no longer have the node.
func (d *NodeDockable) update() bool {
	place, ok := d.world.place(d.path)
	if !ok {
		return false
	}
	if place.center != d.place.center || place.radius != d.place.radius {
		d.mapView.SetFrames(nodeFrames(&place))
	}
	d.place = place
	m := d.world.mapView.Map()
	for _, path := range []spec.Path{continentPath(d.path), d.path} {
		if own := d.world.nodeMap(path); own != nil {
			m = own
		}
	}
	if m != d.mapView.Map() {
		d.mapView.SetMap(m)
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

// Generating implements MapDockable.
func (d *NodeDockable) Generating() bool {
	return d.world.Generating() || d.world.nodeGenerating(continentPath(d.path)) || d.world.nodeGenerating(d.path)
}

// closing implements closeObserver. The map of a region is too large to keep once nothing shows it.
func (d *NodeDockable) closing() {
	if d.path.Level() == level.Region {
		d.world.dropNode(d.path)
	}
}

// TitleIcon implements unison.Dockable.
func (d *NodeDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return d.world.TitleIcon(suggestedSize)
}

// Title implements unison.Dockable.
func (d *NodeDockable) Title() string {
	return d.place.name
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

// findRegion returns the region of a continent's map with the given ID, or nil if there is none.
func findRegion(m *gen.Map, id string) *gen.Region {
	for i := range m.Regions {
		if m.Regions[i].ID == id {
			return &m.Regions[i]
		}
	}
	return nil
}

// findCity returns the city of a region of a continent's map with the given ID, or nil if there is none.
func findCity(m *gen.Map, region *gen.Region, id string) *gen.City {
	for _, at := range region.Cities {
		if m.Cities[at].ID == id {
			return &m.Cities[at]
		}
	}
	return nil
}
