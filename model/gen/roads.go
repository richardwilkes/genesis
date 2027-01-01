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
	"cmp"
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/road"
	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// roadSteep is the slope, in meters a kilometer, on which a kilometer of road costs as much as two on the level.
	roadSteep = 50
	// roadMire is how many times as much a kilometer of road costs across wetland or ice as across other land.
	roadMire = 3
	// Crossing a river costs as much as roadFord kilometers of road where the river carries roadStream cubic meters a
	// second, and roadBridge more for each time that it carries e times as much. A smaller stream costs nothing.
	roadStream = 20.0
	roadFord   = 2.0
	roadBridge = 4.0
	// roadWorn is what a kilometer along a road that is already there costs, as a share of what it would otherwise.
	roadWorn = 0.35
	// A stretch of road can cost more for no reason that the map shows, which is what makes a road across a plain
	// wander: up to roadWander times as much again in patches of country up to roadWanderWidth kilometers wide, and up
	// to roadRough times as much again from one cell to the next. Without the second, a road that wanders keeps to the
	// lines of the mesh.
	roadWander      = 2.0
	roadWanderWidth = 60.0
	roadRough       = 3.0
	// roadStray is how much longer than the straight line between two places a road between them may be, as a
	// multiple of it, and roadMargin the kilometers allowed on top of that. A road that would have to be longer is not
	// built.
	roadStray  = 1.7
	roadMargin = 12.0
	// roadWater is how many times as much a kilometer costs across water as over level ground, for a stretch of a
	// highway that has no way around.
	roadWater = 20.0
	// What two places have to do with each other is the product of their populations over the kilometers of road
	// between them. The roadBusyShare of a region's ways that carry the most of that are roads rather than tracks, if
	// they carry at least roadBusy of it, and the roadTrunkShare that carry the most are highways, if they carry at
	// least roadTrunk.
	roadBusy       = 5e5
	roadBusyShare  = 0.45
	roadTrunk      = 5e6
	roadTrunkShare = 0.12
)

// Road is a way between two places. On a continent's map it is a highway between two of the continent's cities. On a
// region's map it is either a stretch of one of those, as far as the map shows it, or a way between two of the
// region's settlements.
type Road struct {
	// Cells holds the cells the road runs through, from the one end to the other. Where roads share a stretch of
	// country they share its cells. Only a stretch of a highway on a region's map may have cells under water, where
	// the finer land has water in its way that it cannot get around.
	Cells []int32
	// From and To are the indexes of the places at its ends, in the map's Cities on a continent's map and in its
	// Settlements on a region's. Either is None for an end of a stretch of a highway that is not at one of the
	// region's settlements.
	From int32
	To   int32
	// Length is how long the road is, in kilometers.
	Length float64
	// Kind says how much of a road it is, which goes by how much it has to carry. A continent's are all highways.
	Kind road.Kind
	// Parent is the index in the parent map's Roads of the highway that this is a stretch of, or None.
	Parent int32
}

// roadLink is two places for a road to join.
type roadLink struct {
	a, b int
	// worth is what the two have to do with each other: the product of their populations over the kilometers between
	// them.
	worth float64
}

// roadLinks returns the pairs of places that are neighbors, which two are if no other is nearer to the point halfway
// between them than they are. Those with the most to do with each other come first. at holds the cell that each place
// stands in, and people how many live there.
func roadLinks(mesh *sphere.Mesh, at []int32, people []int) []roadLink {
	var links []roadLink
	for a := range at {
		for b := a + 1; b < len(at); b++ {
			middle := mesh.Pos[at[a]].Add(mesh.Pos[at[b]]).Normalize()
			reach := middle.Dot(mesh.Pos[at[a]])
			between := false
			for k := range at {
				if k != a && k != b && middle.Dot(mesh.Pos[at[k]]) > reach {
					between = true
					break
				}
			}
			if !between {
				km := mesh.Pos[at[a]].AngleTo(mesh.Pos[at[b]]) * kmPerRadian
				links = append(links, roadLink{a: a, b: b, worth: float64(people[a]) * float64(people[b]) / max(km, 1)})
			}
		}
	}
	slices.SortStableFunc(links, func(x, y roadLink) int { return cmp.Compare(y.worth, x.worth) })
	return links
}

