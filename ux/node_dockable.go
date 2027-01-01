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
	"cmp"
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/settings"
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

// neighborWidth is the least width, in points, that a tab's view must show a node beside its own at for that node's
// map to be shown. A map that small adds nothing that the map above it does not show. It is a variable so that a test
// can change it.
var neighborWidth = 48.0

// nodePlace is what the map of the node that holds a node says of it: its name, and the point of the unit sphere at
// the middle of its land, islands and all, and the angle from there to the farthest of that, in radians.
type nodePlace struct {
	name   string
	center sphere.Vec3
	radius float64
}

// NodeDockable is a tab for a continent of a world or a region of one. It belongs to the world's document, which
// generates the map it shows and closes it when it is itself closed. A continent's tab shows the continent's map, and
// the world's until that is ready. A region's tab shows the region's map, and its continent's until that is ready.
// Beside its own map it shows those of the other continents, or of the other regions of its continent, that are in
// view, if its view is set to and limitRegions has room for them, and its status says while any of them is on its way.
type NodeDockable struct {
	unison.Panel
	world   *WorldDockable
	path    spec.Path
	mapView *MapView
	status  *generationPanel
	// beside holds the nodes whose maps the tab's view had room to show beside its own when the tab was last found
	// to be in front, the nearest to the middle of the view first.
	beside []spec.Path
	place  nodePlace // What the map view frames
	closed bool      // True once the tab is being closed
}

