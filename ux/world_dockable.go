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
	"bytes"
	"context"
	"math"
	"path/filepath"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/jio"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xfilepath"
	"github.com/richardwilkes/toolbox/v3/xmath"
	"github.com/richardwilkes/toolbox/v3/xstrings"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

var (
	_ FileBackedDockable = &WorldDockable{}
	_ KeyedDockable      = &WorldDockable{}
	_ closeObserver      = &WorldDockable{}
	_ MapDockable        = &WorldDockable{}
)

// WorldDockable is the document for a world. It owns the world's spec. Its tab shows the map of the world and, drawn in
// place of that where they reach, the maps of the continents and the regions that its view calls for, if limitRegions
// has room for them. A continent's map is drawn by the overviews of its regions, which are cut one at a time once
// those maps are there. The row under the map says while any of them is on its way.
type WorldDockable struct {
	unison.Panel
	spec      *spec.Spec
	editor    specEditor // What changes the spec
	mapView   *MapView
	generator generator[*gen.Map]
	atlas     *gen.Atlas // Holds the maps of the world as the spec describes it now
	// nodes holds the continents and regions whose maps are wanted, which are brought up to date whenever the spec
	// changes. A continent's is wanted from when it is first opened. A region's is wanted while its tab is open, other
	// than for as long as limitRegions has it let go. Either is also wanted while limitRegions has it shown beside
	// the map of another, or in the world's own tab.
	nodes map[spec.Path]*nodeMap
	// calls holds the nodes whose maps the view of the world's tab called for when the tab was last found to be in
	// front, the one to ask for first first, and keeps those whose maps it was then to keep, which the ones it called
	// for are among.
	calls []spec.Path
	keeps map[spec.Path]bool
	// overviews holds the overviews that the world has of its regions, by which its tabs draw the maps of their
	// continents, and wants the regions whose overviews the view of the world's tab called for when the tab was last
	// found to be in front, the one to cut first first.
	overviews map[spec.Path]*gen.Overview
	wants     []spec.Path
	// cutter cuts the overview of the region at cutting, and uncut holds the regions whose overviews could not be cut
	// from the world as the spec describes it now.
	cutter  generator[*gen.Overview]
	cutting spec.Path
	uncut   map[spec.Path]bool
	// below is how much memory the maps of the world's continents are taken to need.
	below     sized
	highlight highlighting // What the world's maps draw attention to
	status    *generationPanel
	notice    *unison.Panel // Shown while the file was saved by another version of the generator, until dismissed
	path      string        // Empty until the world has been saved
	current   bool          // True once the map shown is of the world as the spec describes it now
	closed    bool          // True once the tab is being closed
	// savedData is the spec as it was when created, loaded or last saved, in the form it is saved in.
	savedData []byte
}

// NewWorldDockable creates a WorldDockable for a new world with a random seed.
func NewWorldDockable() *WorldDockable {
	return newWorldDockable(spec.New(seed.RandomText(), gen.Version), "")
}

// NewWorldDockableFromFile creates a WorldDockable for the world in the file.
func NewWorldDockableFromFile(filePath string) (*WorldDockable, error) {
	s, err := spec.Load(nil, filePath)
	if err != nil {
		return nil, err
	}
	return newWorldDockable(s, filePath), nil
}

func newWorldDockable(s *spec.Spec, filePath string) *WorldDockable {
	d := &WorldDockable{
		spec:      s,
		path:      filePath,
		overviews: make(map[spec.Path]*gen.Overview),
		uncut:     make(map[spec.Path]bool),
	}
	d.Self = d
	d.editor = specEditor{
		spec: s,
		undo: unison.NewUndoManager(maxUndoEdits, func(err error) { errs.Log(err) }),
		changed: func() {
			UpdateTitleForDockable(d)
			d.Regenerate()
			documentsChanged()
		},
	}
	d.savedData = d.data()
	d.SetLayout(&unison.FlexLayout{Columns: 1})
	d.addContent()
	installSaveHandlers(d.AsPanel(), func() *WorldDockable { return d })
	d.Regenerate()
	return d
}

