// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package render

import (
	"math"
	"sync"

	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// flatWide and flatHigh are how much of the world a view of the flat map shows, in radians of longitude from side
	// to side and of latitude from top to bottom, when the map starts to leave the equirectangular: a view that
	// shows either or more is equirectangular. flatTo is the share of them at which the map has become Lambert's.
	flatWide = math.Pi
	flatHigh = 1.8
	flatTo   = 0.6
	// mixedHalfWidth and mixedHalfHeight are the part of the plane that a projection between the equirectangular and
	// Lambert's uses: a little more than the most that Flat has a view of one show. Further out, a point of the sphere
	// may fall at more than one position.
	mixedHalfWidth  = 1.05 * flatWide / 2
	mixedHalfHeight = 1.05 * flatHigh / 2
	// mixedRim is how far from the middle of the plane the steps that Forward takes may go. Lambert's has no point
	// for a position 2 from the middle, and how its points move with the position has no limit near there.
	mixedRim = 1.98
	// mixedSteps is the most steps Forward takes toward where a point falls, mixedStride the longest of them, in
	// radians, and mixedHalvings how often one that does not bring the point nearer is halved.
	mixedSteps    = 16
	mixedStride   = 0.5
	mixedHalvings = 8
	// mixedNear is how short a step ends them. The steps close in on a place by about the square of what is left, so
	// the place found is far nearer than this.
	mixedNear = 1e-8
	// mixedMiss is how far, in radians, the point at the place found may be from the one asked for.
	mixedMiss = 1e-9
	// mixedLoose is how short a step ends them on the way from Lambert's, short of the share that is wanted.
	// mixedFalls is the most falls in the share that are tried on that way, and mixedLeastFall the least of them, as a
	// part of the share that it falls from. mixedAstray is how many times further from the middle than the part of the
	// plane that is used the way may lead before the point is taken to fall outside that part.
	mixedLoose     = 1e-4
	mixedFalls     = 48
	mixedLeastFall = 1.0 / 64
	mixedAstray    = 1.12
	// mixedLeast is the least length that the mean of the two projections' points may have. It is shorter only where
	// the two are on opposite sides of the sphere.
	mixedLeast = 1e-6
	// mixedGrid is how many steps each way across the part of the plane that is used what the projection shows is
	// found from, and mixedCells how many cells each way the plane of Lambert's is divided into to note it.
	mixedGrid  = 32
	mixedCells = 64
	// chartCells is how many cells each way the plane of Lambert's is divided into for a chart, and chartReach how
	// many times further from the middle than the part of the plane that is used a chart goes, so that it has a point
	// that falls a little way outside that part as not shown. chartSpare is how many times further out than it was
	// found to be along the sides of a cell a chart is taken to be within the cell.
	chartCells = 64
	chartReach = 1.25
	chartSpare = 1.5
)

// Mixed is the projection of a flat map that follows what it is zoomed in on: the equirectangular, Lambert's about a
// point, or what lies a share of the way from the one to the other. The point is at the middle of the plane, with north
// straight up there. At a share of 0 the map is cut at the date line, as the equirectangular is. Above that it is cut
// nowhere, and between 0 and 1 it shows only what falls near enough to its middle, where each point of the sphere
// falls once: see Flat, which keeps a view within that.
type Mixed struct {
	round Lambert
	lon   float64
	lat   float64
	share float64
	// shows has a bit for each cell of a grid over the plane of Lambert's about the same point, a row to each
	// element, which is set if a point that this projection shows may fall in the cell there. It is worked out when
	// first needed, at a share between 0 and 1.
	shows  [mixedCells]uint64
	showed sync.Once
	// chart is where the projection has the points of a grid fall, worked out when first needed, at a share between
	// 0 and 1.
	chart    *chart
	surveyed sync.Once
}

