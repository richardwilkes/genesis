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

	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// shoreReach is how far the detail of a lake's shore moves it, as a share of the way from the parent's cell on one
	// side of the shore to the one on the other, and shoreFeature the width of that detail, in cells.
	shoreReach   = 0.2
	shoreFeature = 3
	// courseWander is how much harder or easier the going seems from place to place than it is, as a power of e, which
	// is what makes a course wander, and courseFeature the width of those places, in cells.
	courseWander  = 2.2
	courseFeature = 4
	// courseCut is the height, in meters, that a course will go as far again to avoid cutting through or filling in.
	courseCut = 25
	// pinnedWater names the source of the detail of the shores and the courses that a parent's map settles.
	pinnedWater = "pinned water"
)

// pins holds the water of a map whose place the parent's map has settled: the parent's lakes, and the course from one
// of the parent's cells to the next of each of its rivers, of what its lakes spill and of its larger streams. The
// map's own relief decides the rest.
type pins struct {
	// gate holds where water may reach each cell from, which is where the cell's own water runs to: None for anywhere,
	// a cell for only that cell, which is the next one down a course, and what lakeGate returns for only the cells of
	// a lake.
	gate []int32
	// lakes holds the parent's lakes that reach into the map. They are the map's first lakes, in this order.
	lakes []pinnedLake
	// bays holds, for the outlet of a lake that the edge of the map cuts into parts, a cell of each part that the
	// outlet is not in. The lake joins them beyond the edge.
	bays map[int32][]int32
	// sinks holds the cells of the land that water does not leave: the bottoms of the parent's dry hollows, and the
	// cells at the edge of the map whose way down lies beyond it.
	sinks []int32
	// trunk holds, for each cell of the course of one of the parent's rivers, the cell above it on that course, or
	// None.
	trunk []int32
	// river holds the index in the parent's Rivers of the river whose course each cell is on, or None.
	river []int32
	// runs holds whether each cell of a course has a river in it, which it does if the parent's map has a river
	// there or has as much leaving the cell that the course starts from as makes a river on this map.
	runs []bool
	// carried holds what each cell of a course carries, in cubic meters a second, where that is taken from the
	// parent's map, and is nil where it is not.
	carried []float64
	// most holds the most that each cell off a course may carry, once limit has worked it out, where carried is not
	// nil.
	most []float64
	// entry holds, for each cell outside the parent's lakes where water from beyond the edge enters the map, what the
	// parent's map has running there, and enters whether each cell is one of those.
	entry  map[int32]entry
	enters []bool
	// by holds, for each cell that a flood reaches from the edge of the map, the cell of the parent's that the cell
	// at the edge is nearest to, and None for the rest. It is nil unless only the land beside the edge drains off
	// the map, in which case lineage is that of the map's mesh.
	by      []int32
	lineage *sphere.Lineage
}

// entry is the water that the parent's map has at a cell where water enters the map.
type entry struct {
	// flow is how much of it there is, in cubic meters a second, and area the area of the land that it has drained, in
	// steradians.
	flow float64
	area float64
}

// pinnedLake is one of the parent's lakes as it lies on the map.
type pinnedLake struct {
	// cells holds the cells the lake covers, in ascending order once pin is done.
	cells []int32
	// level is the height of the lake's surface.
	level float64
	// outlet is the cell the lake spills from, or None if it does not spill within the map.
	outlet int32
	// parent is the lake's index in the parent's Lakes.
	parent int32
}

// lakeGate returns what the gate of a cell holds when water may only reach the cell from the numbered lake.
func lakeGate(lake int32) int32 {
	return -2 - lake
}

