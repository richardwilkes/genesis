# Phase 40: timings of generation and of drawing from one command

Status: in progress

Goal: one command gives the times and the sizes that the performance phases go by, so that each of them can say what
it found and what it saved without first writing a test of its own.

Asked for by Rich on 2027-01-01, along with phases 41 to 49, which look for what can be done in less time, in less
memory or in less room on disk. This file holds what those phases share: the rules that they go by and the figures
that they start from.

## Why

- The times in this plan were measured by tests that were not kept, each written again by the session that needed it:
  phases 23 to 27, 30, 35, 38 and 39, and the figures below. Nine phases that each measure before and after need one
  measure that stays the same.
- `-render -stats` gives the time of each stage of one node's map. Nothing gives the time of a pass over every
  region, of a picture, of a map read from the cache, or the bytes that a cell takes.

## Rules for phases 40 to 49

- A phase explores first. It measures where the time or the bytes of its subject go, lists what could be done about
  it and what each would save, and records that in its file whether or not anything comes of it.
- What is a clear win is then done in the same phase: it saves a tenth or more of what the subject takes, by more
  than the spread between runs, and costs nothing else that can be measured.
- What trades one thing for another, such as room on disk for time to read, and what changes a map that is generated
  or a picture that is drawn, is put to Rich with the figures before it is done. A change to what is generated raises
  `gen.Version`.
- A picture may differ for the sake of what is saved, as Rich said on 2027-01-01. Where a change that alters one
  looks worth keeping, he is shown the pictures of before and after, which `-pictures` writes, beside the figures,
  and he decides.
- Otherwise the maps are the same to the last bit and so are the pictures, which each phase shows for "demo" by the
  digests that `-against` compares.
- What runs abreast gives the same result however the work is shared out, as `AGENTS.md` has it.
- The seasonal layers of a map stay: daily weather and street maps are to come and will read them.
- The figures are for "demo" on Rich's machine, an M4 Max with 16 cores and 128 GB, built as `build.sh` builds and
  without the race detector.

## Approach

- A run mode, `-timing`, beside `-render`: it takes a seed or a world's file and writes a report. It keeps nothing
  in the user's cache, and uses a directory of its own that it deletes for what it times of the cache.
- Generation: the world, each continent and each region, one at a time and with no cache, with the time of each
  stage by the clock and by the processor, which says how many cores a stage keeps busy. Then the pass that cuts the
  overview of every region, as the app makes it.
- The cache and the sizes: what a map of each level, a coarse map and an overview take in memory and on disk for
  each cell, and how long each takes to write and to read.
- Drawing: the ladder of views below, each built as the app builds its scene, with the first picture of maps that
  have not been drawn, the best of several after that, the land alone and each overlay alone.
- An option names the part to run and how many regions to take, so that a phase can time its own subject in
  seconds. The report is a table to read and, with an option, rows that two runs can be compared by.

## The form

Agreed with Rich on 2027-01-01. It is a run mode of the app, which times the build that is shipped, on any machine,
and needs nothing from the tests, and not benchmarks run through `build.sh`.

```
genesis -timing all|generation|cache|drawing[,...] [-seed text | file.genesis] [-regions n]
        [-rows file] [-against file] [-keep dir] [-pictures dir]
```

- `-timing` names the parts to run, and the report is tables on standard output. `-seed` is the one that `-render`
  has. The options are named plainly, as those of `-render` are.
- `-regions` takes that many regions, spread evenly over all that the world has, in place of every one.
- `-rows` writes the report to a file as well, a row to a figure with tabs between the part, the subject, the
  measure, the value and the unit. The rows have a digest of each map that was generated and of each picture that
  was drawn.
- `-against` names the rows of an earlier run. The report then gives each figure as it was, as it is and by how much
  it changed, and names each map and each picture whose digest is another.
- `-keep` names a directory for what the drawing part draws from: the maps of the world and of its continents, the
  overviews and the coarse maps of the regions, and the maps of the regions that the nearest views call for. Any
  build that holds a map in the same form reads them, so a later run draws within seconds, and the directory is to
  be deleted once a change alters what is generated. Without it a temporary directory is used and deleted.
  Generation is timed afresh either way.
- `-pictures` names a directory that the picture of each view is written to as a PNG file, which is what Rich is
  shown of a change that alters one.

## Tasks

- [x] The form of it, agreed with Rich.
- [x] Generation: the stages of each level, the regions one at a time and the pass over all of them.
- [x] The cache and the sizes.
- [x] Drawing: the ladder of views.
- [x] The figures below measured again with it, and what differs accounted for.
- [ ] `plan/design.md`: "Command line".