// newNodeDockable creates a NodeDockable, or returns nil if the maps the world has generated have no such node.
func newNodeDockable(world *WorldDockable, path spec.Path) *NodeDockable {
	place, ok := world.place(path)
	if !ok || path.Level() > level.Region {
		return nil
	}
	look := world.mapView
	d := &NodeDockable{
		world:   world,
		path:    path,
		mapView: NewMapView(world.nodeFrames(path, &place), look.Globe(), look.Style(), look.Overlays()),
		place:   place,
	}
	d.Self = d
	d.mapView.OpenCallback = world.OpenNode
	d.mapView.menuCallback = world.placeMenu
	d.mapView.neighbors = settings.Global().MapNeighbors
	// Other maps may have come into view, or gone out of it.
	d.mapView.ViewCallback = func() {
		if limitRegions() {
			documentsChanged()
		}
	}
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.AddChild(newMapToolbar(d.mapView, true))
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

// nodeFrames returns the frames for the tab of one of the world's continents or regions, given what the maps say of
// it. The finest cells that such a tab has to show are those of its node's own map.
func (d *WorldDockable) nodeFrames(path spec.Path, place *nodePlace) *MapFrames {
	radius := place.radius * nodeFrameMargin
	params := d.spec.Params()
	finest := params.ContinentMeshLevel
	if path.Level() == level.Region {
		finest = params.RegionMeshLevel
	}
	return &MapFrames{
		Flat:  render.Frame(place.center, radius, 1024),
		Globe: render.Globe(place.center, radius, 1024),
		Cells: sphere.Spacing(finest),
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
	if frames := d.world.nodeFrames(d.path, &place); place.center != d.place.center || place.radius != d.place.radius {
		d.mapView.SetFrames(frames)
	} else {
		d.mapView.SetCells(frames.Cells)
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
	d.showNeighbors()
	return true
}

// inView returns the nodes whose maps the tab's view has room to show beside its own, the nearest to the middle of
// the view first: the other continents, or the other regions of the tab's continent, whose mainland or one of whose
// islands the view shows at neighborWidth or more. There are none unless the view is set to show them and has the map
// of the tab's own node.
func (d *NodeDockable) inView() []spec.Path {
	own := d.mapView.Map()
	if !d.mapView.Neighbors() || own == nil || own.Path != d.path || own.Parent == nil {
		return nil
	}
	view := d.mapView.View()
	middle, ok := view.Projection.Inverse(view.X, view.Y)
	if !ok {
		return nil
	}
	type sibling struct {
		path  spec.Path
		apart float64
	}
	var found []sibling
	least := neighborWidth * d.mapView.port.density / 2
	look := func(id string, center sphere.Vec3, radius float64, islands []sphere.Cap) {
		if id == d.path.ID() {
			return
		}
		apart := math.Inf(1)
		part := func(center sphere.Vec3, radius float64) {
			if radius*view.Scale >= least && view.Shows(center, radius) {
				apart = min(apart, middle.AngleTo(center)-radius)
			}
		}
		part(center, radius)
		for i := range islands {
			part(islands[i].Center, islands[i].Radius)
		}
		if !math.IsInf(apart, 1) {
			found = append(found, sibling{path: d.path.Parent().Child(id), apart: apart})
		}
	}
	for i := range own.Parent.Continents {
		one := &own.Parent.Continents[i]
		look(one.ID, one.Center, one.Radius, one.Islands)
	}
	for i := range own.Parent.Regions {
		one := &own.Parent.Regions[i]
		look(one.ID, one.Center, one.Radius, one.Islands)
	}
	slices.SortStableFunc(found, func(a, b sibling) int { return cmp.Compare(a.apart, b.apart) })
	paths := make([]spec.Path, len(found))
	for i := range found {
		paths[i] = found[i].path
	}
	return paths
}

// showNeighbors has the tab's view show the maps that the world has of the nodes that inView last gave it. They are
// given in the order of their paths, so that the view is not drawn again just because it has moved.
func (d *NodeDockable) showNeighbors() {
	var maps []*gen.Map
	for _, path := range slices.Sorted(slices.Values(d.beside)) {
		if m := d.world.nodeMap(path); m != nil {
			maps = append(maps, m)
		}
	}
	d.mapView.SetBeside(maps, d.world.heldOverviews())
}

// askNeighbor has the world generate the map of the first of the nodes that inView last gave the tab that it has yet
// to be asked for, if there is room for one more given how much memory the maps counted against regionLimit take
// between them, and returns what they are then taken to take. One more is taken to need what the map of the tab's
// own node does. Only one map that is to be shown beside another is generated at a time in a world.
func (d *NodeDockable) askNeighbor(total int64) int64 {
	if len(d.beside) == 0 || d.world.generatingBeside() {
		return total
	}
	room := d.world.atlas.Size(d.path)
	for _, path := range d.beside {
		if d.world.nodes[path] != nil {
			continue
		}
		if total+room > regionLimit {
			break
		}
		d.world.wantBeside(path)
		return total + room
	}
	return total
}

// neighborProgress returns how much there is of the maps of the nodes that inView last gave the tab, from 0 to 1,
// counting what is done of one that is being generated and leaving out one whose generation was stopped. ok is false
// if none of them is on its way. One is while it is being generated, and one that has yet to be asked for is while
// the world is generating another map to be shown beside one, which is what it waits for.
func (d *NodeDockable) neighborProgress() (fraction float64, ok bool) {
	count := 0
	queued := false
	for _, path := range d.beside {
		switch node := d.world.nodes[path]; {
		case node == nil:
			queued = true
		case node.generator.current != nil:
			fraction += node.fraction
			ok = true
		case node.m != nil:
			fraction++
		default:
			continue
		}
		count++
	}
	if !ok && (!queued || !d.world.generatingBeside()) {
		return 0, false
	}
	return fraction / float64(count), true
}

// showNeighborProgress has the tab's status show that maps to be shown beside the tab's own are on their way, while
// any is, and nothing otherwise. It leaves the status alone while that has the tab's own map to tell of.
func (d *NodeDockable) showNeighborProgress() {
	if node := d.world.nodes[d.path]; node != nil && (node.generator.current != nil || node.stopped != "") {
		return
	}
	if fraction, ok := d.neighborProgress(); ok {
		d.status.showNeighbors(fraction)
	} else {
		d.status.clear()
	}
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
	d.closed = true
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
