// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"runtime"
	"sync"

	"github.com/richardwilkes/genesis/model/enums/style"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/render"
	"github.com/richardwilkes/genesis/model/sphere"
)

const (
	// samples is how many points each way a pixel of an icon is worked out at.
	samples = 4
	// squircle is the power of the curve that bounds the app icon, which is near to that of the icons of GCS and
	// Maptics.
	squircle = 4.4
	// appGlobe and docGlobe are the radius of the globe on the app icon and on the document icon, and docGlobeY how far
	// below the middle of the document icon the middle of its globe is, all as parts of the size of the icon.
	appGlobe  = 0.38
	docGlobe  = 0.27
	docGlobeY = 0.03
	// ambient is how bright the side of the globe that faces away from the light is, and haze how much of the color of
	// the air the rim of the globe takes.
	ambient = 0.3
	haze    = 0.75
	// glow is how bright the air just off the rim of the globe is on the app icon, and glowReach how far off it has
	// fallen to about a third of that, as a part of the globe's radius.
	glow      = 0.85
	glowReach = 0.045
	// shadow is how dark the page just off the rim of the globe is on the document icon, and shadowReach how far off it
	// has fallen to about a third of that, as a part of the globe's radius.
	shadow      = 0.45
	shadowReach = 0.03
)

var (
	// light is the direction that the globe is lit from: x to the right, y up and z toward the viewer.
	light = sphere.Vec3{X: -0.48, Y: 0.56, Z: 0.68}.Normalize()
	// air is the color of the air around the globe.
	air = [3]float64{0.42, 0.68, 1}
)

// planet is a world drawn as a globe that is lit from the upper left.
type planet struct {
	// face is the half of the world that faces the viewer, and radius that of the globe in its pixels.
	face   *image.RGBA
	radius float64
}

// newPlanet returns a world as a globe of the given radius, in pixels, turned to face a point of it.
func newPlanet(world *gen.Map, facing sphere.Vec3, radius int) *planet {
	view := render.Globe(facing, math.Pi/2, 2*radius)
	return &planet{face: render.Raster(render.NewScene(world), style.Biome, &view), radius: float64(radius)}
}

// at returns the color of the globe at a point, given as how far it is to the right of and below the middle of the
// globe in pixels, and false for a point that is off the globe.
func (p *planet) at(x, y float64) (shade [3]float64, on bool) {
	px, py := int(math.Floor(x+p.radius)), int(math.Floor(y+p.radius))
	if !image.Pt(px, py).In(p.face.Rect) {
		return shade, false
	}
	c := p.face.RGBAAt(px, py)
	if c.A == 0 {
		return shade, false
	}
	u, v := x/p.radius, -y/p.radius
	w := math.Sqrt(max(1-u*u-v*v, 0))
	lit := max(u*light.X+v*light.Y+w*light.Z, 0)
	bright := ambient + (1-ambient)*lit
	// The air is seen through more of itself toward the rim.
	slant := 1 - w
	thick := haze * slant * slant * slant
	for i, one := range [3]uint8{c.R, c.G, c.B} {
		shade[i] = float64(one) / 255 * bright
		shade[i] += (air[i]*(0.35+0.65*lit) - shade[i]) * thick
	}
	return shade, true
}

// off returns how far off the rim of the globe a point is, as a part of the globe's radius, and how much of the light
// falls on the rim nearest to it, from none to all.
func (p *planet) off(x, y float64) (far, lit float64) {
	d := math.Hypot(x, y)
	if d == 0 {
		return -1, 1
	}
	return d/p.radius - 1, 0.5 + 0.5*(x*light.X-y*light.Y)/(d*math.Hypot(light.X, light.Y))
}

