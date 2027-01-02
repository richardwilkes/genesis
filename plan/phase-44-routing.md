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
- [ ] What is a clear win, done, with the roads of "demo" shown to be the same.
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

## Notes and deviations

- The counts of the searches and the time of each part of the stage are not figures of the command. They were had
  from counters and timers that were not kept.
