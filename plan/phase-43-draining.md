# Phase 43: the water of a region's map worked out in less time

Status: done

Goal: the stage that drains a map takes a fraction of the time that it does, and gives the same lakes, rivers and
flows.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The hydrology stage is the largest part of a region's map: 71 s of the 202 s for "demo", on one core throughout.
  It is 0.75 s of the 4.7 s that the continents take, again on one core.
- A region and a continent both run `drainPinned`, which keeps the water of the parent's map where it is and lets
  the finer land drain to it.

## What to explore

- Where the time goes within the stage, by lap timers put in for the measuring: the pins taken from the parent's
  map, the flood that fills the hollows in order of height, the gathering of the flow downhill, the lakes that are
  settled, and the rivers that are traced.
- The queue that the flood takes its cells from, which is a heap: one made for keys that mostly rise, or buckets
  by height, may take less for each cell.
- What runs for every cell and does not depend on the cells beside it, shared out among the cores.
- Catchments that do not meet, each drained on a core of its own, if the order in which they are joined afterwards
  can be kept the same.
- What is allocated for each cell or each lake and could be kept from one to the next.
- The world's own hydrology takes 11 ms and is left alone.

## Tasks

- [x] The time of each part of the stage, for the regions and the continents of "demo".
- [x] What could be done about each, and what it would save.
- [x] What is a clear win, done, with the maps of "demo" shown to be the same.
- [x] `plan/design.md`: "Continent and region stages".

## Done when

- `./build.sh -a` passes.
- The time of the stage for the regions and for the continents of "demo" is recorded here, before and after, with
  what each part takes.
- The tests that pin the water of a map pass as they are: a change that alters any map of "demo" is not made without
  Rich's word.

## What was found

On 2027-01-01, by a test that was not kept. It had `drainPinned` say how long each of its parts took for the map of
each of the 4 continents and the 189 regions of "demo", and kept the digest of each map after the stage, which every
change below was held to. The stage ran on one core throughout.

| Part of the stage as it was                       | 189 regions | Share | A region | 4 continents | Share |
| ------------------------------------------------- | ----------- | ----- | -------- | ------------ | ----- |
| The lineage of the mesh                           | 3.10 s      | 4.6%  | 16.4 ms  | 67 ms        | 8.9%  |
| The slices that the pins are kept in              | 0.54 s      | 0.8%  | 2.9 ms   | 4 ms         | 0.5%  |
| The parent's lakes and their shores               | 0.09 s      | 0.1%  | 0.5 ms   | 2 ms         | 0.2%  |
| The land that each of the parent's cells drains   | 2.48 s      | 3.7%  | 13.1 ms  | 6 ms         | 0.8%  |
| The courses                                       | 24.75 s     | 36.6% | 131 ms   | 81 ms        | 10.9% |
| The inlets that a course cuts off                 | 0.55 s      | 0.8%  | 2.9 ms   | 31 ms        | 4.1%  |
| The gates and the bays of the lakes               | 0.03 s      | 0.0%  | 0.2 ms   | 0 ms         | 0.1%  |
| The inflows                                       | 1.19 s      | 1.8%  | 6.3 ms   | 23 ms        | 3.1%  |
| The sinks                                         | 0.44 s      | 0.6%  | 2.3 ms   | 6 ms         | 0.8%  |
| The sea, and where the flood starts               | 0.26 s      | 0.4%  | 1.4 ms   | 12 ms        | 1.6%  |
| The flood                                         | 22.44 s     | 33.2% | 119 ms   | 380 ms       | 51.0% |
| What only the edge could drain, flooded           | 0.65 s      | 1.0%  | 3.5 ms   | 0 ms         | 0.0%  |
| The hollows raised                                | 2.04 s      | 3.0%  | 10.8 ms  | 29 ms        | 3.8%  |
| The basins found                                  | 0.51 s      | 0.8%  | 2.7 ms   | 9 ms         | 1.2%  |
| What runs off each cell                           | 0.20 s      | 0.3%  | 1.1 ms   | 3 ms         | 0.4%  |
| What a stream may carry where it meets a course   | 1.37 s      | 2.0%  | 7.3 ms   | 1 ms         | 0.1%  |
| The flow gathered downhill                        | 4.91 s      | 7.3%  | 26.0 ms  | 51 ms        | 6.9%  |
| The basins settled                                | 0.14 s      | 0.2%  | 0.8 ms   | 2 ms         | 0.3%  |
| The rivers traced                                 | 1.96 s      | 2.9%  | 10.4 ms  | 39 ms        | 5.3%  |
| All                                               | 67.66 s     |       | 358 ms   | 746 ms       |       |

