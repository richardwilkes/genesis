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
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/role"
)

const (
	// wheelZoomRate is how fast the mouse wheel zooms: the natural logarithm of the factor for each point that it would
	// have scrolled by.
	wheelZoomRate = 0.003
	// maxWheelZoom is the largest factor a single turn of the mouse wheel can zoom by.
	maxWheelZoom = 2.0
	// hoverReach is how near to a place the mouse has to be for the place to be taken as what is under it, in points.
	hoverReach = 6
	// turningPixels is the most pixels a picture of a globe has while the globe is being turned, when it matters more
	// that the picture is soon ready than that it is sharp.
	turningPixels = 1000000
	// movedSide is how far from the middle of the last picture of the flat map of a world the points lie that say how
	// the map has turned and grown since, as a part of half of the picture's shorter side.
	movedSide = 0.5
)

// MapFrames holds the part of a map to show when zoomed to fit, both as a flat map and on a globe. The views may be of
// any size, since they are scaled to the panel.
type MapFrames struct {
	Flat  render.View
	Globe render.View
	// Cells is the angle, in radians, between the middles of the finest cells that the map has to show, which sets how
	// far in it can be zoomed. There is no limit if it is 0.
	Cells float64
}

// MapView is a panel that shows a map, either flat or on a globe. Dragging a flat map moves it and dragging a globe
// turns it, and the mouse wheel zooms either. A compass at its top right shows which way north lies, unless the map is
// one that always has north straight up, and a legend at its bottom left how far it is across the map, if it is to
// have one.
type MapView struct {
	unison.Panel
	// HoverCallback is called with a line that describes the point of the map under the mouse, each time that may have
	// changed. The line is empty when there is no such point.
	HoverCallback func(text string)
	// OpenCallback is called with the path of the continent that a double-click on the map is on or, if the view
	// already shows that continent as large as fits or larger, of the region, if the maps say which.
	OpenCallback func(path spec.Path)
	// ViewCallback is called once the part of the map that the panel shows has changed.
	ViewCallback func()
	// menuCallback is called for the contextual menu for a point of the unit sphere that the map shows, given what
	// describes the map and how near to a place the point has to be to be taken for it, in radians. It returns nil if
	// there is nothing to offer there.
	menuCallback func(readout *mapReadout, p sphere.Vec3, reach float64) unison.Menu
	readout      *mapReadout
	compass      *compass
	// highlight is what the map draws attention to, or nil, and wantedHighlight what it should. The two differ while
	// a view waits to be shown, since what is selected and the view that shows it appear together.
	highlight       *render.Highlight
	wantedHighlight *render.Highlight
	revealing       *revealed     // What has yet to be brought into view, or nil
	awaited         *awaited      // The view that waits to be shown, or nil
	picture         *unison.Image // The last picture drawn, or nil if there is none or it could not be drawn
	pictured        picturing     // What picture shows
	wanted          picturing     // What it should show, other than for the view, which port has
	frames          MapFrames
	port            viewport
	told            render.View // The view that ViewCallback was last called for
	mouse           geom.Point
	legendShown     string // What the legend said when the panel was last drawn, or nothing if it had none
	legend          bool
	globe           bool
	hovering        bool
	dragging        bool
	drawing         bool // True while another goroutine is drawing a picture
}

// revealed is the part of the sphere within an angle, in radians, of a point of it, which a view is to be brought
// into, or to fit if fit is true.
type revealed struct {
	center sphere.Vec3
	radius float64
	fit    bool
}

// awaited is a view that takes the place of the one shown once there is a picture of it, along with what it was made
// to bring into view. Until then nothing changes, so the map is never shown as the old picture moved to where the new
// one is going to be.
type awaited struct {
	port     viewport
	revealed revealed
}

// picturing is everything the picture of a map depends on.
type picturing struct {
	scene    *render.Scene
	view     render.View
	overlays render.Overlays
	look     style.Style
}

func (p *picturing) draw() (*unison.Image, error) {
	return render.Picture(p.scene, p.look, &p.view, p.overlays)
}

