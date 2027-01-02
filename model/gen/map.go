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

	"github.com/richardwilkes/genesis/model/enums/biome"
	"github.com/richardwilkes/genesis/model/enums/boundary"
	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
)

// Map is the generated data for one node: a mesh and, for each of its cells, a value in each layer. A layer is nil
// until the stage that fills it in has run, and stays nil if no stage of the node's level does. Treat a map obtained
// from an Atlas as read-only.
type Map struct {
	// Parent is the map of the node that holds this one, which this map's mesh was refined from. It is nil for the
	// world.
	Parent *Map
	// Path is the node the map belongs to.
	Path spec.Path
	// Name is the node's name.
	Name string
	// Params holds the world parameters the map was generated with.
	Params spec.Params
	// Seed is the node's seed.
	Seed seed.Seed
	// Mesh holds the cells. Every layer has one entry per cell, at the cell's index.
	Mesh *sphere.Mesh
	// Plates holds the tectonic plates. Only the world's map has them and the four layers that follow.
	Plates []Plate
	// Plate holds the index in Plates of the plate each cell rides on.
	Plate []int32
	// Crust holds how continental each cell's crust is: positive for continental crust and negative for oceanic,
	// growing in size away from the edge of the continent.
	Crust []float64
	// Boundary holds the kind of plate boundary each cell lies on, which is boundary.None away from a boundary.
	Boundary []boundary.Kind
	// Closing holds how fast the plates on either side of a boundary cell approach each other, as a share of the
	// fastest any plate moves. It is negative where they part, and 0 away from a boundary.
	Closing []float64
	// Elevation holds the height of each cell above sea level, in meters. It is negative under the sea.
	Elevation []float64
	// Temperature holds each cell's average air temperature in each season, in degrees Celsius. The map of a region
	// holds neither it nor Precipitation once its stages have run: Atlas.Seasons gives them.
	Temperature [SeasonCount][]float64
	// MeanTemperature holds each cell's average air temperature over the year, in degrees Celsius.
	MeanTemperature []float64
	// Wind holds the prevailing wind over each cell in each season, as a vector along the surface that points the way
	// the air moves. Its length is the wind's strength, where 1 is a steady trade wind. Only the world's map has it.
	Wind [SeasonCount][]sphere.Vec3
	// Precipitation holds the rain and snow that falls on each cell in each season, in millimeters of water.
	Precipitation [SeasonCount][]float64
	// AnnualPrecipitation holds the rain and snow that falls on each cell over the year, in millimeters of water.
	AnnualPrecipitation []float64
	// Downhill holds the cell that each cell's water runs to. It is None for a cell of the sea, for a cell of a lake
	// other than the lake's outlet, for a dry hollow that the little water that reaches it never leaves, and for a cell
	// of the land at the edge of the map whose way down lies beyond it.
	Downhill []int32
	// Flow holds how much water runs through each cell of the land, in cubic meters a second. For a lake's outlet that
	// is what the lake spills, and it is 0 for the rest of the lake and for the sea. On a region's map, what a cell on
	// the way that the water of one of the continent's cells takes to the next has is taken from the continent's map,
	// whatever the region's map gathers along that way, and a cell whose water runs into such a way has no more than
	// the way does where they meet.
	Flow []float64
	// Inflows holds the water that enters the map from beyond its edge, which is what the parent's map has running
	// there less what reaches it across this map, in the order of its cells. The world's map has none.
	Inflows []Inflow
	// Lake holds the index in Lakes of the lake each cell is part of, or None.
	Lake []int32
	// Lakes holds the lakes.
	Lakes []Lake
	// Rivers holds the rivers, largest first.
	Rivers []River
	// Biome holds what covers each cell.
	Biome []biome.Biome
	// Continents holds the continents, largest first. Only the world's map has them.
	Continents []Continent
	// Continent holds the index in Continents of the continent each cell of the land belongs to, and None for the sea.
	Continent []int32
	// Regions holds the regions of a continent, largest first. Only a continent's map has them.
	Regions []Region
	// Region holds the index in Regions of the region each cell of the continent's land belongs to, and None for the
	// sea, for land that is another continent's and for land at the edge of the map, where cells are not whole.
	Region []int32
	// Cities holds the major cities of a continent, largest first. Only a continent's map has them.
	Cities []City
	// Removed holds the cities that were generated for a continent and that the spec removes. They are not part of
	// the world, but the continent's regions are generated as if they were, so that removing a city leaves the towns
	// and villages around it as they were.
	Removed []City
	// Taken holds the generated names that a continent's regions, cities, lakes and rivers take up, even those of the
	// ones that the spec removes or gives other names. Its regions' maps generate none of them again.
	Taken []string
	// Settlements holds the places of a region where people live: its continent's cities that are in it, as they are
	// numbered there, and then its towns and villages, largest first. Only a region's map has them.
	Settlements []Settlement
	// Roads holds the highways between a continent's cities, in the order they were laid, which is busiest first. For
	// a region it holds the stretches of those that cross the region's map and then the roads between the region's
	// settlements, each in the order they were laid.
	Roads []Road
	// Dropped holds the towns and villages that were generated for a region and that are not part of the world,
	// because the spec removes them or adds a place where they would stand. They keep the names they would have had
	// from being given to anything else, so that the spec dropping one changes no other name.
	Dropped []Settlement
}

