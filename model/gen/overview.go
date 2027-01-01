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

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// overviewSlack is how far the way that an overview has for a river or a highway may pass from a cell that the
// region's map has it run through, as a share of the distance between the cells of the continent's map.
const overviewSlack = 1.0 / 16

// Overview is what a region's finished map has otherwise than its continent's map does of what a view from far out
// shows: where the continent's cities stand, the ways that the continent's rivers and highways take between the
// continent's cells, and what covers those few of the cells that it has another biome for. At those cells a region's
// map has the heights, the climate and the water of its continent's. So a picture of the continent's map that has what
// an overview has, where the overview has it, shows it where a picture of the region's map does, and nothing moves
// when the one map takes over from the other. An overview is small. Treat one obtained from an Atlas as read-only.
type Overview struct {
	// Parent is the continent's map, which the region's map was refined from. The cells, the cities, the rivers and
	// the roads that the overview speaks of are that map's.
	Parent *Map
	// Path is the region's path.
	Path spec.Path
	// Cities holds where each of the continent's cities that are in the region stands, in the order of the region's
	// settlements.
	Cities []Site
	// Rivers holds the way on from each of the region's own cells that a river of the continent's leaves, in the order
	// of the cells.
	Rivers []Course
	// Highways holds the ways of the continent's highways that start at one of the region's own cells, in the order
	// of the highways and then along each.
	Highways []Stretch
	// Biomes holds what covers each of the region's own cells that the region's map has another biome for than the
	// continent's does, in the order of the cells.
	Biomes []Cover
}

// Cover is what a region's map has cover one of its continent's cells.
type Cover struct {
	// Cell is the cell of the continent's map.
	Cell int32
	// Biome is what the region's map has there.
	Biome biome.Biome
}

// Site is where a region's map has one of its continent's cities.
type Site struct {
	// At is the point of the unit sphere that the city stands at.
	At sphere.Vec3
	// City is the index of the city in the continent's Cities.
	City int32
}

// Course is the way that a region's map has a river of its continent's take on from one of the continent's cells.
type Course struct {
	// Points holds the points of the unit sphere that the way passes through. The first is the cell itself. The last
	// is the cell that the continent's map has the water run on to, unless the river ends before it gets there: at
	// the shore of the sea or of a lake, or where it joins another.
	Points []sphere.Vec3
	// Cell is the cell of the continent's map that the way starts from.
	Cell int32
}

// Stretch is the way that a region's map has a highway of its continent's take from one to another of the continent's
// cells that the highway runs through. The maps of the regions that a highway crosses have it go the same way only
// through some of those cells, which is where one stretch ends and the next starts.
type Stretch struct {
	// Points holds the points of the unit sphere that the way passes through. The first and the last are the two
	// cells, or the city that the highway starts or ends at, which stands where the region's map has it.
	Points []sphere.Vec3
	// Road is the index of the highway in the continent's Roads.
	Road int32
	// From and To are the indexes in the highway's Cells of the cells that the way runs between.
	From int32
	To   int32
}

