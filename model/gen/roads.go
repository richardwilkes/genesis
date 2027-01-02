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
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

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
	// roadBands is how many bands the queue of a search has to what the step from one cell to the next costs at the
	// least where there is no road.
	roadBands = 16
	// roadGap is how much further apart than they reach the rooms of two roads must be for the roads to be sought at the
	// same time, as a multiple of what Spacing returns for the mesh. It is further than any two neighboring cells are
	// apart, which is at most 1.1 times that.
	roadGap = 2.0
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
	// What follows wants nothing of what the tier's stages have worked out, and takes much memory.
	ctx.letGo()
	router := newRoadRouter(m, roadGoing(m, ctx.Seed))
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
	wanted := make([]int32, 0, len(links))
	for i, one := range links {
		if !joined[pair{a: int32(one.a), b: int32(one.b)}] {
			wanted = append(wanted, int32(i))
		}
	}
	found, err := router.join(ctx, at, links, wanted, func(share float64) { ctx.Progress(0.2 + 0.7*share) })
	if err != nil {
		return err
	}
	for _, i := range wanted {
		if found[i].cells != nil {
			m.Roads = append(m.Roads, Road{
				Cells:  found[i].cells,
				From:   int32(links[i].a),
				To:     int32(links[i].b),
				Length: found[i].length,
				Parent: None,
			})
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

// newRoadRouter returns a router for the roads of a map, with the going that roadGoing returns for it.
func newRoadRouter(m *Map, going []float64) *roadRouter {
	router := &roadRouter{
		m:      m,
		cells:  make([]roadCell, len(m.Mesh.Pos)),
		perKey: roadBands / (sphere.Spacing(m.Mesh.Level) * kmPerRadian),
	}
	parallel(len(router.cells), func(start, end int) {
		for i := start; i < end; i++ {
			kind := m.Biome[i]
			router.cells[i] = roadCell{
				pos:    m.Mesh.Pos[i],
				height: m.Elevation[i],
				going:  going[i],
				cost:   math.Inf(1),
				wet:    m.Elevation[i] < 0 || m.Lake[i] != None,
				mire:   kind == biome.Wetland || kind == biome.Ice,
				river:  m.Flow[i] >= roadStream,
			}
		}
	})
	return router
}

// roadCell is what a router keeps of a cell, all in one place, so that a search reads one stretch of memory for each
// cell that it comes to.
type roadCell struct {
	pos sphere.Vec3
	// height is how high the cell is, and going what roadGoing returns for it.
	height float64
	going  float64
	// cost is the cost of the cheapest way found to the cell, which is infinite between searches, left how far it is
	// from the cell to where the search is making for, and from the cell before it on that way.
	cost float64
	left float64
	from int32
	// wet is whether the cell is under water, mire whether it is wetland or ice, river whether it has a river to
	// cross, and worn whether a road already runs through it.
	wet   bool
	mire  bool
	river bool
	worn  bool
}

// roadRouter finds the ways that roads take from one cell to another.
type roadRouter struct {
	m     *Map
	cells []roadCell
	// own is what the searches that the router makes one at a time keep.
	own roadSearch
	// perKey is how many bands the queue of a search has to one of cost.
	perKey float64
}

// roadSearch is what one search for a way keeps while it runs, which the next can use again. Searches that run at the
// same time each have their own.
type roadSearch struct {
	touched []int32
	queue   bandQueue
}

// roadWay is the way that a road takes, which has no cells if there is none for it.
type roadWay struct {
	cells  []int32
	length float64
}

// join returns the way of the road between the two places of each link that is wanted, at the link's index. wanted
// holds the indexes of those links, in order, and at the cell of each place. Each road goes by the roads of the links
// before it, as if they were laid one at a time. But a search keeps to the cells through which a road of the length
// allowed could run, and so has nothing to do with a road that can come nowhere near them. A road is therefore sought
// as soon as each one before it that could is laid, at the same time as others. tell is told what share of the roads
// have been sought.
func (r *roadRouter) join(ctx *StageCtx, at []int32, links []roadLink, wanted []int32, tell func(share float64),
) ([]roadWay, error) {
	ways := make([]roadWay, len(links))
	seek := func(s *roadSearch, link int32) {
		ways[link].cells, ways[link].length = r.seek(s, at[links[link].a], at[links[link].b])
	}
	noted := func(done int) error {
		if done%16 != 0 {
			return nil
		}
		tell(float64(done) / float64(len(wanted)))
		return ctx.Canceled()
	}
	workers := min(runtime.GOMAXPROCS(0), len(wanted))
	if workers <= 1 {
		for i, link := range wanted {
			seek(&r.own, link)
			if err := noted(i); err != nil {
				return nil, err
			}
		}
		return ways, nil
	}

	pos := r.m.Mesh.Pos
	rooms := make([]roadRoom, len(wanted))
	for i, link := range wanted {
		rooms[i] = roomFor(pos[at[links[link].a]], pos[at[links[link].b]])
	}
	// waiting holds how many of the roads that each road must follow have yet to be laid, and follow the roads that
	// must follow each, both by their place among those wanted.
	gap := roadGap * sphere.Spacing(r.m.Mesh.Level)
	waiting := make([]int32, len(wanted))
	follow := make([][]int32, len(wanted))
	for later := range rooms {
		for earlier := range later {
			if rooms[earlier].reaches(rooms[later], gap) {
				waiting[later]++
				follow[earlier] = append(follow[earlier], int32(later))
			}
		}
	}

	// Each of the goroutines seeks the roads that it is sent and says when each is laid. Only this goroutine decides
	// what is sent, and it has room for all of them, so none of the sends waits.
	ready := make(chan int32, len(wanted))
	laid := make(chan int32, len(wanted))
	var stopped atomic.Bool
	var seeking sync.WaitGroup
	for range workers {
		seeking.Go(func() {
			var own roadSearch
			for i := range ready {
				if !stopped.Load() {
					seek(&own, wanted[i])
				}
				laid <- i
			}
		})
	}
	sent := 0
	for i := range wanted {
		if waiting[i] == 0 {
			ready <- int32(i)
			sent++
		}
	}
	var err error
	for done := 0; done < sent; done++ {
		i := <-laid
		if err != nil {
			continue
		}
		if err = noted(done); err != nil {
			// The roads that are being sought are waited for, and no more are sent.
			stopped.Store(true)
			continue
		}
		for _, next := range follow[i] {
			waiting[next]--
			if waiting[next] == 0 {
				ready <- next
				sent++
			}
		}
	}
	close(ready)
	seeking.Wait()
	if err != nil {
		return nil, err
	}
	return ways, nil
}

// roadRoom is a ball that holds every cell through which a road between two places could run.
type roadRoom struct {
	middle sphere.Vec3
	// reach is how far from the middle the ball reaches, straight through the unit sphere.
	reach float64
}

// roomFor returns the room of a road between two points. A cell that a road of the length allowed may run through is
// no further from the two of them together than that length, and so no further from the point halfway between them
// than half of it.
func roomFor(a, b sphere.Vec3) roadRoom {
	return roadRoom{middle: a.Add(b).Scale(0.5), reach: roadMost(a, b) / kmPerRadian / 2}
}

// reaches reports whether a cell of this room may be in the other room or beside a cell of it, given a gap that is
// further than any two neighboring cells are apart.
func (r roadRoom) reaches(other roadRoom, gap float64) bool {
	return r.middle.Sub(other.middle).Length() <= r.reach+other.reach+gap
}

// roadMost returns how long a road between two points may be, in kilometers.
func roadMost(a, b sphere.Vec3) float64 {
	return roadStray*(a.AngleTo(b)*kmPerRadian) + roadMargin
}

// route returns the cells of the cheapest way for a road from cell a to cell b and its length in kilometers. If that is
// far longer than the straight line between them, it returns a dearer way that is not, or nil if there is none.
func (r *roadRouter) route(a, b int32) (cells []int32, length float64) {
	return r.seek(&r.own, a, b)
}

// seek returns what route does, for a search that may run at the same time as others.
func (r *roadRouter) seek(s *roadSearch, a, b int32) (cells []int32, length float64) {
	most := roadMost(r.cells[a].pos, r.cells[b].pos)
	// The last of these finds the shortest way there is.
	for _, haste := range []float64{0, 0.5, 0.75, 0.9, 1} {
		cells, length = r.search(s, a, b, most, haste, nil, false)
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
	cells, length = r.search(&r.own, a, b, math.Inf(1), 0, within, false)
	r.wear(cells)
	return cells, length
}

// across returns what along does for a way that may cross the sea and the lakes, which cost it so much that it
// crosses as little of them as it can.
func (r *roadRouter) across(a, b int32, within func(cell int32) bool) (cells []int32, length float64) {
	cells, length = r.search(&r.own, a, b, math.Inf(1), 0, within, true)
	r.wear(cells)
	return cells, length
}

// wear records that a road runs through the cells.
func (r *roadRouter) wear(cells []int32) {
	for _, cell := range cells {
		r.cells[cell].worn = true
	}
}

// search returns the cells of the best way from cell a to cell b and its length in kilometers, or nil if there is none
// that keeps to the cells through which a way of at most the given length could run. haste says what the best way is,
// from 0 for the cheapest to 1 for the shortest. Where within is not nil, the way enters only the cells that it
// reports as open. It crosses water only if afloat is set. Of what the router holds, it writes only to those cells and
// reads only them and the cells beside them.
func (r *roadRouter) search(s *roadSearch, a, b int32, most, haste float64, within func(cell int32) bool, afloat bool,
) (cells []int32, length float64) {
	mesh := r.m.Mesh
	all := r.cells
	start, goal := all[a].pos, all[b].pos
	// How far apart two points are is taken straight through the planet while searching, which is much quicker to
	// work out than the way over its surface, never longer, and as good as the same from one cell to the next.
	apart := func(p, q sphere.Vec3) float64 { return p.Sub(q).Length() * kmPerRadian }
	// The least that a kilometer can cost, which is along a road where the going is as easy as it gets.
	least := (1-haste)*roadWorn + haste
	all[a].cost = 0
	all[a].left = apart(start, goal)
	s.touched = append(s.touched[:0], a)
	s.queue.restart(least*all[a].left, r.perKey)
	s.queue.push(least*all[a].left, a, 0)
	for s.queue.len() > 0 {
		item := s.queue.pop()
		if item.cell == b {
			break
		}
		// An entry that a cheaper way to its cell has overtaken is of no use.
		at := &all[item.cell]
		so := at.cost
		if item.key > so+least*at.left {
			continue
		}
		// What it costs to reach each neighbor this way is worked out for all of them before any is compared with what
		// it costs already, so that working out the one does not wait to hear how the comparison before it went.
		around := mesh.Neighbors(item.cell)
		var costs [6]float64
		for k, next := range around {
			to := &all[next]
			if to.wet && !afloat {
				costs[k] = math.Inf(1)
				continue
			}
			km := apart(at.pos, to.pos)
			var step float64
			if to.wet {
				step = km * roadWater
			} else {
				// A way that comes off the water climbs from its surface.
				slope := math.Abs(to.height-max(at.height, 0)) / km / roadSteep
				step = km * (1 + slope*slope)
				if to.mire {
					step *= roadMire
				}
				if to.river {
					step += roadFord + roadBridge*math.Log(r.m.Flow[next]/roadStream)
				}
				step *= to.going
			}
			if to.worn && at.worn {
				step *= roadWorn
			}
			costs[k] = so + ((1-haste)*step + haste*km)
		}
		for k, next := range around {
			to := &all[next]
			cost := costs[k]
			if !(cost < to.cost) {
				continue
			}
			// Whether a way may enter the cell at all is only worked out for a cell that one would, and once.
			if math.IsInf(to.cost, 1) {
				if within != nil && !within(next) {
					continue
				}
				left := apart(to.pos, goal)
				if apart(start, to.pos)+left > most {
					continue
				}
				to.left = left
				s.touched = append(s.touched, next)
			}
			to.cost = cost
			to.from = item.cell
			s.queue.push(cost+least*to.left, next, 0)
		}
	}
	if !math.IsInf(all[b].cost, 1) {
		for cell := b; cell != a; cell = all[cell].from {
			cells = append(cells, cell)
			length += mesh.Pos[cell].AngleTo(mesh.Pos[all[cell].from]) * kmPerRadian
		}
		cells = append(cells, a)
		slices.Reverse(cells)
	}
	for _, cell := range s.touched {
		all[cell].cost = math.Inf(1)
	}
	return cells, length
}