// next returns a copy of the map for the stages of the next tier to work on, with the given map as its parent. The
// copy has lists of its own of the map's features, so that those stages can change what is said of one, and shares
// the map's layers, which they must leave as they are.
func (m *Map) next(parent *Map) *Map {
	next := *m
	next.Parent = parent
	next.Plates = slices.Clone(m.Plates)
	next.Inflows = slices.Clone(m.Inflows)
	next.Lakes = slices.Clone(m.Lakes)
	next.Rivers = slices.Clone(m.Rivers)
	next.Continents = slices.Clone(m.Continents)
	next.Regions = slices.Clone(m.Regions)
	next.Cities = slices.Clone(m.Cities)
	next.Removed = slices.Clone(m.Removed)
	next.Settlements = slices.Clone(m.Settlements)
	next.Roads = slices.Clone(m.Roads)
	next.Dropped = slices.Clone(m.Dropped)
	return &next
}

// remade returns the mesh of the map of the node at path as its stages make it, given the map of the node that holds
// it, which is nil for the world, and the world's parameters. It returns nil if that map has no such node.
func remade(parent *Map, path spec.Path, params *spec.Params) *sphere.Mesh {
	switch {
	case parent == nil:
		return sphere.NewIcosphere(params.WorldMeshLevel)
	case path.Level() == level.Continent:
		return parent.patch(path, params.ContinentMeshLevel)
	default:
		return parent.patch(path, params.RegionMeshLevel)
	}
}

// patch returns the mesh that the map of the node at path has at a mesh level: the cells of this map that are the
// node's own and a halo of the cells around them, subdivided that far. It returns nil if the map has no such node.
func (m *Map) patch(path spec.Path, meshLevel int) *sphere.Mesh {
	var cells []int32
	switch path.Level() {
	case level.Continent:
		if i := slices.IndexFunc(m.Continents, func(one Continent) bool { return one.ID == path.ID() }); i >= 0 {
			cells = m.Continents[i].Cells
		}
	case level.Region:
		if i := slices.IndexFunc(m.Regions, func(one Region) bool { return one.ID == path.ID() }); i >= 0 {
			cells = m.Regions[i].Cells
		}
	default:
	}
	if cells == nil {
		return nil
	}
	return m.Mesh.Refine(cells, patchHalo, meshLevel-m.Mesh.Level)
}

// Seasons is the climate of a map in each season of the year.
type Seasons struct {
	// Temperature holds each cell's average air temperature in each season, in degrees Celsius.
	Temperature [SeasonCount][]float64
	// Precipitation holds the rain and snow that falls on each cell in each season, in millimeters of water.
	Precipitation [SeasonCount][]float64
}

// shedsSeasons returns whether the map of the node at path goes without the layers of each season once the stages
// that make its land have run. Those of the world and of a continent keep them for the maps below, whose climate is
// brought down from them.
func shedsSeasons(path spec.Path) bool {
	return path.Level() >= level.Region
}

// shed takes the layers of each season out of the map and returns them.
func (m *Map) shed() *Seasons {
	seasons := &Seasons{Temperature: m.Temperature, Precipitation: m.Precipitation}
	m.Temperature, m.Precipitation = [SeasonCount][]float64{}, [SeasonCount][]float64{}
	return seasons
}

// The seasons climate is worked out for, named for what the northern hemisphere has. The southern hemisphere has the
// opposite season at the same time.
const (
	Winter = iota
	Spring
	Summer
	Autumn
	SeasonCount
)

// Plate is one tectonic plate, a rigid piece of the planet's surface that turns about a pole of its own.
type Plate struct {
	// Pole is the point the plate turns about, counter-clockwise as seen from above it.
	Pole sphere.Vec3
	// Spin is how fast the plate turns, in degrees per million years.
	Spin float64
	// Origin is the cell the plate grew from.
	Origin int32
}

// Velocity returns the plate's motion at a point on the unit sphere, in radians per million years.
func (p *Plate) Velocity(at sphere.Vec3) sphere.Vec3 {
	return p.Pole.Cross(at).Scale(p.Spin * math.Pi / 180)
}
