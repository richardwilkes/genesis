// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"weak"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/enums/units"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/genesis/ux"
	"github.com/richardwilkes/genesis/ux/uxtest"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/side"
)

func TestMain(m *testing.M) {
	uxtest.Main(m)
}

// versionNotice is part of the notice that a world was saved by another version of the generator.
const versionNotice = "different version of the generator"

// oceanField is the name of the inspector's field for the share of the world that is ocean, in percent.
const oceanField = "Ocean (percent)"

// session is a headless session along with what the tests do with one.
type session struct {
	check.Checker
	*unison.HeadlessScreen
	t *testing.T
}

func start(t *testing.T, files ...string) *session {
	t.Helper()
	return startScaled(t, 1, files...)
}

// startScaled is start for a screen that has the given number of device pixels to a point.
func startScaled(t *testing.T, scale float32, files ...string) *session {
	t.Helper()
	// One map is generated at a time unless a test has it otherwise, on the UI thread: under the race detector the
	// overviews of several regions at once come faster than a picture is drawn, and the session never goes quiet. It
	// is put back once the session has ended.
	uxtest.Swap(t, ux.AtOnce, 1)
	return &session{Checker: check.New(t), HeadlessScreen: uxtest.StartScaled(t, scale, files...), t: t}
}

// writeWorld writes the file of a world that is quick to generate and returns its path.
func writeWorld(t *testing.T, name string) string {
	t.Helper()
	return writeWorldOfVersion(t, name, gen.Version)
}

// writeWorldOfVersion is writeWorld for a world saved by the given version of the generator.
func writeWorldOfVersion(t *testing.T, name string, version int) string {
	t.Helper()
	s := spec.New(name, version)
	s.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	filePath := filepath.Join(t.TempDir(), name+spec.Extension)
	check.New(t).NoError(s.Save(filePath))
	return filePath
}

// keepMaps has the maps that are generated during the test kept in a directory of its own, as the application keeps
// them in the user's. Call it before the session is started: what it leaves for the end of the test, which waits
// until nothing more is written there, then runs once the session has ended and before the directory is deleted.
func keepMaps(t *testing.T) {
	t.Helper()
	uxtest.Swap(t, &ux.MapCacheDir, t.TempDir())
	t.Cleanup(ux.CloseMapCache)
}

// onUI returns the result of calling f on the UI thread.
func onUI[T any](s *session, f func() T) T {
	s.t.Helper()
	var result T
	s.True(s.Do(func() { result = f() }), "the session has ended")
	return result
}

// panel returns the panel of the given type within root that match accepts, which there must be exactly one of.
func panel[T unison.Paneler](s *session, root unison.Paneler, match func(T) bool) T {
	s.t.Helper()
	found := onUI(s, func() []T {
		return slices.DeleteFunc(uxtest.PanelsOfType[T](root), func(one T) bool { return !match(one) })
	})
	if len(found) != 1 {
		s.t.Fatalf("expected 1 matching %T, found %d", *new(T), len(found))
	}
	return found[0]
}

func (s *session) titles() []string {
	s.t.Helper()
	return onUI(s, func() []string {
		all := ux.AllDockables()
		titles := make([]string, len(all))
		for i, d := range all {
			titles[i] = d.Title()
		}
		return titles
	})
}

// document returns the document with the given title.
func (s *session) document(title string) unison.Dockable {
	s.t.Helper()
	i := slices.Index(s.titles(), title)
	if i < 0 {
		s.t.Fatalf("there is no document with the title %q", title)
	}
	return onUI(s, ux.AllDockables)[i]
}

func (s *session) activeTitle() string {
	s.t.Helper()
	return onUI(s, func() string {
		if d := ux.ActiveDocument(); d != nil {
			return d.Title()
		}
		return ""
	})
}

// active returns the active document, which must be one that shows a map, without waiting for the map.
func (s *session) active() ux.MapDockable {
	s.t.Helper()
	d, ok := onUI(s, ux.ActiveDocument).(ux.MapDockable)
	if !ok {
		s.t.Fatal("the active document is not one with a map")
	}
	return d
}

// waitForMap waits for the active document to show its map as it is now, and returns the document and the map.
func (s *session) waitForMap() (ux.MapDockable, *gen.Map) {
	s.t.Helper()
	d := s.active()
	uxtest.WaitFor(s.t, s.HeadlessScreen, "the map to be generated and drawn",
		func() bool { return !d.Generating() && d.MapView().Drawn() })
	return d, onUI(s, d.MapView().Map)
}

func (s *session) activate(d unison.Dockable) {
	s.t.Helper()
	s.True(s.Do(func() { ux.ActivateDockable(d) }))
}

func (s *session) modified(d unison.Dockable) bool {
	s.t.Helper()
	return onUI(s, d.Modified)
}

func (s *session) press(key unison.KeyCode) {
	s.KeyPress(key, mod.OSMenuCommand())
}

func (s *session) click(p unison.Paneler) {
	s.Click(s.PanelCenter(p))
}

// enter enters the text in the inspector's field with the given name.
func (s *session) enter(name, text string) {
	s.t.Helper()
	field := panel(s, ux.Workspace.Inspector, func(f *unison.Field) bool { return f.Accessibility.Name == name })
	uxtest.EnterText(s.HeadlessScreen, field, text)
}

// pixels returns what the screen shows of the panel.
func (s *session) pixels(p unison.Paneler) *image.NRGBA {
	s.t.Helper()
	size := onUI(s, func() geom.Size { return p.AsPanel().ContentRect(false).Size }).Mul(s.Scale())
	at := s.PanelPoint(p, geom.Point{}).Mul(s.Scale())
	whole := s.Capture()
	area := image.NewNRGBA(image.Rect(0, 0, int(size.Width), int(size.Height)))
	for y := range area.Rect.Dy() {
		for x := range area.Rect.Dx() {
			area.SetNRGBA(x, y, whole.NRGBAAt(int(at.X)+x, int(at.Y)+y))
		}
	}
	return area
}

// cellPoint returns where on the screen the map view shows the middle of a cell of its map.
func (s *session) cellPoint(view *ux.MapView, cell int) geom.Point {
	s.t.Helper()
	offset := onUI(s, func() geom.Point {
		shown := view.View()
		x, y, ok := shown.Projection.Forward(view.Map().Mesh.Pos[cell])
		s.True(ok)
		px, py := shown.Pixel(x, y)
		return geom.NewPoint(float32(px), float32(py)).Div(s.Scale())
	})
	return s.PanelPoint(view, offset)
}

// shows reports whether a map view shows a point of the unit sphere.
func (s *session) shows(view *ux.MapView, p sphere.Vec3) bool {
	s.t.Helper()
	return onUI(s, func() bool {
		shown := view.View()
		x, y, ok := shown.Projection.Forward(p)
		px, py := shown.Pixel(x, y)
		return ok && px >= 0 && py >= 0 && px <= float64(shown.Width) && py <= float64(shown.Height)
	})
}

// spot returns where on the screen the map view shows a point of the unit sphere.
func (s *session) spot(view *ux.MapView, p sphere.Vec3) geom.Point {
	s.t.Helper()
	return s.PanelPoint(view, onUI(s, func() geom.Point {
		shown := view.View()
		x, y, ok := shown.Projection.Forward(p)
		s.True(ok)
		px, py := shown.Pixel(x, y)
		return geom.NewPoint(float32(px), float32(py)).Div(s.Scale())
	}))
}

// middle returns the point of the unit sphere that the map view shows in its middle.
func (s *session) middle(view *ux.MapView) sphere.Vec3 {
	s.t.Helper()
	return onUI(s, func() sphere.Vec3 {
		shown := view.View()
		p, ok := shown.Projection.Inverse(shown.Plane(float64(shown.Width)/2, float64(shown.Height)/2))
		s.True(ok)
		return p
	})
}

// selected returns the paths of the rows that are selected in the navigator.
func (s *session) selected() []spec.Path {
	s.t.Helper()
	return onUI(s, func() []spec.Path {
		rows := ux.Workspace.Navigator.Table().SelectedRows(false)
		paths := make([]spec.Path, len(rows))
		for i, row := range rows {
			paths[i] = row.Path()
		}
		return paths
	})
}

// viewTab is a tab that shows a view of a world: the world's own, or another.
type viewTab interface {
	ux.MapDockable
	Calls() []spec.Path
}

// arrive waits for a world to have an up-to-date map of every node that the view of a tab calls for, and for the tab
// to show them.
func (s *session) arrive(tab viewTab) {
	s.t.Helper()
	world := tab.World()
	uxtest.WaitFor(s.t, s.HeadlessScreen, "the maps that the view calls for to be generated and drawn", func() bool {
		for _, path := range tab.Calls() {
			if world.NodeMap(path) == nil {
				return false
			}
		}
		return len(tab.Calls()) != 0 && !world.Pending() && tab.MapView().Drawn()
	})
}

// limitSlack is how much more memory showContinents and showRegion leave room for than the maps that there are take,
// in bytes, so that none is let go when they are generated again, after which the atlas holds what is left of the
// earlier ones too. It is less than any map takes.
const limitSlack = 2 << 20

// showContinents has the tab of a world show the maps of the continents in view, and then leaves room for no other
// map and abandons what the world began to cut while there was room, so that none of a region is generated and
// neither an overview nor a coarse map is cut until the test makes room. The test has ux.RegionLimit put back.
func (s *session) showContinents(world *ux.WorldDockable) {
	s.t.Helper()
	s.True(s.Do(func() {
		ux.FinerMaps = true
		ux.LimitRegions()
	}))
	uxtest.WaitFor(s.t, s.HeadlessScreen, "the maps of the continents", func() bool {
		for _, path := range world.Calls() {
			if world.NodeMap(path) == nil {
				return false
			}
		}
		if len(world.Calls()) == 0 {
			return false
		}
		*ux.RegionLimit = world.HeldSize() + limitSlack
		world.StopCutting()
		ux.LimitRegions()
		return true
	})
	s.arrive(world)
}

