// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"context"
	"slices"
	"strconv"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// coarseLevels is how many of the mesh levels below a region's own its map is cut down to.
	coarseLevels = 2
	// coarseCellBytes is roughly how many bytes of memory a coarse map takes for each of its cells, most of which is
	// its mesh.
	coarseCellBytes = 160
)

// CoarseLevels returns the mesh levels that the map of a region is cut down to for a view from further out than one
// that calls for the map itself, the coarsest first: the two below a region's own, less any that is no finer than a
// continent's.
func CoarseLevels(params *spec.Params) []int {
	var levels []int
	for one := max(params.RegionMeshLevel-coarseLevels, params.ContinentMeshLevel+1); one < params.RegionMeshLevel; one++ {
		levels = append(levels, one)
	}
	return levels
}

// CoarseShare returns roughly how many bytes of memory a coarse map takes, given how many the region's own map does,
// as ChildSizes has it, and how many levels coarser it is.
func CoarseShare(whole int64, coarser int) int64 {
	return whole >> (2 * coarser) * coarseCellBytes / regionCellBytes
}

// Coarse reports whether the map is that of a region cut down to a coarser mesh level than the region's own, as
// Atlas.Coarse gives it. Such a map has the region's land and none of its rivers, places or roads.
func (m *Map) Coarse() bool {
	return m.Path.Level() == level.Region && m.Mesh.Level < m.Params.RegionMeshLevel
}

// landOf returns what the map of a region has of the land at the cells of a mesh level between its continent's and
// its own, which are the first of its cells: their heights, their climate over the year, their biomes and their
// lakes. It shares the map's layers unless own is true.
func landOf(m *Map, meshLevel int, own bool) *Map {
	_, end := m.Mesh.Added(meshLevel)
	land := &Map{
		Elevation:           m.Elevation[:end],
		MeanTemperature:     m.MeanTemperature[:end],
		AnnualPrecipitation: m.AnnualPrecipitation[:end],
		Biome:               m.Biome[:end],
		Lake:                m.Lake[:end],
		Lakes:               make([]Lake, len(m.Lakes)),
	}
	if own {
		land.Elevation = slices.Clone(land.Elevation)
		land.MeanTemperature = slices.Clone(land.MeanTemperature)
		land.AnnualPrecipitation = slices.Clone(land.AnnualPrecipitation)
		land.Biome = slices.Clone(land.Biome)
		land.Lake = slices.Clone(land.Lake)
	}
	for i := range m.Lakes {
		lake := &m.Lakes[i]
		count, _ := slices.BinarySearch(lake.Cells, end)
		land.Lakes[i] = Lake{Cells: slices.Clone(lake.Cells[:count]), Level: lake.Level, Outlet: None, Parent: lake.Parent}
		if lake.Outlet < end {
			land.Lakes[i].Outlet = lake.Outlet
		}
	}
	return land
}

// coarseMap returns the coarse map of the region at path at a mesh level, given the map of the region's continent and
// what landOf gave for the region's own. It returns nil if the continent has no such region, or the land is not that
// of the mesh that the region has at the level.
func (a *Atlas) coarseMap(parent *Map, path spec.Path, meshLevel int, land *Map) *Map {
	i := slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == path.ID() })
	if i < 0 {
		return nil
	}
	m := *land
	m.Parent = parent
	m.Path = path
	m.Name = parent.Regions[i].Name
	m.Params = parent.Params
	m.Seed = a.spec.NodeSeed(path)
	// The mesh of the region's own map starts out as this one, which has the same cells and halo divided fewer times.
	m.Mesh = parent.Mesh.Refine(parent.Regions[i].Cells, patchHalo, meshLevel-parent.Mesh.Level)
	cells := len(m.Mesh.Pos)
	if len(m.Elevation) != cells || len(m.MeanTemperature) != cells || len(m.AnnualPrecipitation) != cells ||
		len(m.Biome) != cells || len(m.Lake) != cells {
		return nil
	}
	return &m
}

// coarse is a coarse map that an atlas has, along with what says whether it still stands.
type coarse struct {
	m *Map
	// key stands for what the region's map was made from and for the mesh level, and told holds what the stages that
	// made the region's map were told of the spec, which the atlas's spec says too.
	key  string
	told []told
}

// bare returns the coarse map as one that keeps no map of its continent from being let go. standingCoarse gives it
// the map that it is then a coarse map below.
func (c *coarse) bare() *coarse {
	if c.m.Parent == nil {
		return c
	}
	loose := *c.m
	loose.Parent = nil
	return &coarse{m: &loose, key: c.key, told: c.told}
}

// Coarse returns the map of the region at path cut down to a mesh level, which is to be one of those that
// CoarseLevels gives: the cells of that level, which the mesh of the region's own map starts with, and what that map
// has of the land at each. It is the one that the atlas has, or failing that the one in the cache, or failing that one
// cut from the region's map, which is generated if need be, along with those of the nodes that hold it, and let go
// again unless it has been asked for through Node and not forgotten since. The atlas keeps the last coarse map that it
// was asked for of each region until DropCoarse is called for it or the region's continent is forgotten. progress may
// be nil. Canceling ctx returns its error at once.
func (a *Atlas) Coarse(ctx context.Context, path spec.Path, meshLevel int, progress Progress) (*Map, error) {
	if err := path.Validate(); err != nil {
		return nil, err
	}
	params := a.spec.Params()
	if path.Level() != level.Region || !slices.Contains(CoarseLevels(&params), meshLevel) {
		return nil, errs.New(i18n.Text("only a region has a coarse map, at a level between its continent's and its own"))
	}
	node := a.working(path)
	m, err := a.coarse(ctx, node, meshLevel, progress)
	a.worked(node)
	return m, err
}