// installSaveHandlers has the panel carry out the save commands on the world, which may be nil.
func installSaveHandlers(p *unison.Panel, world func() *WorldDockable) {
	p.InstallCmdHandlers(SaveItemID, func(_ any) bool {
		d := world()
		return d != nil && d.needsSave()
	}, func(_ any) { world().Save(false) })
	p.InstallCmdHandlers(SaveAsItemID, func(_ any) bool { return world() != nil }, func(_ any) { world().Save(true) })
}

// needsSave returns true if saving the world would do anything.
func (d *WorldDockable) needsSave() bool {
	// Saving a world from another version of the generator records that it is now a world of this one.
	return d.Modified() || d.spec.GenVersion != gen.Version || Workspace.Inspector.pending()
}

// addContent adds the toolbar, the map and the status row. The map can take the keyboard focus, which is needed for
// commands such as Save, since they are routed through the focus.
func (d *WorldDockable) addContent() {
	global := settings.Global()
	d.mapView = NewMapView(&MapFrames{
		Flat: render.Flat(0, 0, 2048/(2*math.Pi), 2048, 1024),
		// The globe faces where the equator crosses longitude 0, which is in the middle of the flat map.
		Globe: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, 1024),
		Cells: d.finestCells(),
	}, global.MapGlobe, global.MapStyle, render.NewOverlays(global.MapOverlays...))
	d.mapView.OpenCallback = d.OpenNode
	d.mapView.menuCallback = d.placeMenu
	// The view may now call for other maps.
	d.mapView.ViewCallback = func() {
		if limitRegions() {
			documentsChanged()
		}
	}
	d.AddChild(newMapToolbar(d.mapView, false))
	if d.spec.GenVersion != gen.Version {
		d.notice = d.newVersionNotice()
		d.AddChild(d.notice)
	}
	d.AddChild(d.mapView)
	d.status = newGenerationPanel(func() {
		// The maps of the world's nodes cannot be generated without the world's.
		reason := i18n.Text("Generation was canceled")
		d.generator.cancel()
		d.cutter.cancel()
		d.status.showStopped(reason)
		for path := range d.nodes {
			d.cancelNode(path, reason)
		}
	}, d.Regenerate, d.mapView)
	d.generator = generator[*gen.Map]{
		post:     unison.InvokeTask,
		progress: d.status.showProgress,
		done:     d.generated,
	}
	d.cutter = generator[*gen.Overview]{
		post:     unison.InvokeTask,
		progress: func(string, float64) {},
		done:     d.overviewCut,
	}
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
}

// finestCells returns the angle, in radians, between the middles of the cells of the maps of the world's regions, which
// are the finest that its tab has to show.
func (d *WorldDockable) finestCells() float64 {
	return sphere.Spacing(d.spec.Params().RegionMeshLevel)
}

// newVersionNotice returns a panel that warns that the world may not be what it was when it was saved.
func (d *WorldDockable) newVersionNotice() *unison.Panel {
	dismiss := unison.NewButton()
	dismiss.SetTitle(i18n.Text("Dismiss"))
	dismiss.ClickCallback = d.dismissNotice
	_, size, _ := dismiss.Sizes(geom.Size{})
	label := newWrappingLabel(size.Height)
	label.Drawable = &unison.DrawableSVG{
		SVG:  unison.TriangleExclamationSVG,
		Size: geom.NewSize(label.Font.Baseline(), label.Font.Baseline()).Ceil(),
	}
	label.SetTitle(i18n.Text("This world was saved by a different version of the generator and may have changed"))
	return newRow(label, dismiss)
}

func (d *WorldDockable) dismissNotice() {
	if d.notice == nil {
		return
	}
	hadFocus := d.notice.HasInSelfOrDescendants(func(p *unison.Panel) bool { return p.Focused() })
	if hadFocus {
		d.mapView.RequestFocus()
	}
	d.notice.RemoveFromParent()
	d.notice = nil
	d.MarkForLayoutAndRedraw()
}

