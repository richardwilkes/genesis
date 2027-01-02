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
	"math"
	"slices"

	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
)

// None marks an index of a cell, a lake or a river that refers to nothing.
const None = -1

const (
	// basinDepth is how far below its rim, in meters, the floor of a hollow in the land must lie to hold a lake.
	// Shallower hollows have long since filled with sediment and become plains.
	basinDepth = 150
	// riverFlow is the least flow, in cubic meters a second, that counts as a river on a map of the world, and
	// riverBasin the least area of land, in square kilometers, that a river drains. Without the second, every cell of
	// a rain-soaked mountainside would have a river of its own.
	riverFlow  = 400
	riverBasin = 25000
	// evaporationPerDegree is how much water open water gives up to the air in a year, in millimeters, for each degree
	// Celsius of warmth as growingWarmth gives it.
	evaporationPerDegree = 58.93
	// hottest is the temperature, in degrees Celsius, above which more warmth neither evaporates more water nor grows
	// more.
	hottest = 30
	// secondsPerYear turns a volume a year into a flow.
	secondsPerYear = 365.25 * 24 * 3600
	// flowPerRunoff is the flow, in cubic meters a second, that a millimeter of water a year makes when gathered from
	// a steradian of the planet's surface.
	flowPerRunoff = kmPerRadian * kmPerRadian * 1000 / secondsPerYear
)

// Lake is a body of fresh or salt water that lies on the land.
type Lake struct {
	// Name is the lake's name.
	Name string
	// Cells holds the cells the lake covers, in ascending order.
	Cells []int32
	// Level is the height of the lake's surface above sea level, in meters.
	Level float64
	// Outlet is the lake cell that the lake spills from, or None if evaporation takes all the water that reaches it or
	// if it is a lake of the parent map's that spills beyond the edge of this one.
	Outlet int32
	// Parent is the index in the parent map's Lakes of the lake this is a finer map of, or None if that has no such
	// lake.
	Parent int32
}

// River is one river, from its source to where it ends.
type River struct {
	// Name is the river's name.
	Name string
	// Cells holds the cells the river runs through, from its source to the cell it ends in, which is a cell of the
	// sea, of a lake or of the river it joins. On a map that has a parent, a river may also end at the edge of the map
	// or in a dry hollow of the parent's. A river that drains a lake starts at the lake's outlet.
	Cells []int32
	// Flow is how much water the river carries where it ends, in cubic meters a second.
	Flow float64
	// Into is the index in Map.Rivers of the river this one joins, or None if it ends in the sea, in a lake, in a dry
	// hollow or at the edge of the map.
	Into int32
	// Parent is the index in the parent map's Rivers of the river whose course this one follows in finer detail, or
	// None if that has no such river.
	Parent int32
}

// Inflow is the water that runs into a map from land that the map does not show. It enters where a course of the
// parent's starts at the edge of the map, or where it joins one farther in. What reaches a lake from beyond the edge,
// less what the lake loses to the air there, enters at one of the lake's cells. What meets neither enters at the first
// of the parent's cells it reaches that the map shows whole.
type Inflow struct {
	// Cell is the cell the water enters at.
	Cell int32
	// Flow is how much of it there is, in cubic meters a second. It is negative for a lake that loses more beyond the
	// edge than reaches it there.
	Flow float64
	// Area is the area of the land the water has drained, in steradians.
	Area float64
}

// riverLimits says what counts as a river on a map: the least flow, in cubic meters a second, and the least area of
// land drained, in square kilometers.
type riverLimits struct {
	flow  float64
	basin float64
}

// hydrology works out where the rain that falls on the world's land goes.
func hydrology(ctx *StageCtx) error {
	return drain(ctx, nil, riverLimits{flow: riverFlow, basin: riverBasin})
}

