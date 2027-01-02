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
	"strconv"

	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// regionArea is the area a region has on average, in square kilometers, and regionIsland the share of that below
	// which a stretch of land that the sea cuts off is part of the nearest region rather than one or more of its own.
	regionArea   = 800000
	regionIsland = 0.3
	// The going across country, which decides where one region ends and the next begins, is measured in kilometers of
	// level lowland. regionHeight is how much further each kilometer of high ground counts for, at 1,000 meters above
	// the sea, regionClimb how many kilometers each meter of climb or descent adds, regionLake how much further each
	// kilometer of a lake counts for, and regionRiver how many kilometers crossing a large river adds.
	regionHeight = 1.0
	regionClimb  = 0.15
	regionLake   = 2.0
	regionRiver  = 150
	// regionRough is how much harder or easier the going is from one stretch of country to the next for no reason
	// that the map shows, as a power of e, and regionRoughWidth the width of those stretches, in kilometers. It keeps
	// a border across open country from running straight.
	regionRough      = 1.2
	regionRoughWidth = 80
	// regionRiverFlow is the least flow, in cubic meters a second, of a river large enough to part regions.
	regionRiverFlow = 1000
	// regionRounds is how many times the places that regions grow from are moved to the middle of what grew.
	regionRounds = 3
	// seatsDone is how much of the stage's work is done once those places are found.
	seatsDone = 0.3
	// spreadBands is how many bands the queue of spread has to the kilometers between two neighboring cells.
	spreadBands = 64
)

// Region is a part of a continent, bounded by the sea and by the ridges and large rivers that part it from its
// neighbors, together with the islands that lie nearer to it than to any other.
type Region struct {
	// ID identifies the region within its continent. The largest is "r1", the next largest "r2" and so on.
	ID string
	// Name is the region's name.
	Name string
	// Cells holds the cells of the region and its islands, in ascending order.
	Cells []int32
	// Area is the area of those cells, in steradians.
	Area float64
	// Center is the point of the unit sphere at the middle of the region, and Radius the angle, in radians, from there
	// to the farthest of its cells. Its islands are left out, as a continent's are.
	Center sphere.Vec3
	Radius float64
	// Islands holds, for each of the region's islands, a cap that holds the whole of it, in the order of the islands'
	// lowest cells.
	Islands []sphere.Cap
	// Extent is a cap that holds the middle of every one of the region's cells, those of its islands too: the one that
	// Center and Radius describe if that does, and otherwise one near to the smallest that does.
	Extent sphere.Cap
	// Population is how many people the region's land feeds, to the nearest thousand.
	Population int
	// Cities holds the indexes in the map's Cities of the region's cities, largest first.
	Cities []int32
}