// newRow returns a panel that lays the label and the other panel out side by side.
func newRow(label *unison.Label, other unison.Paneler) *unison.Panel {
	row := unison.NewPanel()
	row.SetBorder(unison.NewEmptyBorder(unison.StdInsets()))
	row.SetLayout(&unison.FlexLayout{
		Columns:  2,
		HSpacing: unison.StdHSpacing,
	})
	row.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	row.AddChild(label)
	row.AddChild(other)
	return row
}

// newWrappingLabel returns a label that takes up whatever width there is and shows its text on as many lines as that
// calls for, broken between words. It is never less than minHeight tall.
func newWrappingLabel(minHeight float32) *unison.Label {
	label := unison.NewLabel()
	// indent is how far in the text starts, which leaves room for the label's drawable.
	indent := func() float32 {
		if label.Drawable == nil {
			return 0
		}
		return label.Drawable.LogicalSize().Width + label.Gap
	}
	lines := func(width float32) []*unison.Text {
		return unison.NewTextWrappedLines(label.String(), &label.TextDecoration, width-indent())
	}
	label.SetSizer(func(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
		count := 1
		if hint.Width > 0 {
			count = len(lines(hint.Width))
		}
		size := geom.NewSize(0, max(minHeight, float32(count)*label.Font.LineHeight())).Ceil()
		return size, size, unison.MaxSize(size)
	})
	label.DrawCallback = func(gc *unison.Canvas, _ geom.Rect) {
		rect := label.ContentRect(false)
		wrapped := lines(rect.Width)
		lineHeight := label.Font.LineHeight()
		rect.Y += max(xmath.Floor((rect.Height-float32(len(wrapped))*lineHeight)/2), 0)
		rect.Height = lineHeight
		drawable := label.Drawable
		for _, line := range wrapped {
			unison.DrawLabel(gc, rect, label.HAlign, label.VAlign, label.Font, line, label.OnBackgroundInk,
				label.BackgroundInk, drawable, label.Side, label.Gap, false)
			if drawable != nil {
				// Only the first line has the drawable beside it, and the rest line up with its text.
				rect.X += indent()
				rect.Width -= indent()
				drawable = nil
			}
			rect.Y += lineHeight
		}
	}
	label.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		HGrab:  true,
	})
	return label
}

// Regenerate brings the map of the world up to date with the spec as it is now, and those of the nodes of it whose
// maps have been asked for, and shows the results as they are ready. A map that no change to the spec bears on stays
// as it is, and of the rest only the part that the changes bear on is generated again. What is being generated goes
// on if the changes do not bear on it, and is abandoned if they do.
func (d *WorldDockable) Regenerate() {
	d.mapView.SetCells(d.finestCells())
	// The atlas is revised before any generation is canceled, so that it keeps going what is running that still serves.
	if d.atlas == nil {
		d.atlas = gen.NewAtlas(d.spec)
		d.atlas.SetCache(mapCache)
	} else {
		d.atlas = d.atlas.Revise(d.spec)
	}
	// An overview that is being cut is of the world as the spec described it, and is asked for again if it is wanted.
	d.cutter.cancel()
	clear(d.uncut)
	atlas := d.atlas
	if m := atlas.Ready(spec.WorldPath); m != nil {
		d.generator.cancel()
		d.generated(m, nil)
	} else {
		d.current = false
		// What a generation that was running shows of its progress stays until this one reports its own, which may be
		// the same.
		running := d.Generating()
		d.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
			return atlas.Node(ctx, spec.WorldPath, progress)
		})
		if !running {
			d.status.showProgress("", 0)
		}
	}
	for path, node := range d.nodes {
		if node.beside && atlas.Ready(path) == nil {
			// The maps that are wanted for a view alone are asked for again one at a time.
			d.dropNode(path)
			continue
		}
		d.generateNode(path)
	}
}

