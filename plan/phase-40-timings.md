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
- [ ] The figures below measured again with it, and what differs accounted for.
- [ ] `plan/design.md`: "Command line".

## Done when

- `./build.sh -a` passes.
- One command gives every figure under "What was measured" for "demo", to within the spread between runs.
- A test pins that the report has a row for each stage of each level and for each view, on a world small enough to
  generate in a second.

## What was measured

On 2027-01-01, before phase 39, by tests that were not kept. The world "demo" has 4 continents and 189 regions, at
mesh levels 7, 10 and 13.

### Generation

One map at a time, with no cache.

| Level      | Maps | Cells of each                 | Time of each                                       | All    |
| ---------- | ---- | ----------------------------- | -------------------------------------------------- | ------ |
| World      | 1    | 163,842                       | 0.56 s                                             | 0.56 s |
| Continents | 4    | 0.62 M to 1.97 M              | 0.44 s to 2.23 s                                   | 4.7 s  |
| Regions    | 189  | 0.16 M to 3.38 M, mean 1.28 M | mean 1.07 s, nine in ten under 1.83 s, most 2.99 s | 202 s  |

The stages, with how many cores each keeps busy, which is its processor time over its time by the clock:

| World stage   | Time   | Share | Cores |
| ------------- | ------ | ----- | ----- |
| precipitation | 156 ms | 28%   | 6.0   |
| elevation     | 123 ms | 22%   | 3.0   |
| tectonics     | 119 ms | 21%   | 2.2   |
| partition     | 62 ms  | 11%   | 1.0   |
| temperature   | 52 ms  | 9%    | 1.5   |
| the rest      | 47 ms  | 8%    |       |

| Continent stage, all 4 | Time     | Share | Cores |
| ---------------------- | -------- | ----- | ----- |
| highways               | 1,500 ms | 32%   | 1.5   |
| regions                | 1,170 ms | 25%   | 1.3   |
| refine                 | 929 ms   | 20%   | 2.6   |
| hydrology              | 746 ms   | 16%   | 1.0   |
| cities                 | 234 ms   | 5%    | 4.3   |
| climate, biomes, names | 165 ms   | 3%    |       |

| Region stage, all 189 | Time   | Share | Cores |
| --------------------- | ------ | ----- | ----- |
| hydrology             | 71.4 s | 35%   | 1.0   |
| roads                 | 63.3 s | 31%   | 1.4   |
| refine                | 45.2 s | 22%   | 2.6   |
| settlements           | 10.4 s | 5%    | 2.5   |
| climate               | 7.1 s  | 4%    | 5.3   |
| names                 | 3.4 s  | 2%    | 1.3   |
| biomes                | 1.3 s  | 1%    | 2.9   |

All 189 regions keep 1.7 of the 16 cores busy between them. Cutting the overview and both coarse maps from a region's
map takes 1 ms, and writing them 3 ms.

### The mesh of a region

Over the 189 regions, each way checked to give the same mesh:

| How the mesh is had                           | Bytes a cell on disk | Mean   | Largest, 3.4 M cells |
| --------------------------------------------- | -------------------- | ------ | -------------------- |
| Read as it is kept now                        | 98                   | 6.7 ms | 18 ms                |
| Read without what `finish` derives, then that | 64                   | 103 ms | 280 ms               |
| Refined again from the continent's            | 0                    | 176 ms | 535 ms               |

Refining takes 33 s of the 202 s that the regions take, on one core, and 99 ms of the 176 is `finish`.

### The cache and the sizes

| Read from the cache      | Mean   | Most   |
| ------------------------ | ------ | ------ |
| The world's map          | 10 ms  |        |
| A continent's map        | 51 ms  | 79 ms  |
| A region's map, of 10    | 49 ms  | 86 ms  |
| A coarse map of level 12 | 55 ms  | 111 ms |
| A coarse map of level 11 | 14 ms  | 29 ms  |
| An overview              | 0.4 ms | 1.3 ms |

A region's map takes about 216 bytes a cell, in memory and on disk alike:

| Part                                                 | Bytes a cell |
| ---------------------------------------------------- | ------------ |
| Mesh: positions                                      | 24           |
| Mesh: triangles, two to a cell                       | 24           |
| Mesh: neighbors, how many of them, and whether whole | 26           |
| Mesh: identities, the edge a cell came of, and areas | 24           |
| Temperature and precipitation of the four seasons    | 64           |
| Temperature and precipitation of the year            | 16           |
| Height and flow                                      | 16           |
| The way down, the lake and the biome                 | 9            |
| Rivers, roads, places and names, shared out          | about 13     |

A coarse map takes 29 bytes a cell on disk, where it has no mesh, and 133 in memory.

### Drawing

A picture of 2,200 by 1,400 pixels, two to a point, in the Biome style with the coastline, the rivers, the regions,
the roads and the cities, of a scene built as the app builds it. "First" is the first picture with maps that have
not been drawn before, given where the view brings such maps. "Again" is the best of seven after that. An overlay's
time is that of a picture with it alone, less that of the land alone, and the five come to more than the whole,
since a picture works out its lines while its land is drawn. All in milliseconds.

| View                   | Finer maps     | First | Again | Land | Coast | Rivers | Regions | Roads | Cities |
| ---------------------- | -------------- | ----- | ----- | ---- | ----- | ------ | ------- | ----- | ------ |
| World, flat            | none           | 180   | 126   | 50   | 30    | 19     | 20      | 16    | 9      |
| World, globe, 1,400 sq | none           | 100   | 84    | 33   | 14    | 15     | 8       | 10    | 3      |
| Continent c1           | none           |       | 122   | 49   | 30    | 27     | 17      | 19    | 8      |
| Vibosu, 12 km a point  | none           |       | 197   | 44   | 23    | 129    | 25      | 32    | 9      |
| 9.9 km                 | 57 of level 11 | 565   | 186   | 77   | 25    | 85     | 11      | 32    | 6      |
| 7 km                   | 38 of level 11 |       | 119   | 61   | 19    | 29     | 10      | 21    | 8      |
| 4.9 km                 | 25 of level 12 | 426   | 113   | 65   | 15    | 23     | 9       | 15    | 8      |
| 3.5 km                 | 16 of level 12 |       | 96    | 51   | 15    | 27     | 11      | 13    | 11     |
| 2.6 km                 | 11 of level 12 |       | 80    | 47   | 12    | 23     | 9       | 9     | 5      |
| 2.4 km                 | 10 regions     | 418   | 105   | 60   | 13    | 29     | 6       | 11    | 5      |
| 1.2 km                 | 6 regions      |       | 84    | 44   | 9     | 19     | 5       | 16    | 7      |
| 0.6 km                 | 3 regions      |       | 57    | 37   | 9     | 15     | 7       | 10    | 6      |
| 0.3 km                 | 2 regions      |       | 50    | 34   | 7     | 8      | 4       | 7     | 7      |

A new scene of maps that have been drawn before takes 10 to 20 ms more than "Again". The times of the overlays
differ by about 5 ms from one run to the next.

## Notes and deviations

- The form: Rich chose the run mode when he started the phase, and through the dialog the plain option names, a
  comparison built into the command (`-against`) and a directory that keeps what the drawing part draws from
  (`-keep`), each as recommended. `-pictures` was added when he said, as the phase began, that a picture may differ
  if he has compared the two and agrees.