// showRegion has a tab that is in front zoom in on a point of a region as far as it goes, waits for the maps that its
// view then calls for, which that of the region is one of, and returns that one, having left room for no other map.
// The world must have the map of the region's continent.
func (s *session) showRegion(tab viewTab, region spec.Path, at sphere.Vec3) *gen.Map {
	s.t.Helper()
	world := tab.World()
	s.True(s.Do(func() {
		*ux.RegionLimit = math.MaxInt64
		tab.MapView().Fit(at, 0)
	}))
	uxtest.WaitFor(s.t, s.HeadlessScreen, "the map of the region", func() bool {
		for _, path := range tab.Calls() {
			if world.NodeMap(path) == nil {
				return false
			}
		}
		if world.NodeMap(region) == nil {
			return false
		}
		*ux.RegionLimit = world.HeldSize() + limitSlack
		ux.LimitRegions()
		return true
	})
	return s.settled(tab, region)
}

// settled waits for a world to have an up-to-date map of a node, and for a tab to show it, and returns the map.
func (s *session) settled(tab ux.MapDockable, path spec.Path) *gen.Map {
	s.t.Helper()
	world := tab.World()
	uxtest.WaitFor(s.t, s.HeadlessScreen, "the map of the node to be generated and drawn", func() bool {
		return world.NodeMap(path) != nil && !world.Pending() && tab.MapView().Drawn()
	})
	return onUI(s, func() *gen.Map { return world.NodeMap(path) })
}

// highest returns the highest cell of the continent, and so one that is well clear of the sea.
func highest(m *gen.Map, continent int) int {
	best := -1
	for i, one := range m.Continent {
		if one == int32(continent) && m.Lake[i] == gen.None && (best < 0 || m.Elevation[i] > m.Elevation[best]) {
			best = i
		}
	}
	return best
}

func deepest(m *gen.Map) int {
	return slices.Index(m.Elevation, slices.Min(m.Elevation))
}

func containsAll(text string, parts ...string) bool {
	return !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(text, part) })
}

func seaShare(m *gen.Map) float64 {
	var sea, total float64
	for i, height := range m.Elevation {
		total += m.Mesh.Area[i]
		if height < 0 {
			sea += m.Mesh.Area[i]
		}
	}
	return sea / total
}

// TestOpeningAFileShowsItOnce pins that a file opens in a tab that comes to show its map, and that opening it again
// goes to that tab.
func TestOpeningAFileShowsItOnce(t *testing.T) {
	first := writeWorld(t, "first")
	s := start(t, first, writeWorld(t, "second"))
	s.Equal([]string{"first", "second"}, s.titles())
	s.Equal("second", s.activeTitle())
	s.True(s.Do(func() { ux.OpenFile(first) }))
	s.Equal([]string{"first", "second"}, s.titles())
	s.Equal("first", s.activeTitle())
	d, m := s.waitForMap()
	s.NotNil(m)
	s.Equal(onUI(s, d.World().Spec).Params(), m.Params)
	uxtest.Capture(t, s.HeadlessScreen, "open")
}

// TestSavingANewWorld pins that a new world goes from having no file to being the document of the one it is saved in.
func TestSavingANewWorld(t *testing.T) {
	s := start(t)
	dir := t.TempDir()
	s.True(s.Do(func() { settings.Global().SetLastDir(settings.WorldsLastDirKey, dir) }))
	s.press(unison.KeyN)
	world := s.active().World()
	s.enter(oceanField, "55")
	s.True(s.modified(world))
	made := onUI(s, world.Spec)
	s.press(unison.KeyS)
	s.Equal(made.Seed+spec.Extension, uxtest.AnswerSaveDialog(t, s.HeadlessScreen, "mine"))
	s.Nil(uxtest.Dialog(s.HeadlessScreen))

	filePath := filepath.Join(dir, "mine"+spec.Extension)
	saved, err := spec.Load(nil, filePath)
	s.NoError(err)
	s.Equal(made, saved)
	s.Equal([]string{"mine"}, s.titles())
	s.Equal(filePath, onUI(s, world.BackingFilePath))
	s.False(s.modified(world))
	s.press(unison.KeyW) // Stops the generation, which at the default level of detail is slow
	s.Equal(0, len(s.titles()))
}

// TestClosingAnUnsavedWorldAsksFirst pins what each answer to the question does to the tab and the file, and that a
// world that has never been saved is asked about even if nothing in it has been changed.
func TestClosingAnUnsavedWorldAsksFirst(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response int
		fresh    bool
		open     bool
		saved    bool
	}{
		{name: "cancel", response: unison.ModalResponseCancel, open: true},
		{name: "discard", response: unison.ModalResponseDiscard},
		{name: "save", response: unison.ModalResponseOK, saved: true},
		{name: "never saved", response: unison.ModalResponseDiscard, fresh: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fresh {
				s := start(t)
				s.press(unison.KeyN)
				s.press(unison.KeyW)
				uxtest.AnswerDialog(t, s.HeadlessScreen, tc.response)
				s.Equal(0, len(s.titles()))
				return
			}
			filePath := writeWorld(t, "world")
			s := start(t, filePath)
			d, _ := s.waitForMap()
			s.enter(oceanField, "55")
			s.press(unison.KeyW) // From the inspector, which the edit left the focus in
			uxtest.AnswerDialog(t, s.HeadlessScreen, tc.response)
			if tc.open {
				s.Equal([]string{"world"}, s.titles())
				s.True(s.modified(d))
			} else {
				s.Equal(0, len(s.titles()))
			}
			onDisk, err := spec.Load(nil, filePath)
			s.NoError(err)
			s.Equal(tc.saved, onDisk.World.OceanFraction != nil)
		})
	}
}

// TestRestartingRestoresTheWorkspace pins that the documents, which of them was active, and the layout survive
// quitting. The documents are side by side, since the layout alone says which tab is in front in each place.
func TestRestartingRestoresTheWorkspace(t *testing.T) {
	const width = 217
	s := start(t, writeWorld(t, "first"), writeWorld(t, "second"), writeWorld(t, "third"))
	third := s.document("third")
	s.True(s.Do(func() {
		ux.Workspace.TopDock.RootDockLayout().SetDividerPosition(width)
		docs := ux.Workspace.DocumentDock
		docs.DockTo(third, unison.Ancestor[*unison.DockContainer](third), side.Right)
		ux.ActivateDockable(third)
	}))
	containers := func() int {
		return onUI(s, func() int { return len(uxtest.PanelsOfType[*unison.DockContainer](ux.Workspace.DocumentDock)) })
	}
	s.Equal(2, containers())
	s.True(s.Quit())

	s = start(t)
	s.Equal([]string{"first", "second", "third"}, s.titles())
	s.Equal("third", s.activeTitle())
	s.Equal(2, containers())
	s.Equal(float32(width), onUI(s, ux.Workspace.TopDock.RootDockLayout().DividerPosition))
	_, m := s.waitForMap()
	s.NotNil(m)
}

// TestRestartingWithoutAFile pins that a document whose file has gone is stood in for by a tab that says so, rather
// than by a dialog, and does not keep the others from being reopened.
func TestRestartingWithoutAFile(t *testing.T) {
	lost := writeWorld(t, "lost")
	s := start(t, lost, writeWorld(t, "kept"))
	s.True(s.Quit())
	s.NoError(os.Remove(lost))

	s = start(t)
	s.Nil(uxtest.Dialog(s.HeadlessScreen))
	s.Equal([]string{"Unavailable", "kept"}, s.titles())
	d := s.document("Unavailable")
	s.activate(d)
	panel(s, d, func(l *unison.Label) bool { return l.String() == lost })
	s.press(unison.KeyW)
	s.Equal([]string{"kept"}, s.titles())
}

// TestInspectorEditsCanBeUndone pins that an edit made in the inspector, undoing it and redoing it each change the
// spec, whether the document is modified, and the map.
func TestInspectorEditsCanBeUndone(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	original := onUI(s, d.World().Spec)
	edited := original.Clone()
	edited.World.OceanFraction = new(0.4)
	verify := func(want *spec.Spec, modified bool) {
		t.Helper()
		s.Equal(want, onUI(s, d.World().Spec))
		s.Equal(modified, s.modified(d))
		previous := m
		_, m = s.waitForMap()
		s.True(m != previous, "the map was not generated again")
		s.True(math.Abs(seaShare(m)-want.Params().OceanFraction) < 0.02, "the map is not that of the spec")
	}
	s.enter(oceanField, "40")
	verify(edited, true)
	s.press(unison.KeyZ)
	verify(original, false)
	s.press(unison.KeyY)
	verify(edited, true)
}

// TestNavigatorOpensContinents pins that the navigator lists a world's continents once there are any, and that
// activating one has the world's tab show all of it as large as there is room for, whether the tab showed it smaller
// or larger than that, and opens no other tab.
func TestNavigatorOpensContinents(t *testing.T) {
	s := start(t, writeWorld(t, "world"), writeWorld(t, "zebra"))
	_, other := s.waitForMap()
	s.activate(s.document("world"))
	d, m := s.waitForMap()
	table := onUI(s, ux.Workspace.Navigator.Table)
	want := make([]string, 0, 2+len(m.Continents)+len(other.Continents))
	want = append(want, "world")
	for i := range m.Continents {
		want = append(want, m.Continents[i].Name)
	}
	want = append(want, "zebra")
	for i := range other.Continents {
		want = append(want, other.Continents[i].Name)
	}
	s.Equal(want, onUI(s, func() []string {
		rows := make([]string, table.LastRowIndex()+1)
		for i := range rows {
			rows[i] = table.RowFromIndex(i).CellDataForSort(0)
		}
		return rows
	}))

	// The continent is the one that takes the least room, and so is shown larger once it is all that there is to show.
	view := d.MapView()
	at := 0
	for i := range m.Continents {
		if m.Continents[i].Extent.Radius < m.Continents[at].Extent.Radius {
			at = i
		}
	}
	open := func() (middle sphere.Vec3, scale float64) {
		t.Helper()
		row := onUI(s, func() geom.Rect { return table.CellFrame(1+at, 0) })
		s.DoubleClick(s.PanelPoint(table, row.Center()))
		s.waitForMap()
		s.Equal(2, len(s.titles()))
		return s.middle(view), onUI(s, view.View).Scale
	}
	whole := onUI(s, view.View).Scale
	middle, scale := open()
	s.True(scale > 1.1*whole, "the continent is shown no larger than it was with all of the world in view")
	s.True(s.shows(view, m.Continents[at].Extent.Center), "the continent is not in view")
	uxtest.Capture(t, s.HeadlessScreen, "continent")
	s.True(s.Do(func() { view.Zoom(16) }))
	s.True(onUI(s, view.View).Scale > 2*scale)
	again, same := open()
	s.True(again.Sub(middle).Length() < 1e-9 && math.Abs(same/scale-1) < 1e-9,
		"the view of the continent depends on where the view was")
}