// pin works out what the parent's map settles about a map's water, and shapes the land to suit: a lake's cells are
// leveled at its surface, and a course is cut down wherever the land along it would otherwise rise. The way that the
// water of one of the parent's cells runs on is kept if it carries at least how.course there. The map's Inflows are
// the water that enters it from beyond its edge.
func pin(ctx *StageCtx, how pinning) *pins {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	count := len(mesh.Pos)
	lineage := ctx.lineage()
	p := &pins{
		gate:  make([]int32, count),
		trunk: make([]int32, count),
		river: make([]int32, count),
		runs:  make([]bool, count),
		bays:  make(map[int32][]int32),
		entry: make(map[int32]entry),
	}
	// arriving holds what the parent's map has reaching each of its cells from the cells above it, and above how many
	// of those there are.
	var arriving []float64
	var above []int32
	if how.carry {
		p.carried = make([]float64, count)
		arriving = make([]float64, len(parent.Flow))
		above = make([]int32, len(parent.Flow))
		for i, down := range parent.Downhill {
			if down != None {
				arriving[down] += parent.Flow[i]
				above[down]++
			}
		}
	}
	lakeOf := make([]int32, count)
	for i := range count {
		p.gate[i] = None
		p.trunk[i] = None
		p.river[i] = None
		lakeOf[i] = None
	}
	// One cell is this far across, in the units that noise is measured in.
	cellWidth := icosahedronEdge / math.Pow(2, float64(mesh.Level))

	// A lake covers the cells that are nearer to its cells in the parent's map than to the cells around them, give or
	// take some detail along the shore.
	for k := range parent.Lakes {
		lake := pinnedLake{level: parent.Lakes[k].Level, outlet: None, parent: int32(k)}
		for _, cell := range parent.Lakes[k].Cells {
			if i := mesh.Carried(cell); i != sphere.NoVertex {
				lake.cells = append(lake.cells, i)
				lakeOf[i] = int32(len(p.lakes))
			}
		}
		if len(lake.cells) != 0 {
			p.lakes = append(p.lakes, lake)
		}
	}
	// The shores and the courses follow the parent's seed, so that the maps of all of its children have them alike.
	shore := noise.New(parent.Seed.Derive(pinnedWater).Derive("shore"))
	for k := range p.lakes {
		lake := &p.lakes[k]
		pending := slices.Clone(lake.cells)
		for len(pending) > 0 {
			last := len(pending) - 1
			cell := pending[last]
			pending = pending[:last]
			for _, neighbor := range mesh.Neighbors(cell) {
				if lakeOf[neighbor] != None {
					continue
				}
				var share float64
				for c, corner := range lineage.Corners[neighbor] {
					if corner != sphere.NoVertex && lakeOf[corner] == int32(k) {
						share += lineage.Weights[neighbor][c]
					}
				}
				at := mesh.Pos[neighbor].Scale(1 / (cellWidth * shoreFeature))
				if share > 0 && share+shoreReach*shore.At(at.X, at.Y, at.Z) > 0.5 {
					lakeOf[neighbor] = int32(k)
					lake.cells = append(lake.cells, neighbor)
					pending = append(pending, neighbor)
				}
			}
		}
		for _, cell := range lake.cells {
			m.setHeight(cell, lake.level)
		}
	}

	// The water of each of the parent's cells runs to the cell that it runs to in the parent's map, along a course
	// that finds its own way there. The rivers come first, since a course cannot cross one that has already been laid.
	router := &courseRouter{
		m:       m,
		corners: lineage.Corners,
		gate:    p.gate,
		lakeOf:  lakeOf,
		wander:  noise.New(parent.Seed.Derive(pinnedWater).Derive("course")),
		feature: 1 / (cellWidth * courseFeature),
		going:   make([]float64, count),
		cost:    make([]float64, count),
		from:    make([]int32, count),
	}
	for i := range router.cost {
		router.cost[i] = math.Inf(1)
	}
	laid := make([]bool, len(mesh.Source))
	drained := landDrained(parent)
	// plan returns the course from one of the parent's cells, if there may be one.
	plan := func(a, river int32, carriesOn bool) (course, bool) {
		source := mesh.Source[a]
		down := parent.Downhill[source]
		if down == None || parent.Elevation[source] < 0 {
			return course{}, false
		}
		b := mesh.Carried(down)
		if b == sphere.NoVertex || (!mesh.Complete(a) && !mesh.Complete(b)) {
			return course{}, false
		}
		return course{a: a, b: b, river: river, carriesOn: carriesOn}, true
	}
	// seek finds the way that a course takes, unless one has been laid from its cell already.
	seek := func(c *course, s *search) {
		if !laid[c.a] {
			c.path = router.route(s, c.a, c.b, m.Elevation[c.a], max(parent.Elevation[mesh.Source[c.b]], 0))
		}
	}
	// lay lays a course along the way that was found for it, if any was.
	lay := func(c *course) {
		path := c.path
		if path == nil {
			return
		}
		a, river := c.a, c.river
		source := mesh.Source[a]
		down := mesh.Source[c.b]
		runs := river != None || (parent.Flow[source] >= how.rivers.flow &&
			drained[source]*kmPerRadian*kmPerRadian >= how.rivers.basin)
		bottom := parent.Elevation[down]
		laid[a] = true

		// What leaves a lake starts at the last of the lake's cells along the way before any of another lake, and the
		// way there is lake too.
		start := 0
		if own := lakeOf[a]; own != None {
			for i, cell := range path {
				if lakeOf[cell] == own {
					start = i
				} else if lakeOf[cell] != None {
					break
				}
			}
			for _, cell := range path[:start] {
				if lakeOf[cell] != own {
					lakeOf[cell] = own
					m.setHeight(cell, p.lakes[own].level)
					p.lakes[own].cells = append(p.lakes[own].cells, cell)
				}
			}
			p.lakes[own].outlet = path[start]
		}
		// The course ends at the first cell of a lake, or of the sea if that is where it is bound.
		end := len(path) - 1
		for i := start + 1; i < end; i++ {
			if lake := lakeOf[path[i]]; lake != None {
				end = i
				bottom = p.lakes[lake].level
				break
			}
			if bottom < 0 && m.Elevation[path[i]] < 0 {
				end = i
				break
			}
		}
		bottom = max(bottom, 0)
		// A course that runs all the way to a cell of the parent's dry land gains its share of what that cell adds to
		// the water that reaches it.
		var gain float64
		if p.carried != nil && end == len(path)-1 && parent.Elevation[down] >= 0 && parent.Lake[down] == None {
			gain = max(parent.Flow[down]-arriving[down], 0)
			if arriving[down] > 0 {
				gain *= parent.Flow[source] / arriving[down]
			} else {
				gain /= float64(above[down])
			}
		}
		height := m.Elevation[path[start]]
		for i := start; i < end; i++ {
			cell := path[i]
			if i > start {
				height = min(max(m.Elevation[cell], bottom), height)
				m.setHeight(cell, height)
			}
			p.gate[cell] = path[i+1]
			p.river[cell] = river
			p.runs[cell] = runs
			if p.carried != nil {
				p.carried[cell] = parent.Flow[source] + gain*float64(i-start)/float64(end-start)
			}
			if river != None && (i+1 < end || (c.carriesOn && end == len(path)-1)) {
				p.trunk[path[i+1]] = cell
			}
		}
	}

	// The courses are laid in order, the rivers first, and a course goes by those laid before it. But it is sought
	// only among the cells that lie between its two ends, and laying it changes only those cells, its ends and the
	// lake that it leaves. Two courses that have neither an end nor such a lake in common therefore have nothing to do
	// with each other. So the courses are taken in waves: a course is in the wave after the last course before it
	// that it has something in common with, and the courses of a wave are sought at once, with the cores sharing them
	// out, and then laid in their order.
	var courses []course
	var sizes []int
	waves := newCourseWaves(len(mesh.Source), len(p.lakes))
	add := func(a, river int32, carriesOn bool) {
		c, ok := plan(a, river, carriesOn)
		if !ok {
			return
		}
		c.wave = waves.add(c.a, c.b, lakeOf[a])
		if int(c.wave) == len(sizes) {
			sizes = append(sizes, 0)
		}
		sizes[c.wave]++
		courses = append(courses, c)
	}
	for r := range parent.Rivers {
		cells := parent.Rivers[r].Cells
		for k := range len(cells) - 1 {
			if a := mesh.Carried(cells[k]); a != sphere.NoVertex {
				add(a, int32(r), k+2 < len(cells))
			}
		}
	}
	for a, source := range mesh.Source {
		if parent.Flow[source] >= how.course {
			add(int32(a), None, false)
		}
	}
	// ends holds where the courses of each wave end in inWave, which holds the courses of the first wave in their
	// order, then those of the second, and so on.
	ends := make([]int, len(sizes))
	total := 0
	for i, size := range sizes {
		ends[i] = total
		total += size
	}
	inWave := make([]int32, len(courses))
	for i := range courses {
		inWave[ends[courses[i].wave]] = int32(i)
		ends[courses[i].wave]++
	}
	var alone search
	for i, end := range ends {
		together := inWave[end-sizes[i] : end]
		if len(together) < coursesAbreast {
			for _, at := range together {
				seek(&courses[at], &alone)
			}
		} else {
			parallel(len(together), func(from, to int) {
				var own search
				for _, at := range together[from:to] {
					seek(&courses[at], &own)
				}
			})
		}
		for _, at := range together {
			lay(&courses[at])
		}
	}
	// What a lake spills is followed down until it meets a course, so that the lake has somewhere to spill to.
	for k := range parent.Lakes {
		for cell := parent.Lakes[k].Outlet; cell != None; cell = parent.Downhill[cell] {
			a := mesh.Carried(cell)
			if a == sphere.NoVertex || laid[a] {
				break
			}
			if c, ok := plan(a, None, false); ok {
				seek(&c, &alone)
				lay(&c)
			}
			if !laid[a] {
				break
			}
		}
	}

	// A course that crosses an inlet makes land there, which can cut the head of the inlet off from the sea.
	drainPuddles(m)

	seen := make([]bool, count)
	for k := range p.lakes {
		lake := &p.lakes[k]
		slices.Sort(lake.cells)
		if lake.outlet == None {
			continue
		}
		for _, cell := range lake.cells {
			if cell != lake.outlet {
				p.gate[cell] = lakeGate(int32(k))
			}
		}
		spread := func(from int32) {
			seen[from] = true
			pending := []int32{from}
			for len(pending) > 0 {
				last := len(pending) - 1
				cell := pending[last]
				pending = pending[:last]
				for _, neighbor := range mesh.Neighbors(cell) {
					if lakeOf[neighbor] == int32(k) && !seen[neighbor] {
						seen[neighbor] = true
						pending = append(pending, neighbor)
					}
				}
			}
		}
		spread(lake.outlet)
		for _, cell := range lake.cells {
			if !seen[cell] {
				p.bays[lake.outlet] = append(p.bays[lake.outlet], cell)
				spread(cell)
			}
		}
	}
	p.admit(ctx, lineage, laid, lakeOf, drained)
	p.enters = make([]bool, count)
	for cell := range p.entry {
		p.enters[cell] = true
	}
	if how.edge {
		p.lineage = lineage
		p.by = make([]int32, count)
		for i := range p.by {
			p.by[i] = None
		}
	}
	slices.SortFunc(m.Inflows, func(a, b Inflow) int { return cmp.Compare(a.Cell, b.Cell) })
	for i := range int32(count) {
		if m.Elevation[i] < 0 || lakeOf[i] != None || p.gate[i] != None {
			continue
		}
		switch {
		case !mesh.Complete(i):
			p.sinks = append(p.sinks, i)
			if p.by != nil {
				p.by[i] = homeCell(mesh, lineage, int(i))
			}
		case int(i) < len(mesh.Source) && parent.Downhill[mesh.Source[i]] == None:
			p.sinks = append(p.sinks, i)
		}
	}
	return p
}