// appIcon returns the app icon of the given size, in pixels: a globe of the world, turned to face a point of it, on a
// black field with rounded sides.
func appIcon(world *gen.Map, facing sphere.Vec3, size int) *image.NRGBA {
	fine := size * samples
	globe := newPlanet(world, facing, int(appGlobe*float64(fine)+0.5))
	half := float64(fine) / 2
	return drawn(size, func(x, y float64) (shade [3]float64, alpha float64) {
		x -= half
		y -= half
		if math.Pow(math.Abs(x)/half, squircle)+math.Pow(math.Abs(y)/half, squircle) > 1 {
			return shade, 0
		}
		if on, ok := globe.at(x, y); ok {
			return on, 1
		}
		far, lit := globe.off(x, y)
		strength := glow * (0.3 + 0.7*lit) * math.Exp(-far/glowReach)
		for i := range shade {
			shade[i] = air[i] * strength
		}
		return shade, 1
	})
}

// docIcon returns the icon of a document: the globe of the app icon on a picture of a page, which must be square.
func docIcon(page image.Image, world *gen.Map, facing sphere.Vec3) *image.NRGBA {
	size := page.Bounds().Dx()
	paper := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.Draw(paper, paper.Rect, page, page.Bounds().Min, draw.Src)
	fine := size * samples
	globe := newPlanet(world, facing, int(docGlobe*float64(fine)+0.5))
	half := float64(fine) / 2
	return drawn(size, func(x, y float64) (shade [3]float64, alpha float64) {
		under := paper.NRGBAAt(int(x)/samples, int(y)/samples)
		x -= half
		y -= half + docGlobeY*float64(fine)
		if on, ok := globe.at(x, y); ok {
			return on, 1
		}
		// The globe casts a little shade on the page around it.
		far, _ := globe.off(x, y)
		dim := 1 - shadow*math.Exp(-far/shadowReach)
		for i, one := range [3]uint8{under.R, under.G, under.B} {
			shade[i] = float64(one) / 255 * dim
		}
		return shade, float64(under.A) / 255
	})
}

// drawn returns a square image of the given size, in pixels, each pixel of which is the mean of what at returns for
// the points of it that are worked out. at is given a point in those, of which a pixel has samples each way, and
// returns its color and how much of that there is, from none to all.
func drawn(size int, at func(x, y float64) (shade [3]float64, alpha float64)) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	rows := func(start, end int) {
		for py := start; py < end; py++ {
			for px := range size {
				var sum [3]float64
				var cover float64
				for sy := range samples {
					for sx := range samples {
						shade, alpha := at(float64(px*samples+sx)+0.5, float64(py*samples+sy)+0.5)
						for i := range sum {
							sum[i] += shade[i] * alpha
						}
						cover += alpha
					}
				}
				if cover == 0 {
					continue
				}
				img.SetNRGBA(px, py, color.NRGBA{
					R: channel(sum[0] / cover),
					G: channel(sum[1] / cover),
					B: channel(sum[2] / cover),
					A: channel(cover / (samples * samples)),
				})
			}
		}
	}
	workers := min(runtime.GOMAXPROCS(0), size)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() { rows(i*size/workers, (i+1)*size/workers) })
	}
	wg.Wait()
	return img
}

// channel returns a part of a color, from none to all, as a byte.
func channel(v float64) uint8 {
	return uint8(min(max(v, 0), 1)*255 + 0.5)
}

// shrunk returns an image a whole number of times smaller each way, each pixel the mean of those that it stands for.
func shrunk(img *image.NRGBA, times int) *image.NRGBA {
	size := img.Rect.Size().Div(times)
	small := image.NewNRGBA(image.Rectangle{Max: size})
	for py := range size.Y {
		for px := range size.X {
			var sum [3]float64
			var cover float64
			for sy := range times {
				for sx := range times {
					c := img.NRGBAAt(img.Rect.Min.X+px*times+sx, img.Rect.Min.Y+py*times+sy)
					alpha := float64(c.A) / 255
					sum[0] += float64(c.R) / 255 * alpha
					sum[1] += float64(c.G) / 255 * alpha
					sum[2] += float64(c.B) / 255 * alpha
					cover += alpha
				}
			}
			if cover != 0 {
				small.SetNRGBA(px, py, color.NRGBA{
					R: channel(sum[0] / cover),
					G: channel(sum[1] / cover),
					B: channel(sum[2] / cover),
					A: channel(cover / float64(times*times)),
				})
			}
		}
	}
	return small
}