func (d *WorldDockable) generated(m *gen.Map, err error) {
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the world", err))
		d.status.showStopped(i18n.Text("The world could not be generated"))
		return
	}
	d.status.clear()
	d.current = true
	if m != d.mapView.Map() {
		d.mapView.SetMap(m)
	}
	for path := range d.nodes {
		if findContinent(m, continentPath(path)) == nil {
			d.dropNode(path)
		}
	}
	d.showFiner()
	d.updateTabs(func(*NodeDockable) bool { return true })
	documentsChanged()
}

// updateTabs brings the tabs of the world's nodes that match up to date with the maps there now are, and closes those
// whose nodes are no longer there.
func (d *WorldDockable) updateTabs(match func(tab *NodeDockable) bool) {
	for _, tab := range d.nodeTabs() {
		switch {
		case !match(tab):
		case tab.update():
			UpdateTitleForDockable(tab)
		default:
			closeDockable(tab)
		}
	}
}

// nodeMap is the map of one of a world's nodes, along with what generates it.
type nodeMap struct {
	generator generator[*gen.Map]
	// m is the map as last generated, which stays until a newer one is ready. It is nil until there is one.
	m *gen.Map
	// stopped says why no map is on its way, if there is no up-to-date one.
	stopped string
	// size is how much memory the world's atlas held for the node when m was generated, in bytes, if the map is that
	// of a region or is wanted only to be shown beside another. It is 0 for a continent that has been opened, whose
	// map is kept however much that is.
	size int64
	// shown is what Workspace.shown was when the node's tab was last found to be in front, or a tab whose view has the
	// node beside its own or calls for its map.
	shown int
	// fraction is how much of the generation that is running is done, from 0 to 1.
	fraction float64
	// below is how much memory the maps of a continent's regions are taken to need.
	below sized
	// beside is true while the map is wanted for a view alone: to be shown beside that of another node, or in the
	// world's tab.
	beside bool
}

// wantNode has the world keep the map of one of its continents or regions generated from here on, starting now.
func (d *WorldDockable) wantNode(path spec.Path) {
	if node := d.nodes[path]; node != nil {
		if node.beside {
			node.beside = false
			if path.Level() != level.Region {
				node.size = 0
			}
		}
		return
	}
	d.addNode(path, false)
}

// wantBeside has the world generate the map of one of its continents or regions for a view alone, to be shown beside
// that of another node or in the world's tab, and keep it until limitRegions has it let go.
func (d *WorldDockable) wantBeside(path spec.Path) {
	if d.nodes[path] == nil {
		d.addNode(path, true)
	}
}

func (d *WorldDockable) addNode(path spec.Path, beside bool) {
	if d.nodes == nil {
		d.nodes = make(map[spec.Path]*nodeMap)
	}
	node := &nodeMap{
		// A map is wanted for a tab that is in front, or is about to be.
		shown:  Workspace.shown,
		beside: beside,
	}
	node.generator = generator[*gen.Map]{
		post: unison.InvokeTask,
		progress: func(stage string, fraction float64) {
			node.fraction = fraction
			d.showStatus(path, func(tab *NodeDockable) { tab.status.showProgress(stage, fraction) })
		},
		done: func(m *gen.Map, err error) { d.nodeGenerated(path, m, err) },
	}
	d.nodes[path] = node
	d.generateNode(path)
}

// dropNode has the world let go of the map of one of its nodes and no longer keep it generated, along with the maps
// of the nodes below it that are wanted for a view alone, which the atlas forgets with it. The tabs that show any of
// them no longer do, nor wait for it.
func (d *WorldDockable) dropNode(path spec.Path) {
	node := d.nodes[path]
	if node == nil {
		return
	}
	for other, one := range d.nodes {
		if one.beside && other.Parent() == path {
			one.generator.cancel()
			delete(d.nodes, other)
		}
	}
	node.generator.cancel()
	delete(d.nodes, path)
	d.atlas.Forget(path)
	if path.Level() == level.Continent {
		d.dropOverviews(path)
	}
	for _, tab := range d.nodeTabs() {
		if tab.path.Parent() == path.Parent() {
			tab.showNeighbors()
			tab.showNeighborProgress()
		}
	}
	d.showFiner()
	d.showFinerProgress()
}