// NewMixed returns the projection about the point at a longitude and latitude, in radians, that is a share of the way
// from the equirectangular, at 0, to Lambert's, at 1.
func NewMixed(lon, lat, share float64) *Mixed {
	lat = min(max(lat, -math.Pi/2), math.Pi/2)
	sinLat, cosLat := math.Sincos(lat)
	sinLon, cosLon := math.Sincos(lon)
	center, east, north := axes(sphere.Vec3{X: cosLat * cosLon, Y: cosLat * sinLon, Z: sinLat})
	if cosLat < 1e-9 {
		// At a pole, north is the way the meridian of the longitude goes on.
		east = sphere.Vec3{X: -sinLon, Y: cosLon}
		north = center.Cross(east)
	}
	return &Mixed{
		round: Lambert{center: center, east: east, north: north},
		lon:   lon,
		lat:   lat,
		share: min(max(share, 0), 1),
	}
}

// mark works out shows. It takes the points at a grid of positions over the part of the plane that is used, and marks
// every cell that lies between where Lambert's has the corners of each square of that grid, and the cells around
// those, since the sides of the square are not straight there.
func (m *Mixed) mark() {
	var cells [mixedGrid + 1][mixedGrid + 1][2]int
	for i := range cells {
		for k := range cells[i] {
			var x, y float64
			p, ok := m.Inverse((2*float64(i)/mixedGrid-1)*mixedHalfWidth, (2*float64(k)/mixedGrid-1)*mixedHalfHeight)
			if ok {
				x, y, ok = m.round.Forward(p)
			}
			if !ok {
				// Nothing is known of what lies around a position that shows no point, so no point is ruled out.
				for row := range m.shows {
					m.shows[row] = math.MaxUint64
				}
				return
			}
			cells[i][k] = [2]int{mixedCell(x), mixedCell(y)}
		}
	}
	for i := range mixedGrid {
		for k := range mixedGrid {
			corners := [...][2]int{cells[i][k], cells[i+1][k], cells[i][k+1], cells[i+1][k+1]}
			left, right, low, high := mixedCells, 0, mixedCells, 0
			for _, corner := range corners {
				left, right = min(left, corner[0]), max(right, corner[0])
				low, high = min(low, corner[1]), max(high, corner[1])
			}
			left, right = max(left-1, 0), min(right+1, mixedCells-1)
			bits := (uint64(1)<<(right-left+1) - 1) << left
			for row := max(low-1, 0); row <= min(high+1, mixedCells-1); row++ {
				m.shows[row] |= bits
			}
		}
	}
}

// mixedCell returns the cell of the grid over the plane of Lambert's that a position along one of its axes is in.
func mixedCell(along float64) int {
	return min(max(int((along+2)*mixedCells/4), 0), mixedCells-1)
}

// chart holds where the points that Lambert's has at the corners of a grid over its plane fall on the plane of a
// projection between the equirectangular and Lambert's about the same point. Where a point between the corners falls
// is had from the corners around it, in a fraction of the time that finding it by steps takes.
type chart struct {
	// at holds the position of the point at each corner of the grid, a row to each element.
	at [chartCells + 1][chartCells + 1][2]float64
	// off holds how far, in radians, the chart may be from where a point falls in each cell of the grid, a row to
	// each element. It is infinite for a cell that the chart has nothing for.
	off [chartCells][chartCells]float32
}

// cubic returns the weights that the values at -1, 0, 1 and 2 have in the cubic through them, at a position from 0
// to 1.
func cubic(t float64) [4]float64 {
	a, b, c := t+1, t-1, t-2
	return [4]float64{-t * b * c / 6, a * b * c / 2, -a * t * c / 2, a * t * b / 6}
}

// find returns where the point that Lambert's has at a position within mixedRim of the middle of its plane falls, by
// the cubics through the four corners nearest to it each way. ok is false if that may be further from where the point
// falls than within, in radians.
func (c *chart) find(u, v float64, within float32) (x, y float64, ok bool) {
	u = (u + 2) * chartCells / 4
	v = (v + 2) * chartCells / 4
	column, row := int(u), int(v)
	if c.off[row][column] > within {
		return 0, 0, false
	}
	across := cubic(u - float64(column))
	for i, weight := range cubic(v - float64(row)) {
		corners := c.at[row-1+i][column-1 : column+3 : column+3]
		x += weight * (across[0]*corners[0][0] + across[1]*corners[1][0] + across[2]*corners[2][0] +
			across[3]*corners[3][0])
		y += weight * (across[0]*corners[0][1] + across[1]*corners[1][1] + across[2]*corners[2][1] +
			across[3]*corners[3][1])
	}
	return x, y, true
}

