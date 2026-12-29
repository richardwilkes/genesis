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
	"context"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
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

// NodeDockable is a tab for one node of a world, other than the world itself. It belongs to the world's document, which
// closes it when it is itself closed. It generates the node's own map, and shows the world's until that is ready. For
// now only continents can be shown.
type NodeDockable struct {
	unison.Panel
	world     *WorldDockable
	path      spec.Path
	mapView   *MapView
	generator generator
	status    *generationPanel
	title     string
	center    sphere.Vec3 // The middle and radius of what the map view frames
	radius    float64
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
	d.status = newGenerationPanel(func() {
		d.cancelGeneration(i18n.Text("Generation was canceled"))
	}, func() { world.regenerateNode(d) }, d.mapView)
	d.generator = generator{
		post:     unison.InvokeTask,
		progress: d.status.showProgress,
		done:     d.generated,
	}
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
	installSaveHandlers(d.AsPanel(), d.World)
	d.regenerate()
	return d
}

func nodeFrames(continent *gen.Continent) *MapFrames {
	radius := continent.Radius * nodeFrameMargin
	return &MapFrames{
		Flat:  render.Frame(continent.Center, radius, 1024),
		Globe: render.Globe(continent.Center, radius, 1024),
	}
}

// update brings the tab up to date with the world's map as it is now: its title, the part of the map it frames, if
// the node has moved or changed size, and the map it shows, unless that is the node's own. Returns false if the
// world's map no longer has the node.
func (d *NodeDockable) update() bool {
	m := d.world.mapView.Map()
	continent := findContinent(m, d.path)
	if continent == nil {
		return false
	}
	d.title = continent.Name
	if shown := d.mapView.Map(); shown == nil || shown.Path != d.path {
		d.mapView.SetMap(m)
	}
	if continent.Center != d.center || continent.Radius != d.radius {
		d.center = continent.Center
		d.radius = continent.Radius
		d.mapView.SetFrames(nodeFrames(continent))
	}
	return true
}

// regenerate generates the node's map from the world's spec as it is now and shows the result once it is ready,
// abandoning any generation of it that is already running. Until then the tab goes on showing what it did.
func (d *NodeDockable) regenerate() {
	atlas := d.world.atlas
	path := d.path
	d.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
		return atlas.Node(ctx, path, progress)
	})
	d.status.showProgress("", 0)
}

// cancelGeneration abandons the generation of the node's map, if it is running, and shows why there is none.
func (d *NodeDockable) cancelGeneration(reason string) {
	if d.generator.current != nil {
		d.generator.cancel()
		d.status.showStopped(reason)
	}
}

func (d *NodeDockable) generated(m *gen.Map, err error) {
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the map", err), "node", string(d.path))
		d.status.showStopped(i18n.Text("The map could not be generated"))
		return
	}
	d.status.clear()
	d.mapView.SetMap(m)
	documentsChanged()
}

// Generating implements MapDockable.
func (d *NodeDockable) Generating() bool {
	return d.generator.current != nil || d.world.Generating()
}

// closing implements closeObserver.
func (d *NodeDockable) closing() {
	d.generator.cancel()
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