// regions divides a continent's land into regions. Each region grows from one place over the land around it until it
// meets its neighbors, more slowly over high or steep ground and across large rivers, so that the borders settle on
// the ridges and the rivers. The places are spread evenly over the world's map of the continent, which is quick, and
// the regions then grow over the continent's own.
func regions(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	count := len(mesh.Pos)
	continent := int32(slices.IndexFunc(parent.Continents, func(one Continent) bool { return one.ID == m.Path.ID() }))
	if continent < 0 {
		return errs.New(i18n.Text("the world has no %q", string(m.Path)))
	}

	// A cell of the land is of the continent that the nearest of the world's cells of land around it is of. Where the
	// world has only sea around it, it is of the continent that the nearest cell settled that way is of, or of this
	// one if there is no such cell in its part of the map.
	lineage := ctx.lineage()
	holder := make([]int32, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			holder[i] = None
			if m.Elevation[i] < 0 {
				continue
			}
			var most float64
			for k, corner := range lineage.Corners[i] {
				if corner == sphere.NoVertex {
					break
				}
				if on := parent.Continent[mesh.Source[corner]]; on != None && lineage.Weights[i][k] > most {
					most = lineage.Weights[i][k]
					holder[i] = on
				}
			}
		}
	})
	settled := make([]int32, 0, count)
	for i, on := range holder {
		if on != None {
			settled = append(settled, int32(i))
		}
	}
	for at := 0; at < len(settled); at++ {
		cell := settled[at]
		for _, neighbor := range mesh.Neighbors(cell) {
			if holder[neighbor] == None {
				holder[neighbor] = holder[cell]
				settled = append(settled, neighbor)
			}
		}
	}
	// The cells at the edge of the map are not whole, and what the map has there is not to be relied on.
	own := make([]bool, count)
	for i, on := range holder {
		own[i] = m.Elevation[i] >= 0 && (on == continent || on == None) && mesh.Complete(int32(i))
	}

	seats, err := regionSeats(ctx, parent, continent)
	if err != nil {
		return err
	}
	ctx.Progress(seatsDone)
	seeds := make([]int32, len(seats))
	for i, seat := range seats {
		seeds[i] = mesh.Carried(seat)
	}
	m.Region = spread(mesh, seeds, func(cell int32) bool { return own[cell] }, regionCost(m, noise.New(ctx.Seed)))
	if err = ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.8)

	m.Regions = make([]Region, len(seeds))
	for i := range int32(count) {
		if at := m.Region[i]; at != None {
			region := &m.Regions[at]
			region.Center = region.Center.Add(mesh.Pos[i].Scale(mesh.Area[i]))
		}
	}
	for i := range m.Regions {
		region := &m.Regions[i]
		if region.Center.Length() < 1e-12 {
			region.Center = mesh.Pos[seeds[i]]
		}
		region.Center = region.Center.Normalize()
	}
	for i := range int32(count) {
		if at := m.Region[i]; at != None {
			region := &m.Regions[at]
			region.Radius = max(region.Radius, region.Center.AngleTo(mesh.Pos[i]))
		}
	}
	attachIslands(m, own)

	// The largest region comes first. Regions were numbered in the order of the places they grew from, which settles
	// the order of any that are the same size.
	for i := range int32(count) {
		if at := m.Region[i]; at != None {
			region := &m.Regions[at]
			region.Cells = append(region.Cells, i)
			region.Area += mesh.Area[i]
		}
	}
	parallel(len(m.Regions), func(start, end int) {
		for i := start; i < end; i++ {
			region := &m.Regions[i]
			region.Extent = extent(mesh, region.Cells, sphere.Cap{Center: region.Center, Radius: region.Radius})
		}
	})
	order := make([]int32, len(m.Regions))
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortStableFunc(order, func(a, b int32) int { return cmp.Compare(m.Regions[b].Area, m.Regions[a].Area) })
	place := make([]int32, len(order))
	sorted := make([]Region, len(order))
	for to, from := range order {
		place[from] = int32(to)
		sorted[to] = m.Regions[from]
		sorted[to].ID = "r" + strconv.Itoa(to+1)
	}
	m.Regions = sorted
	for i, at := range m.Region {
		if at != None {
			m.Region[i] = place[at]
		}
	}
	return nil
}

// regionCost returns the function that gives how far it is from one cell of a map to a neighbor of it, as the going
// across country has it. rough is the source of what the map does not show.
func regionCost(m *Map, rough noise.Noise) func(from, to int32) float64 {
	mesh := m.Mesh
	river := make([]bool, len(mesh.Pos))
	for i := range m.Rivers {
		cells := m.Rivers[i].Cells
		for _, cell := range cells[:len(cells)-1] {
			river[cell] = m.Flow[cell] >= regionRiverFlow
		}
	}
	// How much further a kilometer counts for in each cell.
	weight := make([]float64, len(mesh.Pos))
	parallel(len(weight), func(start, end int) {
		for i := start; i < end; i++ {
			height := max(m.Elevation[i], 0) / 1000
			at := mesh.Pos[i].Scale(kmPerRadian / regionRoughWidth)
			weight[i] = math.Exp(regionRough*rough.At(at.X, at.Y, at.Z)) + regionHeight*height*math.Sqrt(height)
			if m.Lake[i] != None {
				weight[i] += regionLake
			}
		}
	})
	return func(from, to int32) float64 {
		km := mesh.Pos[to].Sub(mesh.Pos[from]).Length() * kmPerRadian
		cost := km*weight[to] + regionClimb*math.Abs(m.Elevation[to]-m.Elevation[from])
		if river[to] && !river[from] {
			cost += regionRiver
		}
		return cost
	}
}

