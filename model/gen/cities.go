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
	"sync"

	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/noise"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// cityDensity is how many people a square kilometer of the best land feeds.
	cityDensity = 15
	// Land feeds no one where the year's temperature averages cityCold degrees Celsius or less, or where cityDry
	// millimeters of rain or less fall in the year, and all that warmth and rain allow from cityMild and cityWet.
	cityCold = -4
	cityMild = 10
	cityDry  = 150
	cityWet  = 700
	// citySteep is the slope, in meters a kilometer, at which land feeds half of what level land would, and is worth
	// half as much to build on.
	citySteep = 20
	// A river serves a city, and waters the land it runs through, from a flow of cityStream cubic meters a second,
	// and does all that a river can from cityRiver. cityWatered is the share of what wet land feeds that the least
	// such river brings the land to, however dry it is.
	cityStream  = 10.0
	cityRiver   = 3000.0
	cityWatered = 0.4
	// What a site is worth goes by the people around it, times the sum of cityInland, which every site has, cityWater
	// for the largest river, cityLake of that for the shore of a lake, and cityHarbor for the coast.
	cityInland = 0.3
	cityWater  = 1.0
	cityLake   = 0.5
	cityHarbor = 0.6
	// cityChance is how much more or less a site is worth for no reason that the map shows, as a power of e, and
	// cityChanceWidth the width of the stretches of country that share such luck, in kilometers.
	cityChance      = 0.3
	cityChanceWidth = 200
	// cityArea is the area of land a continent has for each of its cities, in square kilometers.
	cityArea = 400000
	// No two cities are within cityNear kilometers of each other, and a site within cityFar kilometers of a city is
	// worth less the nearer to it that it is.
	cityNear = 150
	cityFar  = 600
	// cityLeast is the share of the best site's worth below which a site gets no city.
	cityLeast = 0.02
	// The first city chosen on a continent of n people has cityFirst·√n of them, and the k-th has that divided by k
	// to the power of cityRank, give or take a share of cityVary.
	cityFirst = 50
	cityRank  = 0.8
	cityVary  = 0.15
	// cityShare is the most of a region's people that one city holds.
	cityShare = 0.2
)

// placedPeople holds how many people a settlement of each kind that the spec adds has, unless the spec says.
var placedPeople = [...]int{settlement.Village: 1500, settlement.Town: 10000, settlement.City: 50000}

// City is one of a continent's major cities.
type City struct {
	// ID identifies the city within its region. The largest city that is generated for a region is "s1", the next
	// largest "s2" and so on. One that the spec adds has the ID it is given there.
	ID string
	// Name is the city's name.
	Name string
	// Cell is the cell the city stands in.
	Cell int32
	// Region is the index in the map's Regions of the region the city is in.
	Region int32
	// Population is how many people live in the city.
	Population int
}

// cities gives each region of a continent its population and places the continent's major cities. The land feeds as
// many people as its warmth, its water and its slope allow. A city goes where the most people are within reach, and
// by preference on a river, a lake or the coast and on level ground. The best site is taken first, and each one after
// it is the best of those far enough from the cities there already are.
func cities(ctx *StageCtx) error {
	m := ctx.Map
	mesh := m.Mesh
	count := len(mesh.Pos)

	feeds, worth := habitat(m, func(cell int) bool { return m.Region[cell] != None })
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.2)

	const squareKm = kmPerRadian * kmPerRadian
	people := make([]float64, len(m.Regions))
	for i, at := range m.Region {
		if at != None {
			people[at] += feeds[i] * mesh.Area[i] * squareKm
		}
	}
	var land, total float64
	for i := range m.Regions {
		region := &m.Regions[i]
		region.Population = int(math.Round(people[i]/1000)) * 1000
		land += region.Area
		total += people[i]
	}

	// The people within reach of a place are those of the world's cells around it.
	lineage := mesh.Lineage()
	around := make([]float64, len(ctx.Parent.Mesh.Pos))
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
	around = smooth(ctx.Parent.Mesh, around, 1)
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
			at := mesh.Pos[i].Scale(kmPerRadian / cityChanceWidth)
			worth[i] *= near * math.Exp(cityChance*chance.At(at.X, at.Y, at.Z))
		}
	})
	if err := ctx.Canceled(); err != nil {
		return err
	}
	ctx.Progress(0.4)

	// left holds what each site is still worth, given the cities chosen so far.
	var sites []int32
	var left []float64
	for i, one := range worth {
		if one > 0 {
			sites = append(sites, int32(i))
			left = append(left, one)
		}
	}
	wanted := max(int(land*squareKm/cityArea+0.5), 1)
	far := math.Cos(cityFar / kmPerRadian)
	chosen := make([]int32, 0, wanted)
	for len(chosen) < wanted {
		best := largest(left)
		if best < 0 || left[best] <= 0 || (len(chosen) != 0 && left[best] < cityLeast*worth[chosen[0]]) {
			break
		}
		chosen = append(chosen, sites[best])
		at := mesh.Pos[sites[best]]
		parallel(len(sites), func(start, end int) {
			for i := start; i < end; i++ {
				if cos := at.Dot(mesh.Pos[sites[i]]); cos > far {
					km := math.Acos(min(cos, 1)) * kmPerRadian
					left[i] = min(left[i], worth[sites[i]]*smoothstep((km-cityNear)/(cityFar-cityNear)))
				}
			}
		})
		if err := ctx.Canceled(); err != nil {
			return err
		}
		ctx.Progress(0.4 + 0.6*float64(len(chosen))/float64(wanted))
	}

	first := cityFirst * math.Sqrt(total)
	vary := ctx.Seed.Derive("population")
	m.Cities = make([]City, len(chosen))
	for k, cell := range chosen {
		rnd := vary.DeriveN(mesh.IDs[cell]).Rand()
		region := m.Region[cell]
		size := first * math.Pow(float64(k+1), -cityRank) * (1 + cityVary*(2*rnd.Float64()-1))
		size = min(size, cityShare*float64(m.Regions[region].Population))
		m.Cities[k] = City{Cell: cell, Region: region, Population: max(int(math.Round(size/100)), 1) * 100}
	}
	// The order in which the cities were chosen settles that of any that are the same size.
	bySize := func(a, b City) int { return cmp.Compare(b.Population, a.Population) }
	slices.SortStableFunc(m.Cities, bySize)

	// A city is numbered before the spec has its say, so that removing or adding one leaves the rest as they were.
	numbered := make([]int, len(m.Regions))
	generated := m.Cities
	m.Cities = make([]City, 0, len(generated))
	for i := range generated {
		city := &generated[i]
		region := &m.Regions[city.Region]
		numbered[city.Region]++
		city.ID = "s" + strconv.Itoa(numbered[city.Region])
		if ctx.Spec.Nodes[m.Path.Child(region.ID).Child(city.ID)].Removed {
			m.Removed = append(m.Removed, *city)
		} else {
			m.Cities = append(m.Cities, *city)
		}
	}
	for i := range m.Regions {
		region := &m.Regions[i]
		for _, placed := range ctx.Spec.Nodes[m.Path.Child(region.ID)].Settlements {
			if placed.Kind != settlement.City {
				continue
			}
			// It stands on the dry land of its region that is nearest to where the spec puts it.
			p := sphere.FromLatLon(placed.Lat, placed.Lon)
			cell := None
			for _, one := range region.Cells {
				if m.Lake[one] == None && (cell == None || p.Dot(mesh.Pos[one]) > p.Dot(mesh.Pos[cell])) {
					cell = int(one)
				}
			}
			if cell == None {
				continue
			}
			m.Cities = append(m.Cities, City{
				ID:         placed.ID,
				Name:       placed.Name,
				Cell:       int32(cell),
				Region:     int32(i),
				Population: placedSize(&placed),
			})
		}
	}
	slices.SortStableFunc(m.Cities, bySize)
	for i := range m.Cities {
		region := &m.Regions[m.Cities[i].Region]
		region.Cities = append(region.Cities, int32(i))
	}
	return nil
}