- The courses and the flood are seven tenths of a region's stage. A region keeps the course from every cell of its
  continent's land, 12,000 to 34,000 of them, where a continent keeps one only for a flow of 150 m³/s or more, so
  for a continent the flood is half and the courses a tenth.
- A course is sought among the cells between its two ends, and what it costs to cross a cell goes by noise there.
  The noise was a quarter of the search. Its kernel branched twice on what is as good as random, so was guessed
  wrong about as often as not: on the order of a point's three offsets, which says which tetrahedron holds it, and
  on the hash that picks one of twelve gradients. A value took 68 ns, and takes 34 with a table for each.
- The search asked of each cell it came to whether both ends are among the cell's three corners, with a branch for
  each corner, which is as hard to guess.
- Most courses have nothing to do with one another. A search reads and writes only the cells between its ends, and
  laying a course changes only those, its ends and the lake that it leaves. Put in waves, each course after the
  last before it that it has an end or such a lake in common with, a region's courses make 60 to 210 waves, and
  over nine in ten are in a wave of 64 or more.
- The flood took its cells from a heap that held 4,000 to 20,000 of them on average and 47,000 at the most, so each
  cell cost 12 to 14 steps down the heap, each a read from memory that waits for the one before. A flood is never
  given a height lower than that of the cell it last gave up, so it needs only the lowest of its cells in order.
- Raising the hollows gave every cell of the land its height again, and with it its five temperatures, though most
  cells are in no hollow.
- Gathering the flow looked every cell up in the map of the cells where water enters, which holds a few hundred.
- The lineage of a mesh is worked out vertex by vertex, 16 ms for a region, but a vertex goes only by the two that
  it lies between, which an earlier level added. Six stages of a region's map each work it out: refine, climate,
  hydrology, settlements twice and names. That was 18.6 s of the 166 s that the regions took.
- The land that each of the continent's cells drains is worked out again for every region of the continent, 13 ms
  each, and is the same each time.
- Nothing that shows is lost to allocation. The slices of the pins take 2.9 ms for a region.

## What could be done about each

| Part               | What could be done                                   | What it saves of the part           |
| ------------------ | ---------------------------------------------------- | ----------------------------------- |
| The courses        | Noise without a branch                               | An eighth                           |
|                    | The corners of a cell tested without a branch        | With the noise, about a fifth       |
|                    | Each wave of courses sought at once, among the cores | With both, four fifths by the clock |
|                    | The going of every cell worked out first, abreast    | Nothing: 1.6 times the work         |
|                    | A search that heads for its end                      | Not known: another map              |
| The flood          | A queue that sorts the cells into bands of height    | Three tenths                        |
|                    | Its closures called directly                         | About 3% of the stage               |
|                    | Catchments flooded apart, each on a core             | Not known: see below                |
| The flow gathered  | A mark for each cell where water enters, not the map | Three tenths                        |
| The hollows raised | Only the cells whose height changes given one        | Two thirds                          |
| The lineage        | The vertices of a level shared among the cores       | Six sevenths, in six stages         |
|                    | Kept from one stage to the next                      | The rest, for 36 bytes a cell       |
| The land drained   | Kept with the continent's map for its regions        | All, for 8 bytes a cell             |
| The rest, 7.9 s    | Each looked over                                     | None is 3% of the stage             |

## What was done

- `noise`: the kernel picks its tetrahedron and its gradient from tables, with no branch on either. The values are
  the same to the last bit, as 15 million points under each of three keys showed before the old kernel was deleted.
- `courseRouter.route` tests the corners of a cell without a branch, and keeps what a search needs apart from what
  the router holds, so that searches can run at once.
- `pin` plans every course first and puts each in its wave. The courses of a wave are sought at once, shared among
  the cores when there are 64 or more, and then laid in their order. A course is sought against exactly what it was
  before: every course that it has anything in common with has been laid or has not, as when each was sought and
  laid in turn.
