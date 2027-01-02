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
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/runmode"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

func init() {
	runmode.Factories = append(runmode.Factories, newTimingRunMode)
}

// The parts of a report, which are also the parts of its rows.
const (
	partGeneration = "generation"
	partCache      = "cache"
	partDrawing    = "drawing"
	partPass       = "pass"
	partAll        = "all"
)

// The size of the pictures that the drawing part draws and how many times it draws each, unless told otherwise, which
// are what the figures of the plan go by.
const (
	DefaultWidth   = 2200
	DefaultHeight  = 1400
	DefaultRepeats = 7
)

// Options says what the timing run mode is to time.
type Options struct {
	// Log is where a line is written as each part of the work starts, which may be nil.
	Log io.Writer
	// Parts holds the parts to run, separated by commas: "generation", "cache" and "drawing", or "all" for all three,
	// and "pass", which "all" leaves out.
	Parts string
	// Together holds how many regions the pass part generates at once, and more than one such number, separated by
	// commas, for a pass with each. None is taken to be one.
	Together string
	// Seed is the seed of the world to generate, when no spec file is given.
	Seed string
	// Rows is the path of a file to write the figures to as rows, which is empty for none.
	Rows string
	// Against is the path of a file of rows that an earlier run wrote, to compare this one with, which is empty for
	// none.
	Against string
	// Keep is the path of a directory to keep what is generated for the cache and the drawing parts in, so that a later
	// run finds it there. A temporary one is used and deleted if it is empty.
	Keep string
	// Pictures is the path of a directory to write the picture of each view to, which is empty for none.
	Pictures string
	// Regions is how many regions to take, spread evenly over all that the world has, which is 0 for every one.
	Regions int
	// Width and Height are the size of the pictures, in pixels, and Repeats is how many times each is drawn for the
	// best of them. The defaults are taken for those that are 0.
	Width   int
	Height  int
	Repeats int
}

// newTimingRunMode registers 'timing' and its options on flagSet as a side effect of being called, and returns the
// runmode.Mode that reports what a world takes to generate, to keep and to draw.
func newTimingRunMode(flagSet *flag.FlagSet) runmode.Mode {
	if flagSet == nil {
		flagSet = flag.CommandLine
	}
	var opts Options
	flagSet.StringVar(&opts.Parts, "timing", "", i18n.Text("Report how long a world takes to generate and to draw and what its maps take in memory and on disk, and exit. The value is a `list` of the parts to run, separated by commas: generation, cache, drawing, or all for those three, and pass, for the pass that the app makes over the regions of a world. The world is the one in the %s file named on the command line, or the one -seed generates", spec.Extension))
	flagSet.StringVar(&opts.Together, "together", "", i18n.Text("Have the pass part of -timing generate this `number` of regions at once, or make a pass with each of several numbers, separated by commas"))
	seed := runmode.SeedFlag(flagSet)
	flagSet.IntVar(&opts.Regions, "regions", 0, i18n.Text("Have -timing take this `number` of regions, spread evenly over those that the world has, in place of every one"))
	flagSet.StringVar(&opts.Rows, "rows", "", i18n.Text("The `file` that -timing writes its figures to, a row to a figure with tabs between its columns, along with a digest of each map and picture"))
	flagSet.StringVar(&opts.Against, "against", "", i18n.Text("A `file` that -rows wrote on an earlier run, which -timing compares its figures, maps and pictures with"))
	flagSet.StringVar(&opts.Keep, "keep", "", i18n.Text("The `directory` that -timing keeps in what it draws from, so that a later run need not generate it. Any build whose maps are of the same form reads it, so delete it once what is generated changes. A temporary one is used and deleted without this"))
	flagSet.StringVar(&opts.Pictures, "pictures", "", i18n.Text("The `directory` that -timing writes the picture of each view to, as a PNG file"))
	return runmode.Mode{
		Name:      "timing",
		Requested: func() bool { return opts.Parts != "" },
		Start: func(files []string) {
			opts.Seed = seed()
			opts.Log = os.Stderr
			// An interrupt ends the run as an error does, so that the temporary directory is deleted.
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
			err := Run(ctx, &opts, files, os.Stdout)
			stop()
			if err != nil {
				xos.ExitWithMsg(runmode.PlainMessage(err))
			}
			xos.Exit(0)
		},
	}
}

