// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package timing

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

const (
	// density is how many pixels the pictures have to a point, which is what a display of high density has.
	density = 2
	// continentMargin is how much further than its farthest cell the picture of a continent reaches, as a multiple.
	continentMargin = 1.08
)

// ladder holds how many kilometers the views about a city show to a point, from the farthest out to the nearest. At
// the mesh levels that a world has unless it is told otherwise, they are a little to either side of where a view
// comes to call for the coarse maps of each level and for the maps of the regions themselves, and then on in.
var ladder = []float64{12, 9.9, 7, 4.9, 3.5, 2.6, 2.4, 1.2, 0.6, 0.3}

// lines holds the overlays that the pictures have, in the order that they are drawn, with the measure that the rows
// give the time of each as.
var lines = []struct {
	measure string
	kind    overlay.Overlay
}{
	{kind: overlay.Coastline, measure: "coast"},
	{kind: overlay.Rivers, measure: "rivers"},
	{kind: overlay.Regions, measure: "regions"},
	{kind: overlay.Roads, measure: "roads"},
	{kind: overlay.Cities, measure: "cities"},
}

// sight is one of the views that are drawn.
type sight struct {
	// key is the subject of the view's rows, and name is what the table calls it.
	key  string
	name string
	view render.View
}

// sights returns the views to draw of a world: all of it as a flat map and as a globe, its largest continent, and
// the ladder of views about the largest city of that continent. A world with no land has only the first two, and a
// continent with no city has no ladder.
func (t *timing) sights(world *gen.Map) ([]sight, error) {
	width, height := t.opts.Width, t.opts.Height
	all := []sight{
		{
			key:  "world flat",
			name: i18n.Text("World, flat"),
			view: render.Flat(0, 0, min(float64(width)/(2*math.Pi), float64(height)/math.Pi), width, height),
		},
		{
			key:  "world globe",
			name: i18n.Text("World, globe"),
			view: render.Globe(sphere.Vec3{X: 1}, math.Pi/2, min(width, height)),
		},
	}
	if len(world.Continents) != 0 {
		largest := &world.Continents[0]
		radians := func(at sphere.Vec3) (lon, lat float64) {
			lat, lon = at.LatLon()
			return lon * math.Pi / 180, lat * math.Pi / 180
		}
		lon, lat := radians(largest.Extent.Center)
		reach := continentMargin * max(largest.Extent.Radius, sphere.Spacing(world.Mesh.Level))
		all = append(all, sight{
			key:  "continent",
			name: i18n.Text("Continent %s", largest.ID),
			view: render.Flat(lon, lat, float64(min(width, height))/(2*reach), width, height),
		})
		continent, err := t.reading().Node(t.ctx, spec.WorldPath.Child(largest.ID), nil)
		if err != nil {
			return nil, err
		}
		if len(continent.Cities) != 0 {
			city := &continent.Cities[0]
			lon, lat = radians(continent.Mesh.Pos[city.Cell])
			for i, km := range ladder {
				each := strconv.FormatFloat(km, 'f', -1, 64)
				one := sight{
					key:  each + " km",
					name: i18n.Text("%s km", each),
					view: render.Flat(lon, lat, density*world.Params.RadiusKM/km, width, height),
				}
				if i == 0 {
					one.name = i18n.Text("%s, %s km a point", city.Name, each)
				}
				all = append(all, one)
			}
		}
	}
	for i := range all {
		all[i].view.Density = density
	}
	return all, nil
}

// staged is the scene of a view and what it was made from.
type staged struct {
	scene *render.Scene
	// coarse is how many coarse maps of each mesh level the scene has, and regions how many maps of regions.
	coarse  map[int]int
	regions int
}