// admit works out the map's Inflows, given which of the cells carried over from the parent have had the course from
// them laid, the lake that each cell is in, and what landDrained returns for the parent's map.
func (p *pins) admit(ctx *StageCtx, lineage *sphere.Lineage, laid []bool, lakeOf []int32, drained []float64) {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh

	// entering holds the parent's own inflows, which the map must be given wherever it shows the whole of their cells.
	entering := make(map[int32]Inflow, len(parent.Inflows))
	for _, one := range parent.Inflows {
		entering[one.Cell] = one
	}
	// crossing returns how much of the water that the parent's map has reaching one of its cells comes there straight
	// from beyond the edge, and the area of the land that it has drained.
	crossing := func(source int32) (flow, area float64) {
		flow = entering[source].Flow
		area = entering[source].Area
		for _, neighbor := range parent.Mesh.Neighbors(source) {
			if parent.Downhill[neighbor] != source {
				continue
			}
			if cell := mesh.Carried(neighbor); cell == sphere.NoVertex || (!laid[cell] && !mesh.Complete(cell)) {
				flow += parent.Flow[neighbor]
				area += drained[neighbor]
			}
		}
		return flow, area
	}
	// joining returns the same for all that comes from beyond the edge without having met a course or a lake on the
	// map. Where such water crosses whole cells, the map itself gathers only what those add to it.
	var joining func(source int32) (flow, area float64)
	joining = func(source int32) (flow, area float64) {
		flow, area = crossing(source)
		for _, neighbor := range parent.Mesh.Neighbors(source) {
			if parent.Downhill[neighbor] != source || parent.Lake[neighbor] != None {
				continue
			}
			if cell := mesh.Carried(neighbor); cell != sphere.NoVertex && !laid[cell] && mesh.Complete(cell) {
				moreFlow, moreArea := joining(neighbor)
				flow += moreFlow
				area += moreArea
			}
		}
		return flow, area
	}
	// meets reports whether the way down from one of the parent's cells comes to a course on the map, or to a lake that
	// spills there, before it leaves the map or ends.
	meets := func(source int32) bool {
		for ; source != None; source = parent.Downhill[source] {
			cell := mesh.Carried(source)
			switch {
			case cell == sphere.NoVertex:
				return false
			case laid[cell]:
				return true
			case lakeOf[cell] != None:
				return p.lakes[lakeOf[cell]].outlet != None
			case !mesh.Complete(cell):
				return false
			}
		}
		return false
	}

	// Water that joins a course within the map from beyond the edge enters where it joins, and water that meets neither
	// a course nor a lake that spills enters at the first whole cell it reaches. A course from the edge has all that
	// the parent's map has running there, but for what other courses bring. What else the map gathers in any of these
	// places is not known until its water is drained, when trim takes off what is too much.
	for i, source := range mesh.Source {
		a := int32(i)
		if lakeOf[a] != None || parent.Downhill[source] == None {
			continue
		}
		if !laid[a] {
			if !mesh.Complete(a) {
				continue
			}
			if flow, area := crossing(source); area > 0 && !meets(source) {
				m.Inflows = append(m.Inflows, Inflow{Cell: a, Flow: flow, Area: area})
				p.entry[a] = entry{flow: parent.Flow[source], area: drained[source]}
			}
			continue
		}
		if mesh.Complete(a) {
			if flow, area := joining(source); area > 0 {
				m.Inflows = append(m.Inflows, Inflow{Cell: a, Flow: flow, Area: area})
				p.entry[a] = entry{flow: parent.Flow[source], area: drained[source]}
			}
			continue
		}
		inflow := Inflow{Cell: a, Flow: parent.Flow[source], Area: drained[source]}
		for _, neighbor := range parent.Mesh.Neighbors(source) {
			if parent.Downhill[neighbor] != source {
				continue
			}
			if above := mesh.Carried(neighbor); above != sphere.NoVertex && laid[above] {
				inflow.Flow -= parent.Flow[neighbor]
				inflow.Area -= drained[neighbor]
			}
		}
		inflow.Flow = max(inflow.Flow, 0)
		inflow.Area = max(inflow.Area, 0)
		m.Inflows = append(m.Inflows, inflow)
		p.entry[a] = entry{flow: parent.Flow[source], area: drained[source]}
	}

	// shown holds the area of each of the parent's cells that is on the map.
	shown := make([]float64, len(mesh.Source))
	for i, corners := range lineage.Corners {
		for k, corner := range corners {
			if corner != sphere.NoVertex {
				shown[corner] += lineage.Weights[i][k] * mesh.Area[i]
			}
		}
	}
	// A lake that spills has what the parent's map has reaching it from beyond the edge, and loses what the part of it
	// there, if any, gives up to the air. The water enters at the first of its cells that the edge cuts, or at the
	// first of all if none is.
	for k := range p.lakes {
		lake := &p.lakes[k]
		if lake.outlet == None {
			continue
		}
		inflow := Inflow{Cell: None}
		for _, source := range parent.Lakes[lake.parent].Cells {
			cell := mesh.Carried(source)
			if cell == sphere.NoVertex || !mesh.Complete(cell) {
				hidden := parent.Mesh.Area[source]
				if cell != sphere.NoVertex {
					hidden = max(hidden-shown[cell], 0)
					if inflow.Cell == None {
						inflow.Cell = cell
					}
				}
				gain := parent.AnnualPrecipitation[source] - evaporationDemand(parent, int(source))
				inflow.Flow += gain * hidden * flowPerRunoff
				inflow.Area += hidden
			}
			flow, area := joining(source)
			inflow.Flow += flow
			inflow.Area += area
		}
		if inflow.Cell == None {
			if inflow.Area == 0 {
				continue
			}
			inflow.Cell = mesh.Carried(parent.Lakes[lake.parent].Cells[0])
		}
		m.Inflows = append(m.Inflows, inflow)
	}
}

