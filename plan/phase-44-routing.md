# Phase 44: roads and highways laid in less time

Status: in progress

Goal: the roads of a region and the highways of a continent take a fraction of the time that they do, and run where
they ran.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The roads stage is 63 s of the 202 s that the regions of "demo" take, and keeps 1.4 cores busy. The highways
  stage is 1.5 s of the 4.7 s that the continents take, the largest part of them.
- Both lay one way at a time with `roadRouter.search`, which goes from cell to cell toward the place that it is
  making for. A road that is laid wears the ground for those that follow, so the order in which they are laid is part
  of the result.

## What to explore

- How many searches a map has, how many cells each one touches, and how much of the stage is the searches and how
  much the rest: holding the continent's highways to the finer land, and the traffic that ranks the roads.
- A tighter guess of what is left to go, which is what keeps a search from spreading: the least that a kilometer
  can cost is now that of a worn road everywhere.
- A search from both ends at once.
- One search from a place to every place that it is joined to, where a place has several roads.
- Searches that cannot touch the same ground, made at once and laid in their order. Whether two can touch is told
  by the room that each is allowed.
- The queue, as in [phase 43](phase-43-draining.md), and what a search sets up and clears for each way.

## Tasks

- [x] The searches of the regions and the continents of "demo" counted and timed.
- [x] What could be done about them, and what it would save.
- [x] What is a clear win, done, with the roads of "demo" shown to be the same.
- [ ] `plan/design.md`: "Continent and region stages".

## Done when

- `./build.sh -a` passes.
- The time of both stages for "demo" is recorded here, before and after.
- Every road and highway of "demo" has the cells that it had. A search that finds another way of the same cost is a
  change to what is generated, and is put to Rich.

## What was found

On 2027-01-01, by a test that was not kept. It kept the map of each of the 189 regions of "demo" as it stands before
its roads on disk, 47 GB of them, so that a run read each in 44 ms and laid its roads and nothing else. The code as
it was ran from a copy with counters in it, and the digest of the roads that it laid on each of the 193 maps is what
every change below was held to.

| Part of the stage as it was    | 189 regions | Share | 4 continents | Share |
| ------------------------------ | ----------- | ----- | ------------ | ----- |
| The going of every cell        | 2.52 s      | 4.3%  | 48 ms        | 3.3%  |
| The continent's highways, held | 2.65 s      | 4.5%  |              |       |
| The links between the places   | 18 ms       | 0.0%  | 1 ms         | 0.0%  |
| The roads of the links, sought | 53.82 s     | 91.1% | 1,426 ms     | 96.7% |
| The traffic that ranks them    | 77 ms       | 0.1%  |              |       |
| All                            | 59.08 s     |       | 1,474 ms     |       |
| The same on one core           | 79.62 s     |       | 1,685 ms     |       |

The regions have 12,525 places, 21,633 links between them and 22,249 roads, the stretches of highways among them.
The continents have 385 cities, 741 links and 587 highways. A search is one try at a way: a link has up to five,
each in more haste than the last, until the way is short enough for a road.

| Searches of the regions  | Count  | Cells taken off the queue | Cells come to, mean | Half under | Nine in ten | Most      | Time    |
| ------------------------ | ------ | ------------------------- | ------------------- | ---------- | ----------- | --------- | ------- |
| A highway held, along it | 6,347  | 14.0 M                    | 2,087               | 263        | 8,947       | 58,130    | 2.12 s  |
| A link, the cheapest way | 21,613 | 331.7 M                   | 14,316              | 6,364      | 27,090      | 1,013,434 | 39.18 s |
| The same in haste, 0.5   | 2,952  | 91.8 M                    | 26,407              | 11,366     | 58,707      | 814,919   | 10.62 s |
| 0.75                     | 1,044  | 28.3 M                    | 20,711              | 9,885      | 45,958      | 381,221   | 3.19 s  |
| 0.9                      | 99     | 4.4 M                     | 30,898              | 10,019     | 88,177      | 363,783   | 0.47 s  |
| 1, the shortest way      | 71     | 3.3 M                     | 30,981              | 11,073     | 86,325      | 334,974   | 0.34 s  |
| All                      | 32,126 | 473.5 M                   | 13,307              | 5,538      | 26,640      | 1,013,434 | 55.93 s |

The continents have 956 searches, which take 11.9 M cells off their queues, 11,278 to a search, in 1.43 s.

- The searches are 95% of the stage, and a cell taken off the queue costs 118 ns, or 151 ns along a held highway. Of
  the 21,613 links that are not already joined by a highway, 392 have no way at all within the room allowed, and 2,952
  have one that is too long and are sought again in haste, which is a quarter of the time. No highway of "demo" has to
  leave its cells or cross water.
- A search comes to most of what its room allows, and a better guess does not change that. What is left to go is
  guessed at 0.35 of its length, which is what a road over the easiest going costs, where the going of a cell makes a
  kilometer cost from 1 to 6, and a third of that along a road. So a search spreads from its start to every cell that
  is cheaper to reach than its end, and what stops it is the room: the cells that a road of the length allowed could
  run through.
