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
	"bytes"
	"context"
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

// WorldDockable is the document for a world. It owns the world's spec and the maps that are generated from it. Its tab
// shows a view of the world, and NewView opens others, each in a tab of its own that closes along with this one. A tab
// is called by the world and by the smallest of its nodes that has all of the land that its view shows.
type WorldDockable struct {
	unison.Panel
	worldView // The view that the world's own tab shows
	spec      *spec.Spec
	editor    specEditor      // What changes the spec
	views     []*ViewDockable // The other views of the world that are open, in the order they were opened
	generator generator[*gen.Map]
	atlas     *gen.Atlas // Holds the maps of the world as the spec describes it now
	// nodes holds the continents and regions whose maps are wanted, which are those that a view of the world called
	// for and that limitRegions has not let go. They are brought up to date when the spec changes.
	nodes map[spec.Path]*nodeMap
	// overviews holds the overviews that the world has of its regions, by which its views draw the maps of their
	// continents.
	overviews map[spec.Path]*gen.Overview
	// coarse holds the coarse maps that the world has of its regions, from which its views draw a region that they
	// have no map of. limitRegions lets go of those that no view keeps.
	coarse map[spec.Path]*coarseMap
	// cutter cuts the overview of the region at cutting, along with a coarse map of it at the mesh level coarsening if
	// that is not 0, and uncut holds the regions that an overview or a coarse map could not be had of from the world
	// as the spec describes it now.
	cutter     generator[*gen.Overview]
	cutting    spec.Path
	coarsening int
	uncut      map[spec.Path]bool
	// reader reads the coarse maps of reading, which are at hand, a few at a time.
	reader  generator[[]*gen.Map]
	reading []render.CoarseCall
	// below is how much memory the maps of the world's continents are taken to need.
	below     sized
	highlight highlighting // What the world's views draw attention to
	// told has the row under the map of a view show how the generation of the world's own map stands.
	told    func(status *generationPanel)
	notice  *unison.Panel // Shown while the file was saved by another version of the generator, until dismissed
	path    string        // Empty until the world has been saved
	current bool          // True once the map shown is of the world as the spec describes it now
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
		coarse:    make(map[spec.Path]*coarseMap),
		uncut:     make(map[spec.Path]bool),
	}
	d.Self = d
	d.editor = specEditor{
		spec: s,
		undo: unison.NewUndoManager(maxUndoEdits, func(err error) { errs.Log(err) }),
		changed: func() {
			d.updateTitles()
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
	d.make(d, d, nil)
	d.AddChild(newMapToolbar(d.mapView))
	if d.spec.GenVersion != gen.Version {
		d.notice = d.newVersionNotice()
		d.AddChild(d.notice)
	}
	d.AddChild(d.mapView)
	d.generator = generator[*gen.Map]{
		post: unison.InvokeTask,
		progress: func(stage string, fraction float64) {
			d.tell(func(status *generationPanel) { status.showProgress(stage, fraction) })
		},
		done: d.generated,
	}
	d.cutter = generator[*gen.Overview]{
		post:     unison.InvokeTask,
		progress: func(string, float64) {},
		done:     d.overviewCut,
	}
	d.reader = generator[[]*gen.Map]{
		post:     unison.InvokeTask,
		progress: func(string, float64) {},
		done:     d.coarseRead,
	}
	d.AddChild(newReadoutRow(d.mapView, d.status, d.status.height()))
}

// eachView calls f with each of the world's views: that of its own tab, and then the others in the order they were
// opened.
func (d *WorldDockable) eachView(f func(v *worldView)) {
	f(&d.worldView)
	for _, one := range d.views {
		f(&one.worldView)
	}
}

// kept reports whether any of the world's views is to keep the map of the node at path, going by what each was to keep
// when its tab was last in front.
func (d *WorldDockable) kept(path spec.Path) bool {
	found := false
	d.eachView(func(v *worldView) { found = found || v.keeps[path] })
	return found
}

// tell has the row under the map of each of the world's views show how the generation of the world's own map stands,
// as it has that of a view that is opened later.
func (d *WorldDockable) tell(show func(status *generationPanel)) {
	d.told = show
	d.eachView(func(v *worldView) { show(v.status) })
}

// updateTitles updates the tabs of the world's views after a change to what the world is called or to whether it is
// modified.
func (d *WorldDockable) updateTitles() {
	d.eachView(func(v *worldView) { UpdateTitleForDockable(v.tab) })
}

// cancel abandons the generation of the world's map, and of those of its nodes, which cannot be generated without it.
func (d *WorldDockable) cancel() {
	d.generator.cancel()
	d.stopCutting()
	d.stopReading()
	d.tell(func(status *generationPanel) { status.showStopped(i18n.Text("Generation was canceled")) })
	// A map that was on its way is asked for again once the world's is.
	for _, node := range d.nodes {
		if node.generator.current != nil {
			node.generator.cancel()
			node.stale = true
		}
	}
}

// NewView opens another view of the world in a tab of its own, which starts out showing what the view of the world
// that is in front does.
func (d *WorldDockable) NewView() *ViewDockable {
	view := newViewDockable(d, d.frontView())
	d.views = append(d.views, view)
	DisplayNewDockable(view)
	return view
}

// finestCells returns the angle, in radians, between the middles of the cells of the maps of the world's regions, which
// are the finest that a view of it has to show.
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

// Regenerate brings the map of the world up to date with the spec as it is now, and shows it once it is ready. A map
// that no change to the spec bears on stays as it is, and of the rest only the part that the changes bear on is
// generated again. What is being generated goes on if the changes do not bear on it, and is abandoned if they do. The
// map of a node that the changes bear on stays until askFiner has it generated again, which it does one at a time.
func (d *WorldDockable) Regenerate() {
	d.eachView(func(v *worldView) { v.mapView.SetCells(d.finestCells()) })
	// The atlas is revised before any generation is canceled, so that it keeps going what is running that still serves.
	if d.atlas == nil {
		d.atlas = gen.NewAtlas(d.spec)
		d.atlas.SetCache(mapCache)
	} else {
		d.atlas = d.atlas.Revise(d.spec)
	}
	// What is being cut or read is of the world as the spec described it, and is asked for again if it is wanted.
	d.stopCutting()
	d.stopReading()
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
			d.tell(func(status *generationPanel) { status.showProgress("", 0) })
		}
	}
	// Every node is marked before anything is told of one, which may have another asked for.
	var going []spec.Path
	for path, node := range d.nodes {
		if node.generator.current != nil || atlas.Ready(path) != nil {
			going = append(going, path)
		} else {
			node.stale = true
		}
	}
	slices.Sort(going)
	for _, path := range going {
		if d.nodes[path] != nil {
			d.generateNode(path)
		}
	}
}