// TestDoubleClickingTheMapOpensWhatIsThere pins that double-clicking the sea does nothing, that double-clicking a
// continent which the map shows small has the tab show all of it and the navigator select it, that double-clicking a
// continent which is shown as large as fits does the same for the region under the mouse, which the inspector then
// renames and generates afresh, that opening a settlement shows its region, and that the tab is called by the world
// and by what holds all of the land in view.
func TestDoubleClickingTheMapOpensWhatIsThere(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	view := d.MapView()
	s.showContinents(world)
	whole := onUI(s, view.View)
	s.DoubleClick(s.cellPoint(view, deepest(m)))
	s.waitForMap()
	s.Equal(whole, onUI(s, view.View))
	s.Equal([]spec.Path{spec.WorldPath}, s.selected())

	top := m.Mesh.Pos[highest(m, 1)]
	s.DoubleClick(s.spot(view, top))
	s.waitForMap()
	continentPath := spec.WorldPath.Child(m.Continents[1].ID)
	s.Equal([]spec.Path{continentPath}, s.selected())
	fitted := onUI(s, view.View).Scale
	s.True(fitted > 1.1*whole.Scale, "the continent is shown no larger than it was with all of the world in view")
	s.True(s.shows(view, m.Continents[1].Extent.Center), "the continent is not in view")
	s.Equal([]string{"world"}, onUI(s, func() []string {
		titles := make([]string, 0, 1)
		for _, one := range ux.AllDockables() {
			titles = append(titles, strings.SplitN(one.Title(), ":", 2)[0])
		}
		return titles
	}))

	// The continent's map has the cell that was double-clicked, which is well clear of the sea there too.
	own := onUI(s, func() *gen.Map { return world.NodeMap(continentPath) })
	region := &own.Regions[own.Region[own.Mesh.Carried(int32(highest(m, 1)))]]
	regionPath := continentPath.Child(region.ID)
	s.DoubleClick(s.spot(view, top))
	s.waitForMap()
	s.Equal([]spec.Path{regionPath}, s.selected())
	nearer := onUI(s, view.View).Scale
	s.True(nearer > 1.1*fitted, "the region is shown no larger than it was with all of its continent in view")
	s.True(s.shows(view, region.Extent.Center), "the region is not in view")
	uxtest.Capture(t, s.HeadlessScreen, "region")

	// The navigator has the region selected, so a name given in the inspector is the region's.
	s.enter("Name", "Westmarch")
	renamed := s.settled(world, continentPath)
	s.True(renamed != own, "the map of the continent was not generated again")
	s.Equal("Westmarch", renamed.Regions[own.Region[own.Mesh.Carried(int32(highest(m, 1)))]].Name)
	s.click(panel(s, ux.Workspace.Inspector, func(b *unison.Button) bool { return b.Text.String() == "Generate Afresh" }))
	s.Equal(1, onUI(s, world.Spec).Nodes[regionPath].Reroll)
	s.settled(world, continentPath)

	// Zoomed in as far as it goes, all of the land in view is the continent's, if not the region's.
	s.showRegion(world, regionPath, top)
	title := s.activeTitle()
	s.True(title == "world: "+renamed.Name || title == "world: Westmarch", "the tab is called %q", title)

	// The map of a continent that is out of view is kept while there is room for it, and is brought up to date when the
	// continent is renamed, as is that of the region, from what it was made from before.
	far := spec.WorldPath.Child(m.Continents[0].ID)
	s.False(slices.Contains(onUI(s, world.Calls), far), "the view calls for the map of the other continent")
	was := onUI(s, func() *gen.Map { return world.NodeMap(regionPath) })
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, far) }))
	s.enter("Name", "Farland")
	s.Equal("Farland", s.settled(world, far).Name)
	now := onUI(s, func() *gen.Map { return world.NodeMap(regionPath) })
	s.True(now != was, "the map of the region is of the world as it was")
	s.True(&now.Elevation[0] == &was.Elevation[0], "the map of the region was generated from nothing")

	s.True(s.Do(view.ZoomToFit))
	s.waitForMap()
	s.Equal("world", s.activeTitle())

	s.True(s.Do(func() { world.OpenNode(regionPath.Child("s1")) }))
	s.waitForMap()
	s.True(math.Abs(onUI(s, view.View).Scale/nearer-1) < 1e-9, "opening a settlement does not show its region")
}

// highlit returns how many of the pixels that the screen shows of a panel are of the color that a map draws attention
// to something in.
func (s *session) highlit(p unison.Paneler) int {
	s.t.Helper()
	img := s.pixels(p)
	want := render.HighlightColor
	var count int
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] == uint8(want.Red()) && img.Pix[i+1] == uint8(want.Green()) && img.Pix[i+2] == uint8(want.Blue()) {
			count++
		}
	}
	return count
}

// holdPictures has the pictures that map views ask for from here on wait to be drawn until the function it returns is
// called, or the test ends.
func (s *session) holdPictures() (release func()) {
	s.t.Helper()
	var held func()
	s.True(s.Do(func() { held = ux.HoldPictures() }))
	var once sync.Once
	release = func() { once.Do(func() { s.Do(held) }) }
	s.t.Cleanup(release)
	return release
}

// TestSelectingInTheNavigatorShowsWhatIsSelected pins that selecting a row of the navigator brings what it is for into
// view on the map of the active document and draws a line around it there, that selecting the world takes the line
// away again, and that a region has a line drawn around it too, and a city a ring.
func TestSelectingInTheNavigatorShowsWhatIsSelected(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	view := d.MapView()
	table := onUI(s, ux.Workspace.Navigator.Table)
	selectRow := func(row int) {
		frame := onUI(s, func() geom.Rect { return table.CellFrame(row, 0) })
		s.Click(s.PanelPoint(table, frame.Center()))
	}

	// Zoomed far in, the map has no room for at least one of the continents.
	s.True(s.Do(func() { view.Zoom(16) }))
	at := slices.IndexFunc(m.Continents, func(one gen.Continent) bool { return !s.shows(view, one.Center) })
	if at < 0 {
		t.Fatal("the map shows the middle of every continent")
	}
	s.Equal(0, s.highlit(view))
	zoomed := onUI(s, view.View).Scale

	// The line and the new view show at the same time, which is once there is a picture of that view to show.
	release := s.holdPictures()
	selectRow(1 + at)
	s.Equal([]string{"world"}, s.titles())
	s.Equal(zoomed, onUI(s, view.View).Scale, "the view changed before there was a picture of it")
	s.Equal(0, s.highlit(view), "the line was drawn before there was a picture of the new view")
	release()
	s.waitForMap()
	s.True(s.shows(view, m.Continents[at].Center), "the continent that was selected is not in view")
	s.True(onUI(s, view.View).Scale < zoomed, "the map still has no room for the continent")
	s.True(s.highlit(view) > 100, "no line is drawn around the continent")
	uxtest.Capture(t, s.HeadlessScreen, "selected")

	// With no new view to wait for, a change to what is selected shows at once.
	release = s.holdPictures()
	selectRow(0)
	s.Equal(0, s.highlit(view))
	other := (at + 1) % len(m.Continents)
	if !s.shows(view, m.Continents[other].Center) {
		t.Fatal("the map, zoomed out for one continent, does not show the next")
	}
	selectRow(1 + other)
	s.True(s.highlit(view) > 100, "the line waited for a picture that was not needed")
	selectRow(0)
	release()

	// With the map of the continent to go by, a line is drawn around a region of it that is selected, and a ring around
	// a city.
	s.showContinents(d.World())
	path := spec.WorldPath.Child(m.Continents[at].ID)
	s.True(s.Do(func() { d.World().OpenNode(path) }))
	s.waitForMap()
	own := onUI(s, func() *gen.Map { return d.World().NodeMap(path) })
	city := &own.Cities[0]
	region := path.Child(own.Regions[city.Region].ID)
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(d.World(), region) }))
	around := s.highlit(view)
	s.True(around > 100, "no line is drawn around the region")
	uxtest.Capture(t, s.HeadlessScreen, "selected-region")
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(d.World(), region.Child(city.ID)) }))
	ring := s.highlit(view)
	s.True(ring > 20 && ring < around, "no ring is drawn around the city")
	uxtest.Capture(t, s.HeadlessScreen, "selected-city")
}

