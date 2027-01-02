// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package timing

import (
	"strconv"
	"time"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
)

// leastPart is the fewest bytes a cell that a part of a map takes for the report to give it a line of its own.
const leastPart = 0.5

// keeping is what the cache takes for the things of one kind that it keeps.
type keeping struct {
	// key is the subject of the kind's rows, and name is what the table calls it.
	key    string
	name   string
	cut    spread
	wrote  spread
	read   spread
	cells  int
	memory int64
	disk   int64
	count  int
	// isCut is true for what is cut from the map of a region, which takes time of its own.
	isCut bool
}

// kept takes in what the cache took to keep one of the kind.
func (k *keeping) kept(one gen.Kept) {
	k.disk += one.Bytes
	k.wrote = append(k.wrote, one.Wrote)
	if k.isCut {
		k.cut = append(k.cut, one.Cut)
	}
}

// reading returns the atlas that reads from the cache, which it makes the first time.
func (t *timing) reading() *gen.Atlas {
	if t.reader == nil {
		t.reader = gen.NewAtlas(t.spec)
		t.reader.SetCache(t.cache)
	}
	return t.reader
}

// read times a call that is to read something of the node at path from the cache, and fails if the call generated
// the node's map instead.
func (t *timing) read(path spec.Path, call func(progress gen.Progress) error) (time.Duration, error) {
	generated := false
	start := time.Now()
	err := call(func(of spec.Path, stage string, _ float64) {
		if of == path && stage != "" {
			generated = true
		}
	})
	took := time.Since(start)
	if err == nil && generated {
		err = errs.New(i18n.Text("the map of %q was generated, where it was to be read from the cache", string(path)))
	}
	return took, err
}