// drain works out where the rain that falls on the land goes. It fills the hollows in the land, with sediment where
// they are shallow and with lakes where they are deep, so that every cell has a way down to the sea or to a lake. Then
// it gathers each cell's runoff down those ways, and takes the largest flows as the rivers. Where fixed is not nil, it
// holds the water whose place the map's parent has settled, which is left where it is, and says where the map's own
// rivers run, what a course carries and how much a stream that joins one may. Where it is nil the map is the world's,
// whose relief is too coarse to bring its streams together, so a gatherer picks their ways down.
func drain(ctx *StageCtx, fixed *pins, least riverLimits) error {
	m := ctx.Map
	mesh := m.Mesh
	count := len(mesh.Pos)

	// Let the sea rise over the land. The level it has to reach to cover a cell is the height of the lowest way out of
	// there, and the neighbor the water arrives from is the way out.
	level := make([]float64, count)
	reached := make([]bool, count)
	m.Downhill = make([]int32, count)
	m.Lake = make([]int32, count)
	var sources []int32
	var highest float64
	for i, height := range m.Elevation {
		m.Downhill[i] = None
		m.Lake[i] = None
		if height >= 0 {
			highest = max(highest, height)
			continue
		}
		reached[i] = true
		if slices.ContainsFunc(mesh.Neighbors(int32(i)), func(neighbor int32) bool { return m.Elevation[neighbor] >= 0 }) {
			sources = append(sources, int32(i))
		}
	}
	// exits holds the cell that each basin's water would spill from. The lakes that are fixed are the first basins.
	var exits []int32
	var open, gates func(from, to int32) bool
	var bays map[int32][]int32
	if fixed != nil {
		exits, sources = fixed.place(m, reached, level, sources)
		open = fixed.open(m)
		gates = fixed.gates(m)
		bays = fixed.bays
	}
	queue := newFloodQueue(highest)
	order := flood(mesh, m.Elevation, sources, reached, level, m.Downhill, open, bays, queue)
	if fixed != nil {
		// What only the edge could have drained, and may not, drains to what lies between.
		if strays := fixed.strays(m, reached); len(strays) != 0 {
			order = append(order, flood(mesh, m.Elevation, strays, reached, level, m.Downhill, gates, nil, queue)...)
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.3)

	// A cell that lies below the level the water reached is in a hollow. All of a hollow is raised to that level, and
	// its deep parts, where they thaw at that height, may hold lakes.
	bed := slices.Clone(m.Elevation)
	for _, cell := range order {
		// Most cells are not in a hollow, and giving a cell the height that it has changes nothing.
		if math.Float64bits(level[cell]) != math.Float64bits(m.Elevation[cell]) {
			m.setHeight(cell, level[cell])
		}
	}
	if fixed != nil {
		fixed.widen(m, level, bed)
	}
	for _, cell := range order {
		if m.Lake[cell] != None || !holdsWater(m, level, bed, cell) {
			continue
		}
		// The first cell of a basin that the water reached is the one it would spill from.
		basin := int32(len(exits))
		exits = append(exits, cell)
		m.Lake[cell] = basin
		pending := []int32{cell}
		for len(pending) > 0 {
			last := len(pending) - 1
			next := pending[last]
			pending = pending[:last]
			for _, neighbor := range mesh.Neighbors(next) {
				if m.Lake[neighbor] == None && holdsWater(m, level, bed, neighbor) {
					m.Lake[neighbor] = basin
					pending = append(pending, neighbor)
				}
			}
		}
	}

	// What the rain leaves behind runs off, and open water gives up more to the air than the land it covers would.
	runoff := make([]float64, count)
	loss := make([]float64, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			if bed[i] >= 0 {
				runoff[i], loss[i] = waterBalance(m, i)
			}
		}
	})

	// Gather the runoff downhill, taking the cells from the highest way out to the lowest so that each has all the
	// water from above before it passes it on. A basin gathers the water that reaches any of its cells, and passes on
	// from its exit whatever would be left once it was full.
	// The area of land that drains through each cell is gathered the same way.
	m.Flow = make([]float64, count)
	drained := make([]float64, count)
	for _, inflow := range m.Inflows {
		m.Flow[inflow.Cell] = inflow.Flow
		drained[inflow.Cell] = inflow.Area
	}
	var gather *gatherer
	if fixed == nil {
		gather = &gatherer{m: m, level: level, reached: reached, seed: ctx.Seed}
	}
	gathered := make([]float64, len(exits))
	reach := make([]float64, len(exits))
	lost := make([]float64, len(exits))
	if fixed != nil {
		fixed.limit(m, order)
	}
	for _, cell := range slices.Backward(order) {
		m.Flow[cell] += runoff[cell]
		drained[cell] += mesh.Area[cell]
		if fixed != nil {
			fixed.trim(m, cell, drained)
		}
		basin := m.Lake[cell]
		if basin == None {
			if fixed != nil {
				fixed.carry(m, cell)
			}
			if gather != nil {
				m.Downhill[cell] = gather.wayDown(cell)
			}
			if down := m.Downhill[cell]; bed[down] >= 0 {
				m.Flow[down] += m.Flow[cell]
				drained[down] += drained[cell]
			}
			continue
		}
		gathered[basin] += m.Flow[cell]
		reach[basin] += drained[cell]
		lost[basin] += loss[cell]
		if cell != exits[basin] {
			continue
		}
		if spilled := gathered[basin] - lost[basin]; spilled > 0 {
			m.Flow[m.Downhill[cell]] += spilled
			drained[m.Downhill[cell]] += reach[basin]
		}
	}
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.6)

	// Settle what each basin holds.
	members := make([][]int32, len(exits))
	for _, cell := range order {
		if basin := m.Lake[cell]; basin != None {
			members[basin] = append(members[basin], cell)
		}
	}
	for basin, cells := range members {
		exit := exits[basin]
		spilled := gathered[basin] - lost[basin]
		if fixed != nil && basin < len(fixed.lakes) {
			lake := &fixed.lakes[basin]
			lake.fill(m, max(spilled, 0), reach[basin], drained)
			if lake.outlet != None {
				fixed.carry(m, lake.outlet)
			}
			continue
		}
		if spilled > 0 {
			// The lake is full to the rim, and what it does not lose leaves by its exit.
			lake := Lake{Cells: cells, Level: level[exit], Outlet: exit, Parent: None}
			for _, cell := range cells {
				m.Lake[cell] = int32(len(m.Lakes))
				m.setHeight(cell, lake.Level)
				if cell != exit {
					m.Downhill[cell] = None
					m.Flow[cell] = 0
				}
			}
			m.Flow[exit] = spilled
			if fixed != nil {
				fixed.carry(m, exit)
			}
			drained[exit] = reach[basin]
			slices.Sort(lake.Cells)
			m.Lakes = append(m.Lakes, lake)
			continue
		}
		settleBasin(m, cells, bed, gathered[basin], runoff, loss, drained, level, reached, gates, least.flow, gather,
			queue)
	}
	ctx.Progress(0.8)

	runs := func(cell int32) bool {
		return m.Flow[cell] >= least.flow && drained[cell]*kmPerRadian*kmPerRadian >= least.basin
	}
	if fixed == nil {
		m.Rivers = traceRivers(m, runs, nil)
		return nil
	}
	// A cell where no water leaves keeps what reaches it, along with what runs off it.
	for _, cell := range fixed.sinks {
		m.Flow[cell] += runoff[cell]
	}
	m.Rivers = traceRivers(m, fixed.rivers(m, runs), fixed.trunk)
	return nil
}

