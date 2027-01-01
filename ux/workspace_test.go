// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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

// TestNavigatorOpensContinents pins that the navigator lists a world's continents once there are any, that activating
// one goes to its only tab, and that the tab closes along with the world.
func TestNavigatorOpensContinents(t *testing.T) {
	s := start(t, writeWorld(t, "world"), writeWorld(t, "zebra"))
	_, other := s.waitForMap()
	world := s.document("world")
	s.activate(world)
	_, m := s.waitForMap()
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

	name := m.Continents[1].Name
	for range 2 {
		row := onUI(s, func() geom.Rect { return table.CellFrame(2, 0) })
		s.DoubleClick(s.PanelPoint(table, row.Center()))
		s.Equal([]string{"world", name, "zebra"}, s.titles())
		s.Equal(name, s.activeTitle())
		uxtest.Capture(t, s.HeadlessScreen, "continent")
		s.activate(world)
	}

	s.press(unison.KeyW)
	s.Equal([]string{"zebra"}, s.titles())
}

// TestDoubleClickingTheMapOpensWhatIsThere pins that double-clicking a world's map opens the continent under the
// mouse, if any, and that double-clicking a continent's opens the region, in a tab that shows the region's own map
// framed on the region, which zoomed in on a village names it under the mouse, and that the navigator and the
// inspector follow, where the region can be renamed and generated afresh. The world keeps the region's map up to date
// for as long as the tab is open, and no longer.
func TestDoubleClickingTheMapOpensWhatIsThere(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	s.DoubleClick(s.cellPoint(d.MapView(), deepest(m)))
	s.Equal([]string{"world"}, s.titles())
	s.DoubleClick(s.cellPoint(d.MapView(), highest(m, 1)))
	s.Equal([]string{"world", m.Continents[1].Name}, s.titles())
	continentPath := spec.WorldPath.Child(m.Continents[1].ID)
	s.Equal(continentPath, s.active().NodePath())

	// The continent's map has the cell that was double-clicked, which is well clear of the sea there too.
	tab, own := s.waitForMap()
	top := own.Mesh.Carried(int32(highest(m, 1)))
	region := &own.Regions[own.Region[top]]
	s.DoubleClick(s.cellPoint(tab.MapView(), int(top)))
	s.Equal([]string{"world", own.Name, region.Name}, s.titles())
	part, shown := s.waitForMap()
	regionPath := continentPath.Child(region.ID)
	s.Equal(regionPath, part.NodePath())
	s.Equal(regionPath, shown.Path)
	s.True(shown.Parent == own, "the map of the region is not made from the one its continent's tab shows")
	view := onUI(s, part.MapView().View)
	middle, ok := view.Projection.Inverse(view.Plane(float64(view.Width)/2, float64(view.Height)/2))
	s.True(ok)
	s.True(middle.Sub(region.Center).Length() < 1e-9, "the map is not framed on the region")
	// The village is the smallest that the tab shows, which it does not if the village is on one of the region's
	// islands.
	var village *gen.Settlement
	for i := len(shown.Settlements) - 1; i >= 0 && village == nil; i-- {
		x, y, found := view.Projection.Forward(shown.Mesh.Pos[shown.Settlements[i].Cell])
		px, py := view.Pixel(x, y)
		if found && px > 0 && py > 0 && px < float64(view.Width) && py < float64(view.Height) {
			village = &shown.Settlements[i]
		}
	}
	if village == nil {
		t.Fatal("the tab shows none of the region's settlements")
	}
	// A village is marked, and so named, from as far in as the view goes.
	for range 3 {
		s.Wheel(s.cellPoint(part.MapView(), int(village.Cell)), geom.NewPoint(0, 1000), mod.None)
	}
	s.waitForMap()
	s.MouseMove(s.cellPoint(part.MapView(), int(village.Cell)), mod.None)
	panel(s, part, func(l *unison.Label) bool { return containsAll(l.String(), village.Name, region.Name, own.Name) })
	uxtest.Capture(t, s.HeadlessScreen, "region")

	// The navigator has the region selected, so a name given in the inspector is the region's, and activating one of
	// its cities there goes to the region's tab.
	s.Equal([]spec.Path{part.NodePath()}, onUI(s, func() []spec.Path {
		rows := ux.Workspace.Navigator.Table().SelectedRows(false)
		paths := make([]spec.Path, len(rows))
		for i, row := range rows {
			paths[i] = row.Path()
		}
		return paths
	}))
	s.enter("Name", "Westmarch")
	_, renamed := s.waitForMap()
	s.Equal(regionPath, renamed.Path)
	s.True(renamed != shown)
	s.Equal([]string{"world", own.Name, "Westmarch"}, s.titles())
	s.click(panel(s, ux.Workspace.Inspector, func(b *unison.Button) bool { return b.Text.String() == "Generate Afresh" }))
	s.Equal(1, onUI(s, d.World().Spec).Nodes[regionPath].Reroll)
	_, renamed = s.waitForMap()
	s.activate(d)
	s.True(s.Do(func() { d.World().OpenNode(regionPath.Child("s1")) }))
	s.Equal("Westmarch", s.activeTitle())

	// Closing the tab lets go of the region's map, which is generated afresh when the region is opened again.
	kept := func(path spec.Path) *gen.Map { return onUI(s, func() *gen.Map { return d.World().NodeMap(path) }) }
	s.True(kept(regionPath) == renamed)
	s.press(unison.KeyW)
	s.Equal([]string{"world", own.Name}, s.titles())
	s.True(kept(regionPath) == nil, "the map of the region was kept")
	s.True(kept(continentPath) != nil, "the map of the continent was not kept")
	s.True(s.Do(func() { d.World().OpenNode(regionPath) }))
	_, again := s.waitForMap()
	s.Equal(regionPath, again.Path)
	s.True(again != renamed, "the map of the region outlived its tab")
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
// away again, and that a tab draws no line around the node that it is itself for.
func TestSelectingInTheNavigatorShowsWhatIsSelected(t *testing.T) {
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

	// The tab of a continent draws a line around a region of it that is selected and a ring around a city, but nothing
	// around the continent.
	path := spec.WorldPath.Child(m.Continents[at].ID)
	s.True(s.Do(func() { d.World().OpenNode(path) }))
	tab, own := s.waitForMap()
	s.Equal(0, s.highlit(tab.MapView()))
	city := &own.Cities[0]
	region := path.Child(own.Regions[city.Region].ID)
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(d.World(), region) }))
	around := s.highlit(tab.MapView())
	s.True(around > 100, "no line is drawn around the region")
	uxtest.Capture(t, s.HeadlessScreen, "selected-region")
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(d.World(), region.Child(city.ID)) }))
	ring := s.highlit(tab.MapView())
	s.True(ring > 20 && ring < around, "no ring is drawn around the city")
	uxtest.Capture(t, s.HeadlessScreen, "selected-city")

	// Going back to a tab selects its row again, which is not the user's doing and so leaves its map as it was.
	s.True(s.Do(func() { tab.MapView().Zoom(8) }))
	zoomed = onUI(s, tab.MapView().View).Scale
	s.activate(d)
	s.activate(tab)
	s.Equal(path, onUI(s, func() spec.Path { return ux.Workspace.Navigator.Table().SelectedRows(false)[0].Path() }))
	s.Equal(zoomed, onUI(s, tab.MapView().View).Scale)
}