// spread grows a region from each of the seeds over the cells that within reports, each cell going to the region
// that reaches it first by the distances that cost gives between neighbors. It returns the region of each cell, as
// the index of its seed, or None for a cell that none reached.
func spread(mesh *sphere.Mesh, seeds []int32, within func(cell int32) bool, cost func(from, to int32) float64) []int32 {
	region := make([]int32, len(mesh.Pos))
	// nearest holds the least distance at which each cell is waiting to be reached.
	nearest := make([]float64, len(mesh.Pos))
	for i := range region {
		region[i] = None
		nearest[i] = math.Inf(1)
	}
	var queue bandQueue
	queue.restart(0, spreadBands/(sphere.Spacing(mesh.Level)*kmPerRadian))
	for i, seed := range seeds {
		nearest[seed] = 0
		queue.push(0, seed, int32(i))
	}
	for queue.len() > 0 {
		item := queue.pop()
		if region[item.cell] != None {
			continue
		}
		region[item.cell] = item.tag
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if region[neighbor] != None || !within(neighbor) {
				continue
			}
			// A cell that two regions would reach at the same distance goes to the one whose seed comes first.
			if distance := item.key + cost(item.cell, neighbor); distance <= nearest[neighbor] {
				nearest[neighbor] = distance
				queue.push(distance, neighbor, item.tag)
			}
		}
	}
	return region
}

// regionSeats returns the cells of the world that a continent's regions grow from. Each stretch of the continent's
// land that is large enough has as many as its area calls for. They start far apart from one another, the first at a
// place drawn from the seed, and are then moved a few times to the middle of what grows from them. The only error is
// that of a canceled generation.
func regionSeats(ctx *StageCtx, world *Map, continent int32) ([]int32, error) {
	mesh := world.Mesh
	cells := world.Continents[continent].Cells
	rnd := ctx.Seed.Rand()
	cost := regionCost(world, noise.New(ctx.Seed))
	// lowland scales a distance down for a cell on high ground, which is a poor place for a region to grow from.
	lowland := func(cell int32) float64 {
		height := max(world.Elevation[cell], 0) / 1000
		return 1 / (1 + regionHeight*height*math.Sqrt(height))
	}

	// Find the stretches of land, largest first.
	piece := make(map[int32]int32, len(cells))
	var pieces [][]int32
	for _, cell := range cells {
		if _, done := piece[cell]; done {
			continue
		}
		id := int32(len(pieces))
		piece[cell] = id
		members := []int32{cell}
		for at := 0; at < len(members); at++ {
			for _, neighbor := range mesh.Neighbors(members[at]) {
				if _, done := piece[neighbor]; !done && world.Continent[neighbor] == continent {
					piece[neighbor] = id
					members = append(members, neighbor)
				}
			}
		}
		slices.Sort(members)
		pieces = append(pieces, members)
	}
	areas := make([]float64, len(pieces))
	var total float64
	for i, members := range pieces {
		for _, cell := range members {
			areas[i] += mesh.Area[cell] * kmPerRadian * kmPerRadian
		}
		total += areas[i]
	}
	order := make([]int, len(pieces))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(areas[b], areas[a]) })

	// distance holds how far each cell is from the nearest of the places on its stretch of land.
	distance := make([]float64, len(mesh.Pos))
	for i := range distance {
		distance[i] = math.Inf(1)
	}
	var seats []int32
	var before float64
	for rank, i := range order {
		members := pieces[i]
		if rank > 0 && areas[i] < regionIsland*regionArea {
			break
		}
		within := func(cell int32) bool { return piece[cell] == int32(i) && world.Continent[cell] == continent }
		wanted := max(int(areas[i]/regionArea+0.5), 1)
		own := []int32{members[rnd.Intn(len(members))]}
		reach(mesh, own[0], distance, within, cost)
		// remote holds the cells by how far each was, when last looked at, from the places there were, farthest first.
		// A new place only brings cells nearer, so the first that is as far as it was is the farthest.
		var remote cellQueue
		remoteness := func(cell int32) float64 { return distance[cell] * lowland(cell) }
		for _, cell := range members {
			remote.push(-remoteness(cell), cell, 0)
		}
		for len(own) < min(wanted, len(members)) {
			if err := ctx.Canceled(); err != nil {
				return nil, err
			}
			ctx.Progress(seatsDone * (before + areas[i]*float64(len(own))/float64(wanted)) / total)
			// The next goes where the going from those there are is longest.
			next := remote.pop()
			for far := remoteness(next.cell); -next.key != far; far = remoteness(next.cell) {
				remote.push(-far, next.cell, 0)
				next = remote.pop()
			}
			if next.key == 0 {
				break
			}
			own = append(own, next.cell)
			reach(mesh, next.cell, distance, within, cost)
		}
		for range regionRounds {
			if err := ctx.Canceled(); err != nil {
				return nil, err
			}
			grown := spread(mesh, own, within, cost)
			centers := make([]sphere.Vec3, len(own))
			for _, cell := range members {
				centers[grown[cell]] = centers[grown[cell]].Add(mesh.Pos[cell].Scale(mesh.Area[cell]))
			}
			nearest := make([]float64, len(own))
			for k := range nearest {
				nearest[k] = math.Inf(1)
			}
			for _, cell := range members {
				k := grown[cell]
				if away := centers[k].Normalize().AngleTo(mesh.Pos[cell]) / lowland(cell); away < nearest[k] {
					nearest[k] = away
					own[k] = cell
				}
			}
		}
		seats = append(seats, own...)
		before += areas[i]
	}
	return seats, ctx.Canceled()
}