## Done when

- `./build.sh -a` passes.
- One command gives every figure under "What was measured" for "demo", to within the spread between runs.
- A test pins that the report has a row for each stage of each level and for each view, on a world small enough to
  generate in a second.

## What was measured

On 2027-01-01, with `./genesis -timing all -seed demo -rows`, twice over. The figures are those of the first run,
and "The spread between runs" says how far the second was from them. The world "demo" has 4 continents and 189
regions, at mesh levels 7, 10 and 13. A run takes 5 minutes 40 seconds and 14.4 GB of memory at the most, and one
that only draws, from a directory that `-keep` has filled, takes 55 seconds.

### Generation

One map at a time, with no cache. The world's is the quickest of three.

| Level      | Maps | Fewest cells | Mean    | Most   | Least time | Mean   | Nine in ten | Most   | All    |
| ---------- | ---- | ------------ | ------- | ------ | ---------- | ------ | ----------- | ------ | ------ |
| World      | 1    |              | 163,842 |        |            | 547 ms |             |        | 547 ms |
| Continents | 4    | 615,528      | 1.26 M  | 1.97 M | 439 ms     | 1.19 s | 2.25 s      | 2.25 s | 4.77 s |
| Regions    | 189  | 161,821      | 1.28 M  | 3.38 M | 119 ms     | 1.06 s | 1.83 s      | 2.98 s | 200 s  |

The stages, with how many cores each keeps busy, which is its processor time over its time by the clock. "The rest"
is what passes outside any stage, which for the world is the making of its mesh.

| World stage   | Time    | Share | Cores |
| ------------- | ------- | ----- | ----- |
| precipitation | 152 ms  | 28%   | 6.1   |
| elevation     | 120 ms  | 22%   | 3.1   |
| tectonics     | 118 ms  | 21%   | 2.3   |
| partition     | 60 ms   | 11%   | 1.0   |
| temperature   | 50 ms   | 9%    | 1.6   |
| winds         | 15 ms   | 3%    | 4.1   |
| hydrology     | 10 ms   | 2%    | 1.0   |
| names         | 0.58 ms | 0%    | 1.0   |
| biomes        | 0.34 ms | 0%    | 4.4   |
| the rest      | 21 ms   | 4%    |       |
| all           | 547 ms  | 100%  | 3.3   |

| Continent stage, all 4 | Time    | Share | Cores |
| ---------------------- | ------- | ----- | ----- |
| highways               | 1.49 s  | 31%   | 1.5   |
| regions                | 1.17 s  | 24%   | 1.3   |
| refine                 | 961 ms  | 20%   | 2.6   |
| hydrology              | 749 ms  | 16%   | 1.0   |
| cities                 | 242 ms  | 5%    | 4.2   |
| climate                | 142 ms  | 3%    | 5.7   |
| biomes                 | 18 ms   | 0%    | 3.5   |
| names                  | 6.0 ms  | 0%    | 1.0   |
| all                    | 4.77 s  | 100%  | 1.9   |

| Region stage, all 189 | Time   | Share | Cores |
| --------------------- | ------ | ----- | ----- |
| hydrology             | 70.9 s | 35%   | 1.0   |
| roads                 | 62.6 s | 31%   | 1.4   |
| refine                | 44.5 s | 22%   | 2.6   |
| settlements           | 10.2 s | 5%    | 2.6   |
| climate               | 7.08 s | 4%    | 5.4   |
| names                 | 3.32 s | 2%    | 1.3   |
| biomes                | 1.30 s | 1%    | 2.8   |
| all                   | 200 s  | 100%  | 1.7   |

All 189 regions keep 1.7 of the 16 cores busy between them. The overview and both coarse maps of a region take
0.64 ms to cut from its map and 2.9 ms to write, on average, so the pass that the app makes over the regions of a
world takes the 200 s and 0.7 s more.

### The cache and the sizes

What the cache keeps, on average. The maps of regions are ten, spread evenly over the 189. Each was read on an atlas
of its own from files that had just been written, which the system still held in memory.

