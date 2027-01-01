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

// kmPerRadian turns distances over the mesh into the kilometers they would be on a planet the size of Earth. Landforms
// are sized by it whatever the planet's radius, so a planet of another size is the same map at another scale.
const kmPerRadian = 6371.0

// The parts a plate boundary cell can play in shaping the land around it.
const (
	// collision is either side of a boundary where two continents converge: a high, wide mountain belt.
	collision = iota
	// cordillera is the continental side of a boundary where an ocean floor dives under a continent: a coastal range.
	cordillera
	// trench is the side of a convergent boundary that dives under the other: a deep, narrow trough.
	trench
	// arc is the oceanic side that stays on top where two ocean floors converge: a chain of volcanic islands.
	arc
	// ridge is either side of a boundary where ocean floor spreads apart: a broad mid-ocean rise.
	ridge
	// rift is either side of a boundary where a continent is pulled apart: a valley between raised shoulders.
	rift
	roleCount
)

// Heights above peakSqueezeFrom meters are squeezed into the peakSqueezeRoom meters above it.
const (
	peakSqueezeFrom = 4000
	peakSqueezeRoom = 5000
)

// volcanoReach is how far from its middle a volcano raises the land, in widths of its cone. Beyond that it would add
// less than a meter.
const volcanoReach = 3

// roleReach is how far from the boundary each role shapes the land, in kilometers.
var roleReach = [roleCount]float64{1400, 900, 300, 600, 1500, 700}

// elevation gives every cell a height. It starts from the crust, high where continental and deep where oceanic, adds
// what the plate boundaries build, noise and hotspot volcanoes, sets sea level so that the ocean covers its share of
// the world, and then wears the land down a little.
func elevation(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	m.Elevation = crustLevel(m)
	ctx.Progress(0.2)

	// Each role's effect is worked out from the distance to the nearest boundary cell that plays it, on the same plate.
	roles, strength := boundaryRoles(m)
	var distances [roleCount][]float64
	var sources [roleCount][]int32
	parallel(roleCount, func(start, end int) {
		for role := start; role < end; role++ {
			distances[role], sources[role] = distanceFrom(mesh, roles[role], roleReach[role]/kmPerRadian, m.Plate)
		}
	})
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.5)

	relief := noise.New(ctx.Seed.Derive("relief"))
	warp := noise.Fractal{Octaves: 3, Frequency: 2, Lacunarity: 2, Gain: 0.5}
	broad := noise.Fractal{Octaves: 7, Frequency: 1.6, Lacunarity: 2.05, Gain: 0.56}
	rugged := noise.Fractal{Octaves: 5, Frequency: 7, Lacunarity: 2.1, Gain: 0.55}
	crests := noise.New(ctx.Seed.Derive("crests"))
	old := noise.Fractal{Octaves: 4, Frequency: 2.6, Lacunarity: 2.1, Gain: 0.5}
	ancient := noise.New(ctx.Seed.Derive("ancient"))
	parallel(len(mesh.Pos), func(start, end int) {
		for i := start; i < end; i++ {
			p := mesh.Pos[i]
			x, y, z := relief.Warp(warp, 0.12, p.X, p.Y, p.Z)
			ridged := crests.Ridged(rugged, x, y, z)
			var built float64
			for role := range roleCount {
				if source := sources[role][i]; source != sphere.NoVertex {
					built += strength[source] * roleProfile(role, distances[role][i]*kmPerRadian, ridged)
				}
			}
			// Continents are rougher than the ocean floor, and carry the worn-down ranges of boundaries long gone.
			onContinent := smoothstep(m.Elevation[i]/400 + 1)
			worn := max(ancient.Ridged(old, x, y, z)-0.5, 0) * 2
			height := m.Elevation[i] + built + (350+500*onContinent)*relief.FBM(broad, x, y, z) +
				1600*onContinent*worn*worn
			// Where several effects pile up, the excess is squeezed so that no peak is absurdly high.
			if over := height - peakSqueezeFrom; over > 0 {
				height = peakSqueezeFrom + over/(1+over/peakSqueezeRoom)
			}
			m.Elevation[i] = height
		}
	})
	addHotspots(ctx)
	ctx.Progress(0.8)

	setSeaLevel(m)
	erode(m)
	setSeaLevel(m)
	return ctx.Canceled()
}