// TestSettlementsAreAddedRemovedAndRenamed pins that the menu of a map that shows a region's own removes the
// settlement under the mouse and adds one there, which the navigator then selects, and that the inspector puts back
// one that was removed, changes one that was added, takes it out again and adds one to the region that is selected.
// What is done to a village leaves the maps above the region's as they were.
func TestSettlementsAreAddedRemovedAndRenamed(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	view := d.MapView()
	s.showContinents(world)
	continentPath := spec.WorldPath.Child(m.Continents[1].ID)
	own := onUI(s, func() *gen.Map { return world.NodeMap(continentPath) })
	regionPath := continentPath.Child(own.Regions[own.Cities[0].Region].ID)
	shown := s.showRegion(world, regionPath, own.Mesh.Pos[own.Cities[0].Cell])
	if len(shown.Settlements) < 4 {
		t.Fatalf("the region has %d settlements", len(shown.Settlements))
	}
	here := shown.Settlements[len(shown.Settlements)-1]
	there := shown.Settlements[len(shown.Settlements)-2]
	find := func(id string) *gen.Settlement {
		for i := range shown.Settlements {
			if shown.Settlements[i].ID == id {
				return &shown.Settlements[i]
			}
		}
		return nil
	}
	selected := s.selected
	// wait waits for the map of the region to be up to date and shown.
	wait := func() { shown = s.settled(world, regionPath) }
	inspector := ux.Workspace.Inspector
	button := func(name string) *unison.Button {
		return panel(s, inspector, func(b *unison.Button) bool { return b.Accessibility.Name == name })
	}
	// The menu has an item for each kind of settlement to add, then a separator, then the one to remove what is there,
	// once the tab is zoomed in on the cell as far as it goes, where its view marks every kind.
	const village, removal = 0, 4
	choose := func(cell int32, item int) {
		at := shown.Mesh.Pos[cell]
		s.True(s.Do(func() { view.Fit(at, 0) }))
		wait()
		uxtest.ChooseContextItem(t, s.HeadlessScreen, ux.Workspace.Window, s.spot(view, at), item)
		wait()
	}

	// A village that is removed stays in the navigator, where the inspector puts it back.
	choose(there.Cell, removal)
	s.Nil(find(there.ID))
	s.Equal(map[spec.Path]spec.Node{regionPath.Child(there.ID): {Removed: true}}, onUI(s, world.Spec).Nodes)
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, regionPath.Child(there.ID)) }))
	s.Equal([]spec.Path{regionPath.Child(there.ID)}, selected())
	s.click(panel(s, inspector, func(b *unison.CheckBox) bool { return b.Accessibility.Name == "Removed" }))
	wait()
	s.NotNil(find(there.ID))
	s.Equal(0, len(onUI(s, world.Spec).Nodes))

	// A village that is added is where the mouse was, and is what the inspector then changes.
	choose(here.Cell, village)
	added := regionPath.Child("p1")
	s.Equal([]spec.Path{added}, selected())
	s.Equal(gen.Settlement{
		ID:         "p1",
		Name:       find("p1").Name,
		Cell:       here.Cell,
		City:       gen.None,
		Population: find("p1").Population,
		Traits:     here.Traits,
	}, *find("p1"))
	s.enter("Name", "Newtown")
	wait()
	s.Equal("Newtown", find("p1").Name)
	// None of this has had the maps of the world and of the continent generated again.
	s.True(onUI(s, view.Map) == m, "the map of the world was generated again")
	s.True(onUI(s, func() *gen.Map { return world.NodeMap(continentPath) }) == own,
		"the map of the continent was generated again")
	uxtest.ChoosePopupItem(t, s.HeadlessScreen,
		panel(s, inspector, func(*unison.PopupMenu[settlement.Kind]) bool { return true }), int(settlement.Town))
	wait()
	s.Equal(settlement.Town, find("p1").Kind)
	s.enter("Population", "12,345")
	wait()
	s.Equal(12345, find("p1").Population)
	lat, lon := shown.Mesh.Pos[there.Cell].LatLon()
	s.enter("Latitude (°)", strconv.FormatFloat(lat, 'f', 4, 64))
	s.enter("Longitude (°)", strconv.FormatFloat(lon, 'f', 4, 64))
	wait()
	s.Equal(there.Cell, find("p1").Cell)
	uxtest.Capture(t, s.HeadlessScreen, "settlement")
	s.click(button("Remove Settlement"))
	wait()
	s.Nil(find("p1"))
	s.Equal(0, len(onUI(s, world.Spec).Nodes))

	// The inspector adds a village to the region that is selected, which undoing takes away again.
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, regionPath) }))
	s.click(button("Add Settlement"))
	wait()
	s.Equal([]spec.Path{added}, selected())
	s.Equal(settlement.Village, find("p1").Kind)
	s.press(unison.KeyZ)
	wait()
	s.Nil(find("p1"))
}

// TestViewsOfAWorld pins that New View opens another view of the active world in a tab of its own, which starts out
// showing what the view in front does, that each view then has a place and a look of its own, that both show the world
// as a change makes it and draw attention to what is selected in the navigator, and that closing the other view leaves
// the world open, while closing the world closes both.
func TestViewsOfAWorld(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	first, before := s.waitForMap()
	s.True(s.Do(func() { first.MapView().Zoom(4) }))
	s.waitForMap()
	place := onUI(s, first.MapView().View)
	newView := func() *ux.ViewDockable {
		t.Helper()
		uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, ux.NewViewItemID)
		d, _ := s.waitForMap()
		view, ok := d.(*ux.ViewDockable)
		if !ok {
			t.Fatal("the active document is not another view of the world")
		}
		return view
	}
	second := newView()
	s.Equal(2, len(s.titles()))
	s.True(second.World() == first.World())
	s.Equal(place, onUI(s, second.MapView().View))
	s.True(onUI(s, second.MapView().Map) == before, "the view does not show the map of the world")

	// The first is moved and the second given another look, and neither changes the other.
	s.True(s.Do(first.MapView().ZoomToFit))
	s.NotEqual(place, onUI(s, first.MapView().View))
	s.Equal(place, onUI(s, second.MapView().View))
	popup := panel(s, second, func(*unison.PopupMenu[style.Style]) bool { return true })
	uxtest.ChoosePopupItem(t, s.HeadlessScreen, popup, slices.Index(style.Styles, style.Elevation))
	s.Equal(style.Elevation, onUI(s, second.MapView().Style))
	s.Equal(style.DefaultStyle, onUI(s, first.MapView().Style))

	s.enter(oceanField, "65")
	_, after := s.waitForMap()
	s.True(after != before)
	s.True(onUI(s, first.MapView().Map) == after, "the world's own view does not show the world as it is now")
	s.press(unison.KeyZ)
	s.waitForMap()
	s.Nil(onUI(s, second.MapView().Highlight))
	s.True(s.Do(func() {
		ux.Workspace.Navigator.SelectNode(first.World(), spec.WorldPath.Child(before.Continents[0].ID))
	}))
	s.NotNil(onUI(s, second.MapView().Highlight))

	// The view closes without a word, and the world stays. Another view closes along with the world.
	s.press(unison.KeyW)
	s.Nil(uxtest.Dialog(s.HeadlessScreen))
	s.Equal([]string{"world"}, s.titles())
	newView()
	s.activate(first)
	s.press(unison.KeyW)
	s.Equal(0, len(s.titles()))
}

// TestViewOfAWorldWithoutAMap pins that a view which is opened while its world has no map says why, as the world's own
// tab does, and that its buttons have the world generated and stop that.
func TestViewOfAWorldWithoutAMap(t *testing.T) {
	s := start(t)
	s.press(unison.KeyN) // At the default level of detail, so that there is ample time to cancel it
	world := s.active().World()
	button := func(tab unison.Paneler, title string) *unison.Button {
		return panel(s, tab, func(b *unison.Button) bool { return b.Text.String() == title })
	}
	s.click(button(world, "Cancel"))
	uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, ux.NewViewItemID)
	view, ok := s.active().(*ux.ViewDockable)
	if !ok {
		t.Fatal("the active document is not another view of the world")
	}
	s.click(button(view, "Generate"))
	s.True(onUI(s, world.Generating))
	s.click(button(view, "Cancel"))
	s.False(onUI(s, world.Generating))
}

// TestMapsOfViewsBehindAreLetGoFirst pins that a map which a view of a world keeps is kept while that view is behind
// another, that over the limit it is let go before any that the view in front calls for, though it is the newer, after
// which nothing keeps it from being freed, that it is generated again at the cost of the others once its view is the
// one in front, and that a map which only a view that has been closed kept is let go.
func TestMapsOfViewsBehindAreLetGoFirst(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	s.showContinents(world)
	// Each view is zoomed in on a city of a continent of its own, so neither calls for a map that the other does.
	var regions [2]spec.Path
	var cities [2]sphere.Vec3
	for i := range regions {
		path := spec.WorldPath.Child(m.Continents[i].ID)
		own := onUI(s, func() *gen.Map { return world.NodeMap(path) })
		regions[i] = path.Child(own.Regions[own.Cities[0].Region].ID)
		cities[i] = own.Mesh.Pos[own.Cities[0].Cell]
	}
	s.showRegion(world, regions[0], cities[0])
	first := onUI(s, world.Calls)
	uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, ux.NewViewItemID)
	other, ok := s.active().(*ux.ViewDockable)
	if !ok {
		t.Fatal("the active document is not another view of the world")
	}
	s.showRegion(other, regions[1], cities[1])
	second := onUI(s, other.Calls)
	// kept returns how many of the maps that a view called for the world still has.
	kept := func(paths []spec.Path) int {
		return onUI(s, func() int {
			count := 0
			for _, path := range paths {
				if world.Wants(path) {
					count++
				}
			}
			return count
		})
	}
	s.False(slices.ContainsFunc(first, func(path spec.Path) bool { return slices.Contains(second, path) }),
		"the views call for the same map")
	s.Equal(len(first), kept(first), "a map that the view behind keeps was let go with room for it")

	// With the world's own view in front and over the limit by a byte, one map goes, which is one that only the other
	// view calls for.
	s.activate(world)
	s.waitForMap()
	behind := onUI(s, func() []weak.Pointer[gen.Map] {
		maps := make([]weak.Pointer[gen.Map], len(second))
		for i, path := range second {
			maps[i] = weak.Make(world.NodeMap(path))
		}
		return maps
	})
	s.True(s.Do(func() {
		*ux.RegionLimit = world.HeldSize() - 1
		ux.LimitRegions()
	}))
	s.Equal(len(second)-1, kept(second), "not just one of the maps that only the view behind calls for went")
	s.Equal(len(first), kept(first), "a map that the view in front calls for was let go")
	runtime.GC()
	runtime.GC()
	for i, path := range second {
		if !onUI(s, func() bool { return world.Wants(path) }) {
			s.True(behind[i].Value() == nil, "something still holds the map of %s, which was let go", path)
		}
	}

	// In front again with room for no more, the other view has its map once more, which one that it does not call for
	// makes room for.
	s.True(s.Do(func() { *ux.RegionLimit = world.HeldSize() }))
	s.activate(other)
	s.arrive(other)
	s.Equal(len(second), kept(second))
	s.True(kept(first) < len(first), "the maps that only the view behind calls for were all kept")

	// With room for every map, those that the other view alone kept go when it is closed.
	s.True(s.Do(func() {
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
	}))
	s.press(unison.KeyW)
	s.Equal(1, len(s.titles()))
	s.False(onUI(s, func() bool { return world.Wants(regions[1]) }), "the map that the closed view kept is still kept")
}