func (d *WorldDockable) generated(m *gen.Map, err error) {
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the world", err))
		d.tell(func(status *generationPanel) { status.showStopped(i18n.Text("The world could not be generated")) })
		return
	}
	d.tell((*generationPanel).clear)
	d.current = true
	d.eachView(func(v *worldView) {
		if m != v.mapView.Map() {
			v.mapView.SetMap(m)
		}
	})
	for path := range d.nodes {
		if findContinent(m, continentPath(path)) == nil {
			d.dropNode(path)
		}
	}
	d.showFiner()
	documentsChanged()
}

// nodeMap is the map of one of a world's nodes, along with what generates it.
type nodeMap struct {
	generator generator[*gen.Map]
	// m is the map as last generated, which stays until a newer one is ready. It is nil until there is one.
	m *gen.Map
	// size is how much memory the world's atlas held for the node when m was generated, in bytes.
	size int64
	// shown is what Workspace.shown was when a tab in front was last found to have a view that calls for the map.
	shown int
	// fraction is how much of the generation that is running is done, from 0 to 1.
	fraction float64
	// below is how much memory the maps of a continent's regions are taken to need.
	below sized
	// stale is true from when the spec is changed in a way that bears on the map, or its generation is abandoned,
	// until it is generated again.
	stale bool
}

// wantNode has the world generate the map of one of its continents or regions for a view, and keep it until
// limitRegions has it let go.
func (d *WorldDockable) wantNode(path spec.Path) {
	if d.nodes[path] != nil {
		return
	}
	if d.nodes == nil {
		d.nodes = make(map[spec.Path]*nodeMap)
	}
	// A map is wanted for a tab that is in front.
	node := &nodeMap{shown: Workspace.shown}
	node.generator = generator[*gen.Map]{
		post: unison.InvokeTask,
		progress: func(_ string, fraction float64) {
			node.fraction = fraction
			d.showFinerProgress()
		},
		done: func(m *gen.Map, err error) { d.nodeGenerated(path, m, err) },
	}
	d.nodes[path] = node
	d.generateNode(path)
}