// TestSettlementsAreAddedRemovedAndRenamed pins that the menu of a region's map removes the settlement under the mouse
// and adds one there, which the navigator then selects, and that the inspector puts back one that was removed, changes
// one that was added, takes it out again and adds one to the region that is selected. What is done to a village leaves
// the maps above the region's as they were.
func TestSettlementsAreAddedRemovedAndRenamed(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	continentPath := spec.WorldPath.Child(m.Continents[1].ID)
	s.True(s.Do(func() { world.OpenNode(continentPath) }))
	_, own := s.waitForMap()
	regionPath := continentPath.Child(own.Regions[own.Cities[0].Region].ID)
	s.True(s.Do(func() { world.OpenNode(regionPath) }))
	tab, shown := s.waitForMap()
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
	selected := func() []spec.Path {
		return onUI(s, func() []spec.Path {
			rows := ux.Workspace.Navigator.Table().SelectedRows(false)
			paths := make([]spec.Path, len(rows))
			for i, row := range rows {
				paths[i] = row.Path()
			}
			return paths
		})
	}
	inspector := ux.Workspace.Inspector
	button := func(name string) *unison.Button {
		return panel(s, inspector, func(b *unison.Button) bool { return b.Accessibility.Name == name })
	}
	// The menu has an item for each kind of settlement to add, then a separator, then the one to remove what is there,
	// once the tab is zoomed in on the cell as far as it goes, where its view marks every kind.
	const village, removal = 0, 4
	choose := func(cell int32, item int) {
		view := tab.MapView()
		s.True(s.Do(view.ZoomToFit))
		for range 3 {
			s.Wheel(s.cellPoint(view, int(cell)), geom.NewPoint(0, 1000), mod.None)
		}
		s.waitForMap()
		uxtest.ChooseContextItem(t, s.HeadlessScreen, ux.Workspace.Window, s.cellPoint(view, int(cell)), item)
		_, shown = s.waitForMap()
	}

	// A village that is removed stays in the navigator, where the inspector puts it back.
	choose(there.Cell, removal)
	s.Nil(find(there.ID))
	s.Equal(map[spec.Path]spec.Node{regionPath.Child(there.ID): {Removed: true}}, onUI(s, world.Spec).Nodes)
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, regionPath.Child(there.ID)) }))
	s.Equal([]spec.Path{regionPath.Child(there.ID)}, selected())
	s.click(panel(s, inspector, func(b *unison.CheckBox) bool { return b.Accessibility.Name == "Removed" }))
	_, shown = s.waitForMap()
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
	_, shown = s.waitForMap()
	s.Equal("Newtown", find("p1").Name)
	// None of this has had the maps of the world and of the continent generated again.
	s.True(onUI(s, d.MapView().Map) == m, "the map of the world was generated again")
	s.True(onUI(s, func() *gen.Map { return world.NodeMap(continentPath) }) == own,
		"the map of the continent was generated again")
	uxtest.ChoosePopupItem(t, s.HeadlessScreen,
		panel(s, inspector, func(*unison.PopupMenu[settlement.Kind]) bool { return true }), int(settlement.Town))
	_, shown = s.waitForMap()
	s.Equal(settlement.Town, find("p1").Kind)
	s.enter("Population", "12,345")
	_, shown = s.waitForMap()
	s.Equal(12345, find("p1").Population)
	lat, lon := shown.Mesh.Pos[there.Cell].LatLon()
	s.enter("Latitude (°)", strconv.FormatFloat(lat, 'f', 4, 64))
	s.enter("Longitude (°)", strconv.FormatFloat(lon, 'f', 4, 64))
	_, shown = s.waitForMap()
	s.Equal(there.Cell, find("p1").Cell)
	uxtest.Capture(t, s.HeadlessScreen, "settlement")
	s.click(button("Remove Settlement"))
	_, shown = s.waitForMap()
	s.Nil(find("p1"))
	s.Equal(0, len(onUI(s, world.Spec).Nodes))

	// The inspector adds a village to the region that is selected, which undoing takes away again.
	s.True(s.Do(func() { ux.Workspace.Navigator.SelectNode(world, regionPath) }))
	s.click(button("Add Settlement"))
	_, shown = s.waitForMap()
	s.Equal([]spec.Path{added}, selected())
	s.Equal(settlement.Village, find("p1").Kind)
	s.press(unison.KeyZ)
	_, shown = s.waitForMap()
	s.Nil(find("p1"))
}

