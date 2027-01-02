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
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
)

// coarseBatch is about how long the world reads coarse maps for before it has its views show those that it has read.
const coarseBatch = 100 * time.Millisecond

// coarseMap is a coarse map that a world has of one of its regions.
type coarseMap struct {
	m *gen.Map
	// size is how much memory the world's atlas held for the coarse map when it was read, in bytes.
	size int64
	// shown is what Workspace.shown was when a tab in front was last found to have a view that calls for a coarse map
	// of the region.
	shown int
}

// landLevel returns the mesh level of the finest map that the world has of the land of the region at path, below the
// map that it has of the region's continent: that of the region's own map, of its coarse map, or 0 if it has neither.
func (d *WorldDockable) landLevel(path spec.Path) int {
	if m := d.nodeMap(path); m != nil {
		return m.Mesh.Level
	}
	if one := d.coarse[path]; one != nil && one.m.Parent == d.nodeMap(path.Parent()) {
		return one.m.Mesh.Level
	}
	return 0
}

// keptCoarse reports whether any of the world's views is to keep the coarse map that the world has of the region at
// path, going by what each was to keep when its tab was last in front. None is once the world has the region's own
// map.
func (d *WorldDockable) keptCoarse(path spec.Path) bool {
	if d.nodeMap(path) != nil {
		return false
	}
	meshLevel := d.coarse[path].m.Mesh.Level
	found := false
	d.eachView(func(v *worldView) { found = found || v.holds[path] >= meshLevel })
	return found
}

// readCoarse has the world read the coarse maps of a batch, the first first, until it has read for about as long as
// coarseBatch. One that cannot be read is not asked for again until the world is generated again.
func (d *WorldDockable) readCoarse(batch []render.CoarseCall) {
	atlas := d.atlas
	d.reading = batch
	d.reader.start(func(ctx context.Context, _ gen.Progress) ([]*gen.Map, error) {
		start := time.Now()
		// read holds the map of each call that was got to, or nil for one that could not be read.
		var read []*gen.Map
		for _, call := range batch {
			m, err := atlas.Coarse(ctx, call.Path, call.Level, nil)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if err != nil {
				errs.Log(errs.NewWithCause("unable to read the coarse map", err), "node", string(call.Path))
			}
			read = append(read, m)
			if time.Since(start) >= coarseBatch {
				break
			}
		}
		return read, nil
	})
}

// coarseRead takes the coarse maps that the world asked for last, has the views in front draw them, and asks for more.
func (d *WorldDockable) coarseRead(read []*gen.Map, _ error) {
	batch := d.reading
	d.reading = nil
	for i, m := range read {
		if m == nil {
			d.uncut[batch[i].Path] = true
		} else {
			d.takeCoarse(m)
		}
	}
	if limitRegions() {
		documentsChanged()
	}
}

// takeCoarse has the world keep a coarse map of one of its regions, in place of the one that it had, until
// limitRegions has it let go. m may be nil.
func (d *WorldDockable) takeCoarse(m *gen.Map) {
	if m != nil {
		d.coarse[m.Path] = &coarseMap{m: m, size: d.atlas.CoarseSize(m.Path), shown: Workspace.shown}
	}
}

// dropCoarse has the world let go of the coarse map of the region at path.
func (d *WorldDockable) dropCoarse(path spec.Path) {
	delete(d.coarse, path)
	d.atlas.DropCoarse(path)
}

// refreshCoarse brings the coarse maps that the world has of a continent's regions up to date with the map that it
// now has of the continent, letting go of those that no longer stand.
func (d *WorldDockable) refreshCoarse(continent spec.Path) {
	for path, one := range d.coarse {
		if path.Parent() != continent {
			continue
		}
		if m := d.atlas.ReadyCoarse(path); m == nil {
			d.dropCoarse(path)
		} else if m != one.m {
			d.coarse[path] = &coarseMap{m: m, size: one.size, shown: one.shown}
		}
	}
}

// dropCoarseBelow lets go of the coarse maps that the world has of a continent's regions, which its atlas forgets
// along with the continent's map, and stops reading those that are being read, which may be of those.
func (d *WorldDockable) dropCoarseBelow(continent spec.Path) {
	d.stopReading()
	for path := range d.coarse {
		if path.Parent() == continent {
			delete(d.coarse, path)
		}
	}
}

// stopReading abandons the coarse maps that are being read, and lets go of what the world and its atlas have of those
// regions, so that the atlas keeps none that the world does not know of.
func (d *WorldDockable) stopReading() {
	if d.reader.current == nil {
		return
	}
	d.reader.cancel()
	for _, call := range d.reading {
		d.dropCoarse(call.Path)
	}
	d.reading = nil
}

// stopCutting abandons the overviews that are being cut, and the coarse maps that are being cut with them, as
// stopReading does what is being read.
func (d *WorldDockable) stopCutting() {
	for path := range d.cuts {
		d.stopCut(path)
	}
}

// stopCut abandons the overview of the region at path, if it is being cut, and the coarse map that is being cut with
// it.
func (d *WorldDockable) stopCut(path spec.Path) {
	one := d.cuts[path]
	if one == nil {
		return
	}
	one.generator.cancel()
	delete(d.cuts, path)
	if one.level != 0 {
		d.dropCoarse(path)
	}
}
