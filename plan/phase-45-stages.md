# Phase 45: the other stages of generation in less time

Status: in progress

Goal: what is left of generation after phases 41 to 44 has been looked over, and what was worth doing is done.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The world's map takes 0.56 s, which is what is waited for first when a world is opened and after every change to
  its parameters. Precipitation, elevation and tectonics are seven tenths of it, and partition and temperature keep
  one core busy or little more.
- Of a continent's stages, regions took a quarter, 1.17 s for the four of "demo", on 1.3 cores. Since
  [phase 44](phase-44-routing.md) it is the largest part of them: 1.16 s of 2.5 s.
- Of a region's, settlements took 10 s of the 202 s, the climate 7 s and the names 3 s, and the refine stage took
  12 s beyond its mesh. Since [phase 43](phase-43-draining.md), which has the noise take half the time and shares
  the lineage of a mesh among the cores, and [phase 44](phase-44-routing.md), they take 4.7 s, 4.4 s and 0.7 s of
  80 s, and the refine stage 8.7 s with its mesh, which is 2.2 s of that.
- The going of a region's roads is worked out for every dry cell of its map, 22 s of work for the 189 on one core,
  though a search comes to half of them. [Phase 44](phase-44-routing.md) has what was tried.
- Nothing has yet measured what the collector costs generation, which allocates every layer of every map afresh.

## What to explore

- Each of those stages, as phases 43 and 44 explore theirs: where its time goes, what of it runs on one core and
  need not, and what it allocates.
- The share of generation that is the collector's, and what it is with the collector told to run less often while
  maps are generated.
- The lineage of a region's mesh is worked out six times, by refine, climate, hydrology, settlements twice and
  names, and a continent's as often: 2.4 ms each time on 16 cores and 16 ms of work on one, which is what
  counts with eight regions at once. Kept from one stage to the next it is 36 bytes a cell while a map is generated.
  The picture of a map's relief works it out as well.
- `parallel` starts a goroutine for every core at each call. Whether that costs anything where it is called for
  little work, or where several maps are generated at once after [phase 41](phase-41-together.md).

## Tasks

- [x] The time of each part of the stages above, and the collector's share.
- [x] What could be done about each, and what it would save.
- [ ] What is a clear win, done, with the maps of "demo" shown to be the same.
- [ ] `plan/design.md`, where what was done changes it.

## Done when

- `./build.sh -a` passes.
- The time of the world's map, of the continents and of the regions of "demo" is recorded here, before and after,
  along with what was looked at and left.

## What was found

On 2027-01-01, by a test that was not kept. It had each of the stages below say how long each of its parts took, by
the clock and by the processors, for the world's map five times over, the 4 continents and the 189 regions of
"demo", one map at a time, and held every map of every change below to the digest that `./genesis -timing` had given
it before the phase.

The stages of a region's map, all 189, as they were. The work is the time of the processors, which is what counts
once eight regions are generated at once.

| Part of the stage as it was                         | By the clock | Work   | Cores |
| --------------------------------------------------- | ------------ | ------ | ----- |
| refine: the mesh                                    | 2.18 s       | 14.5 s | 6.6   |
| refine: the lineage of the mesh                     | 0.45 s       | 4.06 s | 9.0   |
| refine: the continent's cells with a say            | 0.13 s       | 0.24 s | 1.8   |
| refine: whose each of the continent's cells is      | 0.14 s       | 0.15 s | 1.1   |
| refine: how strong the detail is, and the base      | 0.14 s       | 0.79 s | 5.8   |
| refine: the rings of the halo                       | 0.24 s       | 0.25 s | 1.0   |
| refine: two layers brought down                     | 1.92 s       | 21.2 s | 11.1  |
| refine: the detail added                            | 2.83 s       | 33.6 s | 11.9  |
| refine: the puddles raised                          | 0.59 s       | 0.60 s | 1.0   |
| refine                                              | 8.62 s       | 75.4 s | 8.7   |
| climate: the continent's layers at sea level        | 0.49 s       | 0.51 s | 1.0   |
| climate: the lineage of the mesh                    | 0.46 s       | 4.07 s | 8.9   |
| climate: the continent's cells with a say           | 0.13 s       | 0.24 s | 1.8   |
| climate: nine layers brought down                   | 2.81 s       | 29.8 s | 10.6  |
| climate: the layers fitted to the land              | 0.46 s       | 4.76 s | 10.4  |
| climate                                             | 4.35 s       | 39.4 s | 9.1   |
| settlements: the lineage of the mesh, twice         | 0.91 s       | 8.07 s | 8.8   |
| settlements: the continent's cell that each is by   | 0.11 s       | 0.96 s | 8.7   |
| settlements: what the land feeds                    | 0.64 s       | 4.91 s | 7.6   |
| settlements: the people about each continent's cell | 1.11 s       | 1.12 s | 1.0   |
| settlements: those evened out                       | 0.37 s       | 3.08 s | 8.2   |
| settlements: what each site is worth                | 0.76 s       | 8.05 s | 10.6  |
| settlements: the best site about each cell          | 0.34 s       | 0.35 s | 1.0   |
| settlements: the places chosen                      | 0.38 s       | 0.38 s | 1.0   |
| settlements                                         | 4.63 s       | 26.9 s | 5.8   |
| names: the lineage of the mesh                      | 0.46 s       | 4.07 s | 8.8   |
| names: the continent's cell that each is by         | 0.11 s       | 0.96 s | 8.8   |
| names: the names themselves                         | 0.10 s       | 0.10 s | 1.0   |
| names                                               | 0.67 s       | 5.13 s | 7.7   |

