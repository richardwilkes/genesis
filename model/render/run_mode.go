// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/overlay"
	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/runmode"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

func init() {
	runmode.Factories = append(runmode.Factories, newRenderRunMode)
}

// frameMargin is how much further than its farthest cell the picture of a node reaches, as a multiple.
const frameMargin = 1.08

// DefaultOverlays holds the keys of the overlays the render run mode draws unless told otherwise.
const DefaultOverlays = "rivers,coastline,regions,roads,cities"

// Options says what the render run mode is to draw.
type Options struct {
	// Output is the path of the PNG file to write.
	Output string
	// Seed is the seed of the world to generate, when no spec file is given.
	Seed string
	// Node is the path of the node to draw, which is empty for the world.
	Node string
	// Style is the key of the style to draw the map in.
	Style string
	// Overlays holds the keys of the overlays to draw over the map, separated by commas.
	Overlays string
	// Size is the width of the image, in pixels.
	Size int
	// Stats asks for a report on the generation to be written along with the image.
	Stats bool
	// Refined asks for the map to be drawn as the tab of a world draws it once all that it calls for from far out is
	// there: from the maps of the continents in the picture, by the overviews of their regions, and from the coarse
	// maps of those regions that a view as far in calls for.
	Refined bool
}

// newRenderRunMode registers 'render' and its options on flagSet as a side effect of being called, and returns the
// runmode.Mode that writes a map to an image file.
func newRenderRunMode(flagSet *flag.FlagSet) runmode.Mode {
	if flagSet == nil {
		flagSet = flag.CommandLine
	}
	var opts Options
	keys := make([]string, len(style.Styles))
	for i, one := range style.Styles {
		keys[i] = one.Key()
	}
	flagSet.StringVar(&opts.Output, "render", "", i18n.Text("Write a map of a world to the PNG `file` and exit. The world is the one in the %s file named on the command line, or the one -seed generates", spec.Extension))
	flagSet.StringVar(&opts.Seed, "seed", "", i18n.Text("The seed `text` of the world -render generates when no file is named"))
	flagSet.StringVar(&opts.Node, "node", "", i18n.Text("The `path` of the part of the world -render draws, such as c2 for its second largest continent or c2/r1 for the largest region of that. The whole world is drawn when this is empty"))
	flagSet.StringVar(&opts.Style, "style", style.DefaultStyle.Key(), i18n.Text("The style -render draws the map in. Valid values are: %s", strings.Join(keys, ", ")))
	keys = make([]string, len(overlay.Overlays))
	for i, one := range overlay.Overlays {
		keys[i] = one.Key()
	}
	flagSet.StringVar(&opts.Overlays, "overlays", DefaultOverlays, i18n.Text("The overlays -render draws over the map, as a `list` separated by commas, which may be empty. Valid values are: %s", strings.Join(keys, ", ")))
	flagSet.IntVar(&opts.Size, "size", 2048, i18n.Text("The width in `pixels` of the image -render writes"))
	flagSet.BoolVar(&opts.Stats, "stats", false, i18n.Text("Have -render report on the world it generated"))
	flagSet.BoolVar(&opts.Refined, "refined", false, i18n.Text("Have -render draw the map as the tab of a world does: from the maps of the continents in the picture, with the land of their regions as fine as a view that far in has it, and their cities, rivers and highways where the maps of their regions have them. It generates the map of every region in the picture first, which takes far longer"))
	return runmode.Mode{
		Name:      "render",
		Requested: func() bool { return opts.Output != "" },
		Start: func(files []string) {
			if err := Render(&opts, files, os.Stdout); err != nil {
				xos.ExitWithMsg(plainMessage(err))
			}
			xos.Exit(0)
		},
	}
}

// plainMessage returns the message of err and of each error that caused it, one to a line. It leaves out the stack
// traces an errs.Error carries, which are of no use to someone at a command line.
func plainMessage(err error) string {
	var lines []string
	for err != nil {
		text := err.Error()
		var cause error
		if detailed, ok := errors.AsType[*errs.Error](err); ok {
			// The text of an error that wraps an errs.Error usually includes that one's, stack trace and all.
			text = strings.Replace(text, detailed.Error(), detailed.Message(), 1)
			if strings.Contains(text, detailed.Message()) {
				cause = detailed.Unwrap()
			} else {
				cause = detailed
			}
		}
		// The message of an error made by errs.Wrap is that of its cause.
		if len(lines) == 0 || lines[len(lines)-1] != text {
			lines = append(lines, text)
		}
		err = cause
	}
	return strings.Join(lines, "\n  ")
}

// stageTime is how long a stage of the generation took.
type stageTime struct {
	stage string
	took  time.Duration
}

// stageTimer works out how long each stage took from the progress the generation reports.
type stageTimer struct {
	started time.Time
	stages  []stageTime
	running bool // Whether the last of the stages has yet to end
}