// survey works out the chart. A corner has its point where forward finds it. One whose point forward does not show
// has it where steps from a corner beside it lead, as far out as chartReach. A cell has something once each of the
// sixteen corners that it goes by has a place. The cubic through four corners is furthest from what it follows midway
// between the middle two, so how far out the chart is there, along the sides of a cell, says how far out it may be
// within the cell: no further than the most along the sides that run one way and the most along those that run the
// other come to.
func (m *Mixed) survey() {
	const side = chartCells + 1
	c := &chart{}
	lands := make([]landing, side*side)
	known := make([]bool, side*side)
	// point returns the point that Lambert's has at a position on the grid, if that is within mixedRim.
	point := func(column, row float64) (p sphere.Vec3, ok bool) {
		u, v := column*4/chartCells-2, row*4/chartCells-2
		if u*u+v*v >= mixedRim*mixedRim {
			return p, false
		}
		return m.round.Inverse(u, v)
	}
	found := make([]int32, 0, side*side)
	for i := range lands {
		if p, ok := point(float64(i%side), float64(i/side)); ok {
			if lands[i], known[i] = m.forward(p); known[i] {
				found = append(found, int32(i))
			}
		}
	}
	for next := 0; next < len(found); next++ {
		from := int(found[next])
		// No corner on the edge of the grid is within mixedRim, so each that is found has one on every side.
		for _, i := range [...]int{from - 1, from + 1, from - side, from + side} {
			if known[i] {
				continue
			}
			if p, ok := point(float64(i%side), float64(i/side)); ok {
				to, reached := m.toward(p, m.share, &lands[from], mixedNear)
				if reached && math.Abs(to.x) <= chartReach*mixedHalfWidth &&
					math.Abs(to.y) <= chartReach*mixedHalfHeight {
					lands[i], known[i] = to, true
					found = append(found, int32(i))
				}
			}
		}
	}
	// off holds how far out the chart is midway from each corner to the next one along its row, and to the next one up
	// its column.
	off := make([][2]float64, side*side)
	for i := range off {
		off[i] = [2]float64{math.Inf(1), math.Inf(1)}
	}
	for _, corner := range found {
		i := int(corner)
		c.at[i/side][i%side] = [2]float64{lands[i].x, lands[i].y}
		for way, stride := range [...]int{1, side} {
			before, next, after := i-stride, i+stride, i+2*stride
			if after >= len(known) || !known[before] || !known[next] || !known[after] {
				continue
			}
			column, row := float64(i%side), float64(i/side)
			if way == 0 {
				column += 0.5
			} else {
				row += 0.5
			}
			p, _ := point(column, row)
			// The point at the place that the chart has is off from p by what the place is off, which how the point
			// moves with the place turns back into a distance on the plane.
			to, ok := m.land(m.share, (9*(lands[i].x+lands[next].x)-lands[before].x-lands[after].x)/16,
				(9*(lands[i].y+lands[next].y)-lands[before].y-lands[after].y)/16)
			if !ok {
				continue
			}
			if x, y, mapped := to.step(p.Sub(to.at)); mapped {
				off[i][way] = math.Hypot(x, y)
			}
		}
	}
	for row := range chartCells {
	cells:
		for column := range chartCells {
			c.off[row][column] = float32(math.Inf(1))
			if row == 0 || column == 0 || row == chartCells-1 || column == chartCells-1 {
				continue
			}
			i := row*side + column
			for r := -1; r <= 2; r++ {
				for k := -1; k <= 2; k++ {
					if !known[i+r*side+k] {
						continue cells
					}
				}
			}
			c.off[row][column] = float32(chartSpare * (max(off[i][0], off[i+side][0]) + max(off[i][1], off[i+1][1])))
		}
	}
	m.chart = c
}