// letGoRegion has the world let go of the map of a region whose tab stays open, and which shows the map of the
// region's continent from here on.
func (d *WorldDockable) letGoRegion(path spec.Path) {
	d.dropNode(path)
	d.eachTabOf(path, func(tab *NodeDockable) {
		tab.update()
		d.showNodeStatus(tab)
	})
}

// generateNode brings the map of a node that wantNode has been called for up to date with the spec as it is now.
func (d *WorldDockable) generateNode(path spec.Path) {
	node := d.nodes[path]
	atlas := d.atlas
	node.stopped = ""
	if m := atlas.Ready(path); m != nil {
		node.generator.cancel()
		d.nodeGenerated(path, m, nil)
		return
	}
	running := node.generator.current != nil
	node.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
		return atlas.Node(ctx, path, progress)
	})
	if !running {
		node.fraction = 0
		d.showStatus(path, d.showNodeStatus)
	}
}

// regenerateNode generates the map of a node again. If the world's own map is neither up to date nor on its way, that
// is generated too, since a node's tab shows the world's map around the node's. The same goes for the map of a
// region's continent, and for those of a continent's regions, which were stopped along with it.
func (d *WorldDockable) regenerateNode(path spec.Path) {
	if !d.current && !d.Generating() {
		d.Regenerate()
		return
	}
	for other, node := range d.nodes {
		if (other == path.Parent() || other.Parent() == path) && node.stopped != "" {
			d.generateNode(other)
		}
	}
	d.generateNode(path)
}

// cancelNode abandons the generation of a node's map and of those of the nodes that are part of it, if they are
// running, and has their tabs show why there is none on its way.
func (d *WorldDockable) cancelNode(path spec.Path, reason string) {
	for other, node := range d.nodes {
		if (other == path || other.Parent() == path) && node.generator.current != nil {
			node.generator.cancel()
			node.stopped = reason
			d.showStatus(other, d.showNodeStatus)
		}
	}
}

func (d *WorldDockable) nodeGenerated(path spec.Path, m *gen.Map, err error) {
	node := d.nodes[path]
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the map", err), "node", string(path))
		node.stopped = i18n.Text("The map could not be generated")
		d.showStatus(path, d.showNodeStatus)
		return
	}
	node.m = m
	if path.Level() == level.Region || node.beside {
		node.size = d.atlas.Size(path)
	}
	if path.Level() == level.Continent {
		d.refreshOverviews(path)
	}
	d.showStatus(path, d.showNodeStatus)
	d.showFiner()
	// The tab of a region frames what its continent's map says is the region, and the tab of a node may show the map
	// beside its own.
	d.updateTabs(func(tab *NodeDockable) bool {
		return tab.path == path || tab.path.Parent() == path || tab.path.Parent() == path.Parent()
	})
	documentsChanged()
}

// showNodeStatus has a node's tab show how the generation of its map is going, and failing that how the maps that it
// is to show beside its own are coming on.
func (d *WorldDockable) showNodeStatus(tab *NodeDockable) {
	switch node := d.nodes[tab.path]; {
	case node != nil && node.generator.current != nil:
		tab.status.showProgress("", 0)
	case node != nil && node.stopped != "":
		tab.status.showStopped(node.stopped)
	default:
		tab.showNeighborProgress()
	}
}

// showStatus calls own with each of the tabs for the node at path, which is to show how the generation of the node's
// map is going, and has the tabs that may show that map along with their own show how theirs are coming on.
func (d *WorldDockable) showStatus(path spec.Path, own func(tab *NodeDockable)) {
	for _, tab := range d.nodeTabs() {
		switch {
		case tab.path == path:
			own(tab)
		case tab.path.Parent() == path.Parent():
			tab.showNeighborProgress()
		}
	}
	d.showFinerProgress()
}

// generatingBeside returns true while a map that is wanted for a view alone is being generated, or an overview is
// being cut, which the map of a region may be generated for.
func (d *WorldDockable) generatingBeside() bool {
	if d.cutter.current != nil {
		return true
	}
	for _, node := range d.nodes {
		if node.beside && node.generator.current != nil {
			return true
		}
	}
	return false
}