// roads lays a region's roads. The stretches of its continent's highways that cross its map come first, held to
// where the continent's map has them. Then each of the region's settlements is joined to those around it: two places
// are joined if no third lies between them. Each road takes the cheapest way over the land, which keeps to level
// ground, goes around the sea and the lakes, crosses rivers where it must and follows a road that is already there
// where it can, unless that makes it too long, when it takes a shorter way that costs more. Where the land is all the
// same to it, it wanders. The busiest roads are laid first, so that the lesser ones join them. A road between
// settlements is then a track, a road or a highway by how much of the coming and going between all the region's places
// would use it, against the region's other roads.
func roads(ctx *StageCtx) error {
	m := ctx.Map
	places := m.Settlements
	count := len(places)
	if count < 2 && len(ctx.Parent.Roads) == 0 {
		return nil
	}
	router := newRoadRouter(m, ctx.Seed)
	holdHighways(ctx, router)
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.2)

	// Two cities that a highway joins have their road already.
	type pair struct{ a, b int32 }
	joined := make(map[pair]bool)
	for i := range m.Roads {
		if one := &m.Roads[i]; one.From != None && one.To != None {
			joined[pair{a: min(one.From, one.To), b: max(one.From, one.To)}] = true
		}
	}
	at := make([]int32, count)
	people := make([]int, count)
	for i := range places {
		at[i] = places[i].Cell
		people[i] = places[i].Population
	}
	links := roadLinks(m.Mesh, at, people)
	for i, one := range links {
		if !joined[pair{a: int32(one.a), b: int32(one.b)}] {
			if cells, length := router.route(at[one.a], at[one.b]); cells != nil {
				m.Roads = append(m.Roads, Road{
					Cells:  cells,
					From:   int32(one.a),
					To:     int32(one.b),
					Length: length,
					Parent: None,
				})
			}
		}
		if i%16 == 0 {
			if err := ctx.Canceled(); err != nil {
				return err
			}
			ctx.Progress(0.2 + 0.7*float64(i)/float64(len(links)))
		}
	}

	// The coming and going between two places takes the shortest way by road, and counts toward every road on it.
	type way struct {
		to   int32
		road int32
	}
	ways := make([][]way, count)
	for i := range m.Roads {
		// A stretch of a highway that leaves the region is of no use for getting about within it.
		if one := &m.Roads[i]; one.From != None && one.To != None {
			ways[one.From] = append(ways[one.From], way{to: one.To, road: int32(i)})
			ways[one.To] = append(ways[one.To], way{to: one.From, road: int32(i)})
		}
	}
	carried := make([]float64, len(m.Roads))
	far := make([]float64, count)
	by := make([]int32, count)
	var queue cellQueue
	for start := range count {
		for i := range far {
			far[i] = math.Inf(1)
			by[i] = None
		}
		far[start] = 0
		queue.items = queue.items[:0]
		queue.push(0, int32(start), 0)
		for queue.len() > 0 {
			item := queue.pop()
			if item.key > far[item.cell] {
				continue
			}
			for _, next := range ways[item.cell] {
				if km := item.key + m.Roads[next.road].Length; km < far[next.to] {
					far[next.to] = km
					by[next.to] = next.road
					queue.push(km, next.to, 0)
				}
			}
		}
		for end := start + 1; end < count; end++ {
			if math.IsInf(far[end], 1) {
				continue
			}
			share := float64(places[start].Population) * float64(places[end].Population) / max(far[end], 1)
			// The way back to the start has fewer roads than there are places.
			place := int32(end)
			for range count {
				taken := by[place]
				if taken == None {
					break
				}
				carried[taken] += share
				if one := &m.Roads[taken]; one.From == place {
					place = one.To
				} else {
					place = one.From
				}
			}
		}
	}
	// The continent's highways are highways whatever they carry here, and the rest are ranked among themselves.
	var ranked []float64
	for i := range m.Roads {
		if m.Roads[i].Parent == None {
			ranked = append(ranked, carried[i])
		}
	}
	if len(ranked) == 0 {
		return nil
	}
	slices.Sort(ranked)
	least := func(share float64) float64 { return ranked[int((1-share)*float64(len(ranked)-1)+0.5)] }
	trunk := max(roadTrunk, least(roadTrunkShare))
	busy := max(roadBusy, least(roadBusyShare))
	for i := range m.Roads {
		switch one := &m.Roads[i]; {
		case one.Parent != None:
		case carried[i] >= trunk:
			one.Kind = road.Highway
		case carried[i] >= busy:
			one.Kind = road.Road
		default:
			one.Kind = road.Track
		}
	}
	return nil
}