// charted returns where the point p of the unit sphere falls, at a share between 0 and 1, as the chart has it, and
// whether that is within the part of the plane that the projection uses. known is false if the chart may be further
// from where the point falls than within, in radians, in which case the place is to be found by steps.
func (m *Mixed) charted(p sphere.Vec3, within float32) (x, y float64, shown, known bool) {
	u, v, ok := m.round.Forward(p)
	if !ok || u*u+v*v >= mixedRim*mixedRim {
		return 0, 0, false, true
	}
	m.surveyed.Do(m.survey)
	x, y, known = m.chart.find(u, v, within)
	return x, y, known && m.uses(x, y), known
}

// About returns the longitude and latitude, in radians, of the point the projection is about.
func (m *Mixed) About() (lon, lat float64) {
	return m.lon, m.lat
}

// Share returns how far the projection is from the equirectangular, at 0, to Lambert's, at 1.
func (m *Mixed) Share() float64 {
	return m.share
}

// Forward implements Projection. Between the equirectangular and Lambert's, where a point falls is found by steps from
// a first guess, and a point is not shown if it falls outside the part of the plane that the projection uses.
func (m *Mixed) Forward(p sphere.Vec3) (x, y float64, ok bool) {
	switch m.share {
	case 0:
		x, y, _ = Equirectangular{}.Forward(p)
		return x - m.lon, y - m.lat, true
	case 1:
		return m.round.Forward(p)
	}
	to, ok := m.forward(p)
	return to.x, to.y, ok
}

// landing is a position on the plane of a projection between the equirectangular and Lambert's, the point of the unit
// sphere that falls there, and how that point moves with the position along x and along y.
type landing struct {
	x   float64
	y   float64
	at  sphere.Vec3
	byX sphere.Vec3
	byY sphere.Vec3
}

// step returns the step on the plane that brings the point at the landing nearest to one that is off from it by the
// given amount, were the plane to map onto the sphere the same way all around the landing. ok is false where it does
// not map onto the sphere at all.
func (l *landing) step(off sphere.Vec3) (x, y float64, ok bool) {
	xx, xy, yy := l.byX.Dot(l.byX), l.byX.Dot(l.byY), l.byY.Dot(l.byY)
	det := xx*yy - xy*xy
	if det < 1e-300 {
		return 0, 0, false
	}
	offX, offY := l.byX.Dot(off), l.byY.Dot(off)
	return (yy*offX - xy*offY) / det, (xx*offY - xy*offX) / det, true
}

// forward returns where the point p of the unit sphere falls, at a share between 0 and 1.
func (m *Mixed) forward(p sphere.Vec3) (to landing, ok bool) {
	roundX, roundY, ok := m.round.Forward(p)
	if !ok || roundX*roundX+roundY*roundY >= mixedRim*mixedRim {
		return to, false
	}
	m.showed.Do(m.mark)
	if m.shows[mixedCell(roundY)]&(1<<mixedCell(roundX)) == 0 {
		return to, false
	}
	// The steps start from between where the two projections have the point.
	flatX, flatY, _ := Equirectangular{}.Forward(p)
	flatX, flatY = math.Remainder(flatX-m.lon, 2*math.Pi), flatY-m.lat
	if to, ok = m.land(m.share, (1-m.share)*flatX+m.share*roundX, (1-m.share)*flatY+m.share*roundY); ok {
		if to, ok = m.toward(p, m.share, &to, mixedNear); ok && m.uses(to.x, to.y) {
			return to, true
		}
	}
	// Near a pole the guess can be too far off for the steps to find the place, and further out they can find
	// another place that the point falls at. It is then followed from where Lambert's has it, as the share falls from
	// 1, for as long as that keeps near the part of the plane that is used.
	x, y := roundX, roundY
	share, fall := 1.0, (1-m.share)/2
	for range mixedFalls {
		if math.Abs(x) > mixedAstray*mixedHalfWidth || math.Abs(y) > mixedAstray*mixedHalfHeight ||
			fall < share*mixedLeastFall {
			break
		}
		next := max(share-fall, m.share)
		within := mixedLoose
		if next == m.share {
			within = mixedNear
		}
		if to, ok = m.land(next, x, y); ok {
			to, ok = m.toward(p, next, &to, within)
		}
		switch {
		case !ok:
			fall /= 2
		case next == m.share:
			return to, m.uses(to.x, to.y)
		default:
			x, y, share = to.x, to.y, next
			fall *= 2
		}
	}
	return to, false
}