// trim takes off the inflow at a cell whatever would give the cell more water, or more land drained, than the parent's
// map has there, once the cell has all that the map itself brings it.
func (p *pins) trim(m *Map, cell int32, drained []float64) {
	if !p.enters[cell] {
		return
	}
	most := p.entry[cell]
	at := slices.IndexFunc(m.Inflows, func(one Inflow) bool { return one.Cell == cell })
	inflow := &m.Inflows[at]
	flow := min(max(m.Flow[cell]-most.flow, 0), inflow.Flow)
	inflow.Flow -= flow
	m.Flow[cell] -= flow
	area := min(max(drained[cell]-most.area, 0), inflow.Area)
	inflow.Area -= area
	drained[cell] -= area
}

// limit works out the most that each cell off a course may carry, given the cells in the order that a flood reached
// them, if what a course carries is taken from the parent's map. That is what the course that the cell's water runs
// into carries where it joins it, so that no stream is larger than the river it joins. There is no limit for a cell
// whose water reaches a lake or the sea first.
func (p *pins) limit(m *Map, order []int32) {
	if p.carried == nil {
		return
	}
	p.most = make([]float64, len(p.gate))
	for i := range p.most {
		p.most[i] = math.Inf(1)
	}
	for _, cell := range order {
		switch down := m.Downhill[cell]; {
		case down == None || m.Elevation[down] < 0 || (m.Lake[down] != None && m.Lake[down] != m.Lake[cell]):
		case p.gate[down] >= 0:
			p.most[cell] = p.carried[down]
		default:
			p.most[cell] = p.most[down]
		}
	}
}