// roadGoing returns how many times as much a stretch of road costs in each cell of a map's dry land as the land there
// accounts for, which is at least once. It differs from one patch of country to the next and from cell to cell. A
// cell under water has none.
func roadGoing(m *Map, from seed.Seed) []float64 {
	mesh := m.Mesh
	patches := noise.New(from.Derive("patches"))
	fractal := noise.Fractal{Octaves: 3, Frequency: 1, Lacunarity: 2, Gain: 0.5}
	rough := from.Derive("rough")
	going := make([]float64, len(mesh.Pos))
	parallel(len(going), func(start, end int) {
		for i := start; i < end; i++ {
			if m.Elevation[i] < 0 || m.Lake[i] != None {
				continue
			}
			at := mesh.Pos[i].Scale(kmPerRadian / roadWanderWidth)
			own := rough.DeriveN(mesh.IDs[i]).Rand()
			going[i] = 1 + roadWander*(patches.FBM(fractal, at.X, at.Y, at.Z)+1)/2 + roadRough*own.Float64()
		}
	})
	return going
}

// newRoadRouter returns a router for the roads of a map, with the going that the seed gives it.
func newRoadRouter(m *Map, from seed.Seed) *roadRouter {
	count := len(m.Mesh.Pos)
	router := &roadRouter{
		m:     m,
		going: roadGoing(m, from),
		cost:  make([]float64, count),
		from:  make([]int32, count),
		worn:  make([]bool, count),
	}
	for i := range router.cost {
		router.cost[i] = math.Inf(1)
	}
	return router
}

// roadRouter finds the ways that roads take from one cell to another.
type roadRouter struct {
	m *Map
	// going holds what roadGoing returns for the map.
	going []float64
	// cost holds the cost of the cheapest way found to each cell, which is infinite between searches, and from the
	// cell before it on that way.
	cost    []float64
	from    []int32
	touched []int32
	// worn holds whether a road already runs through each cell.
	worn  []bool
	queue cellQueue
}

// route returns the cells of the cheapest way for a road from cell a to cell b and its length in kilometers. If that is
// far longer than the straight line between them, it returns a dearer way that is not, or nil if there is none.
func (r *roadRouter) route(a, b int32) (cells []int32, length float64) {
	straight := r.m.Mesh.Pos[a].AngleTo(r.m.Mesh.Pos[b]) * kmPerRadian
	most := roadStray*straight + roadMargin
	// The last of these finds the shortest way there is.
	for _, haste := range []float64{0, 0.5, 0.75, 0.9, 1} {
		cells, length = r.search(a, b, most, haste, nil, false)
		if cells == nil {
			return nil, 0
		}
		if length <= most {
			r.wear(cells)
			return cells, length
		}
	}
	return nil, 0
}

// along returns the cells of the cheapest way for a road from cell a to cell b that enters only cells that within
// reports as open to it, and its length in kilometers, or nil if there is none.
func (r *roadRouter) along(a, b int32, within func(cell int32) bool) (cells []int32, length float64) {
	cells, length = r.search(a, b, math.Inf(1), 0, within, false)
	r.wear(cells)
	return cells, length
}

