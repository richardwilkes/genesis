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
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

const (
	// The largest of a region's towns has settleFirst·√n people where the region has n, and the k-th has that divided
	// by k to the power of settleRank, give or take a share of settleVary. settleBelow is the most that the largest
	// has as a share of the region's smallest city.
	settleFirst = 12
	settleRank  = 0.7
	settleVary  = 0.15
	settleBelow = 0.9
	// settleLeast is how many people the smallest place that a region's map shows is meant to have, and settleMost how
	// many towns and villages a region has at most.
	settleLeast = 1000
	settleMost  = 300
	// settleTown is how many people make a town of a village.
	settleTown = 5000
	// No place is within settleNear kilometers of a village of settleLeast people. A larger place keeps others
	// further off, by its size to the power of settleSpread, up to settleNearMost kilometers. A site less than
	// settleFar times as far away as that is worth less the nearer it is.
	settleNear     = 8.0
	settleSpread   = 0.4
	settleNearMost = 30.0
	settleFar      = 3.0
	// settleReach is how far the people that a place draws on live, in cells of the continent's map.
	settleReach = 3
	// settleChance is how much more or less a site is worth for no reason that the map shows, as a power of e, and
	// settleChanceWidth the width of the stretches of country that share such luck, in kilometers.
	settleChance      = 0.3
	settleChanceWidth = 40
)

// Traits says what the site of a settlement has going for it.
type Traits uint8

// What a site can have.
const (
	// Coastal is set for a settlement on the sea.
	Coastal Traits = 1 << iota
	// Lakeside is set for a settlement on the shore of a lake.
	Lakeside
	// Riverside is set for a settlement on a river.
	Riverside
)

// Settlement is a place in a region where people live: one of its continent's cities, a town or a village.
type Settlement struct {
	// ID identifies the settlement within its region. The cities come first, numbered as the continent's map numbers
	// them, and the rest follow, largest first.
	ID string
	// Name is the settlement's name.
	Name string
	// Cell is the cell the settlement stands in.
	Cell int32
	// City is the index in the parent map's Cities of the city that the settlement is, or None.
	City int32
	// Population is how many people live in the settlement.
	Population int
	// Kind says how large a place it is.
	Kind settlement.Kind
	// Traits says what its site has.
	Traits Traits
}