// cut returns the overview of a region from its map once the stages that put people on the land have run, with that
// map's parent as its own.
func cut(m *Map) *Overview {
	parent := m.Parent
	mesh := m.Mesh
	o := &Overview{Parent: parent, Path: m.Path}
	own := int32(slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() }))
	slack := overviewSlack * sphere.Spacing(parent.Mesh.Level)
	carried := int32(len(mesh.Source))
	line := func(cells []int32) []sphere.Vec3 {
		points := make([]sphere.Vec3, len(cells))
		for i, cell := range cells {
			points[i] = mesh.Pos[cell]
		}
		return thinned(points, slack)
	}

	for i := range m.Settlements {
		if one := &m.Settlements[i]; one.City != None {
			o.Cities = append(o.Cities, Site{At: mesh.Pos[one.Cell], City: one.City})
		}
	}

	// A region's map keeps the way on from every cell of its continent's, so a river of the continent's runs from the
	// one of those cells to the next on the region's map too, by a way of its own between them.
	leaves := make(map[int32]bool)
	for i := range parent.Rivers {
		cells := parent.Rivers[i].Cells
		for _, cell := range cells[:len(cells)-1] {
			if parent.Region[cell] == own {
				leaves[cell] = true
			}
		}
	}
	for i := range m.Rivers {
		cells := m.Rivers[i].Cells
		last := len(cells) - 1
		for k := 0; k < last; k++ {
			if cells[k] >= carried || !leaves[mesh.Source[cells[k]]] {
				continue
			}
			from := mesh.Source[cells[k]]
			end := k + 1
			for end < last && cells[end] >= carried {
				end++
			}
			// A way that comes to another of the continent's cells than the one that the water runs on to there is
			// none of the continent's river's.
			if cells[end] >= carried || mesh.Source[cells[end]] == parent.Downhill[from] {
				o.Rivers = append(o.Rivers, Course{Points: line(cells[k : end+1]), Cell: from})
			}
			k = end - 1
		}
	}
	slices.SortFunc(o.Rivers, func(a, b Course) int { return int(a.Cell - b.Cell) })

	for i := range m.Roads {
		road := &m.Roads[i]
		if road.Parent == None {
			continue
		}
		highway := parent.Roads[road.Parent].Cells
		// at holds where the stretch is at each of the highway's cells that it runs through, as the index of that
		// cell among the stretch's own, and None for the rest. A stretch that starts or ends at a city of the
		// region's does so where the highway does.
		at := make([]int32, len(highway))
		for k := range at {
			at[k] = None
		}
		for k, cell := range road.Cells {
			if cell < carried {
				if j := slices.Index(highway, mesh.Source[cell]); j >= 0 {
					at[j] = int32(k)
				}
			}
		}
		if road.From != None {
			at[0] = 0
		}
		if road.To != None {
			at[len(at)-1] = int32(len(road.Cells) - 1)
		}
		from := None
		for j, k := range at {
			if k == None {
				continue
			}
			if from != None && at[from] < k && parent.Region[highway[from]] == own {
				o.Highways = append(o.Highways, Stretch{
					Points: line(road.Cells[at[from] : k+1]),
					Road:   road.Parent,
					From:   int32(from),
					To:     int32(j),
				})
			}
			from = j
		}
	}
	slices.SortStableFunc(o.Highways, func(a, b Stretch) int {
		if a.Road != b.Road {
			return int(a.Road - b.Road)
		}
		return int(a.From - b.From)
	})

	for i, source := range mesh.Source {
		if parent.Region[source] == own && m.Biome[i] != parent.Biome[source] {
			o.Biomes = append(o.Biomes, Cover{Cell: source, Biome: m.Biome[i]})
		}
	}
	slices.SortFunc(o.Biomes, func(a, b Cover) int { return int(a.Cell - b.Cell) })
	return o
}

// thinned returns the points of a line less those that the line through the rest passes within slack of, which is a
// distance on the unit sphere. The first and the last of them stay.
func thinned(points []sphere.Vec3, slack float64) []sphere.Vec3 {
	if len(points) < 3 {
		return slices.Clone(points)
	}
	kept := make([]bool, len(points))
	kept[0] = true
	kept[len(points)-1] = true
	// Each span between two points that stay is gone through for the point that is farthest from the line between
	// them, which stays too if that is too far.
	spans := [][2]int{{0, len(points) - 1}}
	for len(spans) != 0 {
		span := spans[len(spans)-1]
		spans = spans[:len(spans)-1]
		start := points[span[0]]
		along := points[span[1]].Sub(start)
		length := along.Dot(along)
		farthest := -1
		most := slack
		for i := span[0] + 1; i < span[1]; i++ {
			off := points[i].Sub(start)
			if length > 0 {
				off = off.Sub(along.Scale(min(max(off.Dot(along)/length, 0), 1)))
			}
			if distance := off.Length(); distance > most {
				farthest, most = i, distance
			}
		}
		if farthest >= 0 {
			kept[farthest] = true
			spans = append(spans, [2]int{span[0], farthest}, [2]int{farthest, span[1]})
		}
	}
	count := 0
	for _, keep := range kept {
		if keep {
			count++
		}
	}
	thin := make([]sphere.Vec3, 0, count)
	for i, keep := range kept {
		if keep {
			thin = append(thin, points[i])
		}
	}
	return thin
}

// overview is an overview that an atlas has, along with what says whether it still stands.
type overview struct {
	o *Overview
	// key stands for what the region's map was made from, and told holds what the stages that made it were told of the
	// spec, which the atlas's spec says too.
	key  string
	told []told
}

// bare returns the overview as one that keeps no map of its continent from being let go. standing gives it the map
// that it is then an overview of.
func (o *overview) bare() *overview {
	if o.o.Parent == nil {
		return o
	}
	loose := *o.o
	loose.Parent = nil
	return &overview{o: &loose, key: o.key, told: o.told}
}