// TestWorldTabDrawsFinerMapsWithinTheLimit pins that the tab of a world shows the maps of the continents in view and
// that of no region while all of the world is in view, that zoomed in on a region it calls for that region's map and
// asks for none while there is no room for one, that once there is room it says that maps are on their way until they
// are there, with no button to cancel, shows the region's map and, zoomed in on a village of it, names that under the
// mouse, and that zoomed back out it lets the maps of the regions go.
func TestWorldTabDrawsFinerMapsWithinTheLimit(t *testing.T) {
	// The limit and whether finer maps are shown are changed on the UI thread, and put back once the session has ended.
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	view := d.MapView()
	// shown returns the paths of the maps that the tab shows along with the world's, in order, less the coarse maps of
	// regions, which it calls for from further out.
	shown := func() []spec.Path {
		return onUI(s, func() []spec.Path {
			paths := make([]spec.Path, 0, len(view.Beside()))
			for _, one := range view.Beside() {
				if !one.Coarse() {
					paths = append(paths, one.Path)
				}
			}
			return paths
		})
	}
	// regions returns those of the paths that are of regions.
	regions := func(paths []spec.Path) []spec.Path {
		return slices.DeleteFunc(slices.Clone(paths), func(path spec.Path) bool { return path.Level() != level.Region })
	}
	arrive := func() { s.arrive(world) }
	s.Equal(0, len(shown()))
	s.True(s.Do(func() {
		ux.FinerMaps = true
		ux.LimitRegions()
	}))
	arrive()
	every := make([]spec.Path, len(m.Continents))
	for i := range m.Continents {
		every[i] = spec.WorldPath.Child(m.Continents[i].ID)
	}
	slices.Sort(every)
	s.Equal(every, shown())

	// With room for the maps of the continents alone, zooming in on a region calls for its map and asks for none.
	continentPath := spec.WorldPath.Child(m.Continents[0].ID)
	continent := onUI(s, func() *gen.Map { return world.NodeMap(continentPath) })
	region := &continent.Regions[continent.Cities[0].Region]
	regionPath := continentPath.Child(region.ID)
	s.True(s.Do(func() {
		*ux.RegionLimit = 0
		for _, path := range every {
			*ux.RegionLimit += world.NodeSize(path)
		}
	}))
	at := func(p sphere.Vec3) geom.Point { return s.spot(view, p) }
	for range 3 {
		s.Wheel(at(region.Center), geom.NewPoint(0, 1000), mod.None)
	}
	s.waitForMap()
	calls := onUI(s, world.Calls)
	s.True(slices.Contains(calls, regionPath), "the view does not call for the map of the region that it is zoomed in on")
	for _, path := range regions(calls) {
		s.False(onUI(s, func() bool { return world.Wants(path) }), "%s was asked for with no room for it", path)
	}
	s.Equal(every, shown())

	// waiting returns how full the bar is that the tab shows while maps that its view calls for are on their way, or
	// -1 if it shows no such thing. It is for the UI thread.
	waiting := func() float32 {
		bars := uxtest.PanelsOfType[*unison.ProgressBar](d)
		if len(bars) != 1 || !slices.ContainsFunc(uxtest.PanelsOfType[*unison.Label](d), func(l *unison.Label) bool {
			return l.String() == "Generating more detail…"
		}) {
			return -1
		}
		return bars[0].Current()
	}
	s.Equal(float32(-1), onUI(s, waiting))
	var bar float32
	var cancel bool
	s.True(s.Do(func() {
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
		bar = waiting()
		cancel = slices.ContainsFunc(uxtest.PanelsOfType[*unison.Button](d), func(b *unison.Button) bool {
			return b.Text.String() == "Cancel"
		})
	}))
	s.True(bar > 0 && bar < 1, "with the map of the continent there and those of its regions to come, the bar is at %v", bar)
	s.False(cancel, "the maps that the view calls for have a button to cancel them")
	arrive()
	s.Equal(float32(-1), onUI(s, waiting))
	s.True(slices.Contains(shown(), regionPath), "the map of the region is not shown")
	own := onUI(s, func() *gen.Map { return world.NodeMap(regionPath) })
	if len(own.Settlements) == 0 {
		t.Fatal("the region has no settlements")
	}
	place := &own.Settlements[len(own.Settlements)-1]
	for range 4 {
		s.Wheel(at(own.Mesh.Pos[place.Cell]), geom.NewPoint(0, 1000), mod.None)
	}
	arrive()
	s.MouseMove(at(own.Mesh.Pos[place.Cell]), mod.None)
	panel(s, d, func(l *unison.Label) bool { return containsAll(l.String(), "°", place.Name) })
	uxtest.Capture(t, s.HeadlessScreen, "finer")

	s.True(s.Do(view.ZoomToFit))
	s.waitForMap()
	s.Equal(every, shown())
	for _, path := range regions(calls) {
		s.False(onUI(s, func() bool { return world.Wants(path) }), "%s is kept though the view is zoomed out", path)
	}
}

// TestWorldTabDrawsByOverviews pins that the tab of a world has the overview of every region of each continent in view
// cut once the maps that its view calls for are there, and none while there is no room for the map of a region, that it
// says how many are left while they are cut, with no button to cancel, that it draws by those that it has, that a city
// which is selected is ringed where the overview of its region has it, and that a picture which was being drawn when
// an overview came is shown until there is one with the overview.
func TestWorldTabDrawsByOverviews(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	// The world has little land, and so few regions, and their maps are coarse, since that of every one of them is
	// generated.
	small := spec.New("world", gen.Version)
	small.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	small.World.MeshLevel.Region = new(8)
	small.World.OceanFraction = new(0.95)
	file := filepath.Join(t.TempDir(), "world"+spec.Extension)
	check.New(t).NoError(small.Save(file))
	s := start(t, file)
	d, m := s.waitForMap()
	world := d.World()
	view := d.MapView()
	// refining returns how many overviews the row under the map says are left to cut, or -1 if it says no such thing.
	// It is for the UI thread.
	refining := func() int {
		for _, label := range uxtest.PanelsOfType[*unison.Label](d) {
			var left int
			if _, err := fmt.Sscanf(label.String(), "Refining the far view: %d regions to go…", &left); err == nil {
				return left
			}
		}
		return -1
	}

	// With room for the map of one continent alone, the view has the map of the one nearest its middle, and calls for
	// the overviews of its regions.
	var path, other spec.Path
	s.True(s.Do(func() {
		ux.FinerMaps = true
		ux.LimitRegions()
		path, other = world.Calls()[0], world.Calls()[1]
	}))
	uxtest.WaitFor(t, s.HeadlessScreen, "the map of the first continent", func() bool {
		if world.NodeMap(path) == nil {
			return false
		}
		*ux.RegionLimit = world.NodeSize(path)
		ux.LimitRegions()
		return true
	})
	uxtest.WaitFor(t, s.HeadlessScreen, "the map of the other continent to be let go", func() bool {
		return !world.Wants(other) && view.Drawn()
	})
	continent := onUI(s, func() *gen.Map { return world.NodeMap(path) })
	var cutting bool
	s.True(s.Do(func() {
		ux.LimitRegions()
		cutting = world.Cutting()
	}))
	s.Equal(len(continent.Regions), len(onUI(s, world.OverviewCalls)))
	s.False(cutting, "an overview is cut with no room for the map of its region")
	s.Equal(-1, onUI(s, refining))

	// With room, the map of the other continent comes first.
	var coming bool
	s.True(s.Do(func() {
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
		coming = world.Wants(other) && world.NodeMap(other) == nil
		cutting = world.Cutting()
	}))
	s.True(coming, "the map of the other continent is not on its way")
	s.False(cutting, "an overview is cut while a map that the view calls for is on its way")
	var left int
	var cancel bool
	uxtest.WaitFor(t, s.HeadlessScreen, "the tab to say that overviews are being cut", func() bool {
		left = refining()
		cancel = slices.ContainsFunc(uxtest.PanelsOfType[*unison.Button](d), func(b *unison.Button) bool {
			return b.Text.String() == "Cancel"
		})
		return left > 0
	})
	s.False(cancel, "the overviews have a button to cancel them")
	uxtest.WaitFor(t, s.HeadlessScreen, "every overview that the view calls for to be cut and drawn by", func() bool {
		return len(view.Overviews()) == len(world.OverviewCalls()) && refining() < 0 && view.Drawn()
	})
	regions := 0
	for i := range m.Continents {
		regions += len(onUI(s, func() *gen.Map { return world.NodeMap(spec.WorldPath.Child(m.Continents[i].ID)) }).Regions)
	}
	all := onUI(s, view.Overviews)
	s.Equal(regions, len(all))
	s.True(left <= regions, "%d of %d overviews were left to cut", left, regions)

	// A city stands where the overview of its region has it, which is not at the cell that the continent's map has it
	// in.
	var city spec.Path
	var site sphere.Vec3
	for _, o := range all {
		for _, one := range o.Cities {
			if one.At != o.Parent.Mesh.Pos[o.Parent.Cities[one.City].Cell] {
				city, site = o.Path.Child(o.Parent.Cities[one.City].ID), one.At
			}
		}
	}
	if city == "" {
		t.Fatal("every city is at a cell of its continent's map")
	}
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, city) }))
	s.Equal([]sphere.Vec3{site}, onUI(s, view.Highlight).Spots)
	s.waitForMap()

	// A picture of the maps without the overviews is being drawn when the overviews come.
	var release func()
	t.Cleanup(func() {
		if release != nil {
			s.Do(release)
		}
	})
	beside := onUI(s, view.Beside)
	s.True(s.Do(func() {
		release = ux.HoldPictures()
		view.SetBeside(beside, nil)
	}))
	uxtest.WaitFor(t, s.HeadlessScreen, "a picture to be started", view.Drawing)
	s.True(s.Do(func() {
		view.SetBeside(beside, all)
		release()
		release = ux.HoldPictures()
	}))
	var drawnBy int
	uxtest.WaitFor(t, s.HeadlessScreen, "the picture that was being drawn to be shown", func() bool {
		var ok bool
		drawnBy, ok = view.PicturedOverviews()
		return ok
	})
	s.Equal(0, drawnBy)
	s.True(s.Do(func() {
		release()
		release = nil
	}))
	s.waitForMap()
	drawnBy, _ = view.PicturedOverviews()
	s.Equal(len(all), drawnBy)
}