// crustLevel returns the height the crust alone gives each cell: a continental platform that rises gently inland from
// a shallow shelf, and an ocean floor that drops away from the shelf's edge to the abyssal plain.
func crustLevel(m *Map) []float64 {
	mesh := m.Mesh
	var margin []int32
	for i := range int32(len(mesh.Pos)) {
		for _, neighbor := range mesh.Neighbors(i) {
			if (m.Crust[i] > 0) != (m.Crust[neighbor] > 0) {
				margin = append(margin, i)
				break
			}
		}
	}
	level := make([]float64, len(mesh.Pos))
	if len(margin) == 0 {
		// All one kind of crust.
		for i := range level {
			if m.Crust[i] > 0 {
				level[i] = 600
			} else {
				level[i] = -4000
			}
		}
		return level
	}
	fromMargin, _ := distanceFrom(mesh, margin, math.Inf(1), nil)
	parallel(len(level), func(start, end int) {
		for i := start; i < end; i++ {
			km := fromMargin[i] * kmPerRadian
			if m.Crust[i] > 0 {
				level[i] = -120 + 320*smoothstep(km/450) + 280*smoothstep(km/2400)
			} else {
				level[i] = -250 - 3750*smoothstep(km/320)
			}
		}
	})
	return level
}

// boundaryRoles returns the boundary cells that play each role, and for every boundary cell how strongly it plays its
// role, from 0 to 1, which grows with the speed at which the plates meet or part.
func boundaryRoles(m *Map) (roles [roleCount][]int32, strength []float64) {
	mesh := m.Mesh
	strength = make([]float64, len(mesh.Pos))
	for cell := range int32(len(mesh.Pos)) {
		kind := m.Boundary[cell]
		if kind != boundary.Convergent && kind != boundary.Divergent {
			continue
		}
		// The crust across the boundary is whichever kind most of the bordering cells of other plates have.
		var across, continental int
		other := int32(-1)
		for _, neighbor := range mesh.Neighbors(cell) {
			if m.Plate[neighbor] == m.Plate[cell] {
				continue
			}
			across++
			if m.Crust[neighbor] > 0 {
				continental++
			}
			if other < 0 || m.Plate[neighbor] < other {
				other = m.Plate[neighbor]
			}
		}
		own := m.Crust[cell] > 0
		facing := 2*continental > across
		role := -1
		switch {
		case kind == boundary.Convergent && own && facing:
			role = collision
		case kind == boundary.Convergent && own:
			role = cordillera
		case kind == boundary.Convergent && facing:
			role = trench
		case kind == boundary.Convergent && m.Plate[cell] > other:
			// Where two ocean floors meet, one must dive. Which one is arbitrary, but must be the same all along.
			role = trench
		case kind == boundary.Convergent:
			role = arc
		case !own && !facing:
			role = ridge
		case own && facing:
			role = rift
		}
		if role >= 0 {
			roles[role] = append(roles[role], cell)
			strength[cell] = 0.35 + 0.65*smoothstep(math.Abs(m.Closing[cell])/0.9)
		}
	}
	return roles, strength
}

// roleProfile returns the height a boundary role adds at a distance from the boundary, in kilometers, for a role
// played at full strength. ridged, from 0 to 1, varies the height of what is built along its length, so that ranges
// have peaks and passes and island arcs are chains rather than walls.
func roleProfile(role int, km, ridged float64) float64 {
	bell := func(center, width float64) float64 {
		d := (km - center) / width
		return math.Exp(-d * d)
	}
	switch role {
	case collision:
		return (2600+3400*ridged)*bell(0, 380) + 1300*(1-smoothstep(km/1300))
	case cordillera:
		return (1800+3200*ridged)*bell(170, 200) + 500*(1-smoothstep(km/800))
	case trench:
		return -3200 * bell(0, 90)
	case arc:
		return (2400 + 3600*ridged) * bell(180, 100)
	case ridge:
		return (1500+500*ridged)*bell(0, 520) - 500*bell(0, 60)
	case rift:
		return -900*bell(0, 80) + 450*bell(230, 160)
	default:
		return 0
	}
}