// stage returns the scene that the app draws a view from once all that the view calls for is there: the map of the
// world, those of the continents and of the regions that the view calls for, a coarse map of each region that it
// calls for one of and not for its own, and the overviews of the regions of the continents that it shows any of.
func (t *timing) stage(world *gen.Map, view *render.View) (*staged, error) {
	atlas := t.reading()
	var continents []*gen.Map
	for _, path := range render.Calls(view, world, nil) {
		m, err := atlas.Node(t.ctx, path, nil)
		if err != nil {
			return nil, err
		}
		continents = append(continents, m)
	}
	// The app gives a scene its maps in the order of their paths, those that are coarse after the rest.
	calls := render.Calls(view, world, continents)
	set := &staged{coarse: make(map[int]int), regions: len(calls) - len(continents)}
	var beside []*gen.Map
	whole := make(map[spec.Path]bool)
	for _, path := range slices.Sorted(slices.Values(calls)) {
		m, err := atlas.Node(t.ctx, path, nil)
		if err != nil {
			return nil, err
		}
		beside = append(beside, m)
		whole[path] = true
	}
	coarser := render.CoarseCalls(view, world, continents)
	slices.SortFunc(coarser, func(a, b render.CoarseCall) int { return strings.Compare(string(a.Path), string(b.Path)) })
	for _, call := range coarser {
		if whole[call.Path] {
			continue
		}
		m, err := atlas.Coarse(t.ctx, call.Path, call.Level, nil)
		if err != nil {
			return nil, err
		}
		beside = append(beside, m)
		set.coarse[call.Level]++
	}
	var overviews []*gen.Overview
	for _, path := range slices.Sorted(slices.Values(render.OverviewCalls(view, world, continents))) {
		o, err := atlas.Overview(t.ctx, path, nil)
		if err != nil {
			return nil, err
		}
		overviews = append(overviews, o)
	}
	set.scene = render.NewSceneOver(overviews, world, beside...)
	return set, nil
}

// finer returns what the table says of the maps that the scene has below those of the continents.
func (s *staged) finer() string {
	var all []string
	for _, meshLevel := range slices.Sorted(maps.Keys(s.coarse)) {
		all = append(all, i18n.Text("%d of level %d", s.coarse[meshLevel], meshLevel))
	}
	if s.regions != 0 {
		all = append(all, i18n.Text("%d regions", s.regions))
	}
	if len(all) == 0 {
		return i18n.Text("none")
	}
	return strings.Join(all, ", ")
}

// milliseconds returns a length of time to the nearest millisecond, without the unit.
func milliseconds(d time.Duration) string {
	return strconv.FormatInt(d.Round(time.Millisecond).Milliseconds(), 10)
}

// pictured is a picture, of which only what the report needs is named.
type pictured interface {
	ToNRGBA() (*image.NRGBA, error)
	ToPNG(compressionLevel int) ([]byte, error)
}

// picture draws a view of a scene in the Biome style with the given overlays, as many times as it is told to, and
// returns the last picture and the least time that one took.
func (t *timing) picture(scene *render.Scene, view *render.View, which render.Overlays, times int) (pictured, time.Duration, error) {
	var last pictured
	best := time.Duration(math.MaxInt64)
	for range times {
		if err := t.ctx.Err(); err != nil {
			return nil, 0, err
		}
		start := time.Now()
		img, err := render.Picture(scene, style.Biome, view, which)
		if err != nil {
			return nil, 0, err
		}
		best = min(best, time.Since(start))
		last = img
	}
	return last, best, nil
}