// TestWorldTabDrawsByCoarseMaps pins that the tab of a world whose view is in on a region, though not as far as it
// calls for the region's map at, has a coarse map of the region cut and shows it, that the coarse maps count toward
// the limit and are let go before the map of their continent, that the world lets go of them once the view is back
// out, that in again it shows the coarse map which is then read, and that further in it shows the region's own map in
// place of that, which the world then lets go.
func TestWorldTabDrawsByCoarseMaps(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	// A coarse map that has been let go is read from where the maps that are generated are kept.
	keepMaps(t)
	// The world has one small continent, whose cells a view of all of it shows too near each other to keep a coarse
	// map for, and its regions have a coarse map at one level.
	small := spec.New("world", gen.Version)
	small.World.MeshLevel.World = new(spec.MinWorldMeshLevel)
	small.World.MeshLevel.Continent = new(8)
	small.World.MeshLevel.Region = new(10)
	small.World.OceanFraction = new(0.97)
	file := filepath.Join(t.TempDir(), "world"+spec.Extension)
	check.New(t).NoError(small.Save(file))
	s := start(t, file)
	d, _ := s.waitForMap()
	world := d.World()
	view := d.MapView()
	s.True(s.Do(func() {
		ux.FinerMaps = true
		ux.LimitRegions()
	}))
	s.arrive(world)
	continentPath := onUI(s, world.Calls)[0]
	continent := onUI(s, func() *gen.Map { return world.NodeMap(continentPath) })
	region := &continent.Regions[len(continent.Regions)-1]
	regionPath := continentPath.Child(region.ID)
	levels := gen.CoarseLevels(&continent.Params)
	s.Equal(1, len(levels))
	// zoomIn turns the wheel over the middle of the region until the view shows the cells of the continent's map at
	// least the given number of points apart, which a turn no more than doubles.
	zoomIn := func(points float64) {
		for onUI(s, func() bool {
			shown := view.View()
			apart, ok := shown.Apart(sphere.Spacing(continent.Mesh.Level))
			return ok && apart < points
		}) {
			s.Wheel(s.spot(view, region.Center), geom.NewPoint(0, 1000), mod.None)
		}
	}
	// coarse returns the coarse map of the region that the view shows, or nil if it shows none. It is for the UI
	// thread.
	coarse := func() *gen.Map {
		for _, m := range view.Beside() {
			if m.Path == regionPath && m.Coarse() {
				return m
			}
		}
		return nil
	}

	// A view that calls for the region's map once it shows those cells 3 points apart calls for the coarse map at half
	// that.
	zoomIn(1.5)
	uxtest.WaitFor(t, s.HeadlessScreen, "the coarse map of the region to be cut and drawn", func() bool {
		return coarse() != nil && view.Drawn()
	})
	s.Equal(levels[0], onUI(s, coarse).Mesh.Level)
	s.False(onUI(s, func() bool { return world.Wants(regionPath) }), "the map of the region is kept for a coarse map of it")

	// With room for the map of the continent alone, the coarse maps go and it stays.
	var left int
	var kept bool
	s.True(s.Do(func() {
		*ux.RegionLimit = world.HeldSize()
		ux.LimitRegions()
		left = len(world.CoarseMaps())
		kept = world.NodeMap(continentPath) != nil
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
	}))
	s.Equal(0, left)
	s.True(kept, "the map of the continent was let go before the coarse maps of its regions")
	uxtest.WaitFor(t, s.HeadlessScreen, "the coarse map of the region to be shown again", func() bool {
		return coarse() != nil && view.Drawn()
	})

	s.True(s.Do(view.ZoomToFit))
	uxtest.WaitFor(t, s.HeadlessScreen, "the coarse maps to be let go", func() bool { return len(world.CoarseMaps()) == 0 })

	uxtest.WaitFor(t, s.HeadlessScreen, "the coarse map of the region to be kept with the maps that are generated",
		func() bool { return world.CoarseAtHand(regionPath, levels[0]) })
	zoomIn(1.5)
	uxtest.WaitFor(t, s.HeadlessScreen, "the coarse map of the region to be read and drawn", func() bool {
		return coarse() != nil && view.Drawn()
	})

	zoomIn(3)
	s.arrive(world)
	own := onUI(s, func() *gen.Map { return world.NodeMap(regionPath) })
	s.True(own != nil && slices.Contains(onUI(s, view.Beside), own), "the map of the region is not shown")
	s.Nil(onUI(s, coarse), "the coarse map of the region is shown along with the region's own")
	s.False(slices.Contains(onUI(s, world.CoarseMaps), regionPath), "the world keeps a coarse map of a region that it has the map of")
}

// TestMapsAreGeneratedSeveralAtOnce pins that a world has the maps that its view calls for generated at once, the
// nearest to the middle of the view first, and no more of them than there are places for or than there is room for
// while they are on their way, that it has its overviews cut likewise, in the places and the room that are left, and
// that a view which moves on stops what it no longer calls for: the overviews of a continent that it no longer shows,
// whose places the maps that it now calls for take, and the maps of the regions that it is no longer in on.
func TestMapsAreGeneratedSeveralAtOnce(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, _ := s.waitForMap()
	world := d.World()
	view := d.MapView()
	// onWay returns what the map of a node counts for while it is generated, which is half as much again as it is
	// taken to need for a continent and two and a quarter times as much for a region. It is for the UI thread.
	onWay := func(path spec.Path) int64 {
		need := world.Need(path)
		if path.Level() == level.Region {
			return need * 9 / 4
		}
		return need + need/2
	}
	sorted := func(paths []spec.Path) []spec.Path { return slices.Sorted(slices.Values(paths)) }
	regions := func(paths []spec.Path) []spec.Path {
		return slices.DeleteFunc(slices.Clone(paths), func(path spec.Path) bool { return path.Level() != level.Region })
	}

	// A map that is begun in a call on the UI thread is still on its way when the call looks, since it is on that
	// thread that the world takes a map which is done.
	var calls, alone, cramped, both []spec.Path
	s.True(s.Do(func() {
		*ux.AtOnce = 1
		ux.FinerMaps = true
		ux.LimitRegions()
		calls = world.Calls()
		alone = world.GeneratingNodes()
		if len(calls) != 2 {
			return
		}
		*ux.AtOnce = 2
		*ux.RegionLimit = onWay(calls[0]) + onWay(calls[1]) - 1
		ux.LimitRegions()
		cramped = world.GeneratingNodes()
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
		both = world.GeneratingNodes()
		// One at a time from here, so that no overview is cut before showContinents has the last of the continents.
		*ux.AtOnce = 1
	}))
	if len(calls) != 2 {
		t.Fatalf("the view calls for the maps of %d continents", len(calls))
	}
	s.Equal(calls[:1], alone, "with one place")
	s.Equal(calls[:1], cramped, "with two places and room for less than two maps that are on their way")
	s.Equal(sorted(calls), both, "with two places and room")

	s.showContinents(world)
	var lack, crampedCuts, cuts, stayed, near, begun, back []spec.Path
	var gone spec.Path
	s.True(s.Do(func() {
		// An overview that was cut before showContinents left no room for one is not cut again.
		have := view.Overviews()
		for _, path := range world.OverviewCalls() {
			if !slices.ContainsFunc(have, func(o *gen.Overview) bool { return o.Path == path }) {
				lack = append(lack, path)
			}
		}
		if len(lack) < 3 {
			return
		}
		*ux.AtOnce = 3
		*ux.RegionLimit = world.HeldSize() + onWay(lack[0]) + onWay(lack[1]) + onWay(lack[2]) - 1
		ux.LimitRegions()
		// Those that are on their way count when the world is looked at again.
		ux.LimitRegions()
		crampedCuts = world.Cuts()
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
		cuts = world.Cuts()

		// The view moves in on a city of the continent that the region nearest its middle is not of, as far as it
		// goes.
		gone = lack[0].Parent()
		stay := world.Calls()[0]
		if stay == gone {
			stay = world.Calls()[1]
		}
		own := world.NodeMap(stay)
		shown := view.View()
		x, y, _ := shown.Projection.Forward(own.Mesh.Pos[own.Cities[0].Cell])
		px, py := shown.Pixel(x, y)
		city := geom.NewPoint(float32(px), float32(py)).Div(s.Scale())
		for range 40 {
			view.MouseWheelCallback(city, geom.NewPoint(0, 1000), mod.None)
		}
		ux.LimitRegions()
		stayed = world.Cuts()
		near = regions(world.Calls())
		begun = world.GeneratingNodes()

		view.ZoomToFit()
		ux.LimitRegions()
		back = world.GeneratingNodes()
		// Nothing is left on its way.
		ux.FinerMaps = false
		ux.LimitRegions()
	}))
	if len(lack) < 3 {
		t.Fatalf("the view calls for %d overviews that the world lacks", len(lack))
	}
	s.Equal(sorted(lack[:2]), crampedCuts, "with three places and room for less than three maps that are on their way")
	s.Equal(sorted(lack[:3]), cuts, "with three places and room")
	kept := 0
	for _, path := range lack[:3] {
		if path.Parent() != gone {
			kept++
			s.True(slices.Contains(stayed, path), "the overview of %s was stopped with its continent in view", path)
		}
	}
	s.False(slices.ContainsFunc(stayed, func(path spec.Path) bool { return path.Parent() == gone }),
		"an overview is still being cut for a continent that the view no longer shows")
	s.True(len(near) != 0, "the view calls for the map of no region")
	s.Equal(sorted(near[:min(len(near), 3-kept)]), begun, "the maps in the places of the overviews that were stopped")
	// An overview that is cut from a map which is on its way for the view has no other generated for it.
	count := len(begun)
	for _, path := range stayed {
		if !slices.Contains(begun, path) {
			count++
		}
	}
	s.True(count <= 3, "%d maps are on their way with three places", count)
	s.Equal(0, len(regions(back)), "a map is still on its way for a view that no longer calls for it")
}