// TestRegionsOverTheLimitAreLetGo pins that the maps of the regions whose tabs are behind others are let go, the one
// that was in front the longest ago first, until those that are left take no more memory than the limit, that nothing
// then keeps such a map from being freed, that the tab stays open and has the map again once it is in front, and that
// the map of the region in front is kept even when it alone is over the limit.
func TestRegionsOverTheLimitAreLetGo(t *testing.T) {
	// The limit is changed on the UI thread, and put back once the session has ended.
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	continentPath := spec.WorldPath.Child(m.Continents[0].ID)
	s.True(s.Do(func() { world.OpenNode(continentPath) }))
	_, own := s.waitForMap()
	if len(own.Regions) < 3 {
		t.Fatalf("the continent has %d regions", len(own.Regions))
	}
	var paths [3]spec.Path
	var tabs [3]ux.MapDockable
	for i := range paths {
		paths[i] = continentPath.Child(own.Regions[i].ID)
		s.True(s.Do(func() { world.OpenNode(paths[i]) }))
		tabs[i], _ = s.waitForMap()
	}
	kept := func() [3]bool {
		return onUI(s, func() (has [3]bool) {
			for i, path := range paths {
				has[i] = world.NodeMap(path) != nil
			}
			return has
		})
	}
	limit := func(bytes func() int64) { s.True(s.Do(func() { *ux.RegionLimit = bytes() })) }
	s.Equal([3]bool{true, true, true}, kept())
	first := onUI(s, func() weak.Pointer[gen.Map] { return weak.Make(world.NodeMap(paths[0])) })

	// With room for two of the maps and none of the tabs in front, the one that was in front first goes.
	limit(func() int64 { return world.NodeSize(paths[1]) + world.NodeSize(paths[2]) })
	s.activate(d)
	s.Equal([3]bool{false, true, true}, kept())
	runtime.GC()
	runtime.GC()
	s.True(first.Value() == nil, "something still holds the map that was let go")

	limit(func() int64 { return 1 })
	s.activate(tabs[1])
	s.Equal([3]bool{false, true, false}, kept())

	s.activate(tabs[0])
	_, shown := s.waitForMap()
	s.Equal(paths[0], shown.Path)
	s.Equal([3]bool{true, false, false}, kept())
	s.Equal(5, len(s.titles()))
}