// agrees returns whether a spec says everything in a list of what stages were told.
func agrees(list []told, s *spec.Spec) bool {
	for i := range list {
		if !list[i].holds(s) {
			return false
		}
	}
	return true
}

// Overview returns the overview of the region at path: the one that the atlas has, or failing that the one in the
// cache, or failing that one cut from the region's map, which is generated if need be, along with those of the nodes
// that hold it. The region's map is let go once the overview is cut, unless it has been asked for through Node and
// not forgotten since. progress may be nil. Canceling ctx returns its error at once.
func (a *Atlas) Overview(ctx context.Context, path spec.Path, progress Progress) (*Overview, error) {
	if err := path.Validate(); err != nil {
		return nil, err
	}
	if path.Level() != level.Region {
		return nil, errs.New(i18n.Text("only a region has an overview"))
	}
	node := a.working(path)
	o, err := a.overview(ctx, node, progress)
	a.worked(node)
	return o, err
}

// working counts a call as at work on the node at path and on those above it, so that none of them lets go in the
// meantime of what the call is about to wait for, and returns what the atlas has of the node.
func (a *Atlas) working(path spec.Path) *atlasNode {
	a.lock.Lock()
	defer a.lock.Unlock()
	node := a.at(path)
	for one := node; one != nil; one = one.above {
		one.callers++
	}
	return node
}

// worked ends what working began for a node, and lets go of the node's map unless it has been asked for through Node.
func (a *Atlas) worked(node *atlasNode) {
	a.lock.Lock()
	defer a.lock.Unlock()
	for one := node; one != nil; one = one.above {
		one.callers--
		if one.callers == 0 {
			one.releaseAll()
		}
	}
	if node.callers == 0 && !node.asked && a.nodes[node.path] == node {
		delete(a.nodes, node.path)
	}
}

func (a *Atlas) overview(ctx context.Context, node *atlasNode, progress Progress) (*Overview, error) {
	above, err := a.resolve(ctx, node.above, progress, false)
	if err != nil {
		return nil, err
	}
	key := a.overviewKey(node.path, &above)
	parent := above[namesTier].m
	a.lock.Lock()
	o := a.standing(node.path, key, parent)
	a.lock.Unlock()
	if o != nil {
		return o, nil
	}
	o, list, found := a.cache.loadOverview(ctx, a.spec, key)
	if !found {
		var got tiers
		if got, err = a.resolve(ctx, node, progress, true); err != nil {
			return nil, err
		}
		o, _ = a.reap(node, &above, &got)
		return o, nil
	}
	o.Parent = parent
	o.Path = node.path
	a.lock.Lock()
	a.overviews[node.path] = &overview{o: o, key: key, told: list}
	a.lock.Unlock()
	return o, nil
}

// overviewKey returns what stands for all that the overview of the region at path is made from, other than what the
// stages that make the region's map are told of the spec, given the makings of its continent's map.
func (a *Atlas) overviewKey(path spec.Path, above *tiers) string {
	return a.cutKey("overview", path, above)
}

// cutKey returns what stands for all that something of the given kind that is cut from the map of the region at path
// is made from, other than what the stages that make that map are told of the spec, given the makings of its
// continent's map.
func (a *Atlas) cutKey(kind string, path spec.Path, above *tiers) string {
	made := []string{kind, string(path), above[terrainTier].id, above[placesTier].id}
	for _, stage := range a.pipelines[level.Region] {
		if stage.tier <= placesTier {
			made = append(made, stage.Name)
		}
	}
	return digestOf(made...)
}

// standing returns the overview that the atlas has of the region at path, if it stands for what key stands for, as one
// of the given map of the region's continent. The caller holds the lock.
func (a *Atlas) standing(path spec.Path, key string, parent *Map) *Overview {
	have := a.overviews[path]
	if have == nil || have.key != key {
		return nil
	}
	// The continent's map is another once it has been given other names, which the overview does not go by.
	if have.o.Parent != parent {
		renamed := *have.o
		renamed.Parent = parent
		a.overviews[path] = &overview{o: &renamed, key: key, told: have.told}
		return &renamed
	}
	return have.o
}

// ReadyOverview returns the overview of the region at path if the atlas has it and nothing of the map of the
// region's continent is left to generate. Otherwise it returns nil.
func (a *Atlas) ReadyOverview(path spec.Path) *Overview {
	a.lock.Lock()
	defer a.lock.Unlock()
	if a.overviews[path] == nil {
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
	return a.standing(path, a.overviewKey(path, above), above[namesTier].m)
}