// dropNode has the world let go of the map of one of its nodes and no longer keep it generated, along with the maps
// of the nodes below it, which the atlas forgets with it, and the overviews and the coarse maps of a continent's
// regions.
func (d *WorldDockable) dropNode(path spec.Path) {
	node := d.nodes[path]
	if node == nil {
		return
	}
	for other, one := range d.nodes {
		if other.Parent() == path {
			one.generator.cancel()
			delete(d.nodes, other)
		}
	}
	node.generator.cancel()
	delete(d.nodes, path)
	d.atlas.Forget(path)
	if path.Level() == level.Continent {
		d.dropOverviews(path)
		d.dropCoarseBelow(path)
	}
	d.showFiner()
	d.showFinerProgress()
}

// generateNode brings the map of a node that wantNode has been called for up to date with the spec as it is now.
func (d *WorldDockable) generateNode(path spec.Path) {
	node := d.nodes[path]
	atlas := d.atlas
	node.stale = false
	if m := atlas.Ready(path); m != nil {
		node.generator.cancel()
		d.nodeGenerated(path, m, nil)
		return
	}
	if node.generator.current == nil {
		node.fraction = 0
	}
	node.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
		return atlas.Node(ctx, path, progress)
	})
	d.showFinerProgress()
}

func (d *WorldDockable) nodeGenerated(path spec.Path, m *gen.Map, err error) {
	node := d.nodes[path]
	if err != nil {
		errs.Log(errs.NewWithCause("unable to generate the map", err), "node", string(path))
		d.showFinerProgress()
		return
	}
	node.m = m
	node.size = d.atlas.Size(path)
	if path.Level() == level.Continent {
		d.refreshOverviews(path)
		d.refreshCoarse(path)
	}
	d.showFiner()
	documentsChanged()
}

// generatingNode returns true while the map of one of the world's nodes is being generated, or an overview is being
// cut, which the map of a region may be generated for.
func (d *WorldDockable) generatingNode() bool {
	if d.cutter.current != nil {
		return true
	}
	for _, node := range d.nodes {
		if node.generator.current != nil {
			return true
		}
	}
	return false
}

// nodeMap returns the map of one of the world's nodes as last generated, or nil if there is none.
func (d *WorldDockable) nodeMap(path spec.Path) *gen.Map {
	if node := d.nodes[path]; node != nil {
		return node.m
	}
	return nil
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

// OpenNode shows all of a node of the world, as large as there is room for, in the view of the world that is in
// front, which is the world's own tab if the active document shows another world or none. A settlement has no extent,
// so it is its region that is shown. It does nothing if the maps generated so far have no such node.
func (d *WorldDockable) OpenNode(path spec.Path) {
	d.fit(d.frontView(), path)
}

// fit has a view of the world show all of a node of it, as OpenNode does.
func (d *WorldDockable) fit(view *MapView, path spec.Path) {
	if path.Level() == level.Settlement {
		path = path.Parent()
	}
	if path == spec.WorldPath {
		view.ZoomToFit()
		return
	}
	if place, ok := d.place(path); ok {
		view.Fit(place.center, place.radius)
	}
}

// openIn has a view of the world show all of the node that was double-clicked in it, and the navigator select the
// node, as it has one that is opened there.
func (d *WorldDockable) openIn(view *MapView, path spec.Path) {
	d.fit(view, path)
	Workspace.Navigator.selectNode(d, path)
}

// frontView returns the view of the world that the active document has, or failing that the one of the world's own
// tab, which it brings to the front.
func (d *WorldDockable) frontView() *MapView {
	if shown, ok := ActiveDocument().(MapDockable); ok && shown.World() == d {
		return shown.MapView()
	}
	ActivateDockable(d)
	return d.mapView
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
	for _, view := range slices.Clone(d.views) {
		closeDockable(view)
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

// Title implements unison.Dockable.
func (d *WorldDockable) Title() string {
	return d.title()
}

// Name implements FileBackedDockable. A world that has never been saved goes by its seed.
func (d *WorldDockable) Name() string {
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
		if filePath, ok = chooseFileToSave(initialDir, xfilepath.SanitizeName(d.Name())+spec.Extension, spec.Extension,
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
	d.updateTitles()
	documentsChanged()
	return true
}

// nodePlace is what the map of the node that holds a node says of it: its name, and the point of the unit sphere at
// the middle of its land, islands and all, and the angle from there to the farthest of that, in radians.
type nodePlace struct {
	name   string
	center sphere.Vec3
	radius float64
}

// continentPath returns the path of the continent that the node at path is, or is part of.
func continentPath(path spec.Path) spec.Path {
	for path.Level() > level.Continent {
		path = path.Parent()
	}
	return path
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