// addHotspots raises chains of volcanoes where plates have drifted over plumes rising from deep in the planet. The
// youngest and tallest volcano of a chain is over the plume, and the older ones trail off the way the plate moves.
func addHotspots(ctx *StageCtx) {
	m := ctx.Map
	mesh := m.Mesh
	rnd := ctx.Seed.Derive("hotspots").Rand()
	for range 8 + rnd.Intn(9) {
		at := randomDirection(&rnd)
		cell := mesh.Nearest(at, 0)
		plate := &m.Plates[m.Plate[cell]]
		height := 3800 + 1800*rnd.Float64()
		if m.Crust[cell] > 0 {
			height *= 0.3
		}
		// Each step back along the chain is the plate's turn about its pole that carries a volcano this far.
		spacing := (130 + 90*rnd.Float64()) / kmPerRadian
		turn := spacing / max(plate.Pole.Cross(at).Length(), 0.15)
		sin, cos := math.Sincos(turn)
		volcanoes := 3 + rnd.Intn(7)
		for i := range volcanoes {
			raiseVolcano(m, at, height*math.Pow(1-float64(i)/float64(volcanoes+1), 1.5), &rnd)
			at = at.Scale(cos).Add(plate.Pole.Cross(at).Scale(sin)).Add(plate.Pole.Scale(plate.Pole.Dot(at) * (1 - cos)))
		}
	}
}

// raiseVolcano adds a cone of the given height at a point, spread over the cells within reach of it.
func raiseVolcano(m *Map, at sphere.Vec3, height float64, rnd *seed.Rand) {
	mesh := m.Mesh
	width := (35 + 30*rnd.Float64()) / kmPerRadian
	// The search spreads out from the nearest cell, which is raised however far off it is.
	cells := []int32{mesh.Nearest(at, 0)}
	seen := map[int32]bool{cells[0]: true}
	for i := 0; i < len(cells); i++ {
		cell := cells[i]
		d := mesh.Pos[cell].Sub(at).Length() / width
		m.Elevation[cell] += height * math.Exp(-d*d)
		for _, neighbor := range mesh.Neighbors(cell) {
			if !seen[neighbor] && mesh.Pos[neighbor].Sub(at).Length() < volcanoReach*width {
				seen[neighbor] = true
				cells = append(cells, neighbor)
			}
		}
	}
}

// setSeaLevel shifts every elevation so that the ocean's share of the world lies below zero.
func setSeaLevel(m *Map) {
	level := levelAbove(m.Mesh, m.Elevation, 1-m.Params.OceanFraction)
	if math.IsInf(level, 1) {
		// No land: put the sea just above the highest point.
		level = -math.MaxFloat64
		for _, height := range m.Elevation {
			level = max(level, height)
		}
		level++
	} else if math.IsInf(level, -1) {
		// No ocean: put the sea just below the lowest point.
		level = math.MaxFloat64
		for _, height := range m.Elevation {
			level = min(level, height)
		}
		level--
	}
	for i := range m.Elevation {
		m.Elevation[i] -= level
	}
}

// erode wears the land down a little by moving each land cell part of the way to the average of its neighbors, which
// softens lone spikes and pits without flattening the ranges.
func erode(m *Map) {
	mesh := m.Mesh
	next := make([]float64, len(m.Elevation))
	for range 2 {
		parallel(len(next), func(start, end int) {
			for i := start; i < end; i++ {
				height := m.Elevation[i]
				next[i] = height
				if height <= 0 {
					continue
				}
				neighbors := mesh.Neighbors(int32(i))
				var sum float64
				for _, neighbor := range neighbors {
					sum += m.Elevation[neighbor]
				}
				next[i] = height + 0.25*(sum/float64(len(neighbors))-height)
			}
		})
		m.Elevation, next = next, m.Elevation
	}
}