// eachTabOf calls f with each of the tabs for the node at path.
func (d *WorldDockable) eachTabOf(path spec.Path, f func(tab *NodeDockable)) {
	for _, tab := range d.nodeTabs() {
		if tab.path == path {
			f(tab)
		}
	}
}

// nodeMap returns the map of one of the world's nodes as last generated, or nil if there is none.
func (d *WorldDockable) nodeMap(path spec.Path) *gen.Map {
	if node := d.nodes[path]; node != nil {
		return node.m
	}
	return nil
}

// nodeGenerating returns true while the map of one of the world's nodes is being generated.
func (d *WorldDockable) nodeGenerating(path spec.Path) bool {
	node := d.nodes[path]
	return node != nil && node.generator.current != nil
}

// place returns what the maps generated so far say of the node at path, which is other than the world. ok is false if
// they have no such node, which is so of a region or a settlement until the map of its continent has been asked for
// and generated.
func (d *WorldDockable) place(path spec.Path) (place nodePlace, ok bool) {
	switch path.Level() {
	case level.Continent:
		if continent := findContinent(d.mapView.Map(), path); continent != nil {
			extent := continent.Extent
			return nodePlace{name: continent.Name, center: extent.Center, radius: extent.Radius}, true
		}
	case level.Region:
		if m := d.nodeMap(path.Parent()); m != nil {
			if region := findRegion(m, path.ID()); region != nil {
				extent := region.Extent
				return nodePlace{name: region.Name, center: extent.Center, radius: extent.Radius}, true
			}
		}
	case level.Settlement:
		if one, found := d.settlement(path); found {
			return nodePlace{name: one.name, center: one.at}, true
		}
	default:
	}
	return place, false
}

// Generating implements MapDockable.
func (d *WorldDockable) Generating() bool {
	return d.generator.current != nil
}

// Spec returns a copy of the world's spec.
func (d *WorldDockable) Spec() *spec.Spec {
	return d.spec.Clone()
}

// World implements MapDockable.
func (d *WorldDockable) World() *WorldDockable {
	return d
}

// NodePath implements MapDockable.
func (d *WorldDockable) NodePath() spec.Path {
	return spec.WorldPath
}

// MapView implements MapDockable.
func (d *WorldDockable) MapView() *MapView {
	return d.mapView
}

// populationText returns how many people live in the node at path, or says that this is not known yet.
func (d *WorldDockable) populationText(path spec.Path) string {
	switch path.Level() {
	case level.Continent:
		if m := d.nodeMap(path); m != nil {
			var people int
			for i := range m.Regions {
				people += m.Regions[i].Population
			}
			return xstrings.CommaInt(people)
		}
	case level.Region:
		if m := d.nodeMap(path.Parent()); m != nil {
			if region := findRegion(m, path.ID()); region != nil {
				return xstrings.CommaInt(region.Population)
			}
		}
	case level.Settlement:
		if one, ok := d.settlement(path); ok && one.people != 0 {
			return xstrings.CommaInt(one.people)
		}
	default:
	}
	return i18n.Text("Not generated yet")
}

// OpenNode brings the tab for the node of the world to the front, first opening it beside the world's if need be. A
// city has no tab of its own, so it is the tab of its region. It does nothing if the maps generated so far have no
// such node.
func (d *WorldDockable) OpenNode(path spec.Path) {
	if path == spec.WorldPath {
		ActivateDockable(d)
		return
	}
	if path.Level() == level.Settlement {
		path = path.Parent()
	}
	for _, tab := range d.nodeTabs() {
		if tab.path == path {
			ActivateDockable(tab)
			return
		}
	}
	dc := unison.Ancestor[*unison.DockContainer](d)
	tab := newNodeDockable(d, path)
	if dc == nil || tab == nil {
		return
	}
	// The tab goes after those of the world's nodes that already follow it.
	dockables := dc.Dockables()
	index := slices.Index(dockables, unison.Dockable(d)) + 1
	for index < len(dockables) {
		if other, ok := dockables[index].(*NodeDockable); !ok || other.world != d {
			break
		}
		index++
	}
	dc.Stack(tab, index)
	documentsChanged()
	ActivateDockable(tab)
}

