# Phase 45: the other stages of generation in less time

Status: done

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
- [x] What is a clear win, done, with the maps of "demo" shown to be the same.
- [x] `plan/design.md`, where what was done changes it.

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

## What was done

- `parallel`, in `gen` and in `sphere`, splits its indexes into eight ranges for each core, and a goroutine takes
  the next that is left once it is done with one. A loop that is shared out now keeps 13 to 15 cores busy.
- `StageCtx` has the lineage of the map's mesh and the descent from the parent's map for the stages of a tier, each
  worked out when it is first asked for. Refine, the climate and the water share them, and the settlements work
  the lineage out once where they did twice. The water lets them go before its flood, and the roads and the
  highways before their searches, so that the flood and the searches hold nothing that they did not before. The
  lineage of a region's mesh is now worked out three times, by refine, by the settlements and by the roads for the
  highways that they hold, and that of a continent's three times where it was five.
- `sphere.Mesh.LineageOf` gives the lineage of one vertex by itself, from the vertices that it lies between. The
  names stage asks it for the few lakes and rivers that the region's map has of its own, in place of working out
  which cell of the continent's every cell is by.
- `descent` keeps what it reads by the involved cells alone, those carried over first, so that a corner of a cell
  is its own place among them: where each is, what is beside it, and for each layer its value and its slope there.
  `bring` keeps the cells with a say for the last four sets of corners that it came to, and takes a layer as a
  function, which it asks only about the involved cells and the ones beside them. The climate's derived layers
  are such functions and are no longer made.
- `refine` takes whose each of the parent's cells is from the parent's map, which has it as a layer, and keeps how
  strong the detail is, the lowered heights and how much of the detail is kept for the involved cells alone.
- `settlements` sums the people about each cell that was carried over, and `smoothCarried` evens them out over
  those cells and the two rings around them. A pass brings nothing further than a ring, so that is what the
  whole continent smoothed gives at those cells, to the last bit.
- `distanceFrom` and `growPlates` take their cells from a `bandQueue`, and put a cell in it only with a distance no
  greater than the least that it is waiting with. `spread` takes its cells from one too. Each gives up its cells in
  the order that the heap did.
- `highestFirst` sorts the cells for `levelAbove` by the digits of their values, 16 bits at a time.
- `precipitation` carries the moisture of all four seasons in each step, swaps the rain of a step with that of the
  step before in place of copying it, and sums what is measured as it falls.
- The extents of a continent's regions, and of the world's continents, are worked out among the cores.

The parts again, by the same timers, for the 189 regions one at a time:

| Part of a region's stage                       | Was    | Is     | Work, was | Is     |
| ---------------------------------------------- | ------ | ------ | --------- | ------ |
| refine: the mesh                               | 2.18 s | 1.67 s | 14.5 s    | 15.2 s |
| refine: the lineage of the mesh                | 0.45 s | 0.36 s | 4.06 s    | 4.09 s |
| refine: the continent's cells with a say       | 0.13 s | 0.12 s |           |        |
| refine: whose each is, the strength, the halo  | 0.51 s | 0.10 s |           |        |
| refine: two layers brought down                | 1.92 s | 0.85 s | 21.2 s    | 11.9 s |
| refine: the detail added                       | 2.83 s | 2.29 s | 33.6 s    | 33.9 s |
| refine: the puddles raised                     | 0.59 s | 0.59 s |           |        |
| refine                                         | 8.62 s | 5.97 s | 75.4 s    | 66.7 s |
| climate: the continent's layers at sea level   | 0.49 s |        |           |        |
| climate: the lineage and the cells with a say  | 0.59 s |        |           |        |
| climate: nine layers brought down              | 2.81 s | 1.39 s | 29.8 s    | 18.8 s |
| climate: the layers fitted to the land         | 0.46 s | 0.35 s |           |        |
| climate                                        | 4.35 s | 1.75 s | 39.4 s    | 23.5 s |
| settlements: the lineage of the mesh           | 0.91 s | 0.38 s |           |        |
| settlements: the continent's cell each is by   | 0.11 s | 0.09 s |           |        |
| settlements: what the land feeds               | 0.64 s | 0.40 s |           |        |
| settlements: the people about each cell        | 1.11 s | 0.91 s |           |        |
| settlements: those evened out                  | 0.37 s | 0.13 s |           |        |
| settlements: what each site is worth           | 0.76 s | 0.57 s |           |        |
| settlements: the best sites, the places chosen | 0.71 s | 0.70 s |           |        |
| settlements                                    | 4.63 s | 3.17 s | 26.9 s    | 20.7 s |
| names                                          | 0.67 s | 0.09 s | 5.13 s    | 0.09 s |