// serves reports whether a picture of this can be shown for one of other until that is drawn: they are the same, or
// differ only in the overviews and the coarse maps that their scenes have, which come faster than pictures are drawn.
func (p *picturing) serves(other *picturing) bool {
	if *p == *other {
		return true
	}
	if p.scene == nil || other.scene == nil {
		return false
	}
	same := *p
	same.scene = other.scene
	return same == *other && slices.Equal(wholeMaps(p.scene), wholeMaps(other.scene))
}

// wholeMaps returns the maps that a scene was made from, less the coarse maps.
func wholeMaps(scene *render.Scene) []*gen.Map {
	return slices.DeleteFunc(slices.Clone(scene.Maps()), (*gen.Map).Coarse)
}

// drawPicture draws the picture that a map view shows. It is a variable so that a test can hold a picture back.
var drawPicture = (*picturing).draw

// NewMapView creates a MapView, which has no map to begin with. It shows a globe if globe is true and a flat map
// otherwise.
func NewMapView(frames *MapFrames, globe bool, look style.Style, overlays render.Overlays) *MapView {
	v := &MapView{
		wanted: picturing{look: look, overlays: overlays},
		frames: *frames,
		globe:  globe,
	}
	v.port = newViewport(v.frame(), frames.Cells)
	v.Self = v
	v.compass = newCompass(v)
	v.AddChild(v.compass)
	v.FrameChangeCallback = v.compass.place
	v.SetFocusable(true)
	v.SetSizer(func(_ geom.Size) (minSize, prefSize, maxSize geom.Size) {
		prefSize = geom.NewSize(800, 400)
		return geom.NewSize(50, 50), prefSize, unison.MaxSize(prefSize)
	})
	v.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		VAlign: align.Fill,
		HGrab:  true,
		VGrab:  true,
	})
	v.Accessibility.Role = role.Image
	v.Accessibility.Name = i18n.Text("Map")
	v.DrawCallback = v.draw
	v.UpdateCursorCallback = func(_ geom.Point) *unison.Cursor {
		if v.dragging {
			return unison.MoveCursor()
		}
		return unison.ArrowCursor()
	}
	v.MouseDownCallback = v.mouseDown
	v.MouseDragCallback = v.mouseDrag
	v.MouseUpCallback = v.mouseUp
	v.MouseEnterCallback = v.mouseMove
	v.MouseMoveCallback = v.mouseMove
	v.MouseExitCallback = func() bool {
		v.hovering = false
		v.updateHover()
		return true
	}
	v.MouseWheelCallback = v.mouseWheel
	v.ContextMenuCallback = func(where geom.Point) unison.Menu {
		if p, ok := v.pointAt(where); ok && v.menuCallback != nil && v.readout != nil {
			return v.menuCallback(v.described(), p, v.reach())
		}
		return nil
	}
	return v
}

// SetMap sets the map to show, which is the world's or nil, with none beside it. The part of the projection shown stays
// the same.
func (v *MapView) SetMap(m *gen.Map) {
	if m == nil {
		v.setScene(nil)
	} else {
		v.setScene(render.NewScene(m))
	}
}

// SetBeside sets the maps to show along with the one that SetMap was given, which are those of nodes below its own,
// and the overviews of regions to draw the maps by. What render.NewSceneOver has no place for beside that map is left
// out.
func (v *MapView) SetBeside(beside []*gen.Map, overviews []*gen.Overview) {
	if v.wanted.scene == nil {
		return
	}
	scene := render.NewSceneOver(overviews, v.Map(), beside...)
	if !slices.Equal(scene.Maps(), v.wanted.scene.Maps()) || !slices.Equal(scene.Overviews(), v.wanted.scene.Overviews()) {
		v.setScene(scene)
	}
}

func (v *MapView) setScene(scene *render.Scene) {
	v.wanted.scene = scene
	// The picture of what was shown stays until there is one of this, but must not keep a map from being let go.
	v.pictured.scene = nil
	if scene == nil {
		v.readout = nil
		v.picture = nil
		v.pictured = picturing{}
	} else {
		v.readout = newMapReadout(scene, v.readout)
	}
	v.updateHover()
	v.MarkForRedraw()
}

