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

	"github.com/richardwilkes/genesis/model/enums/boundary"
	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// crustPerLand is how much continental crust there is for each unit of land, the rest being continental shelf
	// under shallow sea.
	crustPerLand = 1.3
	// marginReach is how far in from a plate's trailing edge its continental crust tends to stop, in radians.
	marginReach = 0.22
	// boundaryShare is the share of the plates' relative motion that must be toward or away from each other for a
	// boundary to count as convergent or divergent rather than transform.
	boundaryShare = 0.4
	// plateBands is how many bands the queue that grows the plates has to what a plate takes to grow from one cell
	// to the next, where the going is neither easy nor hard.
	plateBands = 16
)

// tectonics divides the world into plates, gives each a motion and a share of continental crust, and classes the
// boundaries between them by how the plates on either side move.
func tectonics(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	count := min(m.Params.Plates, len(mesh.Pos))
	rnd := ctx.Seed.Derive("origins").Rand()
	m.Plates = make([]Plate, count)
	rates := make([]float64, count)
	scores := make([]float64, count)
	for i, origin := range plateOrigins(mesh, count, &rnd) {
		r := ctx.Seed.Derive("plate").DeriveN(uint64(i)).Rand()
		m.Plates[i] = Plate{Pole: randomDirection(&r), Spin: 0.1 + float64(0.9*r.Float64()), Origin: origin}
		// A modest spread of growth rates gives a mix of sizes without letting one plate engulf its neighbors.
		rates[i] = 0.7 + float64(0.7*r.Float64())
		scores[i] = float64(2*r.Float64()) - 1
	}
	growPlates(ctx, rates)
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.4)
	edge := classifyBoundaries(m)
	ctx.Progress(0.6)
	formCrust(ctx, scores, edge)
	return ctx.Canceled()
}

// plateOrigins picks the cells the plates grow from, keeping them apart so that no plate starts out hemmed in.
func plateOrigins(mesh *sphere.Mesh, count int, rnd *seed.Rand) []int32 {
	// The least distance between two origins, as a straight line through the sphere, starts at a little over half of
	// what it would be if they were evenly spread.
	apart := 0.6 * math.Sqrt(4*math.Pi/float64(count))
	origins := make([]int32, 0, count)
	for len(origins) < count {
		placed := false
		for range 200 {
			cell := int32(rnd.Intn(len(mesh.Pos)))
			ok := true
			for _, other := range origins {
				if other == cell || mesh.Pos[cell].Sub(mesh.Pos[other]).Length() < apart {
					ok = false
					break
				}
			}
			if ok {
				origins = append(origins, cell)
				placed = true
				break
			}
		}
		if !placed {
			// Too crowded to place another: let them be closer.
			apart *= 0.9
		}
	}
	return origins
}

// randomDirection returns a unit vector pointing in a uniformly random direction.
func randomDirection(rnd *seed.Rand) sphere.Vec3 {
	for {
		v := sphere.Vec3{X: 2*rnd.Float64() - 1, Y: 2*rnd.Float64() - 1, Z: 2*rnd.Float64() - 1}
		if length := v.Length(); length > 0.1 && length <= 1 {
			return v.Normalize()
		}
	}
}

// growPlates assigns every cell to a plate by growing all the plates outward from their origins at once, each at its
// own rate, through terrain that noise makes easier to cross in some places than others. That gives the plates their
// uneven sizes and ragged edges.
func growPlates(ctx *StageCtx, rates []float64) {
	m := ctx.Map
	mesh := m.Mesh
	rough := noise.New(ctx.Seed.Derive("growth"))
	fractal := noise.Fractal{Octaves: 5, Frequency: 1.8, Lacunarity: 2.1, Gain: 0.55}
	resistance := make([]float64, len(mesh.Pos))
	parallel(len(resistance), func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			t := min(max(0.5+0.9*rough.FBM(fractal, p.X, p.Y, p.Z), 0), 1)
			resistance[i] = 0.4 + 6*t*t*t
		}
	})
	m.Plate = make([]int32, len(mesh.Pos))
	for i := range m.Plate {
		m.Plate[i] = -1
	}
	// soonest holds the least that each cell is waiting in the queue with. A plate that would come to it later than
	// that would be passed over when the queue came to it, so it is not put in the queue at all.
	soonest := make([]float64, len(mesh.Pos))
	for i := range soonest {
		soonest[i] = math.Inf(1)
	}
	var queue bandQueue
	queue.restart(0, plateBands/sphere.Spacing(mesh.Level))
	for i := range m.Plates {
		soonest[m.Plates[i].Origin] = 0
		queue.push(0, m.Plates[i].Origin, int32(i))
	}
	for queue.len() > 0 {
		item := queue.pop()
		if m.Plate[item.cell] >= 0 {
			continue
		}
		m.Plate[item.cell] = item.tag
		for _, neighbor := range mesh.Neighbors(item.cell) {
			if m.Plate[neighbor] < 0 {
				step := mesh.Pos[item.cell].Sub(mesh.Pos[neighbor]).Length()
				step *= (resistance[item.cell] + resistance[neighbor]) / 2 / rates[item.tag]
				if key := item.key + step; key <= soonest[neighbor] {
					soonest[neighbor] = key
					queue.push(key, neighbor, item.tag)
				}
			}
		}
	}
}