// note takes in a report made at a time that a stage of a node is running, or that the node is done if stage is empty.
func (s *stageTimer) note(path spec.Path, stage string, now time.Time) {
	if stage != "" && path != spec.WorldPath {
		stage = string(path) + " " + stage
	}
	if s.running {
		last := &s.stages[len(s.stages)-1]
		if last.stage == stage {
			return
		}
		last.took = now.Sub(s.started)
		s.started = now
		s.running = false
	}
	if stage != "" {
		s.stages = append(s.stages, stageTime{stage: stage})
		s.running = true
	}
}

// framedRadius returns the radius to frame a node with, given its own, its area and how many cells it has. A node's
// radius reaches only to the middles of its cells, and so is 0 for a node of one cell, which is framed by the size of
// that cell instead.
func framedRadius(radius, area float64, cells int) float64 {
	return max(radius, math.Sqrt(area/(math.Pi*float64(cells)))) * frameMargin
}

// sceneFromFar returns the scene that the tab of a world draws a view of a map from once all that the view calls for
// from far out is there: the map itself, the maps of the continents that the view shows any of, the overviews of those
// of their regions that it shows any of, and the coarse maps of those that it is far enough in for. It generates them
// all.
func sceneFromFar(atlas *gen.Atlas, m, world *gen.Map, view *View) (*Scene, error) {
	var beside []*gen.Map
	for _, path := range called(view, world, nil, 0, false) {
		one, err := atlas.Node(context.Background(), path, nil)
		if err != nil {
			return nil, err
		}
		beside = append(beside, one)
	}
	continents := len(beside)
	levels := make(map[spec.Path]int)
	for _, call := range CoarseCalls(view, world, beside) {
		levels[call.Path] = call.Level
	}
	var overviews []*gen.Overview
	for _, path := range called(view, world, beside, 0, false)[continents:] {
		if path == m.Path {
			continue
		}
		// The coarse map comes first, since the map of the region that it is cut from leaves the overview behind.
		if meshLevel, ok := levels[path]; ok {
			one, err := atlas.Coarse(context.Background(), path, meshLevel, nil)
			if err != nil {
				return nil, err
			}
			beside = append(beside, one)
		}
		o, err := atlas.Overview(context.Background(), path, nil)
		if err != nil {
			return nil, err
		}
		overviews = append(overviews, o)
	}
	return NewSceneOver(overviews, m, beside...), nil
}