// setHeight changes the height of a cell of the land to one of at least sea level, and its temperatures to suit.
func (m *Map) setHeight(cell int32, height float64) {
	cooling := lapsePerMeter * (height - max(m.Elevation[cell], 0))
	m.Elevation[cell] = height
	m.MeanTemperature[cell] -= cooling
	for season := range m.Temperature {
		m.Temperature[season][cell] -= cooling
	}
}

// waterBalance returns how much of the rain that falls on a cell runs off it, and how much more than the land there
// open water would lose to the air, in cubic meters a second.
func waterBalance(m *Map, cell int) (runoff, loss float64) {
	demand := evaporationDemand(m, cell)
	rain := m.AnnualPrecipitation[cell]
	evaporated := landEvaporation(rain, demand)
	area := m.Mesh.Area[cell]
	return (rain - evaporated) * area * flowPerRunoff, (demand - evaporated) * area * flowPerRunoff
}

// holdsWater reports whether a cell, which has been raised to its level, is in a part of a hollow that is deep enough
// to hold a lake and warm enough at that height to thaw.
func holdsWater(m *Map, level, bed []float64, cell int32) bool {
	if bed[cell] < 0 || level[cell]-bed[cell] <= basinDepth {
		return false
	}
	for season := range m.Temperature {
		if m.Temperature[season][cell] > 0 {
			return true
		}
	}
	return false
}