// SetCells sets the angle, in radians, between the middles of the finest cells that the map has to show, and leaves
// the view where it is unless that is now too far in.
func (v *MapView) SetCells(cells float64) {
	if v.frames.Cells != cells {
		v.frames.Cells = cells
		v.settle()
		v.port.setCells(cells)
		v.updateHover()
		v.MarkForRedraw()
	}
}

// Globe returns true if the map is shown on a globe.
func (v *MapView) Globe() bool {
	return v.globe
}

// SetGlobe sets whether the map is shown on a globe, as it is framed for that.
func (v *MapView) SetGlobe(globe bool) {
	if v.globe != globe {
		v.globe = globe
		v.showFrame()
	}
}

func (v *MapView) frame() *render.View {
	if v.globe {
		return &v.frames.Globe
	}
	return &v.frames.Flat
}

func (v *MapView) showFrame() {
	v.settle()
	v.port.setFrame(v.frame())
	v.compass.describe()
	v.updateHover()
	v.MarkForRedraw()
}

// Legend returns true if the map has a legend of distance.
func (v *MapView) Legend() bool {
	return v.legend
}

// SetLegend sets whether the map has a legend of distance.
func (v *MapView) SetLegend(legend bool) {
	if v.legend != legend {
		v.legend = legend
		v.MarkForRedraw()
	}
}

// View returns the part of the map being shown, sized in the pixels of the display.
func (v *MapView) View() render.View {
	return v.port.view
}

// Map returns the map that SetMap was given, or nil if there is none. It is the first of the maps of the view's scene.
func (v *MapView) Map() *gen.Map {
	if v.wanted.scene == nil {
		return nil
	}
	return v.wanted.scene.Maps()[0]
}

// Style returns the style the map is drawn in.
func (v *MapView) Style() style.Style {
	return v.wanted.look
}

// SetStyle sets the style to draw the map in.
func (v *MapView) SetStyle(look style.Style) {
	v.wanted.look = look
	v.MarkForRedraw()
}

// Overlays returns the overlays drawn over the map.
func (v *MapView) Overlays() render.Overlays {
	return v.wanted.overlays
}

// SetOverlays sets the overlays to draw over the map.
func (v *MapView) SetOverlays(overlays render.Overlays) {
	v.wanted.overlays = overlays
	v.MarkForRedraw()
}

// SetHighlight sets what to draw attention to on the map, which is nothing if it is nil. It shows when the panel is
// next drawn, unless Reveal has a new view on its way, in which case it shows along with that.
func (v *MapView) SetHighlight(highlight *render.Highlight) {
	if v.wantedHighlight != highlight {
		v.wantedHighlight = highlight
		v.MarkForRedraw()
	}
}

// Reveal brings the part of the map within an angle, in radians, of a point of the unit sphere into view, unless all
// of it is there already, by moving the map or turning the globe and, if it would not otherwise fit, making the map
// smaller. The new view is worked out when the panel is next drawn, which is when its size is known, and is shown once
// there is a picture of it.
func (v *MapView) Reveal(center sphere.Vec3, radius float64) {
	v.revealing = &revealed{center: center, radius: radius}
	v.MarkForRedraw()
}

// Fit shows the part of the map within an angle, in radians, of a point of the unit sphere as large as the panel has
// room for, by moving the map or turning the globe and making the map larger or smaller. The new view is worked out
// and shown as that of Reveal is.
func (v *MapView) Fit(center sphere.Vec3, radius float64) {
	v.revealing = &revealed{center: center, radius: radius, fit: true}
	v.MarkForRedraw()
}

// Holder returns the path of the smallest node that has all of the land that the view shows, as far as the maps that
// it has say: a region, a continent, or the world if it shows the land of more than one continent or none at all.
func (v *MapView) Holder() spec.Path {
	if v.readout == nil {
		return spec.WorldPath
	}
	return v.readout.holder(&v.port.view)
}

// showAs has the view show the part of the map that another view does.
func (v *MapView) showAs(other *MapView) {
	v.settle()
	v.port = other.port
	v.compass.describe()
	v.MarkForRedraw()
}

