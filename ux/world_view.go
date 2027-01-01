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
	"maps"
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

// FinerMaps is true if a view of a world shows the maps of the continents and the regions that it calls for, and false
// if it shows the map of the world alone. It is a variable so that a test can keep those maps from being generated.
// Change it on the UI thread.
var FinerMaps = true

// worldView is a view of a world, which a tab shows: the world's own, or another that NewView opened. It has a place, a
// zoom and a look of its own. It shows the map of the world and, drawn in place of that where they reach, the maps that
// the world's document has of the continents and the regions that the view calls for, if limitRegions has room for
// them. A continent's map is drawn by the overviews of its regions, which are cut one at a time once those maps are
// there. The row under the map says while any of them is on its way.
type worldView struct {
	world   *WorldDockable
	tab     unison.Dockable
	mapView *MapView
	status  *generationPanel
	// calls holds the nodes whose maps the view called for when its tab was last found to be in front, the one to ask
	// for first first, and keeps those whose maps it was then to keep, which the ones it called for are among.
	calls []spec.Path
	keeps map[spec.Path]bool
	// wants holds the regions whose overviews the view called for when its tab was last found to be in front, the one
	// to cut first first.
	wants []spec.Path
	// held is the smallest node that had all of the land that the view showed when its tab was last found to be in
	// front, which the tab's title names.
	held   spec.Path
	closed bool // True once the tab is being closed
}

// make gives the view its map view and the row that goes under it, for the tab to add along with a toolbar. The view
// starts out showing what from does, as that does, or all of the world as a new map view does if from is nil.
func (v *worldView) make(world *WorldDockable, tab unison.Dockable, from *MapView) {
	v.world = world
	v.tab = tab
	frames := &MapFrames{
		Flat: render.Flat(0, 0, 2048/(2*math.Pi), 2048, 1024),
		// The globe faces where the equator crosses longitude 0, which is in the middle of the flat map.
		Globe: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 1024),
		Cells: world.finestCells(),
	}
	if from == nil {
		global := settings.Global()
		v.mapView = NewMapView(frames, global.MapGlobe, global.MapStyle, render.NewOverlays(global.MapOverlays...))
		v.mapView.SetLegend(global.MapLegend)
	} else {
		v.mapView = NewMapView(frames, from.Globe(), from.Style(), from.Overlays())
		v.mapView.SetLegend(from.Legend())
		v.mapView.showAs(from)
	}
	v.mapView.OpenCallback = func(path spec.Path) { world.openIn(v.mapView, path) }
	v.mapView.menuCallback = world.placeMenu
	// The view may now call for other maps.
	v.mapView.ViewCallback = func() {
		if limitRegions() {
			documentsChanged()
		}
	}
	v.status = newGenerationPanel(world.cancel, world.Regenerate, v.mapView)
}

// look works out which maps and which overviews the view calls for, and which of the maps that the world has it is to
// keep. Until the map of the world is up to date it calls for none and keeps what it kept.
func (v *worldView) look() {
	v.calls = nil
	v.wants = nil
	if !FinerMaps {
		v.keeps = nil
		return
	}
	world := v.mapView.Map()
	if !v.world.current || world == nil {
		return
	}
	var continents []*gen.Map
	for _, path := range slices.Sorted(maps.Keys(v.world.nodes)) {
		if node := v.world.nodes[path]; path.Level() == level.Continent && node.m != nil {
			continents = append(continents, node.m)
		}
	}
	view := v.mapView.View()
	view.Density = v.mapView.port.density
	v.calls = render.Calls(&view, world, continents)
	v.keeps = make(map[spec.Path]bool)
	for _, path := range render.Keeps(&view, world, continents) {
		v.keeps[path] = true
	}
	v.wants = render.OverviewCalls(&view, world, continents)
}

