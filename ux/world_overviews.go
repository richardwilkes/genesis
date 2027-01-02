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
	"context"
	"maps"
	"slices"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/unison"
)

// cutting is what cuts the overview of one region.
type cutting struct {
	generator generator[*gen.Overview]
	// level is the mesh level of the coarse map that is cut along with the overview, or 0 if none is.
	level int
}

// hasOverview reports whether the world has the overview of the region at path, as one of the map that it has of the
// region's continent.
func (d *WorldDockable) hasOverview(path spec.Path) bool {
	o := d.overviews[path]
	return o != nil && o.Parent == d.nodeMap(path.Parent())
}

// heldOverviews returns the overviews that the world has, in the order of their paths, so that a view is not drawn
// again for nothing.
func (d *WorldDockable) heldOverviews() []*gen.Overview {
	held := make([]*gen.Overview, 0, len(d.overviews))
	for _, path := range slices.Sorted(maps.Keys(d.overviews)) {
		held = append(held, d.overviews[path])
	}
	return held
}

// cut has the world cut the overview of the region at path, and first a coarse map of it at a mesh level if that is
// not 0, from the map of the region that is generated for the two. It may be cutting those of other regions
// meanwhile.
func (d *WorldDockable) cut(path spec.Path, meshLevel int) {
	atlas := d.atlas
	one := &cutting{level: meshLevel}
	one.generator = generator[*gen.Overview]{
		post:     unison.InvokeTask,
		progress: func(string, float64) {},
		done:     func(o *gen.Overview, err error) { d.overviewCut(path, meshLevel, o, err) },
	}
	if d.cuts == nil {
		d.cuts = make(map[spec.Path]*cutting)
	}
	d.cuts[path] = one
	one.generator.start(func(ctx context.Context, progress gen.Progress) (*gen.Overview, error) {
		if meshLevel != 0 {
			if _, err := atlas.Coarse(ctx, path, meshLevel, progress); err != nil {
				return nil, err
			}
		}
		return atlas.Overview(ctx, path, progress)
	})
}

// overviewCut takes the overview of the region at path that the world asked for, and the coarse map that was cut
// along with it if a mesh level was given for one, has the views in front draw by them, and asks for more.
func (d *WorldDockable) overviewCut(path spec.Path, meshLevel int, o *gen.Overview, err error) {
	delete(d.cuts, path)
	if err != nil {
		errs.Log(errs.NewWithCause("unable to cut the overview", err), "node", string(path))
		d.uncut[path] = true
	} else {
		d.overviews[path] = o
		if meshLevel != 0 {
			d.takeCoarse(d.atlas.ReadyCoarse(path))
		}
	}
	if limitRegions() {
		documentsChanged()
		return
	}
	// A city of the region is now where the overview has it.
	d.syncHighlight()
}

// refreshOverviews brings the overviews that the world has of a continent's regions up to date with the map that it
// now has of the continent, letting go of those that no longer stand.
func (d *WorldDockable) refreshOverviews(continent spec.Path) {
	for path := range d.overviews {
		if path.Parent() != continent {
			continue
		}
		if o := d.atlas.ReadyOverview(path); o != nil {
			d.overviews[path] = o
		} else {
			delete(d.overviews, path)
		}
	}
}

// dropOverviews lets go of the overviews that the world has of a continent's regions, and of those that are being
// cut.
func (d *WorldDockable) dropOverviews(continent spec.Path) {
	for path := range d.overviews {
		if path.Parent() == continent {
			delete(d.overviews, path)
		}
	}
	for path := range d.cuts {
		if path.Parent() == continent {
			d.stopCut(path)
		}
	}
}