Bringing layers down takes 41 ns a cell before a layer is touched where it took 78 ns, and 4.1 ns for each layer
where it took 4.6 ns. The detail and the mesh are the work that they were and are done sooner, by cores that no
longer wait. The regions' maps took 281 s of work in all by these timers and take 254 s.

| Part of a continent's regions stage or of the world's map | Was      | Is      |
| --------------------------------------------------------- | -------- | ------- |
| regions: the regions grown                                | 509 ms   | 398 ms  |
| regions: their cells and their extents                    | 335 ms   | 55 ms   |
| regions: how far each cell counts for                     | 21 ms    | 17 ms   |
| regions: the rest                                         | 202 ms   | 200 ms  |
| regions, 4 continents                                     | 1,067 ms | 670 ms  |
| tectonics: the plates grown                               | 45.7 ms  | 15.9 ms |
| tectonics: how far each cell is from the edge of a plate  | 42.5 ms  | 16.8 ms |
| tectonics: the level above which it is continental        | 14.1 ms  | 1.7 ms  |
| tectonics                                                 | 115 ms   | 45 ms   |
| elevation: how far each cell is from the crust's margin   | 46.4 ms  | 18.9 ms |
| elevation: how far from each kind of boundary             | 22.8 ms  | 9.7 ms  |
| elevation: the heights                                    | 16.1 ms  | 12.6 ms |
| elevation: sea level, twice                               | 28.5 ms  | 3.4 ms  |
| elevation                                                 | 115 ms   | 46 ms   |
| temperature: how far each cell is from the sea            | 46.0 ms  | 18.1 ms |
| temperature                                               | 50 ms    | 21 ms   |
| precipitation: the rates of each season                   | 18.4 ms  | 8.3 ms  |
| precipitation: the moisture carried, with the rain summed | 140 ms   | 70 ms   |
| precipitation                                             | 160 ms   | 80 ms   |
| partition: how far each cell is from a mainland           | 44.4 ms  | 14.9 ms |
| partition: the middles and the extents                    | 13.3 ms  | 6.3 ms  |
| partition                                                 | 59 ms    | 23 ms   |

The figures of [phase 40](phase-40-timings.md), with `./genesis -timing generation -seed demo` by the build before
and the build after, the second run against the rows of the first. All 194 maps were the same to the last bit.

| Figure                         | Was    | Is     | Cores, was | Is   |
| ------------------------------ | ------ | ------ | ---------- | ---- |
| The world's map                | 516 ms | 233 ms | 3.3        | 6.6  |
| The 4 continents               | 2.42 s | 1.91 s | 3.0        | 3.7  |
| The 189 regions, one at a time | 79.3 s | 70.1 s | 3.5        | 3.5  |
| A region, mean                 | 420 ms | 371 ms |            |      |
| A region, at the most          | 1.31 s | 1.20 s |            |      |
| World: precipitation           | 152 ms | 78 ms  | 6.2        | 12.5 |
| World: elevation               | 115 ms | 45 ms  | 2.6        | 5.0  |
| World: tectonics               | 113 ms | 41 ms  | 2.1        | 4.1  |
| World: partition               | 60 ms  | 23 ms  | 1.0        | 1.5  |
| World: temperature             | 48 ms  | 22 ms  | 1.5        | 2.1  |
| World: winds                   | 16 ms  | 14 ms  | 4.2        | 4.9  |
| Continents: regions            | 1.09 s | 694 ms | 1.3        | 2.0  |
| Continents: hydrology          | 485 ms | 486 ms | 1.4        | 1.3  |
| Continents: highways           | 357 ms | 362 ms | 4.2        | 4.7  |
| Continents: refine             | 199 ms | 152 ms | 8.6        | 10.1 |
| Continents: cities             | 175 ms | 158 ms | 5.7        | 7.3  |
| Continents: climate            | 87 ms  | 41 ms  | 10.4       | 13.7 |
| Regions: hydrology             | 36.9 s | 35.9 s | 1.7        | 1.7  |
| Regions: roads                 | 22.6 s | 22.0 s | 3.0        | 3.2  |
| Regions: refine                | 8.74 s | 5.97 s | 8.6        | 11.2 |
| Regions: settlements           | 4.69 s | 3.22 s | 5.7        | 6.4  |
| Regions: climate               | 4.40 s | 1.76 s | 8.8        | 13.4 |
| Regions: biomes                | 1.26 s | 1.18 s | 2.8        | 3.1  |
| Regions: names                 | 674 ms | 98 ms  | 7.4        | 1.0  |