// settlements places the towns and villages of a region around its continent's cities, which keep their names and
// their people. A place goes where the most people are within reach, and by preference on a river, a lake or the coast and on level
// ground. The best site is taken first, and each one after it is the best of those far enough from the places there
// already are. Each is smaller than the one before, and the smaller a place, the nearer to it another can be.
func settlements(ctx *StageCtx) error {
	m := ctx.Map
	parent := ctx.Parent
	mesh := m.Mesh
	count := len(mesh.Pos)
	at := slices.IndexFunc(parent.Regions, func(one Region) bool { return one.ID == m.Path.ID() })
	if at < 0 {
		return errs.New(i18n.Text("the continent has no %q", string(m.Path)))
	}
	region := &parent.Regions[at]

	// A cell is the region's if the nearest of the continent's cells around it is. home holds that cell, or None for a
	// cell that is another region's, in the sea or at the edge of the map.
	lineage := mesh.Lineage()
	home := make([]int32, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			home[i] = None
			if m.Elevation[i] < 0 || !mesh.Complete(int32(i)) {
				continue
			}
			var most float64
			nearest := None
			for k, corner := range lineage.Corners[i] {
				if corner != sphere.NoVertex && lineage.Weights[i][k] > most {
					most = lineage.Weights[i][k]
					nearest = int(mesh.Source[corner])
				}
			}
			if parent.Region[nearest] == int32(at) {
				home[i] = int32(nearest)
			}
		}
	})
	feeds, worth := habitat(m, func(cell int) bool { return home[cell] != None })
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.3)

	// The people within reach of a place are those of the continent's cells around it.
	around := make([]float64, len(parent.Mesh.Pos))
	ground := make([]float64, len(around))
	for i := range count {
		for k, corner := range lineage.Corners[i] {
			if corner == sphere.NoVertex {
				break
			}
			share := lineage.Weights[i][k] * mesh.Area[i]
			around[mesh.Source[corner]] += share * feeds[i]
			ground[mesh.Source[corner]] += share
		}
	}
	for i, area := range ground {
		if area > 0 {
			around[i] /= area
		}
	}
	around = smooth(parent.Mesh, around, settleReach)
	chance := noise.New(ctx.Seed)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			if worth[i] == 0 {
				continue
			}
			var near float64
			for k, corner := range lineage.Corners[i] {
				if corner == sphere.NoVertex {
					break
				}
				near += lineage.Weights[i][k] * around[mesh.Source[corner]]
			}
			p := mesh.Pos[i].Scale(kmPerRadian / settleChanceWidth)
			worth[i] *= near * math.Exp(settleChance*chance.At(p.X, p.Y, p.Z))
		}
	})
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.6)

	// The best site about each of the continent's cells is the only one there that a place can take, which keeps the
	// choosing quick and the places apart.
	best := make([]int32, len(parent.Mesh.Pos))
	for i := range best {
		best[i] = None
	}
	for i, from := range home {
		if from != None && worth[i] > 0 && (best[from] == None || worth[i] > worth[best[from]]) {
			best[from] = int32(i)
		}
	}
	var sites []int32
	var left []float64
	for _, cell := range region.Cells {
		if site := best[cell]; site != None {
			sites = append(sites, site)
			left = append(left, worth[site])
		}
	}
	// taken makes the sites around a place of the given size worth less, or nothing, to those that come after it.
	taken := func(cell int32, people float64) {
		near := min(settleNear*math.Pow(max(people/settleLeast, 1), settleSpread), settleNearMost)
		far := settleFar * near
		reach := math.Cos(far / kmPerRadian)
		p := mesh.Pos[cell]
		for i, site := range sites {
			if cos := p.Dot(mesh.Pos[site]); cos > reach {
				km := math.Acos(min(cos, 1)) * kmPerRadian
				left[i] = min(left[i], worth[site]*smoothstep((km-near)/(far-near)))
			}
		}
	}

	// The cities come first, as the continent's map has them. That map says where a city is only to the nearest of
	// its cells, so here the city takes the best site about that cell or one of those beside it, which puts it on the
	// river or the shore that it is there for.
	people := float64(region.Population)
	first := settleFirst * math.Sqrt(people)
	m.Settlements = make([]Settlement, 0, len(region.Cities))
	for _, index := range region.Cities {
		city := &parent.Cities[index]
		cell := mesh.Carried(city.Cell)
		if cell == sphere.NoVertex {
			return errs.New(i18n.Text("the city %q is not on the map of its region", city.ID))
		}
		var most float64
		if site := best[city.Cell]; site != None {
			cell = site
			most = worth[site]
		}
		for _, neighbor := range parent.Mesh.Neighbors(city.Cell) {
			if site := best[neighbor]; site != None && worth[site] > most {
				cell = site
				most = worth[site]
			}
		}
		m.Settlements = append(m.Settlements, Settlement{
			ID:         city.ID,
			Name:       city.Name,
			Cell:       cell,
			City:       index,
			Population: city.Population,
			Kind:       settlement.City,
		})
		taken(cell, float64(city.Population))
		first = min(first, settleBelow*float64(city.Population))
	}

	cities := len(m.Settlements)
	vary := ctx.Seed.Derive("population")
	var sizes []float64
	for k := 1; k <= settleMost; k++ {
		size := first * math.Pow(float64(k), -settleRank)
		if size < settleLeast {
			break
		}
		pick := -1
		for i, one := range left {
			if one > 0 && (pick < 0 || one > left[pick]) {
				pick = i
			}
		}
		if pick < 0 {
			break
		}
		cell := sites[pick]
		taken(cell, size)
		rnd := vary.DeriveN(mesh.IDs[cell]).Rand()
		size *= 1 + settleVary*(2*rnd.Float64()-1)
		m.Settlements = append(m.Settlements, Settlement{Cell: cell, City: None})
		sizes = append(sizes, size)
	}
	for k, size := range sizes {
		one := &m.Settlements[cities+k]
		one.Population = max(int(math.Round(size/10)), 1) * 10
		if one.Kind = settlement.Village; one.Population >= settleTown {
			one.Kind = settlement.Town
		}
	}
	// The order in which the places were chosen settles that of any that are the same size.
	slices.SortStableFunc(m.Settlements[cities:], func(a, b Settlement) int {
		return cmp.Compare(b.Population, a.Population)
	})
	for i := range m.Settlements {
		one := &m.Settlements[i]
		if i >= cities {
			one.ID = "s" + strconv.Itoa(i+1)
		}
		if m.Flow[one.Cell] >= cityStream {
			one.Traits |= Riverside
		}
		for _, neighbor := range mesh.Neighbors(one.Cell) {
			switch {
			case m.Lake[neighbor] != None:
				one.Traits |= Lakeside
			case m.Elevation[neighbor] < 0:
				one.Traits |= Coastal
			case m.Flow[neighbor] >= cityStream:
				one.Traits |= Riverside
			}
		}
	}
	return nil
}
