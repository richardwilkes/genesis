// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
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
		// Squaring the draw makes most plates slow to grow and a few fast, for a mix of sizes.
		u := r.Float64()
		rates[i] = 0.5 + float64(1.5*u*u)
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
	// Evenly spread, the origins would be about this far apart, as a straight line through the sphere.
	apart := 0.6 * math.Sqrt(4*math.Pi/float64(count))
	origins := make([]int32, 0, count)
	for len(origins) < count {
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
				break
			}
		}
		// Too crowded to place another: let them be closer.
		apart *= 0.9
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
	fractal := noise.Fractal{Octaves: 4, Frequency: 2.5, Lacunarity: 2, Gain: 0.5}
	resistance := make([]float64, len(mesh.Pos))
	parallel(len(resistance), func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			t := min(max(0.5+0.7*rough.FBM(fractal, p.X, p.Y, p.Z), 0), 1)
			resistance[i] = 0.6 + 3.4*t*t
		}
	})
	m.Plate = make([]int32, len(mesh.Pos))
	for i := range m.Plate {
		m.Plate[i] = -1
	}
	var queue cellQueue
	for i := range m.Plates {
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
				queue.push(item.key+step, neighbor, item.tag)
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
			var closing, shear float64
			var edges int
			for _, neighbor := range mesh.Neighbors(cell) {
				if m.Plate[neighbor] == m.Plate[cell] {
					continue
				}
				// Compare the two plates' motion where they meet, along the line from this cell to the other.
				at := mesh.Pos[cell].Add(mesh.Pos[neighbor]).Normalize()
				across := mesh.Pos[neighbor].Sub(mesh.Pos[cell])
				across = across.Sub(at.Scale(across.Dot(at))).Normalize()
				relative := mine.Velocity(at).Sub(m.Plates[m.Plate[neighbor]].Velocity(at))
				toward := relative.Dot(across)
				closing += toward
				shear += relative.Sub(across.Scale(toward)).Length()
				edges++
			}
			if edges == 0 {
				continue
			}
			closing /= float64(edges)
			shear /= float64(edges)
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
	fromEdge, _ := distanceFrom(mesh, edge)
	shape := noise.New(ctx.Seed.Derive("crust"))
	warp := noise.Fractal{Octaves: 3, Frequency: 1.5, Lacunarity: 2, Gain: 0.5}
	fractal := noise.Fractal{Octaves: 5, Frequency: 1.7, Lacunarity: 2, Gain: 0.55}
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
			m.Crust[i] = scores[plate] - 1.6*trailing*(1-smoothstep(fromEdge[i]/marginReach)) +
				0.8*shape.FBM(fractal, x, y, z)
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