// classifyBoundaries fills in the boundary kind and closing speed of every cell that borders another plate, and
// returns those cells.
func classifyBoundaries(m *Map) []int32 {
	mesh := m.Mesh
	var fastest float64
	for i := range m.Plates {
		fastest = max(fastest, m.Plates[i].Spin*math.Pi/180)
	}
	m.Boundary = make([]boundary.Kind, len(mesh.Pos))
	m.Closing = make([]float64, len(mesh.Pos))
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			cell := int32(i)
			mine := &m.Plates[m.Plate[cell]]
			// The plate across the boundary is the one most of the bordering cells are on, or the lowest of those.
			other := int32(-1)
			most := 0
			for _, neighbor := range mesh.Neighbors(cell) {
				candidate := m.Plate[neighbor]
				if candidate == m.Plate[cell] {
					continue
				}
				n := 0
				for _, again := range mesh.Neighbors(cell) {
					if m.Plate[again] == candidate {
						n++
					}
				}
				if n > most || (n == most && candidate < other) {
					other = candidate
					most = n
				}
			}
			if other < 0 {
				continue
			}
			// The way across the boundary is judged from the cells two steps around, pulled toward those on the
			// other plate and away from those on this one, which evens out the zigzag of the boundary itself.
			at := mesh.Pos[cell]
			var across sphere.Vec3
			for _, neighbor := range mesh.Neighbors(cell) {
				across = across.Add(pull(m, cell, neighbor, other))
				for _, beyond := range mesh.Neighbors(neighbor) {
					across = across.Add(pull(m, cell, beyond, other))
				}
			}
			across = across.Sub(at.Scale(across.Dot(at)))
			if across.Length() < 1e-12 {
				m.Boundary[cell] = boundary.Transform
				continue
			}
			across = across.Normalize()
			relative := mine.Velocity(at).Sub(m.Plates[other].Velocity(at))
			closing := relative.Dot(across)
			shear := relative.Sub(across.Scale(closing)).Length()
			m.Closing[cell] = closing / fastest
			switch limit := boundaryShare * math.Hypot(closing, shear); {
			case closing > limit:
				m.Boundary[cell] = boundary.Convergent
			case closing < -limit:
				m.Boundary[cell] = boundary.Divergent
			default:
				m.Boundary[cell] = boundary.Transform
			}
		}
	})
	var edge []int32
	for i, kind := range m.Boundary {
		if kind != boundary.None {
			edge = append(edge, int32(i))
		}
	}
	return edge
}

// pull returns the offset from one cell to another, reversed if the other is on the same plate and zero if it is on
// neither that plate nor the one named.
func pull(m *Map, from, to, other int32) sphere.Vec3 {
	switch m.Plate[to] {
	case other:
		return m.Mesh.Pos[to].Sub(m.Mesh.Pos[from])
	case m.Plate[from]:
		return m.Mesh.Pos[from].Sub(m.Mesh.Pos[to])
	default:
		return sphere.Vec3{}
	}
}

// formCrust decides where the continental crust is. Each plate has a score for how continental it is, noise makes the
// outline ragged, and crust is held back from the edge a plate trails behind it as it moves. That leaves a plate's
// leading edge to collide with its neighbor while an ocean opens in its wake, as on Earth. The crust is then whatever
// scores highest, in the amount the ocean fraction calls for.
func formCrust(ctx *StageCtx, scores []float64, edge []int32) {
	m := ctx.Map
	mesh := m.Mesh
	centers := make([]sphere.Vec3, len(m.Plates))
	for i, p := range mesh.Pos {
		centers[m.Plate[i]] = centers[m.Plate[i]].Add(p.Scale(mesh.Area[i]))
	}
	for i := range centers {
		if centers[i].Length() > 0 {
			centers[i] = centers[i].Normalize()
		}
	}
	fromEdge, _ := distanceFrom(mesh, edge, math.Inf(1), nil)
	shape := noise.New(ctx.Seed.Derive("crust"))
	warp := noise.Fractal{Octaves: 3, Frequency: 1.5, Lacunarity: 2, Gain: 0.5}
	fractal := noise.Fractal{Octaves: 6, Frequency: 1.1, Lacunarity: 2, Gain: 0.55}
	m.Crust = make([]float64, len(mesh.Pos))
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			plate := m.Plate[i]
			// How much the cell is on the side of the plate that trails: 0 at the leading edge, 1 at the trailing.
			trailing := 0.5
			center := centers[plate]
			outward := p.Scale(p.Dot(center)).Sub(center)
			velocity := m.Plates[plate].Velocity(p)
			if outward.Length() > 1e-9 && velocity.Length() > 1e-9 {
				trailing = 0.5 - 0.5*velocity.Normalize().Dot(outward.Normalize())
			}
			x, y, z := shape.Warp(warp, 0.25, p.X, p.Y, p.Z)
			m.Crust[i] = 0.45*scores[plate] - 0.9*trailing*(1-smoothstep(fromEdge[i]/marginReach)) +
				shape.FBM(fractal, x, y, z)
		}
	})
	level := levelAbove(mesh, m.Crust, min((1-m.Params.OceanFraction)*crustPerLand, 1))
	if math.IsInf(level, 0) {
		// All crust or none: any level on the right side of every score will do.
		level = math.Copysign(1e6, level)
	}
	for i := range m.Crust {
		m.Crust[i] -= level
	}
}
