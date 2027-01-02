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
	"maps"
	"slices"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/unison"
)

// This file gives the tests in package ux_test access to what only they have a use for.

// Table returns the table that holds the rows.
func (n *Navigator) Table() *unison.Table[*navigatorRow] {
	return n.table
}

// Drawn returns true if the panel shows a picture of its map as it is now, rather than an earlier one.
func (v *MapView) Drawn() bool {
	return v.picture != nil && v.pictured == v.shown() && v.revealing == nil && v.highlight == v.wantedHighlight
}

// Compass returns the panel that shows which way north lies, which is hidden when the map view has none.
func (v *MapView) Compass() *unison.Panel {
	return v.compass.AsPanel()
}

// CompassNorth returns which way the compass has north lie.
func (v *MapView) CompassNorth() render.North {
	return v.compass.north
}

// LegendShown returns what the legend said when the panel was last drawn, or nothing if it had none.
func (v *MapView) LegendShown() string {
	return v.legendShown
}

// Path returns the path of the node the row is for.
func (r *navigatorRow) Path() spec.Path {
	return r.path
}

// Beside returns the maps that the view shows beside its own.
func (v *MapView) Beside() []*gen.Map {
	if v.wanted.scene == nil {
		return nil
	}
	return v.wanted.scene.Maps()[1:]
}

// Overviews returns the overviews that the view draws its maps by.
func (v *MapView) Overviews() []*gen.Overview {
	if v.wanted.scene == nil {
		return nil
	}
	return v.wanted.scene.Overviews()
}

// Drawing returns true while a picture is being drawn.
func (v *MapView) Drawing() bool {
	return v.drawing
}

// PicturedOverviews returns how many overviews the picture that the view shows was drawn by. ok is false if that
// picture is not of the maps that the view has now.
func (v *MapView) PicturedOverviews() (count int, ok bool) {
	if v.picture == nil || v.pictured.scene == nil {
		return 0, false
	}
	return len(v.pictured.scene.Overviews()), true
}

// Highlight returns what the view is to draw attention to, or nil.
func (v *MapView) Highlight() *render.Highlight {
	return v.wantedHighlight
}

// OverviewCalls returns the regions whose overviews the view of the world's tab called for when the tab was last found
// to be in front.
func (d *WorldDockable) OverviewCalls() []spec.Path {
	return d.wants
}

// Cutting returns true while the world is having an overview cut.
func (d *WorldDockable) Cutting() bool {
	return len(d.cuts) != 0
}

// Cuts returns the regions whose overviews the world is having cut, in the order of their paths.
func (d *WorldDockable) Cuts() []spec.Path {
	return slices.Sorted(maps.Keys(d.cuts))
}

// GeneratingNodes returns the nodes whose maps the world is generating for a view, in the order of their paths.
func (d *WorldDockable) GeneratingNodes() []spec.Path {
	var all []spec.Path
	for path, node := range d.nodes {
		if node.generator.current != nil {
			all = append(all, path)
		}
	}
	slices.Sort(all)
	return all
}

// AtOnce is how many maps the open worlds generate at once between them.
var AtOnce = &atOnce

// Need returns how much memory the map of one of the world's nodes is taken to need, in bytes.
func (d *WorldDockable) Need(path spec.Path) int64 {
	return d.need(path)
}

// CoarseMaps returns the regions that the world has a coarse map of, in the order of their paths.
func (d *WorldDockable) CoarseMaps() []spec.Path {
	return slices.Sorted(maps.Keys(d.coarse))
}

// CoarseAtHand reports whether the world can have the coarse map of a region at a mesh level without generating the
// region's map.
func (d *WorldDockable) CoarseAtHand(path spec.Path, meshLevel int) bool {
	return d.atlas.CoarseAtHand(path, meshLevel)
}

// CloseMapCache has nothing more kept of the maps that are generated, deletes those that were, and returns once
// nothing is being written where they were kept. It is for a test that keeps them in a directory of its own to call
// once its session has ended, since what the session was generating goes on after it, and may write what it makes
// even if it was abandoned.
func CloseMapCache() {
	if mapCache == nil {
		return
	}
	mapCache.SetLimit(0)
	// What was cut from a map and had begun to be written by then is written on the goroutine that cut it, which the
	// cache does not wait for.
	generating.Wait()
	mapCache.Wait()
}

// StopCutting abandons what the world is having cut.
func (d *WorldDockable) StopCutting() {
	d.stopCutting()
}

// NodeMap returns the map that the world keeps for one of its nodes, or nil if it keeps none.
func (d *WorldDockable) NodeMap(path spec.Path) *gen.Map {
	return d.nodeMap(path)
}

// Wants returns true if the world keeps the map of one of its nodes generated, whether or not there is one yet.
func (d *WorldDockable) Wants(path spec.Path) bool {
	return d.nodes[path] != nil
}

// Calls returns the nodes whose maps the view called for when its tab was last found to be in front.
func (v *worldView) Calls() []spec.Path {
	return v.calls
}

// Pending returns true while the world is generating the map of one of its nodes, or has one that is to be generated
// again.
func (d *WorldDockable) Pending() bool {
	for _, node := range d.nodes {
		if node.stale || node.generator.current != nil {
			return true
		}
	}
	return false
}

// HeldSize returns how much memory the world takes the maps of its nodes to hold between them, in bytes.
func (d *WorldDockable) HeldSize() int64 {
	var total int64
	for _, node := range d.nodes {
		total += node.size
	}
	return total
}

// RegionLimit is the most memory that the maps of the nodes of the open worlds may take between them, in bytes.
var RegionLimit = &regionLimit

// LimitRegions has the maps that are kept brought within RegionLimit, and returns true if any was let go.
var LimitRegions = limitRegions

// NodeSize returns how much memory the world takes the map of one of its nodes to hold, in bytes.
func (d *WorldDockable) NodeSize(path spec.Path) int64 {
	if node := d.nodes[path]; node != nil {
		return node.size
	}
	return 0
}

// SettingsWindow returns the settings window, or nil if it is not open.
func SettingsWindow() *unison.Window {
	return settingsWnd
}

// SelectNode selects the row for a node of a world, if there is one.
func (n *Navigator) SelectNode(world *WorldDockable, path spec.Path) {
	n.selectNode(world, path)
}

// HoldPictures has the pictures that map views ask for from here on wait to be drawn until the function it returns is
// called. Both it and that function may only be called on the UI thread.
func HoldPictures() (release func()) {
	gate := make(chan struct{})
	draw := drawPicture
	drawPicture = func(p *picturing) (*unison.Image, error) {
		<-gate
		return draw(p)
	}
	return func() {
		drawPicture = draw
		close(gate)
	}
}

// GoesByOwnName reports whether an executable has the name of the application's command.
var GoesByOwnName = goesByOwnName

// DesktopEntry returns the entry that starts the application from the menus of a Linux desktop.
var DesktopEntry = desktopEntry

// MimeInfo returns the types of the application's files as a Linux desktop is told of them.
var MimeInfo = mimeInfo

// UpdateLinuxDesktop writes what a Linux desktop goes by below a directory, and runs the programs that keep its
// caches through run.
var UpdateLinuxDesktop = updateLinuxDesktop

// UpdateWindowsDesktop tells Windows, through set, what opens the application's files, and writes their icon into a
// directory.
var UpdateWindowsDesktop = updateWindowsDesktop