// settleBasin deals with a basin that loses more water to the air than reaches it, and so never fills. The water
// gathers in the lowest part of the basin and spreads until it loses as much as arrives. The rest of the basin stays
// dry and drains to that lake, by the ways down that gather picks if it is not nil.
func settleBasin(m *Map, cells []int32, bed []float64, arriving float64, runoff, loss, drained, level []float64,
	reached []bool, open func(from, to int32) bool, leastRiver float64, gather *gatherer, queue *floodQueue,
) {
	// Let water rise from the lowest point of the basin to find the order in which the cells would be covered.
	lowest := cells[0]
	for _, cell := range cells {
		reached[cell] = false
		m.Lake[cell] = None
		if bed[cell] < bed[lowest] || (bed[cell] == bed[lowest] && cell < lowest) {
			lowest = cell
		}
	}
	level[lowest] = bed[lowest]
	reached[lowest] = true
	m.Downhill[lowest] = None
	order := append([]int32{lowest}, flood(m.Mesh, bed, []int32{lowest}, reached, level, m.Downhill, open, nil, queue)...)

	// Below the rim it is warmer, so less of the rain runs off and open water loses more.
	for _, cell := range order {
		m.setHeight(cell, level[cell])
		ran, lost := waterBalance(m, int(cell))
		m.Flow[cell] += ran - runoff[cell]
		arriving += ran - runoff[cell]
		loss[cell] = lost
	}

	// A cell is covered if the water can keep at least half of it wet, and the lowest cell if there is enough to make a
	// river.
	lake := Lake{Parent: None}
	var lost float64
	for i, cell := range order {
		if lost+loss[cell]/2 > arriving && (i > 0 || arriving < leastRiver) {
			break
		}
		lost += loss[cell]
		lake.Cells = append(lake.Cells, cell)
		lake.Level = level[cell]
	}
	wet := len(lake.Cells)
	for _, cell := range order[:wet] {
		m.Lake[cell] = int32(len(m.Lakes))
		m.setHeight(cell, lake.Level)
		m.Downhill[cell] = None
		m.Flow[cell] = 0
	}
	// So far each cell's flow holds only its own runoff and what reaches it from outside the basin, and likewise the
	// area it drains.
	for _, cell := range slices.Backward(order[wet:]) {
		if gather != nil {
			m.Downhill[cell] = gather.wayDown(cell)
		}
		if down := m.Downhill[cell]; down != None && m.Lake[down] == None {
			m.Flow[down] += m.Flow[cell]
			drained[down] += drained[cell]
		}
	}
	if wet > 0 {
		lake.Outlet = None
		slices.Sort(lake.Cells)
		m.Lakes = append(m.Lakes, lake)
	}
}