// TestNeighborsAreShownWithinTheLimit pins that a region's tab shows the maps of the regions beside it that are in
// view, and of no others, once its Neighbors box is checked, which is saved, that it says how many of them there are
// for as long as one is on its way, that those maps are let go when there is room for the region's own alone, whether
// its tab is in front or not, that nothing then keeps one from being freed and none is asked for, that they come back
// when there is room again, that none is shown that the view has too small to make anything of, that those that
// zooming out brings into view are shown too, and that none is shown or kept once the box is unchecked.
func TestNeighborsAreShownWithinTheLimit(t *testing.T) {
	// The limits are changed on the UI thread, and put back once the session has ended.
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	uxtest.Swap(t, ux.NeighborWidth, *ux.NeighborWidth)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	continentPath := spec.WorldPath.Child(m.Continents[0].ID)
	s.True(s.Do(func() { world.OpenNode(continentPath) }))
	_, continent := s.waitForMap()
	regionPath := continentPath.Child(continent.Regions[0].ID)
	s.True(s.Do(func() { world.OpenNode(regionPath) }))
	opened, _ := s.waitForMap()
	tab, ok := opened.(*ux.NodeDockable)
	s.True(ok)
	view := tab.MapView()
	// beside returns the paths of the maps shown beside the region's, in order.
	beside := func() []spec.Path {
		return onUI(s, func() []spec.Path {
			paths := make([]spec.Path, 0, len(view.Beside()))
			for _, one := range view.Beside() {
				paths = append(paths, one.Path)
			}
			slices.Sort(paths)
			return paths
		})
	}
	// kept returns how many of the maps the world keeps generated.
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
	// shown waits for the tab to show the maps of all the regions in view beside its own, and returns their paths.
	shown := func() []spec.Path {
		uxtest.WaitFor(t, s.HeadlessScreen, "the maps of the neighbors to be generated and drawn", func() bool {
			return len(view.Beside()) != 0 && len(view.Beside()) == len(tab.InView()) && view.Drawn()
		})
		return beside()
	}
	limit := func(bytes func() int64) {
		s.True(s.Do(func() { *ux.RegionLimit = bytes() }))
		s.activate(d)
		s.activate(tab)
	}
	s.Equal(0, len(beside()))
	s.Equal(0, len(onUI(s, tab.InView)))

	box := panel(s, tab, func(b *unison.CheckBox) bool { return b.Text.String() == "Neighbors" })
	s.click(box)
	around := shown()
	wanted := onUI(s, tab.InView)
	slices.Sort(wanted)
	s.Equal(wanted, around)
	for _, path := range around {
		s.Equal(continentPath, path.Parent())
		s.NotEqual(regionPath, path)
	}
	s.True(len(around) < len(continent.Regions)-1, "every region of the continent is shown, in view or not")
	s.True(onUI(s, func() bool { return settings.Global().MapNeighbors }), "the choice is not saved")

	// waiting returns how full the bar is that the tab shows while maps to be shown beside its own are on their way,
	// or -1 if it shows no such thing. It is for the UI thread.
	waiting := func() float32 {
		bars := uxtest.PanelsOfType[*unison.ProgressBar](tab)
		if len(bars) != 1 || !slices.ContainsFunc(uxtest.PanelsOfType[*unison.Label](tab), func(l *unison.Label) bool {
			return l.String() == "Generating the neighbors…"
		}) {
			return -1
		}
		return bars[0].Current()
	}
	// With room for all but one of them, none is on its way. Once there is room for that one too, the tab says how
	// many of them there are, with no button to cancel, until none is in view or all of them are there.
	s.Equal(float32(-1), onUI(s, waiting))
	s.True(s.Do(func() {
		*ux.RegionLimit = world.NodeSize(regionPath)
		for _, path := range around[1:] {
			*ux.RegionLimit += world.NodeSize(path)
		}
		ux.LimitRegions()
	}))
	s.Equal(around[1:], beside())
	s.Equal(float32(-1), onUI(s, waiting))
	var bar, unseen float32
	var cancel bool
	s.True(s.Do(func() {
		*ux.RegionLimit = math.MaxInt64
		ux.LimitRegions()
		bar = waiting()
		cancel = slices.ContainsFunc(uxtest.PanelsOfType[*unison.Button](tab), func(b *unison.Button) bool {
			return b.Text.String() == "Cancel"
		})
		width := *ux.NeighborWidth
		*ux.NeighborWidth = 1e9
		ux.LimitRegions()
		unseen = waiting()
		*ux.NeighborWidth = width
		ux.LimitRegions()
	}))
	s.Equal(float32(float64(len(around)-1)/float64(len(around))), bar)
	s.False(cancel, "the maps of the neighbors have a button to cancel them")
	s.Equal(float32(-1), unseen)
	s.Equal(around, shown())
	s.Equal(float32(-1), onUI(s, waiting))

	// With room for the region's map alone and its tab behind another, the maps beside it go and its own stays.
	first := onUI(s, func() weak.Pointer[gen.Map] { return weak.Make(world.NodeMap(around[0])) })
	s.True(s.Do(func() { *ux.RegionLimit = world.NodeSize(regionPath) }))
	s.activate(d)
	s.Equal(0, kept(around))
	runtime.GC()
	runtime.GC()
	s.True(first.Value() == nil, "something still holds the map of a neighbor that was let go")
	s.activate(tab)
	s.Equal(0, len(beside()))
	s.Equal(0, kept(around))
	s.True(onUI(s, func() bool { return world.NodeMap(regionPath) != nil }), "the region's own map was let go")

	limit(func() int64 { return math.MaxInt64 })
	s.Equal(around, shown())

	// They go when there is no longer room for them, though they are in view of the tab in front.
	s.True(s.Do(func() {
		*ux.RegionLimit = world.NodeSize(regionPath)
		ux.LimitRegions()
	}))
	s.Equal(0, len(beside()))
	s.Equal(0, kept(around))
	s.True(onUI(s, func() bool { return world.NodeMap(regionPath) != nil }), "the region's own map was let go")
	limit(func() int64 { return math.MaxInt64 })
	s.Equal(around, shown())

	// A world this coarse has no region small enough to be left out, so the width that one has to have is changed.
	width := onUI(s, func() float64 { return *ux.NeighborWidth })
	s.True(s.Do(func() { *ux.NeighborWidth = 1e9 }))
	limit(func() int64 { return math.MaxInt64 })
	s.Equal(0, len(beside()))
	s.True(s.Do(func() { *ux.NeighborWidth = width }))
	limit(func() int64 { return math.MaxInt64 })
	s.Equal(around, shown())

	s.click(panel(s, tab, func(b *unison.Button) bool { return b.Accessibility.Name == "Zoom Out" }))
	more := shown()
	s.True(len(more) > len(around), "zooming out brings no more regions into view")

	s.click(box)
	s.Equal(0, len(beside()))
	s.Equal(0, kept(more))
}