// settle drops whatever view is on its way, for something else that is about to change the one shown.
func (v *MapView) settle() {
	if v.revealing != nil || v.awaited != nil {
		v.revealing = nil
		v.awaited = nil
		v.MarkForRedraw()
	}
}

// adopt shows the view that was waiting to be shown.
func (v *MapView) adopt() {
	v.port = v.awaited.port
	v.awaited = nil
	v.highlight = v.wantedHighlight
	v.updateHover()
}

// Zoom enlarges the map by the factor about the middle of the panel.
func (v *MapView) Zoom(factor float64) {
	v.zoomAbout(factor, float64(v.port.view.Width)/2, float64(v.port.view.Height)/2)
}

// ZoomToFit shows the part of the map that the view frames, which turns a globe back to how it started.
func (v *MapView) ZoomToFit() {
	v.settle()
	v.port.fit()
	v.updateHover()
	v.MarkForRedraw()
}

// FaceNorth turns a globe about its middle until north is straight up there. It does nothing to a flat map.
func (v *MapView) FaceNorth() {
	v.settle()
	if v.port.upright() {
		v.updateHover()
		v.MarkForRedraw()
	}
}

// shown returns what a picture of the map has to show to match the panel. While a globe is being turned, that is a
// picture of fewer pixels, which is stretched to fit.
func (v *MapView) shown() picturing {
	p := v.wanted
	port := &v.port
	if v.awaited != nil {
		port = &v.awaited.port
	}
	p.view = port.view
	p.view.Density = port.density
	if shrink := math.Ceil(math.Sqrt(float64(p.view.Width*p.view.Height) / turningPixels)); shrink > 1 && v.dragging &&
		isGlobe(p.view.Projection) {
		p.view.Width = int(math.Ceil(float64(p.view.Width) / shrink))
		p.view.Height = int(math.Ceil(float64(p.view.Height) / shrink))
		p.view.Scale /= shrink
		p.view.Density /= shrink
	}
	return p
}

func (v *MapView) zoomAbout(factor, px, py float64) {
	v.settle()
	v.port.zoom(factor, px, py)
	v.updateHover()
	v.MarkForRedraw()
}

// syncSize brings the viewport up to date with the size of the panel and the density of the display it is on.
func (v *MapView) syncSize() {
	size := v.ContentRect(true).Size
	density := float64(v.Window().BackingScale().X)
	width := int(math.Ceil(float64(size.Width) * density))
	height := int(math.Ceil(float64(size.Height) * density))
	if width != v.port.view.Width || height != v.port.view.Height || density != v.port.density {
		v.port.resize(width, height, density)
		// A view that was on its way was made for the size the panel had.
		if v.awaited != nil {
			v.revealing = &v.awaited.revealed
			v.awaited = nil
		}
	}
}

func (v *MapView) toPixels(where geom.Point) (px, py float64) {
	return float64(where.X) * v.port.density, float64(where.Y) * v.port.density
}

// pointAt returns the point of the unit sphere shown at a position in the panel. ok is false if there is none.
func (v *MapView) pointAt(where geom.Point) (p sphere.Vec3, ok bool) {
	return v.port.view.Projection.Inverse(v.port.view.Plane(v.toPixels(where)))
}

func (v *MapView) mouseMove(where geom.Point, _ mod.Modifiers) bool {
	v.mouse = where
	v.hovering = true
	v.updateHover()
	return true
}

func (v *MapView) mouseDown(where geom.Point, button, clickCount int, _ mod.Modifiers) bool {
	v.RequestFocus()
	if button != unison.ButtonLeft {
		return false
	}
	if clickCount == 2 && v.OpenCallback != nil && v.readout != nil {
		if p, ok := v.pointAt(where); ok {
			if path, found := v.readout.nodeAt(p, &v.port); found {
				v.OpenCallback(path)
				return true
			}
		}
	}
	v.settle()
	v.port.grab(v.toPixels(where))
	v.dragging = true
	v.UpdateCursorNow()
	return true
}