// reach updates distance, which holds how far each cell is from the nearest of some places, or infinity if there is no
// way there, for one more place. Distances are those that cost gives between neighbors, going only over the cells that
// within reports. Only the cells that the new place is the nearest to are searched.
func reach(mesh *sphere.Mesh, from int32, distance []float64, within func(cell int32) bool,
	cost func(from, to int32) float64,
) {
	var queue cellQueue
	distance[from] = 0
	queue.push(0, from, 0)
	for queue.len() > 0 {
		item := queue.pop()
		if item.key > distance[item.cell] {
			continue
		}
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if !within(neighbor) {
				continue
			}
			if far := item.key + cost(item.cell, neighbor); far < distance[neighbor] {
				distance[neighbor] = far
				queue.push(far, neighbor, 0)
			}
		}
	}
}

// attachIslands gives each stretch of the continent's land that no region grew over to the region nearest to it,
// counting in cells, land and sea alike, as one of that region's islands.
func attachIslands(m *Map, own []bool) {
	if len(m.Regions) == 0 {
		// With no region to give the land to, the search below would never end.
		return
	}
	mesh := m.Mesh
	// Let every region spread over whatever lies around it, a cell at a time.
	nearest := slices.Clone(m.Region)
	reached := make([]int32, 0, len(nearest))
	for i, at := range nearest {
		if at != None {
			reached = append(reached, int32(i))
		}
	}
	for at := 0; at < len(reached); at++ {
		cell := reached[at]
		for _, neighbor := range mesh.Neighbors(cell) {
			if nearest[neighbor] == None {
				nearest[neighbor] = nearest[cell]
				reached = append(reached, neighbor)
			}
		}
	}
	// A stretch of land goes whole to the region that reached its first cell. One that lies in a part of the map that
	// no region's part of it touches goes to the region whose middle is nearest.
	var stretch []int32
	for i := range int32(len(mesh.Pos)) {
		if !own[i] || m.Region[i] != None {
			continue
		}
		to := nearest[i]
		if to == None {
			for k := range m.Regions {
				if to == None || m.Regions[k].Center.Dot(mesh.Pos[i]) > m.Regions[to].Center.Dot(mesh.Pos[i]) {
					to = int32(k)
				}
			}
		}
		m.Region[i] = to
		stretch = append(stretch[:0], i)
		for at := 0; at < len(stretch); at++ {
			for _, neighbor := range mesh.Neighbors(stretch[at]) {
				if own[neighbor] && m.Region[neighbor] == None {
					m.Region[neighbor] = to
					stretch = append(stretch, neighbor)
				}
			}
		}
		m.Regions[to].Islands = append(m.Regions[to].Islands, island(mesh, stretch))
	}
}
