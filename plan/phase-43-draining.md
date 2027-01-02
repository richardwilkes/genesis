# Phase 43: the water of a region's map worked out in less time

Status: in progress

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
- [ ] What is a clear win, done, with the maps of "demo" shown to be the same.
- [ ] `plan/design.md`: "Continent and region stages".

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

## Notes and deviations

- The time of each part of the stage is not a figure of the command. It was had from timers that were not kept.