// kept reads back what the first pass had the cache keep, on an atlas of its own, and writes what each kind of thing
// takes in memory and on disk, how long it takes to write and to read, and what the parts of a region's map take.
func (t *timing) kept(p *pass) error {
	t.log(i18n.Text("Reading from the cache..."))
	atlas := t.reading()
	world := &keeping{key: "world's map", name: i18n.Text("World's map")}
	continents := &keeping{key: "continent's map", name: i18n.Text("Continent's map")}
	regions := &keeping{key: "region's map", name: i18n.Text("Region's map")}
	node := func(kind *keeping, path spec.Path) error {
		var m *gen.Map
		took, err := t.read(path, func(progress gen.Progress) (err error) {
			m, err = atlas.Node(t.ctx, path, progress)
			return err
		})
		if err != nil {
			return err
		}
		kind.count++
		kind.cells += len(m.Mesh.Pos)
		kind.memory += atlas.Size(path)
		kind.read = append(kind.read, took)
		kind.kept(p.kept[path])
		return nil
	}
	if err := node(world, spec.WorldPath); err != nil {
		return err
	}
	for i := range p.continents {
		if err := node(continents, p.continents[i].path); err != nil {
			return err
		}
	}
	seasons := &keeping{key: "region's seasons", name: i18n.Text("Region's seasons")}
	for i, path := range p.stored {
		if err := node(regions, path); err != nil {
			return err
		}
		// The map of a region comes without its seasons, which are read when they are asked for.
		var got *gen.Seasons
		took, err := t.read(path, func(progress gen.Progress) (err error) {
			got, err = atlas.Seasons(t.ctx, path, progress)
			return err
		})
		if err != nil {
			return err
		}
		seasons.count++
		seasons.cells += len(got.Temperature[0])
		seasons.memory += got.Size()
		seasons.read = append(seasons.read, took)
		seasons.kept(p.seasons[i])
		atlas.Forget(path)
	}
	kinds := []*keeping{world, continents, regions, seasons}

	for at, meshLevel := range p.levels {
		kind := &keeping{
			key:   "coarse map of level " + strconv.Itoa(meshLevel),
			name:  i18n.Text("Coarse map of level %d", meshLevel),
			isCut: true,
		}
		for i, path := range p.taken {
			var m *gen.Map
			took, err := t.read(path, func(progress gen.Progress) (err error) {
				m, err = atlas.Coarse(t.ctx, path, meshLevel, progress)
				return err
			})
			if err != nil {
				return err
			}
			kind.count++
			kind.cells += len(m.Mesh.Pos)
			kind.memory += atlas.CoarseSize(path)
			kind.read = append(kind.read, took)
			kind.kept(p.coarse[i][at])
			atlas.DropCoarse(path)
		}
		kinds = append(kinds, kind)
	}
	overviews := &keeping{key: "overview", name: i18n.Text("Overview"), isCut: true}
	for i, path := range p.taken {
		var o *gen.Overview
		took, err := t.read(path, func(progress gen.Progress) (err error) {
			o, err = atlas.Overview(t.ctx, path, progress)
			return err
		})
		if err != nil {
			return err
		}
		overviews.count++
		overviews.memory += o.Size()
		overviews.read = append(overviews.read, took)
		overviews.kept(p.overviews[i])
	}
	kinds = append(kinds, overviews)

	r := &t.report
	r.line(i18n.Text("What the cache keeps, and what that takes, on average"))
	r.line("")
	shown := table{}
	shown.add(i18n.Text("Kept"), i18n.Text("Count"), i18n.Text("Cells"), i18n.Text("In memory"), i18n.Text("A cell"),
		i18n.Text("On disk"), i18n.Text("A cell"), i18n.Text("To cut"), i18n.Text("To write"), i18n.Text("Most"),
		i18n.Text("To read"), i18n.Text("Most"))
	for _, kind := range kinds {
		if kind.count == 0 {
			continue
		}
		count := int64(kind.count)
		r.figure(partCache, kind.key, "count", float64(count), unitCount)
		r.figure(partCache, kind.key, "memory", float64(kind.memory/count), unitBytes)
		r.figure(partCache, kind.key, "disk", float64(kind.disk/count), unitBytes)
		cells, memoryCell, diskCell, cut := "", "", "", ""
		if kind.cells != 0 {
			inMemory := float64(kind.memory) / float64(kind.cells)
			onDisk := float64(kind.disk) / float64(kind.cells)
			r.figure(partCache, kind.key, "cells", float64(kind.cells)/float64(count), unitCells)
			r.figure(partCache, kind.key, "memory a cell", inMemory, unitCellBytes)
			r.figure(partCache, kind.key, "disk a cell", onDisk, unitCellBytes)
			cells = cellCount(float64(kind.cells) / float64(count))
			memoryCell = formatted(inMemory, unitCellBytes)
			diskCell = formatted(onDisk, unitCellBytes)
		}
		if kind.isCut {
			r.time(partCache, kind.key, "cut: mean", kind.cut.mean())
			cut = seconds(kind.cut.mean())
		}
		r.time(partCache, kind.key, "write: mean", kind.wrote.mean())
		r.time(partCache, kind.key, "write: most", kind.wrote.most())
		r.time(partCache, kind.key, "read: mean", kind.read.mean())
		r.time(partCache, kind.key, "read: most", kind.read.most())
		shown.add(kind.name, strconv.Itoa(kind.count), cells, byteCount(kind.memory/count), memoryCell,
			byteCount(kind.disk/count), diskCell, cut, seconds(kind.wrote.mean()), seconds(kind.wrote.most()),
			seconds(kind.read.mean()), seconds(kind.read.most()))
	}
	shown.write(r.out)

	if p.partCells != 0 {
		r.line("")
		r.line(i18n.Text("The map of a region in memory, by its parts, over %d regions", len(p.regions)))
		r.line("")
		shown = table{}
		shown.add(i18n.Text("Part"), i18n.Text("Bytes a cell"))
		var all, rest float64
		for _, part := range p.parts {
			each := float64(part.Bytes) / float64(p.partCells)
			all += each
			if each < leastPart {
				rest += each
				continue
			}
			r.figure(partCache, "region's map: "+part.Name, "memory a cell", each, unitCellBytes)
			shown.add(part.Name, formatted(each, unitCellBytes))
		}
		r.figure(partCache, "region's map: the rest", "memory a cell", rest, unitCellBytes)
		shown.add(i18n.Text("the rest"), formatted(rest, unitCellBytes))
		shown.add(i18n.Text("all"), formatted(all, unitCellBytes))
		shown.write(r.out)
	}

	if len(p.meshes) != 0 {
		var refined, work spread
		largest := &p.meshes[0]
		for i := range p.meshes {
			one := &p.meshes[i]
			refined = append(refined, one.refined)
			work = append(work, one.work)
			if one.cells > largest.cells {
				largest = one
			}
		}
		r.time(partCache, "region's mesh", "refined again: mean", refined.mean())
		r.time(partCache, "region's mesh", "refined again: largest", largest.refined)
		r.time(partCache, "region's mesh", "refined again: work, mean", work.mean())
		r.time(partCache, "region's mesh", "refined again: work, largest", largest.work)
		r.line("")
		r.line(i18n.Text("The mesh of a region, over %d regions, the largest of %s cells", len(p.meshes),
			cellCount(float64(largest.cells))))
		r.line("")
		shown = table{}
		shown.add(i18n.Text("Made again from the continent's"), i18n.Text("Mean"), i18n.Text("Largest"))
		shown.add(i18n.Text("By the clock"), seconds(refined.mean()), seconds(largest.refined))
		shown.add(i18n.Text("Of work"), seconds(work.mean()), seconds(largest.work))
		shown.write(r.out)
	}
	r.line("")
	return nil
}