// placedSize returns how many people a settlement that the spec adds has.
func placedSize(placed *spec.Placed) int {
	if placed.Population > 0 {
		return placed.Population
	}
	return placedPeople[placed.Kind]
}

// habitat returns how many people a square kilometer of each cell feeds, which goes by its warmth, its water and its
// slope, and what a town would make of each cell that counts as a place for one if the same number of people lived
// everywhere: more on a river, a lake or the coast, and on level ground. Both are 0 for the sea and the lakes.
func habitat(m *Map, counts func(cell int) bool) (feeds, worth []float64) {
	mesh := m.Mesh
	count := len(mesh.Pos)
	feeds = make([]float64, count)
	worth = make([]float64, count)
	parallel(count, func(start, end int) {
		for i := start; i < end; i++ {
			if m.Elevation[i] < 0 || m.Lake[i] != None {
				continue
			}
			flow := m.Flow[i]
			var steep float64
			var lake, coast bool
			for _, neighbor := range mesh.Neighbors(int32(i)) {
				if m.Lake[neighbor] != None {
					lake = true
					continue
				}
				if m.Elevation[neighbor] < 0 {
					coast = true
				} else {
					flow = max(flow, m.Flow[neighbor])
				}
				km := mesh.Pos[neighbor].Sub(mesh.Pos[i]).Length() * kmPerRadian
				steep = max(steep, math.Abs(max(m.Elevation[neighbor], 0)-m.Elevation[i])/km)
			}
			level := 1 / (1 + steep*steep/(citySteep*citySteep))
			warm := smoothstep((m.MeanTemperature[i] - cityCold) / (cityMild - cityCold))
			wet := smoothstep((m.AnnualPrecipitation[i] - cityDry) / (cityWet - cityDry))
			if m.Flow[i] >= cityStream {
				wet = max(wet, cityWatered+(1-cityWatered)*riverWorth(m.Flow[i]))
			}
			feeds[i] = cityDensity * warm * wet * level
			if !counts(i) {
				continue
			}
			water := riverWorth(flow)
			if lake {
				water = max(water, cityLake)
			}
			worth[i] = cityInland + cityWater*water
			if coast {
				worth[i] += cityHarbor
			}
			worth[i] *= level
		}
	})
	return feeds, worth
}

// riverWorth returns how much a river with the given flow does for a city or for the land beside it, from 0 for one
// too small to count to 1.
func riverWorth(flow float64) float64 {
	if flow < cityStream {
		return 0
	}
	return min(math.Log(flow/cityStream)/math.Log(cityRiver/cityStream), 1)
}

// largest returns the index of the largest of the values, and of the first of them if several are as large. It
// returns -1 if there are none.
func largest(values []float64) int {
	var lock sync.Mutex
	best := -1
	parallel(len(values), func(start, end int) {
		if start == end {
			return
		}
		at := start
		for i := start + 1; i < end; i++ {
			if values[i] > values[at] {
				at = i
			}
		}
		lock.Lock()
		if best < 0 || values[at] > values[best] || (values[at] == values[best] && at < best) {
			best = at
		}
		lock.Unlock()
	})
	return best
}