// forwardNear returns what forward does, and finds it sooner if p is near the point of another landing. The place is
// found to within about the given number of radians, which is to be mixedNear or more.
func (m *Mixed) forwardNear(p sphere.Vec3, from *landing, within float64) (to landing, ok bool) {
	if to, ok = m.toward(p, m.share, from, within); ok && m.uses(to.x, to.y) {
		return to, true
	}
	return m.forward(p)
}

// uses reports whether a position is within the part of the plane that the projection uses at a share between 0 and
// 1.
func (m *Mixed) uses(x, y float64) bool {
	return math.Abs(x) <= mixedHalfWidth && math.Abs(y) <= mixedHalfHeight
}

// toward returns where on the plane the point p of the unit sphere falls at a share between 0 and 1, by steps from a
// landing near it that end with one shorter than the given number of radians. ok is false if the steps do not find
// it.
func (m *Mixed) toward(p sphere.Vec3, share float64, from *landing, within float64) (to landing, ok bool) {
	to = *from
	off := p.Sub(to.at)
	miss := off.Dot(off)
	for range mixedSteps {
		stepX, stepY, mapped := to.step(off)
		if !mapped {
			return to, false
		}
		long := math.Hypot(stepX, stepY)
		if long > mixedStride {
			stepX *= mixedStride / long
			stepY *= mixedStride / long
			long = mixedStride
		}
		// Where the plane is folded onto the sphere, a whole step may lead to the other side of the fold, so a step is
		// halved until it brings the point nearer.
		for halvings := 0; ; halvings++ {
			if next, found := m.land(share, to.x+stepX, to.y+stepY); found {
				nextOff := p.Sub(next.at)
				if nextMiss := nextOff.Dot(nextOff); nextMiss < miss || long < within {
					to, off, miss = next, nextOff, nextMiss
					break
				}
			}
			if halvings == mixedHalvings {
				return to, false
			}
			stepX /= 2
			stepY /= 2
			long /= 2
		}
		if long < within {
			// The steps also end where the point is as near as it gets without being there. And the side of a fold
			// that is the wrong way round is not the one that a view shows.
			most := mixedMiss * within / mixedNear
			return to, miss < most*most && to.byX.Cross(to.byY).Dot(to.at) > 0
		}
	}
	return to, false
}

// Inverse implements Projection.
func (m *Mixed) Inverse(x, y float64) (p sphere.Vec3, ok bool) {
	switch m.share {
	case 0:
		return Equirectangular{}.Inverse(m.lon+x, m.lat+y)
	case 1:
		return m.round.Inverse(x, y)
	}
	if !m.uses(x, y) {
		return sphere.Vec3{}, false
	}
	// The equirectangular's point is taken on over a pole, where the equirectangular itself ends.
	sinLat, cosLat := math.Sincos(m.lat + y)
	sinLon, cosLon := math.Sincos(m.lon + x)
	rr := x*x + y*y
	k := math.Sqrt(1 - rr/4)
	l := &m.round
	flat := 1 - m.share
	kx, ky, toward := m.share*k*x, m.share*k*y, m.share*(1-rr/2)
	p = sphere.Vec3{
		X: flat*cosLat*cosLon + kx*l.east.X + ky*l.north.X + toward*l.center.X,
		Y: flat*cosLat*sinLon + kx*l.east.Y + ky*l.north.Y + toward*l.center.Y,
		Z: flat*sinLat + kx*l.east.Z + ky*l.north.Z + toward*l.center.Z,
	}
	length := p.Length()
	if length < mixedLeast {
		return sphere.Vec3{}, false
	}
	return p.Scale(1 / length), true
}