// flood lets water rise from the source cells, each of which stands at the level it has been given, over the cells it
// has not yet reached, and returns those cells in the order it reaches them. For each one it sets level to the height
// the water has to stand at to get there, which is no lower than the cell itself, and toward to the neighbor the
// water arrives from. Where open is not nil, the water only goes from one cell to another if it reports that it may.
// From a cell that beyond, which may be nil, holds others for, the water reaches those as well, as if they were its
// neighbors.
func flood(mesh *sphere.Mesh, height []float64, sources []int32, reached []bool, level []float64, toward []int32,
	open func(from, to int32) bool, beyond map[int32][]int32, queue *floodQueue,
) []int32 {
	var order []int32
	reach := func(cell, from int32, key float64) {
		reached[cell] = true
		level[cell] = max(height[cell], key)
		toward[cell] = from
		queue.push(level[cell], cell, 0)
	}
	for _, source := range sources {
		queue.push(level[source], source, 1)
	}
	for queue.len() > 0 {
		item := queue.pop()
		if item.tag == 0 {
			order = append(order, item.cell)
		}
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if reached[neighbor] || (open != nil && !open(item.cell, neighbor)) {
				continue
			}
			reach(neighbor, item.cell, item.key)
		}
		for _, cell := range beyond[item.cell] {
			if !reached[cell] {
				reach(cell, item.cell, item.key)
			}
		}
	}
	return order
}

// gatherer picks the way down for the water of each cell of a flooded map. The flood sends it to the cell's lowest
// neighbor, which on an even slope is the same way for every cell, so that the streams there run side by side and
// never meet.
type gatherer struct {
	m *Map
	// level holds the height the flood reached each cell at, and reached whether it did.
	level   []float64
	reached []bool
	seed    seed.Seed
}

// wayDown returns the neighbor that a cell's water runs to: one of those that stand lower, picked at random, likelier
// the steeper the way there and the more water already runs there next to what the cell brings. A cell with no lower
// neighbor keeps the way the flood gave it. The cells must be asked from the highest to the lowest, each once its flow
// holds all the water from above, so that a stream draws in those that come down beside it.
func (g *gatherer) wayDown(cell int32) int32 {
	mesh := g.m.Mesh
	own := g.level[cell]
	brought := g.m.Flow[cell]
	var ways [6]int32
	var odds [6]float64
	count := 0
	var total float64
	for _, neighbor := range mesh.Neighbors(cell) {
		if !g.reached[neighbor] || g.level[neighbor] >= own {
			continue
		}
		slope := (own - g.level[neighbor]) / mesh.Pos[neighbor].Sub(mesh.Pos[cell]).Length()
		draw := 1.0
		if brought > 0 {
			draw += g.m.Flow[neighbor] / brought
		}
		ways[count] = neighbor
		odds[count] = slope * slope * draw * draw
		total += odds[count]
		count++
	}
	if count == 0 {
		return g.m.Downhill[cell]
	}
	random := g.seed.DeriveN(uint64(cell)).Rand()
	pick := random.Float64() * total
	for i := range count - 1 {
		if pick < odds[i] {
			return ways[i]
		}
		pick -= odds[i]
	}
	return ways[count-1]
}

// landDrained returns the area of the land that drains through each cell of a map whose water has been worked out, in
// steradians. A lake's outlet has what drains into any of the lake's cells, or none if the lake spills nothing.
func landDrained(m *Map) []float64 {
	next := slices.Clone(m.Downhill)
	drained := make([]float64, len(next))
	above := make([]int32, len(next))
	for i := range next {
		if on := m.Lake[i]; on != None && m.Lakes[on].Outlet != int32(i) {
			next[i] = m.Lakes[on].Outlet
		}
		if m.Elevation[i] >= 0 {
			drained[i] = m.Mesh.Area[i]
		}
		if next[i] != None {
			above[next[i]]++
		}
	}
	for _, inflow := range m.Inflows {
		drained[inflow.Cell] += inflow.Area
	}
	var ready []int32
	for i, count := range above {
		if count == 0 {
			ready = append(ready, int32(i))
		}
	}
	for len(ready) > 0 {
		last := len(ready) - 1
		cell := ready[last]
		ready = ready[:last]
		if on := m.Lake[cell]; on != None && m.Lakes[on].Outlet == cell && m.Flow[cell] <= 0 {
			drained[cell] = 0
		}
		down := next[cell]
		area := drained[cell]
		if down == None {
			continue
		}
		if m.Elevation[down] >= 0 {
			drained[down] += area
		}
		above[down]--
		if above[down] == 0 {
			ready = append(ready, down)
		}
	}
	return drained
}