// carry gives a cell what the parent's map has to say of what it carries, if what a course carries is taken from
// there: a cell of a course carries what the course does there, in place of what the map itself has gathered, and
// any other cell no more than limit found that it may.
func (p *pins) carry(m *Map, cell int32) {
	switch {
	case p.carried == nil:
	case p.gate[cell] >= 0:
		m.Flow[cell] = p.carried[cell]
	default:
		m.Flow[cell] = min(m.Flow[cell], p.most[cell])
	}
}

// place tells a flood about the lakes and the sinks: it makes each lake a basin, returning the cells they spill from,
// and adds to the sources those cells that water does not run on from.
func (p *pins) place(m *Map, reached []bool, level []float64, sources []int32) (exits, all []int32) {
	exits = make([]int32, len(p.lakes))
	for k := range p.lakes {
		lake := &p.lakes[k]
		exits[k] = lake.outlet
		for _, cell := range lake.cells {
			m.Lake[cell] = int32(k)
			if lake.outlet == None {
				reached[cell] = true
				level[cell] = lake.level
				sources = append(sources, cell)
			}
		}
	}
	for _, cell := range p.sinks {
		reached[cell] = true
		level[cell] = m.Elevation[cell]
		sources = append(sources, cell)
	}
	return exits, sources
}