// land returns the landing at a position on the plane, at a share between 0 and 1. ok is false if the position is
// further from the middle than the steps that Forward takes may go, or the two projections have points on opposite
// sides of the sphere there.
func (m *Mixed) land(share, x, y float64) (to landing, ok bool) {
	rr := x*x + y*y
	if rr >= mixedRim*mixedRim {
		return to, false
	}
	sinLat, cosLat := math.Sincos(m.lat + y)
	sinLon, cosLon := math.Sincos(m.lon + x)
	k := math.Sqrt(1 - rr/4)
	l := &m.round
	flat := 1 - share
	q := sphere.Vec3{X: cosLat * cosLon, Y: cosLat * sinLon, Z: sinLat}.Scale(flat).
		Add(l.east.Scale(k * x).Add(l.north.Scale(k * y)).Add(l.center.Scale(1 - rr/2)).Scale(share))
	qx := sphere.Vec3{X: -cosLat * sinLon, Y: cosLat * cosLon}.Scale(flat).
		Add(l.east.Scale(k - x*x/(4*k)).Add(l.north.Scale(-x * y / (4 * k))).Add(l.center.Scale(-x)).Scale(share))
	qy := sphere.Vec3{X: -sinLat * cosLon, Y: -sinLat * sinLon, Z: cosLat}.Scale(flat).
		Add(l.east.Scale(-x * y / (4 * k)).Add(l.north.Scale(k - y*y/(4*k))).Add(l.center.Scale(-y)).Scale(share))
	length := q.Length()
	if length < mixedLeast {
		return to, false
	}
	at := q.Scale(1 / length)
	return landing{
		x:   x,
		y:   y,
		at:  at,
		byX: qx.Sub(at.Scale(at.Dot(qx))).Scale(1 / length),
		byY: qy.Sub(at.Scale(at.Dot(qy))).Scale(1 / length),
	}, true
}

// Extent implements Projection. At a share of 0 it is the size of the equirectangular, which is not centered on the
// origin unless that is what the projection is about. Between 0 and 1 it is the part of the plane that the projection
// uses.
func (m *Mixed) Extent() (halfWidth, halfHeight float64) {
	switch m.share {
	case 0:
		return math.Pi, math.Pi / 2
	case 1:
		return 2, 2
	default:
		return mixedHalfWidth, mixedHalfHeight
	}
}

// Flat returns the view of the flat map of the world that has the point at a longitude and latitude, in radians, in the
// middle of an image, or as near to there as the map can be moved, at a scale in pixels to a radian. A view that
// shows half of the way around the world or more, or most of the way from pole to pole, is equirectangular. One that
// shows less is drawn about its middle, a share of the way to Lambert's that grows as it shows less, until it is
// Lambert's. The equirectangular ends at the date line and the poles, and how far past them a view may reach grows
// with that share, so that the map never has to jump as it is zoomed.
func Flat(lon, lat, scale float64, width, height int) View {
	wide := float64(width) / scale
	high := float64(height) / scale
	share := flatShare(max(wide/flatWide, high/flatHigh))
	roomX := max(math.Pi-(1-share)*wide/2, 0)
	roomY := max(math.Pi/2-high/2, 0)
	if share > 0 {
		// Past a pole, the equirectangular's share of the map is the wrong way round, which folds the map once it
		// outweighs Lambert's. This keeps a view within a third of how far that is.
		roomY = math.Pi / 2
		if share < 1 {
			lean := share / (1 - share)
			roomY = min(roomY-high/2+lean*lean/3, roomY)
		}
	}
	if roomX < math.Pi {
		lon = min(max(lon, -roomX), roomX)
	} else {
		lon = math.Remainder(lon, 2*math.Pi)
	}
	return View{
		Projection: NewMixed(lon, min(max(lat, -roomY), roomY), share),
		Scale:      scale,
		Width:      width,
		Height:     height,
	}
}

// flatShare returns how far the flat map is from the equirectangular to Lambert's when a view of it shows the given
// share of flatWide or flatHigh, whichever is the more.
func flatShare(shown float64) float64 {
	along := min(max(math.Log(shown)/math.Log(flatTo), 0), 1)
	return along * along * (3 - 2*along)
}