- From both ends at once, with the guess shared between the two as it has to be, the searches of 24 regions took
  59.1 M cells off their queues against 65.0 M, and those of the continents 12.3 M against 11.9 M. Both ends fill
  the same room. The roads were the same.
- With a guess that knows how far each cell is from the nearest road, since only a step along a road is cheap: 62.3 M
  against 65.0 M, and 11.6 M against 11.9 M, before what it costs to know that. The roads are soon too close together
  for it to tell much.
- For each of the six neighbors of a cell, a search read eight slices of the map and of its own, and took three square
  roots and two divisions, two of the roots to tell whether the neighbor is within the room. One neighbor in six is
  the better for it.
- The queue was one heap of every cell that a search had yet to take, and two fifths of a search's time went to it
  once the cells were in one record.
- Memory is not what a search waits for. One made twice over took as long the second time, 76 ns a cell, with its
  cells fresh in the cache. It waited to hear whether each neighbor was the better for the way, which the processor
  guesses wrong about as often as not and which cannot be told until the arithmetic for that neighbor is done.
- The going is worked out for every dry cell of a map, among the cores, so it is 2.5 s by the clock and 22.3 s of
  work, 28% of the 79.6 s that the stage takes on one core. A search comes to 48% of the dry cells of a region's
  map: the rest lie beyond the room of every road.
- Most roads have nothing to do with one another. A search reads and writes only the cells in its room, and of the
  rest only those beside them. With each road sought as soon as every one before it whose room reaches its own is
  laid, the longest chain of roads that have to follow one another is half of the time of them all.

## What could be done about each

| What could be done                                             | What it saves                                           |
| -------------------------------------------------------------- | ------------------------------------------------------- |
| What a search reads of a cell kept in one record               | 12% of the stage: 59.1 s to 52.0 s                      |
| Whether a neighbor is within the room asked only if it gains   | With the record                                         |
| The queue in bands, as the flood's is                          | A sixth of what is left: to about 43 s                  |
| All six neighbors worked out before any is compared            | An eighth of what is left: to 37.3 s                    |
| Each road sought as soon as it may be, among the cores         | 42% of that by the clock, none of the work: 21.6 s      |
| The roads sought in waves, as the courses are                  | 28% by the clock: the longest road of a wave is long    |
| A search from both ends at once                                | 9% fewer cells for a region, each dearer: nothing       |
| A tighter guess of what is left to go                          | 4% fewer cells at the most                              |
| One search from a place to every place it is joined to         | Nothing: see below                                      |
| What a step costs kept, for the next search that takes it      | Nothing: 6.1 s against 5.7 s for 24 regions             |
| A neighbor that is no dearer to reach passed over at once      | Nothing                                                 |
| The neighbors that gain gathered without a branch              | Nothing: 5.2 s against 5.1 s                            |
| The going of a cell worked out when a search first comes to it | 16% of the work, for 20% more time by the clock         |
| The going worked out only for the cells within a room          | Up to a fifth of the work, less what telling them costs |

## What was done

- `roadRouter` keeps one record of 64 bytes for each cell, with all that a search reads of it: where it is, its
  height, its going, whether it is wet, mire, a river's or worn, and what the search has found of it. A search asks
  whether a cell is within its room, and within the cells that a held highway may use, only for a cell that the way
  would be the better for, and once.
- `bandQueue` is the queue that phase 43 gave the flood, made to serve a search as well: it can be started again
  with the cells of the last search still in it, its bands start at the cost of the search's first cell, and a
  band is a sixteenth of what the step between two cells costs at the least. It gives up the cells in the order
  that the heap did.
- `roadRouter.search` works out what each neighbor of a cell would cost to reach before it compares any of them
  with what the neighbor costs already, so that the arithmetic for one does not wait on the comparison before it.
- `roadRouter.join` lays the roads of a region's links and of a continent's. The room of a road is a ball about the
  point halfway between its ends. A road is sought as soon as every road before it whose room reaches its own, or
  comes nearer to it than two cells are apart, has been laid, by as many goroutines as there are cores, each with a
  queue of its own. A road is sought against exactly the roads that it was: every one that it could have anything in
  common with has been laid, and no other can have a cell that it reads.

The same test, after. All 193 maps have the roads that they had, on 16 cores and on one, and under the race
detector for 16 of the regions.

| Part of the stage              | 189 regions, was | Is      | 4 continents, was | Is       |
| ------------------------------ | ---------------- | ------- | ----------------- | -------- |
| The going of every cell        | 2.52 s           | 2.32 s  | 48 ms             | 42 ms    |
| The records of the cells       |                  | 0.26 s  |                   | 20 ms    |
| The continent's highways, held | 2.65 s           | 1.74 s  |                   |          |
| The links between the places   | 18 ms            | 17 ms   | 1 ms              | 0 ms     |
| The roads of the links, sought | 53.82 s          | 17.23 s | 1,426 ms          | 307 ms   |
| The traffic that ranks them    | 77 ms            | 74 ms   |                   |          |
| All                            | 59.08 s          | 21.63 s | 1,474 ms          | 369 ms   |
| The cores that it keeps busy   | 1.5              | 3.1     | 1.3               | 4.5      |
| The same on one core           | 79.62 s          | 60.44 s | 1,685 ms          | 1,304 ms |