func (v *MapView) mouseDrag(where geom.Point, _ int, _ mod.Modifiers) bool {
	if !v.dragging {
		return false
	}
	v.port.drag(v.toPixels(where))
	v.mouse = where
	v.updateHover()
	v.MarkForRedraw()
	return true
}

func (v *MapView) mouseUp(_ geom.Point, _ int, _ mod.Modifiers) bool {
	if !v.dragging {
		return false
	}
	v.dragging = false
	v.UpdateCursorNow()
	v.MarkForRedraw() // A globe that was turned has yet to be drawn at its full size
	return true
}

func (v *MapView) mouseWheel(where, delta geom.Point, _ mod.Modifiers) bool {
	factor := math.Exp(float64(delta.Y*unison.MouseWheelMultiplier) * wheelZoomRate)
	px, py := v.toPixels(where)
	v.zoomAbout(min(max(factor, 1/maxWheelZoom), maxWheelZoom), px, py)
	return true
}

// reach returns how near to a place a point has to be to be taken for it, in radians.
func (v *MapView) reach() float64 {
	return hoverReach * v.port.density / v.port.view.Scale
}

// described returns what describes the map, which must have one, told which kinds of place the view marks and which
// units the settings have.
func (v *MapView) described() *mapReadout {
	view := v.port.view
	view.Density = v.port.density
	v.readout.least, _ = render.Marked(v.wanted.scene, &view)
	v.readout.units = settings.Global().Units
	return v.readout
}

func (v *MapView) updateHover() {
	if v.HoverCallback == nil {
		return
	}
	var text string
	if v.hovering && v.readout != nil {
		if p, ok := v.pointAt(v.mouse); ok {
			text = v.described().text(p, v.reach())
		}
	}
	v.HoverCallback(text)
}

func (v *MapView) draw(gc *unison.Canvas, dirty geom.Rect) {
	gc.DrawRect(dirty, unison.ThemeSurface.Paint(gc, dirty, paintstyle.Fill))
	// The compass is of the picture and the legend goes over it, so there is neither until that is drawn.
	v.compass.Hidden = true
	v.legendShown = ""
	v.syncSize()
	if v.revealing != nil {
		v.awaited = nil
		port := v.port
		changed := false
		if v.revealing.fit {
			changed = port.frameOn(v.revealing.center, v.revealing.radius)
		} else {
			changed = port.reveal(v.revealing.center, v.revealing.radius)
		}
		if changed {
			v.awaited = &awaited{port: port, revealed: *v.revealing}
		}
		v.revealing = nil
	}
	switch {
	case v.awaited == nil:
		v.highlight = v.wantedHighlight
	case v.wanted.scene == nil:
		v.adopt() // There is no picture to wait for
	}
	if v.ViewCallback != nil && v.port.view != v.told {
		// What the callback does may change what is drawn, so it is left until this has been.
		v.told = v.port.view
		unison.InvokeTask(v.ViewCallback)
	}
	if v.wanted.scene == nil {
		return
	}
	v.refreshPicture()
	if v.picture == nil {
		return
	}
	// Until there is a picture of the current view, the last one is shown, moved and scaled to match. One of a globe
	// that has since been turned is shown as it is.
	was := &v.pictured.view
	if !sameSurface(was.Projection, v.port.view.Projection) {
		return
	}
	scale := float32(1 / v.port.density)
	gc.Scale(geom.NewPoint(scale, scale))
	if follows(was.Projection) && was.Projection != v.port.view.Projection {
		if !v.drawMoved(gc, was) {
			return
		}
	} else {
		left, top := v.port.view.Pixel(was.Plane(0, 0))
		right, bottom := v.port.view.Pixel(was.Plane(float64(was.Width), float64(was.Height)))
		gc.DrawImageInRect(v.picture,
			geom.NewRect(float32(left), float32(top), float32(right-left), float32(bottom-top)), nil, nil)
	}
	// The highlight is drawn each time, rather than into the picture, so that it need not wait for a new picture when
	// the view stays as it is. It is drawn where the picture has what it is for, which on a globe that has since been
	// turned is not where the view does. The compass is of the picture in the same way.
	view := v.port.view
	if isGlobe(view.Projection) {
		view.Projection = was.Projection
	}
	view.Density = v.port.density
	if v.highlight != nil {
		render.DrawHighlight(gc, &view, v.highlight)
	}
	v.compass.show(&view)
	if v.legend {
		gc.Scale(geom.NewPoint(1/scale, 1/scale))
		v.drawLegend(gc, &view)
	}
}