// widen adds to each lake the hollows beside it that its water fills, given the level that a flood reached each cell
// at and the heights from before it. Left to itself, such a hollow would be a lake of its own that spills into this
// one.
func (p *pins) widen(m *Map, level, bed []float64) {
	for k := range p.lakes {
		lake := &p.lakes[k]
		pending := slices.Clone(lake.cells)
		for len(pending) > 0 {
			last := len(pending) - 1
			cell := pending[last]
			pending = pending[:last]
			for _, neighbor := range m.Mesh.Neighbors(cell) {
				if m.Lake[neighbor] == None && level[neighbor] == lake.level && holdsWater(m, level, bed, neighbor) {
					m.Lake[neighbor] = int32(k)
					lake.cells = append(lake.cells, neighbor)
					pending = append(pending, neighbor)
				}
			}
		}
		slices.Sort(lake.cells)
	}
}

// gates returns the function that tells a flood whether water may go from one cell to another, which goes by the
// courses and the lakes.
func (p *pins) gates(m *Map) func(from, to int32) bool {
	return func(from, to int32) bool {
		switch gate := p.gate[to]; {
		case gate == None:
			return true
		case gate >= 0:
			return gate == from
		default:
			return lakeGate(m.Lake[from]) == gate
		}
	}
}

// open returns the function that tells the flood of the whole map whether water may go from one cell to another, which
// the flood must then take it to. It goes by the courses and the lakes. Where only the land beside the edge of the map
// drains off it, the water that rises from a cell at the edge also reaches no further than the cells nearest to the
// cell of the parent's that it is nearest to, or to one beside that. What lies further in then drains as it would
// with no edge there, which is how it drains in the map of a sibling.
func (p *pins) open(m *Map) func(from, to int32) bool {
	gates := p.gates(m)
	if p.by == nil {
		return gates
	}
	around := m.Parent.Mesh
	return func(from, to int32) bool {
		by := p.by[from]
		if by == None || p.gate[to] != None {
			return gates(from, to)
		}
		if home := homeCell(m.Mesh, p.lineage, int(to)); home != by && !slices.Contains(around.Neighbors(by), home) {
			return false
		}
		p.by[to] = by
		return true
	}
}