func (a *Atlas) coarse(ctx context.Context, node *atlasNode, meshLevel int, progress Progress) (*Map, error) {
	above, err := a.resolve(ctx, node.above, progress, false)
	if err != nil {
		return nil, err
	}
	key := a.coarseKey(node.path, meshLevel, &above)
	parent := above[namesTier].m
	a.lock.Lock()
	m := a.standingCoarse(node.path, key, parent)
	a.lock.Unlock()
	if m != nil {
		return m, nil
	}
	land, list, found := a.cache.loadCoarse(ctx, a.spec, key)
	if found {
		m = a.coarseMap(parent, node.path, meshLevel, land)
	}
	if m == nil {
		var got tiers
		if got, err = a.resolve(ctx, node, progress, true); err != nil {
			return nil, err
		}
		_, list = a.reap(node, &above, &got)
		if m = a.coarseMap(parent, node.path, meshLevel, landOf(got[placesTier].m, meshLevel, true)); m == nil {
			return nil, errs.New(i18n.Text("unable to cut down the map of %q", string(node.path)))
		}
	}
	// A call that has been given up is not to leave the atlas with a coarse map that the caller never hears of.
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	a.lock.Lock()
	a.coarser[node.path] = &coarse{m: m, key: key, told: list}
	a.lock.Unlock()
	return m, nil
}

// reap cuts from the map of a region all that the atlas has of a region whose map it lets go, and has the cache keep
// it, so that the map is generated once for all of it: the region's overview, which the atlas takes if it has none
// that stands, and its coarse maps. It is given the makings of the region's map and of its continent's, and returns
// the overview along with what the stages that made the region's map were told.
func (a *Atlas) reap(node *atlasNode, above, got *tiers) (*Overview, []told) {
	from := got[placesTier].m
	key := a.overviewKey(node.path, above)
	parent := above[namesTier].m
	a.lock.Lock()
	list := slices.Concat(got[terrainTier].told, got[placesTier].told)
	o := a.standing(node.path, key, parent)
	a.lock.Unlock()
	if o == nil {
		o = cut(from)
		a.cache.storeOverview(key, list, o)
		o.Parent = parent
		o.Path = node.path
		a.lock.Lock()
		a.overviews[node.path] = &overview{o: o, key: key, told: list}
		a.lock.Unlock()
	}
	for _, meshLevel := range CoarseLevels(&from.Params) {
		a.cache.storeCoarse(a.coarseKey(node.path, meshLevel, above), list, func() *Map {
			return landOf(from, meshLevel, false)
		})
	}
	return o, list
}

// coarseKey returns what stands for all that the coarse map of the region at path at a mesh level is made from, other
// than what the stages that make the region's map are told of the spec, given the makings of its continent's map.
func (a *Atlas) coarseKey(path spec.Path, meshLevel int, above *tiers) string {
	return a.cutKey("coarse "+strconv.Itoa(meshLevel), path, above)
}

// standingCoarse returns the coarse map that the atlas has of the region at path, if it stands for what key stands
// for, as one below the given map of the region's continent. The caller holds the lock.
func (a *Atlas) standingCoarse(path spec.Path, key string, parent *Map) *Map {
	have := a.coarser[path]
	if have == nil || have.key != key {
		return nil
	}
	// The continent's map is another once it has been given other names, which the land does not go by.
	if have.m.Parent != parent {
		renamed := *have.m
		renamed.Parent = parent
		if i := slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == path.ID() }); i >= 0 {
			renamed.Name = parent.Regions[i].Name
		}
		a.coarser[path] = &coarse{m: &renamed, key: key, told: have.told}
		return &renamed
	}
	return have.m
}

// ReadyCoarse returns the coarse map that the atlas has of the region at path, if it stands and nothing of the map of
// the region's continent is left to generate. Otherwise it returns nil.
func (a *Atlas) ReadyCoarse(path spec.Path) *Map {
	a.lock.Lock()
	defer a.lock.Unlock()
	have := a.coarser[path]
	if have == nil {
		return nil
	}
	node := a.nodes[path.Parent()]
	if node == nil {
		return nil
	}
	above := a.ready(node)
	if above == nil {
		return nil
	}
	return a.standingCoarse(path, a.coarseKey(path, have.m.Mesh.Level, above), above[namesTier].m)
}

// CoarseAtHand reports whether Coarse is likely to give the coarse map of the region at path at a mesh level without
// generating the region's map: the atlas has the coarse map or the region's own, or its cache has a coarse map that
// was cut from the continent's map as it is. It is false until nothing of the continent's map is left to generate.
func (a *Atlas) CoarseAtHand(path spec.Path, meshLevel int) bool {
	a.lock.Lock()
	var key string
	found := false
	if node := a.nodes[path.Parent()]; node != nil {
		if above := a.ready(node); above != nil {
			key = a.coarseKey(path, meshLevel, above)
			found = a.standingCoarse(path, key, above[namesTier].m) != nil
			if own := a.nodes[path]; !found && own != nil {
				found = a.ready(own) != nil
			}
		}
	}
	a.lock.Unlock()
	return found || (key != "" && a.cache.has(key))
}

// CoarseSize returns roughly how many bytes of memory the atlas holds for the coarse map of the region at path, which
// is 0 if it has none.
func (a *Atlas) CoarseSize(path spec.Path) int64 {
	a.lock.Lock()
	have := a.coarser[path]
	a.lock.Unlock()
	if have == nil {
		return 0
	}
	return measure([]*Map{have.m})
}

// DropCoarse lets go of the coarse map that the atlas has of the region at path.
func (a *Atlas) DropCoarse(path spec.Path) {
	a.lock.Lock()
	delete(a.coarser, path)
	a.lock.Unlock()
}