// Render generates the world of the spec file named in files, or of the seed in opts when there is none, and writes a
// map of it to the image file opts names. The report opts may ask for is written to stats.
func Render(opts *Options, files []string, stats io.Writer) error {
	look, known := style.ExtractStyle(opts.Style)
	if !known {
		return errs.New(i18n.Text("unknown style %q", opts.Style))
	}
	var which Overlays
	for key := range strings.SplitSeq(opts.Overlays, ",") {
		if key = strings.TrimSpace(key); key != "" {
			kind, ok := overlay.ExtractOverlay(key)
			if !ok {
				return errs.New(i18n.Text("unknown overlay %q", key))
			}
			which = which.With(kind, true)
		}
	}
	node := spec.Path(opts.Node)
	if err := node.Validate(); err != nil {
		return err
	}
	if node.Level() > level.Region {
		return errs.New(i18n.Text("only the world, its continents and their regions can be drawn"))
	}
	if opts.Size < 16 || opts.Size > 16384 {
		return errs.New(i18n.Text("the size must be from %d to %d", 16, 16384))
	}
	var s *spec.Spec
	switch {
	case len(files) > 1:
		return errs.New(i18n.Text("only one file can be rendered at a time"))
	case len(files) == 1 && opts.Seed != "":
		return errs.New(i18n.Text("give either a file or a seed, not both"))
	case len(files) == 1:
		var err error
		if s, err = spec.Load(nil, files[0]); err != nil {
			return err
		}
	default:
		s = spec.New(opts.Seed, gen.Version)
	}

	started := time.Now()
	timer := stageTimer{started: started}
	atlas := gen.NewAtlas(s)
	m, err := atlas.Node(context.Background(), node, func(path spec.Path, stage string, _ float64) {
		timer.note(path, stage, time.Now())
	})
	if err != nil {
		return err
	}
	view := Fit(Equirectangular{}, opts.Size, opts.Size)
	world := m
	for world.Parent != nil {
		world = world.Parent
	}
	switch node.Level() {
	case level.Continent:
		i := slices.IndexFunc(world.Continents, func(one gen.Continent) bool { return one.ID == node.ID() })
		one := &world.Continents[i]
		view = Frame(one.Extent.Center, framedRadius(one.Extent.Radius, one.Area, len(one.Cells)), opts.Size)
	case level.Region:
		regions := m.Parent.Regions
		i := slices.IndexFunc(regions, func(one gen.Region) bool { return one.ID == node.ID() })
		one := &regions[i]
		view = Frame(one.Extent.Center, framedRadius(one.Extent.Radius, one.Area, len(one.Cells)), opts.Size)
	default:
	}
	scene := NewScene(m)
	if opts.Refined {
		if scene, err = sceneFromFar(atlas, m, world, &view); err != nil {
			return err
		}
	}
	generated := time.Since(started)

	started = time.Now()
	img, err := Picture(scene, look, &view, which)
	if err != nil {
		return err
	}
	data, err := img.ToPNG(6)
	if err != nil {
		return err
	}
	drawn := time.Since(started)
	if err = xos.WriteSafeFile(opts.Output, func(w io.Writer) error {
		_, writeErr := w.Write(data)
		return writeErr
	}); err != nil {
		return errs.NewWithCause(opts.Output, err)
	}

	if opts.Stats {
		line := func(text string) { fmt.Fprintln(stats, text) }
		line(i18n.Text("world:       %s", world.Name))
		line(i18n.Text("seed:        %q", s.Seed))
		line(i18n.Text("gen version: %d", gen.Version))
		line(i18n.Text("cells:       %d", len(world.Mesh.Pos)))
		line(i18n.Text("plates:      %d", len(world.Plates)))
		var total, sea float64
		lowest := world.Elevation[0]
		highest := world.Elevation[0]
		for i, height := range world.Elevation {
			total += world.Mesh.Area[i]
			if height < 0 {
				sea += world.Mesh.Area[i]
			}
			lowest = min(lowest, height)
			highest = max(highest, height)
		}
		line(i18n.Text("ocean:       %.1f%%", 100*sea/total))
		line(i18n.Text("elevation:   %.0f m to %.0f m", lowest, highest))
		var landRain, seaRain, landWarmth float64
		for i, height := range world.Elevation {
			if height < 0 {
				seaRain += world.AnnualPrecipitation[i] * world.Mesh.Area[i]
			} else {
				landRain += world.AnnualPrecipitation[i] * world.Mesh.Area[i]
				landWarmth += world.MeanTemperature[i] * world.Mesh.Area[i]
			}
		}
		if land := total - sea; land > 0 {
			line(i18n.Text("land:        %.1f °C, %.0f mm a year", landWarmth/land, landRain/land))
			var rains []float64
			for i, height := range world.Elevation {
				if height >= 0 {
					rains = append(rains, world.AnnualPrecipitation[i])
				}
			}
			slices.Sort(rains)
			line(i18n.Text("land rain:   %.0f / %.0f / %.0f / %.0f / %.0f mm at the 10th / 25th / 50th / 75th / 90th percentile",
				rains[len(rains)/10], rains[len(rains)/4], rains[len(rains)/2], rains[len(rains)*3/4], rains[len(rains)*9/10]))
		}
		if sea > 0 {
			line(i18n.Text("sea:         %.0f mm a year", seaRain/sea))
		}
		land := total - sea
		if land > 0 {
			shares := make([]float64, len(biome.Biomes))
			for i, kind := range world.Biome {
				shares[kind] += world.Mesh.Area[i]
			}
			for _, kind := range biome.Biomes[biome.Lake:] {
				line(i18n.Text("  %-26s %4.1f%% of the land", kind.String()+":", 100*shares[kind]/land))
			}
		}
		line(i18n.Text("continents:  %d", len(world.Continents)))
		for i := range world.Continents {
			one := &world.Continents[i]
			line(i18n.Text("  %-26s %4.1f%% of the land", one.ID+" "+one.Name+":", 100*one.Area/land))
		}
		line(i18n.Text("lakes:       %d", len(world.Lakes)))
		line(i18n.Text("rivers:      %d", len(world.Rivers)))
		for i := range min(len(world.Rivers), 5) {
			line(i18n.Text("  %-26s %.0f m³/s", world.Rivers[i].Name+":", world.Rivers[i].Flow))
		}
		if world != m {
			if node.Level() == level.Continent {
				line(i18n.Text("continent:   %s %s", node.ID(), m.Name))
			} else {
				line(i18n.Text("region:      %s %s", node.ID(), m.Name))
			}
			line(i18n.Text("  cells:     %d", len(m.Mesh.Pos)))
		}
		line(i18n.Text("generated:   %v", generated.Round(time.Millisecond)))
		for _, one := range timer.stages {
			fmt.Fprintf(stats, "  %-14s %v\n", one.stage+":", one.took.Round(time.Millisecond))
		}
		line(i18n.Text("drawn:       %v (%d x %d)", drawn.Round(time.Millisecond), view.Width, view.Height))
	}
	return nil
}