// ask has the world generate one more map, once its own is up to date. That is the first of those that look last gave
// the view which the world has from before the spec was last changed, failing that the first such map that the view is
// to keep, and failing that the first that look gave which has yet to be asked for, if room reports that there is room
// for what the map is taken to need. One that takes the place of another needs no room. Only one such map is generated
// at a time in a world, and the one that is wanted first is not passed over for one that there is room for.
func (v *worldView) ask(room func(need int64) bool) {
	d := v.world
	if !d.current || d.generatingNode() {
		return
	}
	for _, paths := range [][]spec.Path{v.calls, slices.Sorted(maps.Keys(v.keeps))} {
		for _, path := range paths {
			if node := d.nodes[path]; node != nil && node.stale {
				d.generateNode(path)
				return
			}
		}
	}
	for _, path := range v.calls {
		if d.nodes[path] != nil {
			continue
		}
		need := d.need(path)
		if need == 0 {
			continue
		}
		if room(need) {
			d.wantNode(path)
		}
		return
	}
}

// askCut has the world cut the first of the overviews that look last gave the view that it has yet to cut, if it is
// generating the map of no node. An overview is cut from the map of its region, which is generated for as long as that
// takes unless the world keeps it, so room must report that there is room for what that map is taken to need. The one
// that is wanted first is not passed over for one that there is room for.
func (v *worldView) askCut(room func(need int64) bool) {
	d := v.world
	if d.generatingNode() {
		return
	}
	for _, path := range v.wants {
		if d.hasOverview(path) || d.uncut[path] {
			continue
		}
		// An overview is of the map of its continent, so it waits for one that is on its way.
		if continent := d.nodes[path.Parent()]; continent == nil || continent.generator.current != nil {
			continue
		}
		if d.nodes[path] == nil {
			need := d.need(path)
			if need == 0 {
				continue
			}
			if !room(need) {
				return
			}
		}
		d.cut(path)
		return
	}
}

// show has the view show, along with the map of the world, the maps that the world has of the nodes that look last
// had it keep, drawn by the overviews that the world has. They are given in the order of their paths, so that the view
// is not drawn again just because it has moved.
func (v *worldView) show() {
	var finer []*gen.Map
	for _, path := range slices.Sorted(maps.Keys(v.keeps)) {
		if m := v.world.nodeMap(path); m != nil {
			finer = append(finer, m)
		}
	}
	v.mapView.SetBeside(finer, v.world.heldOverviews())
}

// progress returns how much there is of the maps that look last gave the view, from 0 to 1, counting one that has yet
// to be asked for, or to be generated again, as not begun and leaving out one that could not be generated. ok is false
// if none of them is on its way.
func (v *worldView) progress() (fraction float64, ok bool) {
	count := 0
	queued := false
	for _, path := range v.calls {
		switch node := v.world.nodes[path]; {
		case node == nil || node.stale:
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
	if !ok && (!queued || !v.world.generatingNode()) {
		return 0, false
	}
	return fraction / float64(count), true
}

// left returns how many of the overviews that look last gave the view the world has yet to cut.
func (v *worldView) left() int {
	left := 0
	for _, path := range v.wants {
		if !v.world.hasOverview(path) && !v.world.uncut[path] {
			left++
		}
	}
	return left
}

// showProgress has the row under the view's map say that maps which the view calls for are on their way, while any is,
// failing that how many of the overviews that it calls for are left to cut, while one is being cut, and nothing
// otherwise. It leaves the row alone while that has the map of the world to tell of.
func (v *worldView) showProgress() {
	if !v.world.current {
		return
	}
	if fraction, ok := v.progress(); ok {
		v.status.showFiner(fraction)
	} else if left := v.left(); left != 0 && v.world.cutter.current != nil {
		v.status.showOverviews(left, len(v.wants))
	} else {
		v.status.clear()
	}
}

// retitle has the title of the view's tab name the smallest node that has all of the land that the view shows.
func (v *worldView) retitle() {
	if held := v.mapView.Holder(); held != v.held {
		v.held = held
		UpdateTitleForDockable(v.tab)
	}
}

// title returns what the view's tab is called: by the world and, unless the view shows the land of more than one
// continent or of none, by the smallest node that has all of the land that the view shows.
func (v *worldView) title() string {
	if place, ok := v.world.place(v.held); ok && v.held != spec.WorldPath {
		return i18n.Text("%s: %s", v.world.Name(), place.name)
	}
	return v.world.Name()
}