// parts says which parts of the report a run is to have.
type parts struct {
	generation bool
	cache      bool
	drawing    bool
	pass       bool
}

// partsOf returns the parts that a list names.
func partsOf(list string) (parts, error) {
	var which parts
	for name := range strings.SplitSeq(list, ",") {
		switch strings.TrimSpace(name) {
		case partAll:
			which.generation, which.cache, which.drawing = true, true, true
		case partGeneration:
			which.generation = true
		case partCache:
			which.cache = true
		case partDrawing:
			which.drawing = true
		case partPass:
			which.pass = true
		default:
			return which, errs.New(i18n.Text("unknown part %q: the parts are %s, %s, %s, %s and %s", strings.TrimSpace(name),
				partGeneration, partCache, partDrawing, partPass, partAll))
		}
	}
	return which, nil
}

// timing is one run of the run mode.
type timing struct {
	ctx   context.Context
	opts  *Options
	spec  *spec.Spec
	cache *gen.Cache
	// reader is the atlas that reads from the cache what the first pass left there, and generates what the cache
	// lacks, as the app's does.
	reader *gen.Atlas
	// dir is the directory that the cache keeps its files in.
	dir    string
	report report
	// digests is whether the report is to have the digests of the maps and of the pictures.
	digests bool
}

// log writes a line to say what the run has come to.
func (t *timing) log(text string) {
	if t.opts.Log != nil {
		fmt.Fprintln(t.opts.Log, text)
	}
}

// Run times the world of the spec file named in files, or of the seed in opts when there is none, and writes its
// report to out. Canceling ctx ends it.
func Run(ctx context.Context, opts *Options, files []string, out io.Writer) (err error) {
	which, err := partsOf(opts.Parts)
	if err != nil {
		return err
	}
	if opts.Regions < 0 {
		return errs.New(i18n.Text("the number of regions must not be negative"))
	}
	together, err := togetherOf(opts.Together)
	if err != nil {
		return err
	}
	t := &timing{ctx: ctx, opts: opts, report: report{out: out}, digests: opts.Rows != "" || opts.Against != ""}
	switch {
	case len(files) > 1:
		return errs.New(i18n.Text("only one file can be timed at a time"))
	case len(files) == 1 && opts.Seed != "":
		return errs.New(i18n.Text("give either a file or a seed, not both"))
	case len(files) == 1:
		if t.spec, err = spec.Load(nil, files[0]); err != nil {
			return err
		}
	default:
		t.spec = spec.New(opts.Seed, gen.Version)
	}
	var was map[string]row
	if opts.Against != "" {
		if was, err = loadRows(opts.Against); err != nil {
			return err
		}
	}
	if opts.Pictures != "" {
		if err = os.MkdirAll(opts.Pictures, 0o755); err != nil {
			return errs.NewWithCause(opts.Pictures, err)
		}
	}
	if t.dir = opts.Keep; t.dir == "" {
		if t.dir, err = os.MkdirTemp("", "genesis-timing-"); err != nil {
			return errs.Wrap(err)
		}
		defer func() { err = errors.Join(err, os.RemoveAll(t.dir)) }()
	} else if err = os.MkdirAll(t.dir, 0o755); err != nil {
		return errs.NewWithCause(t.dir, err)
	}
	t.cache = gen.OpenSharedCache(t.dir, math.MaxInt64)
	// Nothing is to be written still when the directory is deleted.
	defer t.cache.Wait()

	if which.generation || which.cache {
		var first *pass
		if first, err = t.generate(which); err != nil {
			return err
		}
		if which.generation {
			t.reportGeneration(first)
		}
		if which.cache {
			if err = t.kept(first); err != nil {
				return err
			}
		}
	}
	if which.drawing {
		if err = t.draw(); err != nil {
			return err
		}
	}
	if which.pass {
		if err = t.passes(together); err != nil {
			return err
		}
	}
	if was != nil {
		t.report.against(was, opts.Against)
	}
	if opts.Rows != "" {
		return t.report.save(opts.Rows)
	}
	return nil
}