| Kept                   | Count | Cells   | In memory | A cell | On disk  | A cell | To cut  | To write | Most   | To read | Most   |
| ---------------------- | ----- | ------- | --------- | ------ | -------- | ------ | ------- | -------- | ------ | ------- | ------ |
| World's map            | 1     | 163,842 | 51.1 MB   | 327.3  | 51.1 MB  | 327.1  |         | 10 ms    | 10 ms  | 8.1 ms  | 8.1 ms |
| Continent's map        | 4     | 1.26 M  | 258.9 MB  | 215.4  | 258.8 MB | 215.3  |         | 48 ms    | 77 ms  | 40 ms   | 63 ms  |
| Region's map           | 10    | 1.47 M  | 285.0 MB  | 203.5  | 285.0 MB | 203.4  |         | 52 ms    | 117 ms | 44 ms   | 96 ms  |
| Coarse map of level 11 | 189   | 80,561  | 10.2 MB   | 132.7  | 2.2 MB   | 29.1   | 0.00 ms | 0.59 ms  | 1.5 ms | 13 ms   | 30 ms  |
| Coarse map of level 12 | 189   | 320,596 | 40.4 MB   | 132.3  | 8.9 MB   | 29.0   | 0.00 ms | 1.6 ms   | 4.3 ms | 42 ms   | 111 ms |
| Overview               | 189   |         | 137.7 KB  |        | 127.3 KB |        | 0.64 ms | 0.65 ms  | 3.6 ms | 0.36 ms | 1.3 ms |

The map of a region as it is generated takes 208 bytes a cell, over all 189. One that is read from the cache takes
203.5, since the slices of a mesh that is refined have room to spare that those of one that is read do not.

| Part                | Bytes a cell |
| ------------------- | ------------ |
| Mesh.IDs            | 9.0          |
| Mesh.Pos            | 26.8         |
| Mesh.Edge           | 9.0          |
| Mesh.Tris           | 23.9         |
| Mesh.Area           | 8.0          |
| Mesh.neighbors      | 24.0         |
| Mesh.degree         | 1.0          |
| Mesh.complete       | 1.0          |
| Elevation           | 8.0          |
| Temperature         | 32.0         |
| MeanTemperature     | 8.0          |
| Precipitation       | 32.0         |
| AnnualPrecipitation | 8.0          |
| Downhill            | 4.0          |
| Flow                | 8.0          |
| Lake                | 4.0          |
| Biome               | 1.0          |
| the rest            | 0.3          |
| all                 | 208.0        |

The mesh of a region by itself, over the 189, of which the largest has 3.38 M cells:

| How the mesh is had                | Bytes a cell on disk | Mean   | Largest |
| ---------------------------------- | -------------------- | ------ | ------- |
| Read as it is kept                 | 98.0                 | 7.0 ms | 18 ms   |
| Refined again from the continent's | 0                    | 176 ms | 529 ms  |

Refining the meshes takes 33 s of the 200 s that the regions take.

### Drawing

A picture of 2,200 by 1,400 pixels, two to a point, in the Biome style with the coastline, the rivers, the regions,
the roads and the cities, of a scene made as the app makes it. "First" is the first picture of the scene, which
works out what is kept with each of the "New maps" that no picture had been drawn from. "Again" is the best of seven
after that. An overlay's time is that of a picture with it alone, less that of the land alone, and the five come to
more than the whole, since a picture works out its lines while its land is drawn. All in milliseconds.

| View                  | Finer maps     | New maps | First | Again | Land | Coast | Rivers | Regions | Roads | Cities |
| --------------------- | -------------- | -------- | ----- | ----- | ---- | ----- | ------ | ------- | ----- | ------ |
| World, flat           | none           | 5        | 170   | 120   | 50   | 29    | 21     | 19      | 16    | 8      |
| World, globe          | none           | 0        | 91    | 83    | 34   | 13    | 15     | 8       | 8     | 1      |
| Continent c1          | none           | 0        | 143   | 127   | 48   | 31    | 31     | 17      | 23    | 13     |
| Vibosu, 12 km a point | none           | 0        | 219   | 196   | 45   | 21    | 129    | 14      | 30    | 6      |
| 9.9 km                | 57 of level 11 | 57       | 575   | 178   | 74   | 25    | 82     | 11      | 26    | 7      |
| 7 km                  | 38 of level 11 | 0        | 135   | 116   | 58   | 19    | 27     | 11      | 22    | 9      |
| 4.9 km                | 25 of level 12 | 25       | 428   | 110   | 64   | 15    | 23     | 5       | 13    | 5      |
| 3.5 km                | 16 of level 12 | 0        | 115   | 90    | 50   | 14    | 26     | 8       | 14    | 6      |
| 2.6 km                | 11 of level 12 | 0        | 94    | 77    | 46   | 10    | 20     | 7       | 11    | 6      |
| 2.4 km                | 10 regions     | 10       | 445   | 108   | 62   | 16    | 28     | 10      | 15    | 9      |
| 1.2 km                | 6 regions      | 0        | 103   | 81    | 47   | 9     | 17     | 7       | 15    | 6      |
| 0.6 km                | 3 regions      | 0        | 74    | 61    | 39   | 9     | 15     | 8       | 11    | 5      |
| 0.3 km                | 2 regions      | 0        | 65    | 49    | 37   | 12    | 10     | 5       | 6     | 5      |