// TestWorldTabDrawsFinerMapsWithinTheLimit pins that the tab of a world shows the maps of the continents in view and
// of no region while all of the world is in view, that zoomed in on a region it calls for that region's map and asks
// for none while there is no room for one, that once there is room it says that maps are on their way until they are
// there, with no button to cancel, shows the region's map and, zoomed in on a village of it, names that under the
// mouse, and that zoomed back out it lets the maps of the regions go.
func TestWorldTabDrawsFinerMapsWithinTheLimit(t *testing.T) {
	// The limit and whether finer maps are shown are changed on the UI thread, and put back once the session has ended.
	uxtest.Swap(t, ux.RegionLimit, *ux.RegionLimit)
	s := start(t, writeWorld(t, "world"))
	d, m := s.waitForMap()
	world := d.World()
	view := d.MapView()
	// shown returns the paths of the maps that the tab shows along with the world's, in order.
	shown := func() []spec.Path {
		return onUI(s, func() []spec.Path {
			paths := make([]spec.Path, 0, len(view.Beside()))
			for _, one := range view.Beside() {
				paths = append(paths, one.Path)
			}
			return paths
		})
	}
	// regions returns those of the paths that are of regions.
	regions := func(paths []spec.Path) []spec.Path {
		return slices.DeleteFunc(slices.Clone(paths), func(path spec.Path) bool { return path.Level() != level.Region })
	}
	// arrive waits for the tab to show the map of every node that its view calls for.
	arrive := func() {
		uxtest.WaitFor(t, s.HeadlessScreen, "the maps that the view calls for to be generated and drawn", func() bool {
			for _, path := range world.Calls() {
				if world.NodeMap(path) == nil {
					return false
				}
			}
			return len(world.Calls()) != 0 && view.Drawn()
		})
	}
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
	// at returns where on the screen the view shows a point of the unit sphere.
	at := func(p sphere.Vec3) geom.Point {
		return s.PanelPoint(view, onUI(s, func() geom.Point {
			now := view.View()
			x, y, ok := now.Projection.Forward(p)
			s.True(ok)
			px, py := now.Pixel(x, y)
			return geom.NewPoint(float32(px), float32(py)).Div(s.Scale())
		}))
	}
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

	// The map of a continent that has been opened is kept whatever the limit is. With no room for any other map, the
	// view has the map of that continent alone, and calls for the overviews of its regions.
	path := spec.WorldPath.Child(m.Continents[0].ID)
	s.True(s.Do(func() { world.OpenNode(path) }))
	_, continent := s.waitForMap()
	s.activate(d)
	var cutting bool
	s.True(s.Do(func() {
		*ux.RegionLimit = 0
		ux.FinerMaps = true
		ux.LimitRegions()
		cutting = world.Cutting()
	}))
	s.Equal(len(continent.Regions), len(onUI(s, world.OverviewCalls)))
	s.False(cutting, "an overview is cut with no room for the map of its region")
	s.Equal(-1, onUI(s, refining))

	// With room, the map of the other continent comes first.
	other := spec.WorldPath.Child(m.Continents[1].ID)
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

// TestContinentTabsFollowTheirWorld pins that the tab of a continent comes to show the continent's own map, which
// names its regions and cities under the mouse, that it generates the map again when its world is, and that it closes
// if the continent is no longer there.
func TestContinentTabsFollowTheirWorld(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	world, before := s.waitForMap()
	s.True(s.Do(func() { world.World().OpenNode(spec.WorldPath.Child(before.Continents[0].ID)) }))
	tab, own := s.waitForMap()
	s.True(tab != world)
	s.Equal(tab.NodePath(), own.Path)
	s.True(own.Parent == before)
	city := &own.Cities[0]
	s.MouseMove(s.cellPoint(tab.MapView(), int(city.Cell)), mod.None)
	panel(s, tab, func(l *unison.Label) bool {
		return containsAll(l.String(), city.Name, own.Regions[city.Region].Name, own.Name)
	})
	uxtest.Capture(t, s.HeadlessScreen, "continent-map")

	s.enter(oceanField, "65")
	still, after := s.waitForMap()
	s.True(still == tab, "the tab of the continent is no longer the active one")
	s.Equal(tab.NodePath(), after.Path)
	s.True(after.Parent != before)
	s.True(after.Parent == onUI(s, world.MapView().Map))

	s.enter(oceanField, "100")
	uxtest.WaitFor(t, s.HeadlessScreen, "the world to be generated", func() bool { return !world.World().Generating() })
	s.Equal([]string{"world"}, s.titles())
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
	uxtest.Capture(t, s.HeadlessScreen, "toolbar")

	later := writeWorld(t, "later")
	s.True(s.Do(func() { ux.OpenFile(later) }))
	s.True(onUI(s, func() bool {
		next := s.active().MapView()
		return next.Style() == style.Elevation && next.Overlays() == view.Overlays() &&
			next.Overlays().Has(overlay.Graticule) && next.Globe()
	}))
	other, ok := s.document("other").(ux.MapDockable)
	s.True(ok)
	s.True(onUI(s, func() bool {
		return other.MapView().Style() == style.DefaultStyle && !other.MapView().Overlays().Has(overlay.Graticule) &&
			!other.MapView().Globe()
	}))
}

// globeBox returns the check box of a document's toolbar that has its map shown on a globe.
func globeBox(s *session, d unison.Paneler) *unison.CheckBox {
	s.t.Helper()
	return panel(s, d, func(b *unison.CheckBox) bool { return b.Text.String() == "Globe" })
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

// TestExportImage pins that the command writes what the tab shows, at the size it is shown, for a continent as well as
// a world, and that it remembers the directory apart from the one for worlds.
func TestExportImage(t *testing.T) {
	s := start(t, writeWorld(t, "world"))
	dir := t.TempDir()
	s.NoError(os.Mkdir(filepath.Join(dir, "maps"), 0o700))
	s.True(s.Do(func() { settings.Global().SetLastDir(settings.ImagesLastDirKey, dir) }))
	world, m := s.waitForMap()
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

	s.True(s.Do(func() { world.World().OpenNode(spec.WorldPath.Child(m.Continents[0].ID)) }))
	export("part", m.Continents[0].Name)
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