// drawMoved draws the last picture of the flat map of a world that has since been moved or zoomed. The map is drawn
// about its middle, so the picture is of another map than the view now shows. It is moved, turned and scaled to put
// what was at its middle, and what was a little way to the right of that and below it, where the view now shows them,
// which is right there and near enough around. It returns false if the view does not show what was at the middle.
func (v *MapView) drawMoved(gc *unison.Canvas, was *render.View) bool {
	now := &v.port.view
	// at returns where the view now shows what the picture has at a position.
	at := func(px, py float64) (x, y float64, ok bool) {
		p, ok := was.Projection.Inverse(was.Plane(px, py))
		if !ok {
			return 0, 0, false
		}
		if x, y, ok = now.Projection.Forward(p); !ok {
			return 0, 0, false
		}
		x, y = now.Pixel(x, y)
		return x, y, true
	}
	halfWidth, halfHeight := float64(was.Width)/2, float64(was.Height)/2
	x, y, ok := at(halfWidth, halfHeight)
	if !ok {
		return false
	}
	turn := 0.0
	wider, higher := now.Scale/was.Scale, now.Scale/was.Scale
	side := movedSide * min(halfWidth, halfHeight)
	if sideX, sideY, shown := at(halfWidth+side, halfHeight); shown {
		turn = math.Atan2(sideY-y, sideX-x)
		wider = math.Hypot(sideX-x, sideY-y) / side
	}
	if sideX, sideY, shown := at(halfWidth, halfHeight+side); shown {
		higher = math.Hypot(sideX-x, sideY-y) / side
	}
	gc.Save()
	gc.Translate(geom.NewPoint(float32(x), float32(y)))
	gc.Rotate(float32(turn * 180 / math.Pi))
	gc.Scale(geom.NewPoint(float32(wider), float32(higher)))
	gc.DrawImageInRect(v.picture,
		geom.NewRect(float32(-halfWidth), float32(-halfHeight), float32(was.Width), float32(was.Height)), nil, nil)
	gc.Restore()
	return true
}

// refreshPicture starts another goroutine drawing a new picture if the one there is does not show what it should. Only
// one is drawn at a time, so an older one can never replace a newer one. If more has changed by the time it is done,
// the redraw that follows starts the next.
func (v *MapView) refreshPicture() {
	next := v.shown()
	if v.drawing || next == v.pictured {
		return
	}
	v.drawing = true
	draw := drawPicture
	go func() {
		// The overlays are drawn here too, rather than each time the panel is, since outlining the coasts of a world can
		// take a tenth of a second and the panel is drawn each time the mouse moves.
		img, err := draw(&next)
		unison.InvokeTask(func() {
			v.drawing = false
			if err != nil {
				errs.Log(errs.NewWithCause("unable to draw the map", err))
			}
			// The view that was waiting for this picture is shown along with it.
			if shown := v.shown(); v.awaited != nil && next.serves(&shown) {
				v.adopt()
			}
			// A picture of an earlier view is still of use, as is one that lacks overviews or coarse maps which have
			// come since, but not one of another map, projection or style.
			current := v.wanted
			current.view = next.view
			if next.serves(&current) && sameSurface(next.view.Projection, v.port.view.Projection) {
				v.picture = img
				v.pictured = next
			}
			v.MarkForRedraw()
		})
	}()
}

// sameSurface reports whether a picture of a map in one projection can stand in for one in the other until that is
// ready. It can if they are the same, or are both of a globe, however it is turned, or both of the flat map of a
// world, wherever its middle is.
func sameSurface(a, b render.Projection) bool {
	return a == b || isGlobe(a) && isGlobe(b) || follows(a) && follows(b)
}