// strays returns the cells that the flood of the whole map has reached and that have a neighbor it has not, which
// only water from the edge could get to and was kept from. They are the sources of a flood that reaches the rest.
func (p *pins) strays(m *Map, reached []bool) []int32 {
	if p.by == nil {
		return nil
	}
	var beside []int32
	for i := range int32(len(reached)) {
		if reached[i] && slices.ContainsFunc(m.Mesh.Neighbors(i), func(neighbor int32) bool { return !reached[neighbor] }) {
			beside = append(beside, i)
		}
	}
	return beside
}

// rivers returns the function that tells whether a river runs in a cell of the map, whose water has been drained. On a
// course that is for the parent's map to say, so that the maps of all of its children have the same rivers where they
// overlap. Elsewhere it is what own reports, which goes by the water that the map itself has there. A river runs on
// through the dry land below it.
func (p *pins) rivers(m *Map, own func(cell int32) bool) func(cell int32) bool {
	river := make([]bool, len(p.gate))
	for i := range int32(len(river)) {
		if onCourse := p.gate[i] >= 0; (onCourse && !p.runs[i]) || (!onCourse && !own(i)) {
			continue
		}
		for cell := i; !river[cell]; {
			river[cell] = true
			down := m.Downhill[cell]
			if down == None || m.Elevation[down] < 0 || m.Lake[down] != None {
				break
			}
			cell = down
		}
	}
	return func(cell int32) bool { return river[cell] }
}

// fill makes the lake one of the map's, given what it spills and the area that drains through it.
func (l *pinnedLake) fill(m *Map, spilled, reach float64, drained []float64) {
	for _, cell := range l.cells {
		m.Lake[cell] = int32(len(m.Lakes))
		m.setHeight(cell, l.level)
		if cell != l.outlet {
			m.Downhill[cell] = None
			m.Flow[cell] = 0
		}
	}
	if l.outlet != None {
		m.Flow[l.outlet] = spilled
		drained[l.outlet] = reach
	}
	m.Lakes = append(m.Lakes, Lake{Cells: l.cells, Level: l.level, Outlet: l.outlet, Parent: l.parent})
}

// courseRouter finds the courses that water takes between neighboring cells of the parent's map.
type courseRouter struct {
	m       *Map
	corners [][3]int32
	gate    []int32
	lakeOf  []int32
	wander  noise.Noise
	feature float64
	// going holds how hard the going seems in each cell, apart from its height, or 0 until that has been worked out.
	going []float64
	// cost holds the cost of the cheapest way found to each cell, which is infinite between searches, and from the
	// cell before it on that way.
	cost []float64
	from []int32
}

// search is what one search for a course keeps while it runs, which the next can use again. Searches that run at the
// same time each have their own.
type search struct {
	touched []int32
	queue   cellQueue
}

// course is the way that the water of one of the parent's cells takes to the cell that it runs to in the parent's
// map.
type course struct {
	// path holds the cells of the way, from a to b, once it has been sought, or nil if there is none.
	path []int32
	// a and b are the two cells, as the map has them.
	a int32
	b int32
	// river is the index in the parent's Rivers of the river that runs along the course, or None, and carriesOn is
	// whether that river runs on past b.
	river int32
	// wave is the wave that the course is sought in.
	wave      int32
	carriesOn bool
}

// coursesAbreast is the least number of courses in a wave that are worth sharing among the cores.
const coursesAbreast = 64

// courseWaves says which wave each course is sought in: the one after the last course before it that it has an end in
// common with or that leaves the same lake.
type courseWaves struct {
	// after holds the wave after the last course so far that has each of the parent's cells as an end, and then the
	// same for each lake that a course leaves.
	after []int32
	cells int
}

func newCourseWaves(cells, lakes int) *courseWaves {
	return &courseWaves{after: make([]int32, cells+lakes), cells: cells}
}