// across returns what along does for a way that may cross the sea and the lakes, which cost it so much that it
// crosses as little of them as it can.
func (r *roadRouter) across(a, b int32, within func(cell int32) bool) (cells []int32, length float64) {
	cells, length = r.search(a, b, math.Inf(1), 0, within, true)
	r.wear(cells)
	return cells, length
}

// wear records that a road runs through the cells.
func (r *roadRouter) wear(cells []int32) {
	for _, cell := range cells {
		r.worn[cell] = true
	}
}

// search returns the cells of the best way from cell a to cell b and its length in kilometers, or nil if there is none
// that keeps to the cells through which a way of at most the given length could run. haste says what the best way is,
// from 0 for the cheapest to 1 for the shortest. Where within is not nil, the way enters only the cells that it
// reports as open. It crosses water only if afloat is set.
func (r *roadRouter) search(a, b int32, most, haste float64, within func(cell int32) bool, afloat bool,
) (cells []int32, length float64) {
	m := r.m
	mesh := m.Mesh
	goal := mesh.Pos[b]
	// How far apart two points are is taken straight through the planet while searching, which is much quicker to
	// work out than the way over its surface, never longer, and as good as the same from one cell to the next.
	apart := func(p, q sphere.Vec3) float64 { return p.Sub(q).Length() * kmPerRadian }
	straight := apart(mesh.Pos[a], goal)
	// The least that a kilometer can cost, which is along a road where the going is as easy as it gets.
	least := (1-haste)*roadWorn + haste
	r.cost[a] = 0
	r.touched = append(r.touched[:0], a)
	r.queue.items = r.queue.items[:0]
	r.queue.push(least*straight, a, 0)
	for r.queue.len() > 0 {
		item := r.queue.pop()
		if item.cell == b {
			break
		}
		// An entry that a cheaper way to its cell has overtaken is of no use. What is left to go is worked out just
		// as it was when the entry was made, so that the two agree to the last bit.
		here := mesh.Pos[item.cell]
		so := r.cost[item.cell]
		if left := apart(here, goal); item.key > so+least*left {
			continue
		}
		for _, next := range mesh.Neighbors(item.cell) {
			wet := m.Elevation[next] < 0 || m.Lake[next] != None
			if (wet && !afloat) || (within != nil && !within(next)) {
				continue
			}
			p := mesh.Pos[next]
			left := apart(p, goal)
			if apart(mesh.Pos[a], p)+left > most {
				continue
			}
			km := apart(here, p)
			var step float64
			if wet {
				step = km * roadWater
			} else {
				// A way that comes off the water climbs from its surface.
				slope := math.Abs(m.Elevation[next]-max(m.Elevation[item.cell], 0)) / km / roadSteep
				step = km * (1 + slope*slope)
				if kind := m.Biome[next]; kind == biome.Wetland || kind == biome.Ice {
					step *= roadMire
				}
				if flow := m.Flow[next]; flow >= roadStream {
					step += roadFord + roadBridge*math.Log(flow/roadStream)
				}
				step *= r.going[next]
			}
			if r.worn[next] && r.worn[item.cell] {
				step *= roadWorn
			}
			step = (1-haste)*step + haste*km
			if cost := so + step; cost < r.cost[next] {
				if math.IsInf(r.cost[next], 1) {
					r.touched = append(r.touched, next)
				}
				r.cost[next] = cost
				r.from[next] = item.cell
				r.queue.push(cost+least*left, next, 0)
			}
		}
	}
	if !math.IsInf(r.cost[b], 1) {
		for cell := b; cell != a; cell = r.from[cell] {
			cells = append(cells, cell)
			length += mesh.Pos[cell].AngleTo(mesh.Pos[r.from[cell]]) * kmPerRadian
		}
		cells = append(cells, a)
		slices.Reverse(cells)
	}
	for _, cell := range r.touched {
		r.cost[cell] = math.Inf(1)
	}
	return cells, length
}