On one core the roads of the links take 32.6 s where they took 52.1 s, and the going its 22.3 s as before.

The figures of [phase 40](phase-40-timings.md), with `./genesis -timing generation -seed demo` by the build before
and the build after, the second run against the rows of the first. All 194 maps were the same to the last bit.

| Figure                           | Was    | Is     |
| -------------------------------- | ------ | ------ |
| The roads stage, 189 regions     | 59.8 s | 22.6 s |
| The cores that it keeps busy     | 1.5    | 3.0    |
| The highways stage, 4 continents | 1.45 s | 369 ms |
| The cores that it keeps busy     | 1.3    | 4.3    |
| The hydrology stage, 189 regions | 36.8 s | 37.1 s |
| The 189 regions, one at a time   | 116 s  | 79.5 s |
| A region, mean                   | 615 ms | 420 ms |
| A region, at the most            | 1.92 s | 1.30 s |
| The 4 continents                 | 3.56 s | 2.52 s |

The work, as against the time by the clock: the same command with `-regions 48` and `GOMAXPROCS=1`, by both builds.
All 53 maps were the same.

| On one core, 48 regions          | Was    | Is     |
| -------------------------------- | ------ | ------ |
| The roads stage                  | 19.1 s | 14.8 s |
| The highways stage, 4 continents | 1.79 s | 1.34 s |
| The 48 regions                   | 67.6 s | 63.2 s |
| The 4 continents                 | 6.65 s | 6.21 s |

So between a fifth and a quarter of the work of both stages is gone, and the rest of what the clock shows is the
roads shared among the cores.

The pass that cuts the overview of every region, with `./genesis -timing pass -seed demo -together 8,1`, by both
builds. The time of the roads is that of every region's stage by the clock, added up.

| At once | Was    | Is     | Roads, was | Is     | Most memory, was | Is       | Most in values, was | Is       |
| ------- | ------ | ------ | ---------- | ------ | ---------------- | -------- | ------------------- | -------- |
| 8       | 24.2 s | 21.8 s | 77.3 s     | 41.4 s | 12.41 GB         | 11.84 GB | 11.89 GB            | 11.35 GB |
| 1       | 117 s  | 80.3 s | 59.8 s     | 22.6 s | 3.83 GB          | 4.08 GB  | 3.59 GB             | 3.60 GB  |

With 16 at once the pass takes 21.9 s and 20.03 GB. Another run of the pass with eight at once took 23.5 s and 13.17
GB by the build before, so with eight at once the memory of the two builds is within the spread. With one at a time
the most that the program holds is 0.25 GB more, and the most in its values is the same. A router holds 64 bytes for a
cell while the roads of a map are laid, where it held 21: 82 MB against 27 MB for a region of the mean size, whose map
is 266 MB.

## What was looked at and left

- A search from both ends at once, and a tighter guess: see "What was found". Neither changes how much of its room
  a search comes to.
- One search from a place to every place that it is joined to. The links of a place are not laid one after
  another. Between two of them come links of other places, each of which wears the ground for what follows, so the
  two are searches over different ground.
- The searches made again in haste, a quarter of the time. Each has costs of its own, so it starts afresh, and a
  haste left out would be other roads.
- The going worked out when a search first comes to a cell. For the regions it is 50.9 s of work on one core against
  60.4 s, and 25.9 s by the clock against 21.6 s, since the searches then do what sixteen cores did before them. The
  pass with eight regions at once took 21.0 s with it and 21.6 s without, which is within the spread.
- The going worked out only for the cells that lie within a room. Which those are is not known without a test of
  each cell against the rooms, and a cell that is missed would have to be worked out by the search after all.
- What a step costs kept from one search to the next, for 48 bytes a cell: the arithmetic is not what a search
  waits for once it no longer waits on a comparison.
- The cells kept in an order that puts neighbors together in memory. A search that was made twice took as long the
  second time, so there is little to be had.
- The highways that are held, 1.7 s of the 21.6 s: each stretch is sought in its turn, among cells that are asked of
  the continent's map one by one.

## Notes and deviations

- The test that pins the water of a map is not touched, though its queue is now `bandQueue`: the flood is given
  the same bands, with the first at sea level. `TestGoldenWorld` and the digests of the 194 maps say that the flood
  is what it was.
- `TestRoadRooms` pins when two roads may be sought at once: the room of a road has every cell that its search may
  change, two rooms reach each other if such a cell of the one is a cell of the other or beside one, and no two
  neighboring cells are as far apart as the gap. With the rule taken out, the tests that lay roads do not fail but
  run for ever, as the walk back along a way that two searches wrote at once goes round, which is why the rule has a
  test of its own.
- The tests that lay roads over level land make their router with `levelRouter` once the land is as they want it,
  since a router now takes what it reads of a cell when it is made.
- The counts of the searches and the time of each part of the stage are not figures of the command. They were had
  from counters and timers that were not kept.
- The time of each part of the stage is not a figure of the command. It was had from timers that were not kept.