The regions stage of a continent's map, all 4, and the stages of the world's map, each the mean of five:

| Part of the regions stage as it was         | 4 continents |
| ------------------------------------------- | ------------ |
| The lineage of the mesh                     | 11 ms        |
| Which continent each cell of the land is of | 52 ms        |
| The places that the regions grow from       | 67 ms        |
| How far each cell counts for                | 21 ms        |
| The regions grown                           | 509 ms       |
| Their middles and how far they reach        | 27 ms        |
| The islands given to them                   | 42 ms        |
| Their cells and their extents               | 335 ms       |
| Their order                                 | 3 ms         |
| All                                         | 1,067 ms     |

| Part of a stage of the world's map as it was              | Time    |
| --------------------------------------------------------- | ------- |
| tectonics: how hard each cell is to grow over             | 3.6 ms  |
| tectonics: the plates grown                               | 45.7 ms |
| tectonics: how far each cell is from the edge of a plate  | 42.5 ms |
| tectonics: what each cell scores as crust                 | 8.3 ms  |
| tectonics: the level above which it is continental        | 14.1 ms |
| tectonics, with the rest                                  | 115 ms  |
| elevation: how far each cell is from the crust's margin   | 46.4 ms |
| elevation: how far from each kind of boundary             | 22.8 ms |
| elevation: the heights                                    | 16.1 ms |
| elevation: sea level, twice                               | 28.5 ms |
| elevation, with the rest                                  | 115 ms  |
| temperature: how far each cell is from the sea            | 46.0 ms |
| temperature: the temperatures                             | 2.8 ms  |
| temperature, with the rest                                | 50 ms   |
| precipitation: the rates of each season                   | 18.4 ms |
| precipitation: the moisture carried, 576 steps            | 120 ms  |
| precipitation: the rain copied and summed after each step | 19.4 ms |
| precipitation, with the rest                              | 160 ms  |
| partition: how far each cell is from a mainland           | 44.4 ms |
| partition: the middles and the extents                    | 13.3 ms |
| partition, with the rest                                  | 59 ms   |

- The lineage of a region's mesh was worked out seven times and not six: by refine, climate, hydrology, settlements
  twice, names, and by roads for the highways that it holds. Each time is 2.4 ms by the clock and 21.5 ms of work,
  most of it the memory that 36 bytes a cell take to get and to fill: 3.2 s of the 79 s that the regions took, and
  28 s of their 281 s of work, a tenth of it.
- Bringing a layer down was 51 s of that work, 18% of it. For each cell it gathered the continent's cells with a say
  in it, up to 21 of them, looking through those it had for each one: 78 ns a cell before any layer was touched, and
  4.6 ns for each layer. Two cells in three lie inside a triangle of the continent's and the rest on a side of one,
  and the cells of a triangle follow one another in a mesh, so the same few gatherings come again and again.
- Each region made several lists as long as its continent's map, which has as many cells as its own: the
  continent's temperatures at sea level and its ground, five layers of 10 MB that took 2.6 ms to fill on one core,
  whose each cell is and how far it is from the region, and the people about each cell, which were then evened out
  over the whole continent, three passes and 16 ms of work, though only the cells about the region have any.