The first picture of a scene whose maps have all been drawn from takes 8 to 25 ms more than "Again".

### The spread between runs

The second run had each of the 194 maps and of the 13 pictures, with its overlays and without them, the same to the
last bit. So did the pictures of a third run that only drew, from the directory that the first had kept.

- Generation: each level within 2.5%, and each stage that takes 10 ms or more within 4.5%.
- The cache: a map within 10% to write and to read. What takes under a millisecond differs by more, and the longest
  of anything by more again: 3.6 ms and then 8.7 ms for the overview that took the longest to write.
- Drawing: "Again" within 7 ms and the land within 6 ms, or 11 ms and 6 ms in the third run. An overlay within
  6.5 ms, and 1.5 ms at the median. "First" within 31 ms, and 5 ms at the median.

### What differs from the tests that were not kept

The figures that this phase started with were measured on 2027-01-01, before phase 39, by tests that were not kept.
The command gives the same to within the spread, but for these:

- The times of generation, of the stages, of the mesh and of the ladder of views are the same to within the spread,
  and each view of the ladder brings the same finer maps: 202 s then for the regions against 200 s, 0.56 s for the
  world against 0.55 s, 4.7 s for the continents against 4.8 s.
- A region's map takes 203 bytes a cell and not "about 216". The 13 that were put down to its rivers, roads, places
  and names were what was left of the 216 that `ChildSizes` goes by, which errs on the side of too many. They take
  0.3 bytes a cell.
- Maps read from the cache: 40 ms for a continent's against 51, 44 ms for a region's against 49 and 42 ms for a
  coarse map of level 12 against 55. The longest were 63, 96 and 111 ms against 79, 86 and 111. The ten regions are
  other ones, spread over the world and not those about Vibosu, and the coarse maps are all 189. What the tests
  took their means over was not recorded.
- The mesh read without what `finish` derives, and the share of `finish` in refining, are not measured. They time a
  form of file that the program does not have, and are left to phases 42 and 46, which explore it.
- The world's map is generated three times and each continent's once, where the tests had three and two.
- The first picture is given for every view, with how many of its maps are new, where the tests gave it only for
  the views that bring new maps. The continent is framed by its extent on the flat map, with 8% to spare.

## Notes and deviations

- The form: Rich chose the run mode when he started the phase, and through the dialog the plain option names, a
  comparison built into the command (`-against`) and a directory that keeps what the drawing part draws from
  (`-keep`), each as recommended. `-pictures` was added when he said, as the phase began, that a picture may differ
  if he has compared the two and agrees.
- A stage is timed from the progress that an atlas reports, and not by a wrapped copy of the pipelines as the tests
  did, so nothing of generation is changed for it. What passes between two tiers of a map goes to the stage before,
  which is microseconds.
- The regions are passed over once. Each is generated on an atlas with no cache, and `Atlas.KeepCuts` then writes
  what the app's pass leaves of it, so that pass is the sum of the two and is not run by itself. Once the app
  generates several regions at a time, which is phase 41, the command needs a pass of its own to time that.
- `model/gen` gained what the command needs and nothing else uses: `Map.Digest`, `Map.Parts`, `Map.Refined`,
  `Overview.Size`, `Atlas.Keep`, `Atlas.KeepCuts` and `OpenSharedCache`, and `Cache.Wait` became exported. What a
  cache takes to write cannot be timed from outside the package, since an atlas writes a tier while the next one
  runs.
- A digest cannot go by the bytes that a cache keeps. A slice of structs is kept as the bytes that hold it, padding
  and all, and the padding of `Inflow` differed from one run to the next, though the maps did not. `Map.Digest`
  writes such a slice a field at a time.
- The directory of `-keep` is a cache whose tag is a digest of the form of `Map` and of `Overview`, of the marks
  that start a cache's files and of `gen.Version`. A build that holds a map in another form therefore does not read
  it. One that generates other maps in the same form does, which is why the directory is to be deleted then.
- `-seed` is registered once for both run modes by `runmode.SeedFlag`, and `PlainMessage` moved from `model/render`
  to `runmode` for both to use. A test now gives every run mode the one flag set, as `main` does.
- The report has no time for making a scene. `NewSceneOver` does its work when the first picture is drawn, so the
  time was always 0, and "First" has it.
- Two figures of the tests are not given, as "What differs" says: the mesh read without what `finish` derives, and
  the share of `finish` in refining.