// TestSettingsLimitTheMapCache pins that the maps a world generates are kept in the directory for them, and that the
// settings window sets how much room they may take, which is saved, deletes them all when that is none, refuses what
// is not a number of gigabytes, and applies what has been typed when it is closed.
func TestSettingsLimitTheMapCache(t *testing.T) {
	dir := t.TempDir()
	uxtest.Swap(t, &ux.MapCacheDir, dir)
	s := start(t, writeWorld(t, "world"))
	s.waitForMap()
	kept := func() bool {
		found := false
		s.NoError(filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
			found = found || err == nil && !d.IsDir()
			return nil
		}))
		return found
	}
	uxtest.WaitFor(t, s.HeadlessScreen, "the world's map to be kept", kept)
	uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, unison.PreferencesItemID)
	wnd := onUI(s, ux.SettingsWindow)
	if wnd == nil {
		t.Fatal("the settings window did not open")
	}
	field := panel(s, wnd.Content(), func(f *unison.Field) bool { return f.Accessibility.Name == "Map cache (GB)" })
	s.Equal(strconv.Itoa(settings.DefaultMapCacheGB), onUI(s, field.Text))
	uxtest.Capture(t, s.HeadlessScreen, "settings")
	uxtest.EnterText(s.HeadlessScreen, field, "0")
	uxtest.WaitFor(t, s.HeadlessScreen, "the kept maps to be deleted", func() bool { return !kept() })
	uxtest.EnterText(s.HeadlessScreen, field, "many")
	s.Equal("0", onUI(s, field.Text))
	uxtest.EnterText(s.HeadlessScreen, field, "8")
	s.Equal("8", onUI(s, field.Text))
	s.Equal(8, settings.Load(settings.Path).MapCacheGB)

	s.click(field)
	s.press(unison.KeyA)
	s.Type("16")
	s.True(onUI(s, wnd.AttemptClose), "the settings window refused to close")
	s.True(onUI(s, ux.SettingsWindow) == nil, "the settings window is still open")
	s.Equal(16, settings.Load(settings.Path).MapCacheGB)
}

// TestSettingsChooseTheUnits pins that the units chosen in the settings window are saved, and are what the inspector,
// the line below a map and the legend of a map then show their measures in.
func TestSettingsChooseTheUnits(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	shown := func(name string) string {
		t.Helper()
		field := panel(s, ux.Workspace.Inspector, func(f *unison.Field) bool { return f.Accessibility.Name == name })
		return onUI(s, field.Text)
	}
	s.Equal("6371", shown("Radius (km)"))
	s.click(scaleBox(s, d))
	legendIn := func(unit string) {
		t.Helper()
		uxtest.WaitFor(t, s.HeadlessScreen, "the legend to be in"+unit,
			func() bool { return strings.HasSuffix(d.MapView().LegendShown(), unit) })
	}
	legendIn(" km")
	uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, unison.PreferencesItemID)
	wnd := onUI(s, ux.SettingsWindow)
	if wnd == nil {
		t.Fatal("the settings window did not open")
	}
	popup := panel(s, wnd.Content(), func(*unison.PopupMenu[units.System]) bool { return true })
	uxtest.ChoosePopupItem(t, s.HeadlessScreen, popup, slices.Index(units.Systems, units.USCustomary))
	uxtest.Capture(t, s.HeadlessScreen, "settings-units")
	s.Equal(units.USCustomary, settings.Load(settings.Path).Units)
	s.Equal("3958.756", shown("Radius (mi)"))
	legendIn(" mi")
	s.True(onUI(s, wnd.AttemptClose), "the settings window refused to close")

	s.MouseMove(s.cellPoint(d.MapView(), highest(m, 0)), mod.None)
	readout := panel(s, d, func(l *unison.Label) bool { return containsAll(l.String(), "°", m.Continents[0].Name) })
	text := onUI(s, readout.String)
	s.True(containsAll(text, " ft", "°F", "in/year"), text)
	uxtest.Capture(t, s.HeadlessScreen, "units")
}

// TestFinerMapsFollowTheirWorld pins that the maps of the continents that the tab of a world shows are generated again
// when the world is.
func TestFinerMapsFollowTheirWorld(t *testing.T) {
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, before := s.waitForMap()
	world := d.World()
	view := d.MapView()
	s.showContinents(world)
	s.Equal(len(before.Continents), len(onUI(s, view.Beside)))

	// A map that is generated afresh, as one of a world that has changed this much is, needs room for what it holds
	// meanwhile, which is half as much again.
	s.True(s.Do(func() { *ux.RegionLimit += *ux.RegionLimit / 2 }))
	s.enter(oceanField, "65")
	s.waitForMap()
	uxtest.WaitFor(t, s.HeadlessScreen, "the maps of the continents to be generated again and drawn",
		func() bool { return !world.Pending() && view.Drawn() })
	after := onUI(s, view.Map)
	s.True(after != before)
	s.True(len(onUI(s, view.Beside)) != 0, "the tab shows the map of no continent of the world as it is now")
	for i := range after.Continents {
		path := spec.WorldPath.Child(after.Continents[i].ID)
		if m := onUI(s, func() *gen.Map { return world.NodeMap(path) }); m != nil {
			s.True(m.Parent == after, "the map of %s is of the world as it was", path)
		}
	}
}

// TestToolbarLooksCarryOver pins that the toolbar changes what its own map view draws, and what the views of documents
// opened later start with, but not those of the ones already open.
func TestToolbarLooksCarryOver(t *testing.T) {
	s := start(t, writeWorld(t, "other"), writeWorld(t, "world"))
	d, _ := s.waitForMap()
	view := d.MapView()
	started := s.pixels(view)

	popup := panel(s, d, func(*unison.PopupMenu[style.Style]) bool { return true })
	uxtest.ChoosePopupItem(t, s.HeadlessScreen, popup, slices.Index(style.Styles, style.Elevation))
	s.waitForMap()
	restyled := s.pixels(view)
	s.False(bytes.Equal(started.Pix, restyled.Pix), "the map looks the same in another style")

	s.click(panel(s, d, func(b *unison.CheckBox) bool { return b.Text.String() == overlay.Graticule.String() }))
	s.waitForMap()
	s.False(bytes.Equal(restyled.Pix, s.pixels(view).Pix), "the overlay is not drawn")
	s.click(globeBox(s, d))
	s.click(scaleBox(s, d))
	uxtest.WaitFor(t, s.HeadlessScreen, "the legend to be drawn", func() bool { return view.LegendShown() != "" })
	uxtest.Capture(t, s.HeadlessScreen, "toolbar")

	later := writeWorld(t, "later")
	s.True(s.Do(func() { ux.OpenFile(later) }))
	s.True(onUI(s, func() bool {
		next := s.active().MapView()
		return next.Style() == style.Elevation && next.Overlays() == view.Overlays() &&
			next.Overlays().Has(overlay.Graticule) && next.Globe() && next.Legend()
	}))
	other, ok := s.document("other").(ux.MapDockable)
	s.True(ok)
	s.True(onUI(s, func() bool {
		return other.MapView().Style() == style.DefaultStyle && !other.MapView().Overlays().Has(overlay.Graticule) &&
			!other.MapView().Globe() && !other.MapView().Legend()
	}))
}

// globeBox returns the check box of a document's toolbar that has its map shown on a globe.
func globeBox(s *session, d unison.Paneler) *unison.CheckBox {
	s.t.Helper()
	return panel(s, d, func(b *unison.CheckBox) bool { return b.Text.String() == "Globe" })
}

// scaleBox returns the check box of a document's toolbar that gives its map a legend of distance.
func scaleBox(s *session, d unison.Paneler) *unison.CheckBox {
	s.t.Helper()
	return panel(s, d, func(b *unison.CheckBox) bool { return b.Text.String() == "Scale" })
}

// TestLegendFollowsTheZoomAtOnce pins that a map view has no legend until its toolbar gives it one, and that the
// legend is of the view as it is and not of the picture that it shows: zooming in has it give a shorter distance
// before there is a picture of the new view.
func TestLegendFollowsTheZoomAtOnce(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, _ := s.waitForMap()
	view := d.MapView()
	s.Equal("", onUI(s, view.LegendShown))
	s.click(scaleBox(s, d))
	uxtest.WaitFor(t, s.HeadlessScreen, "the legend to be drawn", func() bool { return view.LegendShown() != "" })
	before := onUI(s, view.LegendShown)
	s.True(strings.HasSuffix(before, " km"), before)
	uxtest.Capture(t, s.HeadlessScreen, "legend")

	release := s.holdPictures()
	// Three presses zoom in by more than any two round distances that follow one another differ by.
	zoomIn := panel(s, d, func(b *unison.Button) bool { return b.Text.String() == "+" })
	for range 3 {
		s.click(zoomIn)
	}
	uxtest.WaitFor(t, s.HeadlessScreen, "the legend to change", func() bool { return view.LegendShown() != before })
	s.False(onUI(s, view.Drawn), "there is a picture of the new view")
	after := onUI(s, view.LegendShown)
	s.True(strings.HasSuffix(after, " km"), after)
	release()
	s.waitForMap()
	s.Equal(after, onUI(s, view.LegendShown))
	uxtest.Capture(t, s.HeadlessScreen, "legend-zoomed")
}

// TestGlobeTurnsAndTurnsBack pins that a globe follows the mouse that drags it, that its compass then shows north as
// no longer straight up, that a click on the compass turns the globe about its middle until it is, and that fitting
// the globe puts it back as it started. A flat map of the world has no compass. The screen is dense enough that the
// pictures drawn while the globe turns are coarse ones, which the one drawn afterward is not.
func TestGlobeTurnsAndTurnsBack(t *testing.T) {
	s := startScaled(t, 2, writeWorld(t, "world"))
	d, _ := s.waitForMap()
	view := d.MapView()
	compass := view.Compass()
	hidden := func() bool { return compass.Hidden }
	s.True(onUI(s, hidden), "a flat map of the world has a compass")
	s.click(globeBox(s, d))
	s.waitForMap()
	s.False(onUI(s, hidden), "a globe has no compass")
	s.Equal(render.North{}, onUI(s, view.CompassNorth))
	fitted := onUI(s, view.View)
	_, ok := fitted.Projection.(*render.Orthographic)
	s.True(ok, "the map is not on a globe")
	started := s.pixels(view)
	under := func(offset geom.Point) sphere.Vec3 {
		shown := onUI(s, view.View)
		p, found := shown.Projection.Inverse(shown.Plane(float64(offset.X*s.Scale()), float64(offset.Y*s.Scale())))
		s.True(found, "%v is off the globe", offset)
		return p
	}

	from := geom.NewPoint(200, 300)
	to := geom.NewPoint(330, 240)
	grabbed := under(from)
	s.MouseDown(s.PanelPoint(view, from), unison.ButtonLeft, mod.None)
	s.MouseMove(s.PanelPoint(view, to), mod.None)
	s.True(under(to).Sub(grabbed).Length() < 1e-6, "the globe did not follow the mouse")
	// Letting go only once the coarse picture is there leaves nothing but that to have the full one drawn.
	uxtest.WaitFor(t, s.HeadlessScreen, "the turned globe to be drawn", view.Drawn)
	s.MouseUp(s.PanelPoint(view, to), unison.ButtonLeft, mod.None)
	s.waitForMap()
	s.False(bytes.Equal(started.Pix, s.pixels(view).Pix), "the globe looks the same after being turned")
	s.True(math.Abs(onUI(s, view.CompassNorth).Angle) > 0.01, "the compass has north straight up on the turned globe")
	uxtest.Capture(t, s.HeadlessScreen, "globe")

	middle := geom.NewPoint(float32(fitted.Width), float32(fitted.Height)).Div(2 * s.Scale())
	faced := under(middle)
	s.click(compass)
	s.True(under(middle).Sub(faced).Length() < 1e-6, "the click on the compass moved what is at the middle of the globe")
	s.waitForMap()
	s.True(math.Abs(onUI(s, view.CompassNorth).Angle) < 1e-9, "the click on the compass left north leaning")
	uxtest.Capture(t, s.HeadlessScreen, "globe-north-up")

	s.click(panel(s, d, func(b *unison.Button) bool { return b.Text.String() == "Fit" }))
	s.Equal(fitted, onUI(s, view.View))
	s.waitForMap()
	s.True(bytes.Equal(started.Pix, s.pixels(view).Pix), "the globe does not look as it did to begin with")
}