The four stages of a region that the phase is about took 18.5 s and take 11.0 s. The hydrology and the roads,
which are five sixths of what the regions now take, are those of phases 43 and 44.

The work, as against the time by the clock: the same command with `-regions 48` and `GOMAXPROCS=1`, by both builds.
All 53 maps were the same.

| On one core, 48 regions | Was    | Is     |
| ----------------------- | ------ | ------ |
| The world's map         | 1.46 s | 1.15 s |
| The 4 continents        | 6.08 s | 5.65 s |
| The 48 regions          | 62.1 s | 54.1 s |
| Regions: refine         | 16.7 s | 14.5 s |
| Regions: hydrology      | 14.8 s | 14.6 s |
| Regions: roads          | 14.6 s | 14.9 s |
| Regions: climate        | 8.36 s | 4.97 s |
| Regions: settlements    | 5.85 s | 4.42 s |
| Regions: names          | 1.07 s | 22 ms  |
| Continents: regions     | 1.36 s | 1.29 s |
| Continents: refine      | 1.33 s | 1.19 s |
| Continents: climate     | 659 ms | 421 ms |
| World: precipitation    | 777 ms | 646 ms |
| World: elevation        | 268 ms | 203 ms |
| World: tectonics        | 212 ms | 150 ms |
| World: partition        | 60 ms  | 31 ms  |
| World: temperature      | 66 ms  | 41 ms  |

So an eighth of the work of a region's map is gone, and a fifth of the world's. The rest of what the clock shows
for the world's map and the continents' is their loops shared among more of the cores.

The pass that cuts the overview of every region, with `./genesis -timing pass -seed demo -together 8,1`, by both
builds:

| At once | Was    | Is     | Most memory, was | Is       | Most in values, was | Is       |
| ------- | ------ | ------ | ---------------- | -------- | ------------------- | -------- |
| 8       | 21.1 s | 18.6 s | 12.41 GB         | 12.36 GB | 12.09 GB            | 12.30 GB |
| 1       | 80.3 s | 71.1 s | 3.89 GB          | 3.85 GB  | 3.60 GB             | 3.74 GB  |

With 16 at once the pass takes 19.1 s and 20.68 GB, where [phase 44](phase-44-routing.md) has 21.9 s and 20.03 GB.
The most that the program holds is within what two runs of one build differ by. The most in its values is 0.1 to
0.2 GB more, which with one map at a time is what had yet to be collected and not what was in use: with the
collector told to run ten times as often, `GOGC=10`, which leaves little uncollected, the same passes give

| At once, `GOGC=10` | Was, two runs    | Is      | Most in values, was | Is      |
| ------------------ | ---------------- | ------- | ------------------- | ------- |
| 8                  | 7.46 GB, 7.34 GB | 7.67 GB | 7.02 GB, 7.00 GB    | 7.32 GB |
| 1                  | 2.43 GB, 2.38 GB | 2.38 GB | 2.27 GB, 2.19 GB    | 2.15 GB |

One map at a time holds no more than it did. Eight at once held 0.3 GB more at the worst moment of that run, 4%,
and nothing holds more for a map than it did. What is likely is that more of the eight are in their flood or
their searches at one time, since the stages that were made shorter are the ones that take the least memory.