// nodeTabs returns the open tabs for the nodes of the world, other than the world itself.
func (d *WorldDockable) nodeTabs() []*NodeDockable {
	var tabs []*NodeDockable
	for _, one := range AllDockables() {
		if tab, ok := one.(*NodeDockable); ok && tab.world == d {
			tabs = append(tabs, tab)
		}
	}
	return tabs
}

// closing implements closeObserver.
func (d *WorldDockable) closing() {
	d.closed = true
	d.generator.cancel()
	d.cutter.cancel()
	for _, node := range d.nodes {
		node.generator.cancel()
	}
	// The atlas keeps nothing going that is not being waited for.
	d.atlas.Forget(spec.WorldPath)
	for _, tab := range d.nodeTabs() {
		closeDockable(tab)
	}
}

// DockKey implements KeyedDockable.
func (d *WorldDockable) DockKey() string {
	if d.path == "" {
		return ""
	}
	return fileDockKeyPrefix + d.path
}

// TitleIcon implements unison.Dockable.
func (d *WorldDockable) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.DocumentSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable. A world that has never been saved goes by its seed.
func (d *WorldDockable) Title() string {
	if d.path != "" {
		return xfilepath.BaseName(d.path)
	}
	if d.spec.Seed != "" {
		return d.spec.Seed
	}
	return i18n.Text("Untitled")
}

// Tooltip implements unison.Dockable.
func (d *WorldDockable) Tooltip() string {
	return d.path
}

// Modified implements unison.Dockable. A world that has never been saved counts as modified, since closing it would
// lose it.
func (d *WorldDockable) Modified() bool {
	return d.path == "" || !bytes.Equal(d.savedData, d.data())
}

func (d *WorldDockable) data() []byte {
	data, err := jio.Marshal(d.spec)
	if err != nil {
		errs.Log(err)
	}
	return data
}

// MayAttemptClose implements unison.TabCloser.
func (d *WorldDockable) MayAttemptClose() bool {
	return true
}

// AttemptClose implements unison.TabCloser.
func (d *WorldDockable) AttemptClose() bool {
	Workspace.Inspector.commit()
	if !attemptSaveIfModified(d) {
		return false
	}
	closeDockable(d)
	return true
}

// BackingFilePath implements FileBackedDockable.
func (d *WorldDockable) BackingFilePath() string {
	return d.path
}

// Save implements FileBackedDockable.
func (d *WorldDockable) Save(saveAs bool) bool {
	Workspace.Inspector.commit()
	filePath := d.path
	if saveAs || filePath == "" {
		var initialDir string
		if filePath != "" {
			initialDir = filepath.Dir(filePath)
		}
		var ok bool
		if filePath, ok = chooseFileToSave(initialDir, xfilepath.SanitizeName(d.Title())+spec.Extension, spec.Extension,
			settings.WorldsLastDirKey); !ok {
			return false
		}
		if other := LocateFileBackedDockable(filePath); other != nil && other != FileBackedDockable(d) {
			unison.ErrorDialogWithMessage(i18n.Text("Unable to save\n%s", filePath),
				i18n.Text("That file is open in another tab."))
			return false
		}
	}
	previousVersion := d.spec.GenVersion
	d.spec.GenVersion = gen.Version
	if err := d.spec.Save(filePath); err != nil {
		d.spec.GenVersion = previousVersion
		unison.ErrorDialogWithError(i18n.Text("Unable to save\n%s", filePath), err)
		return false
	}
	d.path = filePath
	d.savedData = d.data()
	d.dismissNotice()
	settings.Global().AddRecentFile(filePath)
	saveSettings()
	UpdateTitleForDockable(d)
	documentsChanged()
	return true
}