// add returns the wave of the next course, which runs from cell a to cell b and leaves the lake, if that is not None.
func (w *courseWaves) add(a, b, lake int32) int32 {
	wave := max(w.after[a], w.after[b])
	if lake != None {
		left := &w.after[w.cells+int(lake)]
		wave = max(wave, *left)
		*left = wave + 1
	}
	w.after[a], w.after[b] = wave+1, wave+1
	return wave
}

// between reports whether two cells of the parent are both among the corners of a cell, which is to say that the cell
// lies on the edge between them or in a triangle beside it. It does so without a branch, since which corner is which
// is as good as random.
func between(corners [3]int32, a, b int32) bool {
	differ := func(x, y int32) uint32 {
		d := uint32(x ^ y)
		return (d | -d) >> 31
	}
	return differ(corners[0], a)&differ(corners[1], a)&differ(corners[2], a)|
		differ(corners[0], b)&differ(corners[1], b)&differ(corners[2], b) == 0
}

// route returns the cells of the course from cell a to cell b, both of which are cells of the parent, or nil if there
// is none. The course stays between the two: on the edge of the parent's mesh that joins them, or within the
// triangles on either side of it. It keeps clear of the courses already laid and of lakes that neither cell is in,
// prefers ground that lies between the heights top and bottom, and otherwise wanders. It reads and writes what the
// router holds for those cells alone, so courses that have no end in common may be sought at the same time.
func (r *courseRouter) route(s *search, a, b int32, top, bottom float64) []int32 {
	mesh := r.m.Mesh
	r.cost[a] = 0
	s.touched = append(s.touched[:0], a)
	s.queue.items = s.queue.items[:0]
	s.queue.push(0, a, 0)
	for s.queue.len() > 0 {
		item := s.queue.pop()
		if item.cell == b {
			break
		}
		if item.key > r.cost[item.cell] {
			continue
		}
		for _, next := range mesh.Neighbors(item.cell) {
			if next != b {
				if !between(r.corners[next], a, b) || r.gate[next] != None {
					continue
				}
				if lake := r.lakeOf[next]; lake != None && lake != r.lakeOf[a] && lake != r.lakeOf[b] {
					continue
				}
			}
			going := r.going[next]
			if going == 0 {
				at := mesh.Pos[next].Scale(r.feature)
				going = math.Exp(courseWander * r.wander.At(at.X, at.Y, at.Z))
				r.going[next] = going
			}
			height := r.m.Elevation[next]
			weight := going + (max(height-top, 0)+max(bottom-height, 0))/courseCut
			cost := item.key + weight*mesh.Pos[next].Sub(mesh.Pos[item.cell]).Length()
			if cost < r.cost[next] {
				if math.IsInf(r.cost[next], 1) {
					s.touched = append(s.touched, next)
				}
				r.cost[next] = cost
				r.from[next] = item.cell
				s.queue.push(cost, next, 0)
			}
		}
	}
	var path []int32
	if !math.IsInf(r.cost[b], 1) {
		for cell := b; cell != a; cell = r.from[cell] {
			path = append(path, cell)
		}
		path = append(path, a)
		slices.Reverse(path)
	}
	for _, cell := range s.touched {
		r.cost[cell] = math.Inf(1)
	}
	return path
}

// drainPinned works out where the rain that falls on a map that has a parent goes. The parent's lakes are where the
// parent's map has them, and the water of each of the parent's cells runs to the cell that it runs to there, so that
// the parent's rivers keep their courses and what they carry. Between the parent's cells the water goes where the
// map's own relief sends it, which is where the smaller rivers come from.
func drainPinned(ctx *StageCtx) error {
	how := pinnings[ctx.Map.Path.Level()]
	fixed := pin(ctx, how)
	// The flood takes much memory and wants nothing of what the tier's stages have worked out but what the pins hold.
	// A later stage that wants it works it out again.
	ctx.letGo()
	if err := ctx.Canceled(); err != nil {
		return err
	}
	if err := drain(ctx, fixed, how.rivers); err != nil {
		return err
	}
	m := ctx.Map
	for i := range m.Rivers {
		river := &m.Rivers[i]
		for k := len(river.Cells) - 2; k >= 0 && river.Parent == None; k-- {
			river.Parent = fixed.river[river.Cells[k]]
		}
	}
	return nil
}