- `floodQueue` sorts the cells it is given into 65,536 bands, from the sea to the highest land of the map, and keeps
  only those of the lowest band that has any as a heap. It gives up the cells in the order that one heap of them all
  did. One queue serves every flood of a map, with the slices of the bands it has emptied used again.
- `drain` gives a cell a height only if the flood raised it.
- `pins.trim` goes by a mark for each cell.
- `sphere.Mesh.Lineage` works the vertices of each level out among the cores.

The same test, after. All 193 maps had the digest that they had before.

| Part of the stage                                 | 189 regions, was | Is      | 4 continents, was | Is     |
| ------------------------------------------------- | ---------------- | ------- | ----------------- | ------ |
| The lineage of the mesh                           | 3.10 s           | 0.45 s  | 67 ms             | 9 ms   |
| The slices that the pins are kept in              | 0.54 s           | 0.55 s  | 4 ms              | 4 ms   |
| The parent's lakes and their shores               | 0.09 s           | 0.07 s  | 2 ms              | 1 ms   |
| The land that each of the parent's cells drains   | 2.48 s           | 2.45 s  | 6 ms              | 6 ms   |
| The courses                                       | 24.75 s          | 4.54 s  | 81 ms             | 19 ms  |
| The inlets that a course cuts off                 | 0.55 s           | 0.57 s  | 31 ms             | 31 ms  |
| The gates and the bays of the lakes               | 0.03 s           | 0.03 s  | 0 ms              | 0 ms   |
| The inflows                                       | 1.19 s           | 1.22 s  | 23 ms             | 23 ms  |
| The sinks                                         | 0.44 s           | 0.45 s  | 6 ms              | 6 ms   |
| The sea, and where the flood starts               | 0.26 s           | 0.28 s  | 12 ms             | 11 ms  |
| The flood                                         | 22.44 s          | 15.79 s | 380 ms            | 250 ms |
| What only the edge could drain, flooded           | 0.65 s           | 0.66 s  | 0 ms              | 0 ms   |
| The hollows raised                                | 2.04 s           | 0.65 s  | 29 ms             | 11 ms  |
| The basins found                                  | 0.51 s           | 0.50 s  | 9 ms              | 9 ms   |
| What runs off each cell                           | 0.20 s           | 0.17 s  | 3 ms              | 3 ms   |
| What a stream may carry where it meets a course   | 1.37 s           | 1.39 s  | 1 ms              | 1 ms   |
| The flow gathered downhill                        | 4.91 s           | 3.45 s  | 51 ms             | 46 ms  |
| The basins settled                                | 0.14 s           | 0.14 s  | 2 ms              | 2 ms   |
| The rivers traced                                 | 1.96 s           | 1.98 s  | 39 ms             | 40 ms  |
| All                                               | 67.66 s          | 35.35 s | 746 ms            | 474 ms |
| A map, mean                                       | 358 ms           | 187 ms  | 186 ms            | 118 ms |

The flood is now 45% of a region's stage and the courses 13%.

The figures of [phase 40](phase-40-timings.md), with `./genesis -timing generation,cache -seed demo` by the build
before and the build after, the second run against the rows of the first. All 194 maps were the same to the last
bit.

| Figure                                   | Was     | Is      |
| ---------------------------------------- | ------- | ------- |
| The hydrology stage, 189 regions         | 69.3 s  | 36.8 s  |
| The cores that it keeps busy             | 1.0     | 1.7     |
| The hydrology stage, 4 continents        | 752 ms  | 483 ms  |
| The hydrology stage, the world           | 10 ms   | 8.6 ms  |
| The 189 regions, one at a time           | 166 s   | 117 s   |
| A region, mean                           | 878 ms  | 617 ms  |
| A region, at the most                    | 2.61 s  | 1.91 s  |
| The 4 continents                         | 4.08 s  | 3.48 s  |

The noise and the lineage serve other stages, which gained as well:

| Stage                | 189 regions, was | Is      | 4 continents, was | Is      |
| -------------------- | ---------------- | ------- | ----------------- | ------- |
| refine               | 13.0 s           | 9.13 s  | 298 ms            | 200 ms  |
| climate              | 7.13 s           | 4.61 s  | 145 ms            | 82 ms   |
| settlements, cities  | 10.1 s           | 4.75 s  | 241 ms            | 175 ms  |
| names                | 3.33 s           | 731 ms  | 5.8 ms            | 5.8 ms  |
| roads, highways      | 61.7 s           | 59.4 s  | 1.45 s            | 1.43 s  |
| biomes               | 1.26 s           | 1.26 s  | 18 ms             | 15 ms   |
| regions              |                  |         | 1.17 s            | 1.09 s  |