## What was looked at and left

- The collector: see "What was found". Nothing is to be had from it, and `GOGC` is left alone.
- The going of a region's roads worked out only where a road could run. Told by the continent's cells that lie
  within the room of a road or along a highway, with room to spare for what is not known until the searches run,
  64% of the dry cells of 24 regions are where one could. That is 0.8 s of the 21 s that the roads take by the
  clock, 4% of the stage, and 8 s of its 65 s of work. A cell that was left out and that a search then read would
  give other roads, with nothing to say so.
- The lineage kept from the terrain's tier to the tier of the places, which would leave one working out where
  there are two. The tiers of a map are made by goroutines of their own, each of which may be stopped, so something
  would have to let the lineage go whenever the tier after it is not made.
- The roads holding their highways by the lineage that the settlements worked out, which was done and taken out
  again. It has the lineage held while the going of every cell is worked out: the roads took 21.3 s and 21.5 s
  with it in two runs where they take 22.0 s, and the pass with one region at a time held 4.12 GB and 4.04 GB
  against 3.85 GB, with 3.79 GB and 3.85 GB in its values against 3.74 GB. Likewise a continent's regions work the
  lineage out again, 11 ms for the four, in place of its being kept through the flood.
- The people about each of the continent's cells, summed on one core: 0.9 s of the settlements' 3.2 s. A sum goes
  by the order of what is added, which for a cell of the continent's is the order of the region's cells about it,
  so sharing them out would give other sums. The best site about each cell and the choosing of the places, 0.3 s
  and 0.4 s on one core, are likewise what is left of the stage.
- The puddles that refine raises, 0.59 s on one core, and the wetlands of the biomes stage, 0.6 s of its 1.2 s:
  both follow the cells of a stretch of water or of wet ground from one to the next.
- The detail that refine adds, 2.3 s by the clock and 34 s of work, is the noise at each cell, three octaves of it
  and the same again where two siblings meet. [Phase 43](phase-43-draining.md) made the noise take half the time.
- Growing the regions of a continent, 400 ms of the 690 ms that the stage now takes. Half of what is left is
  the queue and the rest is the memory of the cells beside each one, as for a road before
  [phase 44](phase-44-routing.md) kept what a search reads of a cell in one record: an eighth, if the same held.
- The two searches of the world's stages that could run while the cores work out the noise beside them, 18 ms of
  232 ms, and the largest site of a continent found in the pass that marks down the sites about a city, 40 ms of
  1.9 s.
- A continent's cities, 150 ms, and its hydrology and highways, which phases 43 and 44 looked at.

## Notes and deviations

- The lineage of a region's mesh was worked out seven times, where "What to explore" has six: the roads stage
  worked it out as well, for the highways that it holds.
- `parallel` was changed in `sphere` as in `gen`, though the mesh was [phase 42](phase-42-refining.md)'s: what
  holds the one up held up the other.
- Whose each of the parent's cells is was a list of the cells of each sibling, which `refine` wrote out over the
  parent's cells. The parent's map has it as a layer, `Continent` or `Region`, so `refine` reads that, and the
  `sibling` type is gone.
- The bands of a queue are 16 to the distance between two cells for a distance and for the plates, and 64 to the
  distance between two regions' places for the regions, by trial: with 4 the regions were grown in 6% less time,
  and with 64 in a fifth less.
- A search that puts a cell in its queue only with the least distance that it waits with gives the cells up in the
  order that it did, since a cell that waits with a greater one is passed over when it comes up. A distance that is
  equal is still put in, so that which of two cells at one distance comes first is as it was.
- The tests hold what is new to what it took the place of: `TestSmoothCarried` to `smooth` over the whole of the
  parent's mesh, `TestHighestFirst` to a stable sort, `TestLineage` has `LineageOf` give what `Lineage` does, and
  the test of `Gradient` has `GradientOf` give the same. `rings` and the weights of a cell's corners were moved to
  the tests that still use them.
- The time of each part of a stage is not a figure of the command. It was had from timers that were not kept.
- The figures of the pass in `plan/design.md`, which [phase 44](phase-44-routing.md) left as they were, are those
  of this phase.