// draw draws each view of the world as the app does, from a scene that it makes as the app does, and writes how
// long the first picture of the scene took, the best of those after it, the best of the land alone, and what each
// overlay adds to that when it is the only one. The first picture of a scene also works out what is kept with each
// of its maps that no picture has been drawn from before, of which the report says how many there are.
func (t *timing) draw() error {
	if t.opts.Width == 0 {
		t.opts.Width = DefaultWidth
	}
	if t.opts.Height == 0 {
		t.opts.Height = DefaultHeight
	}
	if t.opts.Repeats == 0 {
		t.opts.Repeats = DefaultRepeats
	}
	t.log(i18n.Text("Drawing..."))
	world, err := t.reading().Node(t.ctx, spec.WorldPath, nil)
	if err != nil {
		return err
	}
	sights, err := t.sights(world)
	if err != nil {
		return err
	}
	every := render.NewOverlays()
	for _, line := range lines {
		every = every.With(line.kind, true)
	}
	r := &t.report
	shown := table{left: 2}
	shown.add(i18n.Text("View"), i18n.Text("Finer maps"), i18n.Text("New maps"), i18n.Text("First"), i18n.Text("Again"),
		i18n.Text("Land"), i18n.Text("Coast"), i18n.Text("Rivers"), i18n.Text("Regions"), i18n.Text("Roads"),
		i18n.Text("Cities"))
	drawn := make(map[*gen.Map]bool)
	for i := range sights {
		one := &sights[i]
		t.log(i18n.Text("Drawing: %s...", one.name))
		var set *staged
		if set, err = t.stage(world, &one.view); err != nil {
			return err
		}
		fresh := 0
		for _, m := range set.scene.Maps() {
			if !drawn[m] {
				drawn[m] = true
				fresh++
			}
		}
		var whole, bare pictured
		var first, again, land time.Duration
		if whole, first, err = t.picture(set.scene, &one.view, every, 1); err != nil {
			return err
		}
		if _, again, err = t.picture(set.scene, &one.view, every, t.opts.Repeats); err != nil {
			return err
		}
		if bare, land, err = t.picture(set.scene, &one.view, 0, t.opts.Repeats); err != nil {
			return err
		}
		r.figure(partDrawing, one.key, "maps", float64(len(set.scene.Maps())), unitCount)
		r.figure(partDrawing, one.key, "new maps", float64(fresh), unitCount)
		r.time(partDrawing, one.key, "first", first)
		r.time(partDrawing, one.key, "again", again)
		r.time(partDrawing, one.key, "land", land)
		cells := []string{
			one.name, set.finer(), strconv.Itoa(fresh), milliseconds(first), milliseconds(again), milliseconds(land),
		}
		for _, line := range lines {
			var with time.Duration
			if _, with, err = t.picture(set.scene, &one.view, render.NewOverlays(line.kind), t.opts.Repeats); err != nil {
				return err
			}
			r.time(partDrawing, one.key, line.measure, with-land)
			cells = append(cells, milliseconds(with-land))
		}
		shown.add(cells...)
		if t.digests {
			var digest string
			if digest, err = pixels(whole); err != nil {
				return err
			}
			r.digest(partDrawing, one.key, measurePicture, digest)
			if digest, err = pixels(bare); err != nil {
				return err
			}
			r.digest(partDrawing, one.key, measureLand, digest)
		}
		if t.opts.Pictures != "" {
			if err = t.savePicture(whole, fmt.Sprintf("%02d-%s.png", i+1, strings.ReplaceAll(one.key, " ", "-"))); err != nil {
				return err
			}
		}
	}
	r.line(i18n.Text("Drawing: pictures of %d by %d pixels, %d to a point, the best of %d, in milliseconds", t.opts.Width,
		t.opts.Height, density, t.opts.Repeats))
	r.line("")
	shown.write(r.out)
	r.line("")
	return nil
}

// savePicture writes a picture to a PNG file of the given name in the directory for pictures.
func (t *timing) savePicture(picture pictured, name string) error {
	data, err := picture.ToPNG(6)
	if err != nil {
		return errs.NewWithCause(name, err)
	}
	if err = xos.WriteSafeFile(filepath.Join(t.opts.Pictures, name), func(w io.Writer) error {
		_, writeErr := w.Write(data)
		return writeErr
	}); err != nil {
		return errs.NewWithCause(name, err)
	}
	return nil
}

// pixels returns a digest of the pixels of a picture and of its size.
func pixels(picture pictured) (string, error) {
	img, err := picture.ToNRGBA()
	if err != nil {
		return "", errs.Wrap(err)
	}
	hash := sha256.New()
	size := img.Bounds().Size()
	hash.Write(binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, uint64(size.X)), uint64(size.Y)))
	hash.Write(img.Pix)
	return hex.EncodeToString(hash.Sum(nil)[:8]), nil
}
