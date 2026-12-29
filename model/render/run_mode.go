// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
		detailed, ok := errors.AsType[*errs.Error](err)
		if !ok {
			lines = append(lines, err.Error())
			break
		}
		lines = append(lines, detailed.Message())
		err = detailed.Unwrap()
	}
	return strings.Join(lines, "\n  ")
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

	type timing struct {
		stage string
		took  time.Duration
	}
	var timings []timing
	started := time.Now()
	stageStarted := started
	m, err := gen.NewAtlas(s).Node(context.Background(), node, func(path spec.Path, stage string, _ float64) {
		if stage != "" && path != spec.WorldPath {
			stage = string(path) + " " + stage
		}
		now := time.Now()
		if len(timings) != 0 && timings[len(timings)-1].stage != stage {
			timings[len(timings)-1].took = now.Sub(stageStarted)
			stageStarted = now
		}
		if stage != "" && (len(timings) == 0 || timings[len(timings)-1].stage != stage) {
			timings = append(timings, timing{stage: stage})
		}
	})
	if err != nil {
		return err
	}
	generated := time.Since(started)

	started = time.Now()
	view := Fit(Equirectangular{}, opts.Size, opts.Size)
	world := m
	for world.Parent != nil {
		world = world.Parent
	}
	switch node.Level() {
	case level.Continent:
		i := slices.IndexFunc(world.Continents, func(one gen.Continent) bool { return one.ID == node.ID() })
		view = Frame(world.Continents[i].Center, world.Continents[i].Radius*frameMargin, opts.Size)
	case level.Region:
		regions := m.Parent.Regions
		i := slices.IndexFunc(regions, func(one gen.Region) bool { return one.ID == node.ID() })
		view = Frame(regions[i].Center, regions[i].Radius*frameMargin, opts.Size)
	default:
	}
	img, err := Picture(m, look, &view, which)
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
		fmt.Fprintf(stats, "world:       %s\n", world.Name)
		fmt.Fprintf(stats, "seed:        %q\n", s.Seed)
		fmt.Fprintf(stats, "gen version: %d\n", gen.Version)
		fmt.Fprintf(stats, "cells:       %d\n", len(world.Mesh.Pos))
		fmt.Fprintf(stats, "plates:      %d\n", len(world.Plates))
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
		fmt.Fprintf(stats, "ocean:       %.1f%%\n", 100*sea/total)
		fmt.Fprintf(stats, "elevation:   %.0f m to %.0f m\n", lowest, highest)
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
			fmt.Fprintf(stats, "land:        %.1f °C, %.0f mm a year\n", landWarmth/land, landRain/land)
			var rains []float64
			for i, height := range world.Elevation {
				if height >= 0 {
					rains = append(rains, world.AnnualPrecipitation[i])
				}
			}
			slices.Sort(rains)
			fmt.Fprintf(stats, "land rain:   %.0f / %.0f / %.0f / %.0f / %.0f mm at the 10th / 25th / 50th / 75th / 90th percentile\n",
				rains[len(rains)/10], rains[len(rains)/4], rains[len(rains)/2], rains[len(rains)*3/4], rains[len(rains)*9/10])
		}
		if sea > 0 {
			fmt.Fprintf(stats, "sea:         %.0f mm a year\n", seaRain/sea)
		}
		land := total - sea
		if land > 0 {
			shares := make([]float64, len(biome.Biomes))
			for i, kind := range world.Biome {
				shares[kind] += world.Mesh.Area[i]
			}
			for _, kind := range biome.Biomes[biome.Lake:] {
				fmt.Fprintf(stats, "  %-26s %4.1f%% of the land\n", kind.Key()+":", 100*shares[kind]/land)
			}
		}
		fmt.Fprintf(stats, "continents:  %d\n", len(world.Continents))
		for i := range world.Continents {
			one := &world.Continents[i]
			fmt.Fprintf(stats, "  %-26s %4.1f%% of the land\n", one.ID+" "+one.Name+":", 100*one.Area/land)
		}
		fmt.Fprintf(stats, "lakes:       %d\n", len(world.Lakes))
		fmt.Fprintf(stats, "rivers:      %d\n", len(world.Rivers))
		for i := range min(len(world.Rivers), 5) {
			fmt.Fprintf(stats, "  %-26s %.0f m³/s\n", world.Rivers[i].Name+":", world.Rivers[i].Flow)
		}
		if world != m {
			fmt.Fprintf(stats, "%-12s %s %s\n", node.Level().Key()+":", node.ID(), m.Name)
			fmt.Fprintf(stats, "  cells:     %d\n", len(m.Mesh.Pos))
		}
		fmt.Fprintf(stats, "generated:   %v\n", generated.Round(time.Millisecond))
		for _, one := range timings {
			fmt.Fprintf(stats, "  %-14s %v\n", one.stage+":", one.took.Round(time.Millisecond))
		}
		fmt.Fprintf(stats, "drawn:       %v (%d x %d)\n", drawn.Round(time.Millisecond), view.Width, view.Height)
	}
	return nil
}