- A loop that is shared among the cores kept 11 or 12 of the 16 busy. `parallel` gave each core an equal share, and
  the machine has 12 fast cores and 4 slow ones, so the fast ones waited for the slow. The mesh
  package's own loops kept 7 to 9 busy.
- The collector costs nothing that shows. It took 0.42 s of the regions' 281 s of work, 0.15%, in 162 cycles, for
  235 GB allocated: 1.24 GB for a region, which is 4.7 times what its finished map takes. Told to run less often,
  generation takes longer and holds more, since memory that has not been collected cannot be used again and fresh
  memory is slower to get:

| `GOGC` | 48 regions, one at a time | The pass, 8 at once | Most memory in the pass |
| ------ | ------------------------- | ------------------- | ----------------------- |
| 50     | 19.8 s                    |                     |                         |
| 100    | 19.4 s                    | 21.5 s              | 12.2 GB                 |
| 200    | 20.0 s                    | 22.4 s              | 17.9 GB                 |
| 400    | 20.1 s                    | 22.0 s              | 26.1 GB                 |
| 800    | 20.4 s                    |                     |                         |

- Of the world's map, four searches over the whole mesh for how far each cell is from something took 180 ms of its
  516 ms on one core, and the growing of the plates, which is the same kind of search, 46 ms more. Each put a cell
  in its queue once for every neighbor that was reached before it, three times on average, and took them from one
  heap. Sorting the cells by their values to find a level, three times, took 43 ms.
- The moisture was carried for one season after another, 144 steps each, and a step shared 164,000 cells among 16
  cores, which is too little for them: half of a step went to starting the goroutines and to waiting for them. The
  rain of each step was copied, and summed on one core.
- Of a continent's regions stage, growing the regions is half, on one core, and a third went to the extents of the
  regions that have islands, which move the middle of a cap 256 times over every cell of the region, one region
  after another.
- Where `parallel` is called for little work it costs nothing that shows. The least is the 4 or 6 things that
  partition and elevation share out, and the 576 steps above were the only place where what it takes to start 16
  goroutines was a large part of what they did.

## What could be done about each

| What could be done                                                | What it saves                                   |
| ----------------------------------------------------------------- | ----------------------------------------------- |
| The lineage worked out once for refine, the climate and the water | 2 of the 7: 0.9 s of 79 s, 8 s of 281 s of work |
| The settlements work it out once                                  | Another: 0.45 s, 4 s of work                    |
| The names ask for the lineage of a few cells alone                | Another: 0.57 s of the 0.67 s of the stage      |
| The roads hold their highways by the settlements' lineage         | Another: 0.4 s, for 36 bytes a cell held longer |
| The cells with a say kept for the cells that follow in a triangle | 37 ns a cell: 18 s of work, 1.6 s by the clock  |
| A derived layer worked out only at the cells with a say           | 0.49 s of the climate's 4.35 s                  |
| What refine keeps of the continent's cells, for those with a say  | 0.4 s of refine's 8.6 s                         |
| The people summed and evened out over the cells about the region  | 0.6 s of the settlements' 4.6 s, 3 s of work    |
| `parallel` hands out ranges in turn                               | A tenth of refine, climate and settlements      |
| The same in the mesh package                                      | A fifth of the mesh and of the lineage          |
| The searches of the world's stages from a queue in bands          | 150 ms of the world's 516 ms                    |
| The cells sorted by the digits of their values                    | 37 ms of it                                     |
| The seasons' moisture carried together, with no copy              | 60 to 80 ms of it                               |
| The regions grown from a queue in bands                           | A fifth of that: 100 ms of a continent's 2.4 s  |
| The extents of the regions worked out at once                     | 280 ms of it                                    |
| The collector told to run less often                              | Nothing: it loses time and takes memory         |
| The going worked out only where a road could run                  | 0.8 s of the roads' 21 s, 8 s of 65 s of work   |
| The lineage kept from one tier to the next                        | 0.4 s of 69 s, for memory held between tiers    |
| The people about each cell summed among the cores                 | 0.9 s, were the sums not in another order       |
| A search of the world run beside the noise that follows it        | 18 ms of the world's 232 ms                     |
| The largest site found as the sites about a city are marked down  | 40 ms of a continent's 1.9 s                    |

## Notes and deviations

None yet.