// TestToolbarZooms pins what the zoom buttons do to the view.
func TestToolbarZooms(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, _ := s.waitForMap()
	view := d.MapView()
	press := func(title string) {
		t.Helper()
		s.click(panel(s, d, func(b *unison.Button) bool { return b.Text.String() == title }))
	}
	fitted := onUI(s, view.View)
	press("+")
	press("+")
	zoomed := onUI(s, view.View)
	s.True(math.Abs(zoomed.Scale/fitted.Scale-2.25) < 1e-9)
	press("−")
	s.True(math.Abs(onUI(s, view.View).Scale/fitted.Scale-1.5) < 1e-9)
	press("Fit")
	s.Equal(fitted, onUI(s, view.View))
}

// TestMouseMovesTheMap pins that the wheel zooms about the mouse and that dragging takes the map along with it, on the
// flat map of a world that is zoomed in, which is drawn about its middle and so has a compass.
func TestMouseMovesTheMap(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, _ := s.waitForMap()
	view := d.MapView()
	compass := view.Compass()
	hidden := func() bool { return compass.Hidden }
	s.True(onUI(s, hidden), "the flat map of a world that shows all of it has a compass")
	// Close enough in that the limits on panning don't come into it.
	s.True(s.Do(func() { view.Zoom(8) }))
	s.waitForMap()
	s.False(onUI(s, hidden), "the flat map of a world that is zoomed in has no compass")
	s.Equal(render.North{}, onUI(s, view.CompassNorth))
	under := func(offset geom.Point) sphere.Vec3 {
		shown := onUI(s, view.View)
		p, ok := shown.Projection.Inverse(shown.Plane(float64(offset.X*s.Scale()), float64(offset.Y*s.Scale())))
		s.True(ok)
		return p
	}

	at := geom.NewPoint(150, 120)
	p := under(at)
	scale := onUI(s, view.View).Scale
	s.Wheel(s.PanelPoint(view, at), geom.NewPoint(0, 1), mod.None)
	s.True(onUI(s, view.View).Scale > scale, "turning the wheel up should enlarge the map")
	s.True(under(at).Sub(p).Length() < 1e-9, "the wheel moved what is under the mouse")

	// Until there is a picture of the map about its new middle, the last one is shown where the map has gone.
	s.waitForMap()
	before := s.pixels(view)
	release := s.holdPictures()
	to := geom.NewPoint(230, 90)
	s.Drag(s.PanelPoint(view, at), s.PanelPoint(view, to), 4)
	s.True(under(to).Sub(p).Length() < 1e-9, "the map did not follow the mouse")
	moved := s.pixels(view)
	dx, dy := int((to.X-at.X)*s.Scale()), int((to.Y-at.Y)*s.Scale())
	var same, all int
	for y := max(-dy, 0) + 8; y < before.Rect.Dy()-max(dy, 0)-8; y += 16 {
		for x := max(-dx, 0) + 8; x < before.Rect.Dx()-max(dx, 0)-8; x += 16 {
			was, is := before.NRGBAAt(x, y), moved.NRGBAAt(x+dx, y+dy)
			all++
			apart := math.Abs(float64(was.R)-float64(is.R)) + math.Abs(float64(was.G)-float64(is.G)) +
				math.Abs(float64(was.B)-float64(is.B))
			if apart < 60 {
				same++
			}
		}
	}
	s.True(all > 100 && same > all*8/10, "%d of %d pixels of the last picture moved with the map", same, all)
	release()
	s.waitForMap()
}

// TestReadoutFollowsTheMouse pins that the line below the map describes what is under the mouse, and only while the
// mouse is over the map.
func TestReadoutFollowsTheMouse(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	s.MouseMove(s.cellPoint(d.MapView(), highest(m, 0)), mod.None)
	name := m.Continents[0].Name
	readout := panel(s, d, func(l *unison.Label) bool { return containsAll(l.String(), "°", name) })
	uxtest.Capture(t, s.HeadlessScreen, "readout")
	sea := deepest(m)
	s.MouseMove(s.cellPoint(d.MapView(), sea), mod.None)
	text := onUI(s, readout.String)
	s.True(containsAll(text, "°", m.Biome[sea].String()), text)
	s.False(containsAll(text, name), text)
	s.MouseMove(s.PanelCenter(ux.Workspace.Navigator), mod.None)
	s.Equal("", onUI(s, readout.String))
}

// TestTextWrapsInANarrowTab pins that the notice above the map and the line below it go on to more lines as their tab
// narrows, rather than being cut short.
func TestTextWrapsInANarrowTab(t *testing.T) {
	s := start(t, writeWorldOfVersion(t, "world", gen.Version+1))
	d, m := s.waitForMap()
	s.MouseMove(s.cellPoint(d.MapView(), highest(m, 0)), mod.None)
	labels := map[string]*unison.Label{
		"notice":  panel(s, d, func(l *unison.Label) bool { return containsAll(l.String(), versionNotice) }),
		"readout": panel(s, d, func(l *unison.Label) bool { return containsAll(l.String(), "°", m.Continents[0].Name) }),
	}
	heights := func(navigatorWidth float32) map[string]float32 {
		s.True(s.Do(func() { ux.Workspace.TopDock.RootDockLayout().SetDividerPosition(navigatorWidth) }))
		return onUI(s, func() map[string]float32 {
			result := make(map[string]float32, len(labels))
			for name, label := range labels {
				result[name] = label.FrameRect().Height
			}
			return result
		})
	}
	wide := heights(40)
	uxtest.Capture(t, s.HeadlessScreen, "wide")
	narrow := heights(900)
	uxtest.Capture(t, s.HeadlessScreen, "narrow")
	for name := range labels {
		s.True(narrow[name] > wide[name], "the %s is %v tall, no taller than the %v it was", name, narrow[name],
			wide[name])
	}
}

// TestExportImage pins that the command writes what the tab shows, at the size it is shown, and that it remembers the
// directory apart from the one for worlds.
func TestExportImage(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	dir := t.TempDir()
	s.NoError(os.Mkdir(filepath.Join(dir, "maps"), 0o700))
	s.True(s.Do(func() { settings.Global().SetLastDir(settings.ImagesLastDirKey, dir) }))
	s.waitForMap()
	worldsDir := onUI(s, func() string { return settings.Global().LastDir(settings.WorldsLastDirKey) })
	export := func(name, offer string) {
		t.Helper()
		d, _ := s.waitForMap()
		uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, ux.ExportImageItemID)
		s.Equal(offer+".png", uxtest.AnswerSaveDialog(t, s.HeadlessScreen, name))
		s.Nil(uxtest.Dialog(s.HeadlessScreen))
		f, err := os.Open(filepath.Join(dir, "maps", filepath.Base(name)+".png"))
		s.NoError(err)
		config, err := png.DecodeConfig(f)
		s.NoError(err)
		s.NoError(f.Close())
		view := onUI(s, d.MapView().View)
		s.True(view.Width > 100 && view.Height > 100)
		s.Equal(image.Pt(view.Width, view.Height), image.Pt(config.Width, config.Height))
	}
	export("maps/whole", "world")
	s.Equal(filepath.Join(dir, "maps"),
		onUI(s, func() string { return settings.Global().LastDir(settings.ImagesLastDirKey) }))
	s.Equal(worldsDir, onUI(s, func() string { return settings.Global().LastDir(settings.WorldsLastDirKey) }))
}

// TestExportImageNeedsAMap pins that the command does nothing while the active document has no map.
func TestExportImageNeedsAMap(t *testing.T) {
	s := start(t)
	s.press(unison.KeyN) // At the default level of detail, so that there is ample time to cancel it
	d := s.active()
	s.click(panel(s, d, func(b *unison.Button) bool { return b.Text.String() == "Cancel" }))
	s.False(onUI(s, d.World().Generating))
	s.Nil(onUI(s, d.MapView().Map))
	uxtest.ChooseMenuItem(t, s.HeadlessScreen, ux.Workspace.Window, ux.ExportImageItemID)
	s.Nil(uxtest.Dialog(s.HeadlessScreen))
}

// TestSavingUpdatesTheGeneratorVersion pins that a world from another version of the generator says so until it is
// saved, which records this version, and that it is not taken for a change the user made.
func TestSavingUpdatesTheGeneratorVersion(t *testing.T) {
	filePath := writeWorldOfVersion(t, "world", gen.Version+1)
	s := start(t, filePath)
	d, _ := s.waitForMap()
	notices := func() int {
		return onUI(s, func() int {
			return len(slices.DeleteFunc(uxtest.PanelsOfType[*unison.Label](d),
				func(l *unison.Label) bool { return !containsAll(l.String(), versionNotice) }))
		})
	}
	uxtest.Capture(t, s.HeadlessScreen, "notice")
	s.Equal(1, notices())
	s.False(s.modified(d))
	s.press(unison.KeyS)
	s.Equal(0, notices())
	saved, err := spec.Load(nil, filePath)
	s.NoError(err)
	s.Equal(gen.Version, saved.GenVersion)
}