The work, as against the time by the clock: the same command with `-regions 48` and `GOMAXPROCS=1`, by both builds.
All 53 maps were the same.

| On one core, 48 regions  | Was    | Is     |
| ------------------------ | ------ | ------ |
| The hydrology stage      | 18.5 s | 14.9 s |
| The refine stage         | 22.8 s | 16.7 s |
| The climate stage        | 8.46 s | 8.46 s |
| The 48 regions           | 76.8 s | 66.6 s |
| The 4 continents         | 7.71 s | 6.54 s |

So a fifth of the stage's work is gone, and the rest of what the clock shows is the courses shared among the cores.
The refine stage's gain on one core is the noise, and the climate's on sixteen is the lineage.

The pass that cuts the overview of every region, with `./genesis -timing pass -seed demo -together 8,1`, by both
builds:

| At once | Was    | Is     | Hydrology by the clock, was | Is     | Most memory, was | Is       |
| ------- | ------ | ------ | --------------------------- | ------ | ---------------- | -------- |
| 8       | 29.1 s | 23.8 s | 84.2 s                      | 56.0 s | 12.18 GB         | 12.24 GB |
| 1       | 170 s  | 117 s  | 71.0 s                      | 37.0 s | 3.79 GB          | 3.80 GB  |

With 16 at once the pass takes 22.5 s and 19.94 GB.

## What was looked at and left

- The flood shared among the cores, or catchments flooded apart. The order in which the flood gives up its cells is
  the order in which their flows are added, and a sum goes by the order of what is added, so the order must be the
  one that a single flood gives. Which catchment a cell is in is not known until the flood has reached it.
- The closures that tell the flood where water may pass, called directly: 3% of the stage.
- Narrower bands. With a band for each 1/256 m the flood of 47 regions took 3.63 s, against 3.80 s with 65,536
  bands, for 37 MB of bands where the land reaches 6,000 m.
- The going of every cell worked out before the courses are sought, among the cores. The searches come to five
  cells in eight, so it is 1.6 times the work, and with eight regions at once there are no cores to spare for it.
- A search that heads for its end. Where two ways cost the same it may take the other, which is another map.
- The land that each of a continent's cells drains, kept for all of its regions: 2.5 s of the 35 s, for 8 bytes a
  cell of the continent's map, 10 MB for a continent of "demo". It cannot be worked out for a part of the continent,
  since the sums go by the order of all of its cells. It is a trade, which Rich chose on 2027-01-01 to leave.
- The lineage kept from one stage of a map to the next: see [phase 45](phase-45-stages.md).
- The branch in the noise on whether a corner is within reach of the point. Without it a corner out of reach would
  add a zero that may be negative.
- The rivers traced, what a stream may carry, the strays of the edge, the inflows, the inlets, the basins and the
  sinks: 6.7 s between them and none over 2 s. What was tried on the first three saved little of that.
- The world's hydrology, but for the queue, which is its own too.

## Notes and deviations

- The noise kernel and `sphere.Mesh.Lineage` are not the stage's own, and other stages gained by them, as above.
  The figures that [phase 45](phase-45-stages.md) starts from were brought up to date.
- Any queue that gives up the cells of a flood in the order of their height, then their index, gives the same
  flood, which is why the bands could replace the heap. `TestGoldenWorld` fails if the order changes, and for any
  change to the noise, since every stage of the world goes by both.
- `TestCourseWaves` pins which wave a course is in. The other tests pass with the lake that a course leaves left
  out of that, since no map of theirs has a lake that two courses leave in the other order. With an end left out,
  two searches write the same cells at once, and the walk back along what they found went round for ever: the test
  binary reached 97 GB before it was stopped. The code as it is cannot do that, and `TestGenerationRepeats` seeks
  waves of up to 243 courses on all cores and on one, under the race detector too.
- The cache's writes were 17% to 36% slower in the first run after the change and within 5% in the next two, by the
  same build. Nothing here writes a file.
- The time of each part of the stage is not a figure of the command. It was had from timers that were not kept.