// evaporationDemand returns how much water the air over a cell would take up in a year, in millimeters, if there were
// no end of water for it to take.
func evaporationDemand(m *Map, cell int) float64 {
	return evaporationPerDegree * growingWarmth(m, cell, 0)
}

// landEvaporation returns how much of a year's rain goes back into the air from the land it falls on, given how much
// the air would take if it could. Dry land gives back nearly all its rain, and wet land nearly all the air asks for.
func landEvaporation(rain, demand float64) float64 {
	if demand <= 0 || rain <= 0 {
		return 0
	}
	ratio := rain / demand
	return rain / math.Sqrt(1+ratio*ratio)
}

// traceRivers returns the rivers made up by the cells that runs reports a river in, largest first. Where rivers meet,
// the larger carries on and the smaller ends, unless trunk, which may be nil, holds for the cell where they meet the
// cell above it that the river there comes from. A cell downstream of one with a river in it must have one too, unless
// it is water. No river starts at a cell that water does not leave.
func traceRivers(m *Map, runs func(cell int32) bool, trunk []int32) []River {
	count := len(m.Flow)
	// The river that carries on through a cell is the largest of those that run into it.
	feeder := make([]int32, count)
	for i := range feeder {
		feeder[i] = None
	}
	dry := func(cell int32) bool { return m.Elevation[cell] >= 0 && m.Lake[cell] == None }
	for i := range int32(count) {
		down := m.Downhill[i]
		if down == None || !dry(down) || !runs(i) {
			continue
		}
		if feeder[down] == None || m.Flow[i] > m.Flow[feeder[down]] {
			feeder[down] = i
		}
	}
	for i, above := range trunk {
		if above != None && m.Downhill[above] == int32(i) && dry(int32(i)) && runs(above) {
			feeder[i] = above
		}
	}
	var rivers []River
	owner := make([]int32, count)
	for i := range int32(count) {
		if feeder[i] != None || m.Elevation[i] < 0 || m.Downhill[i] == None || !runs(i) {
			continue
		}
		river := River{Cells: []int32{i}, Into: None, Parent: None}
		cell := i
		for {
			owner[cell] = int32(len(rivers))
			river.Flow = m.Flow[cell]
			down := m.Downhill[cell]
			if down == None {
				break
			}
			river.Cells = append(river.Cells, down)
			if !dry(down) {
				break
			}
			if feeder[down] != cell {
				// Record the cell for now, and look up the river that owns it once every river has been traced.
				river.Into = down
				break
			}
			cell = down
		}
		rivers = append(rivers, river)
	}
	for i := range rivers {
		if rivers[i].Into != None {
			rivers[i].Into = owner[rivers[i].Into]
		}
	}

	// Put the largest first, keeping track of where each river went.
	order := make([]int32, len(rivers))
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortFunc(order, func(a, b int32) int {
		switch {
		case rivers[a].Flow > rivers[b].Flow:
			return -1
		case rivers[a].Flow < rivers[b].Flow:
			return 1
		default:
			return int(rivers[a].Cells[0] - rivers[b].Cells[0])
		}
	})
	place := make([]int32, len(rivers))
	sorted := make([]River, len(rivers))
	for to, from := range order {
		place[from] = int32(to)
		sorted[to] = rivers[from]
	}
	for i := range sorted {
		if sorted[i].Into != None {
			sorted[i].Into = place[sorted[i].Into]
		}
	}
	return sorted
}
