# Phase 41: the maps of several regions generated at once

Status: done

Goal: the pass that cuts the overviews of a world, and a view that calls for the maps of several regions, use the
cores that the machine has.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The 189 regions of "demo" take 202 s, one after another, and keep 1.7 of 16 cores busy. A world's document has one
  overview cut at a time and one map generated at a time, so most of the machine waits for most of three and a half
  minutes.
- The maps of regions do not depend on one another, so nothing about what is generated changes with how many are
  made at once. An atlas is already safe for concurrent use.

## What to explore

- The time of the pass with 2, 4, 8 and 16 regions at once, first at the level of the atlas, with no change to the
  app. The stages that share their own work out among the cores then compete for them, so the gain is less than the
  number suggests.
- What a region takes while it is generated, at its peak and not only once done, which with the limit on memory of
  [phase 11](phase-11-limit.md) says how many there is room for. A region's finished map takes up to 0.7 GB.
- How many to make at once: by the cores, by the room, or both.
- Whether the maps that a view calls for are generated at once too, and how they share the cores with the pass, so
  that what is in view still comes first.
- What the row under the map says while several are on their way, and what is stopped when the view moves on.

## Tasks

- [x] The pass timed at each number, and the peak of memory at each.
- [x] If it is a clear win: the world's document cuts several overviews at once, within the limit on memory.
- [x] If it is a clear win: the maps that a view calls for, likewise.
- [x] Tests for what is done, and `plan/design.md`: "App".

## Done when

- `./build.sh -a` passes.
- The time of the pass for "demo" is recorded here for each number tried, with the memory that each took.
- If the app was changed: tests in `ux` pin that a world has no more generated at once than it has room for, that
  what is nearest the middle of the view is begun first, and that a view which moves on stops what it no longer
  calls for.

## What was found

On 2027-01-01, with `./genesis -timing pass -seed demo -together 1,2,4,8,16`. The pass part of the command is new
with this phase. It has an atlas with a cache of its own give the overview of each region, as the app's pass does,
from as many goroutines as it is told, and looks every 10 ms at the memory that the program holds. "Over the start"
is over what it held with the maps of the world and of the continents, which was 1.1 GB.

| At once | Time   | Times as fast | Cores | Most memory | Over the start |
| ------- | ------ | ------------- | ----- | ----------- | -------------- |
| 1       | 201 s  | 1.00          | 1.7   | 4.00 GB     | 2.90 GB        |
| 2       | 105 s  | 1.90          | 3.4   | 5.53 GB     | 4.43 GB        |
| 4       | 56.6 s | 3.55          | 6.5   | 7.86 GB     | 6.75 GB        |
| 8       | 34.5 s | 5.82          | 11.8  | 11.19 GB    | 10.09 GB       |
| 16      | 29.0 s | 6.92          | 14.9  | 20.69 GB    | 19.58 GB       |

How long the stages took by the clock, all 189 regions together, which is more the longer they wait for a core:

| Stage       | 1 at once | 2 at once | 4 at once | 8 at once | 16 at once |
| ----------- | --------- | --------- | --------- | --------- | ---------- |
| hydrology   | 70.9 s    | 73.5 s    | 77.5 s    | 87.1 s    | 107 s      |
| roads       | 62.7 s    | 65.0 s    | 68.7 s    | 79.2 s    | 112 s      |
| refine      | 44.2 s    | 48.3 s    | 53.6 s    | 69.8 s    | 139 s      |
| settlements | 10.2 s    | 10.6 s    | 11.3 s    | 15.8 s    | 33.8 s     |
| climate     | 7.19 s    | 7.78 s    | 8.97 s    | 15.4 s    | 46.9 s     |
| names       | 3.37 s    | 3.47 s    | 3.63 s    | 4.36 s    | 6.08 s     |
| biomes      | 1.31 s    | 1.37 s    | 1.46 s    | 2.11 s    | 4.57 s     |

- Up to 8 at once, which is half of the cores, the stages take little longer and the pass is nearly as many times
  as fast as there are regions at once. Past that the stages that share their own work out wait for one another:
  refining and the climate take three and six times as long with 16 at once, and the pass gains 5 s for twice the
  memory.
- The memory is what the program holds, which includes what it has yet to clear away. With the collector kept close
  behind (`GOGC=10`), the largest region, of 3.38 M cells, holds 1.09 GB at its peak while it is generated, against
  the 0.70 GB of its finished map: half as much again.

Decided with Rich on 2027-01-01, with these figures:

- The app generates as many regions at once as half of the cores, within the limit on memory of phase 11, against
  which each that is on its way counts for one and a half times what its finished map is taken to need.
- The maps that a view calls for are generated at once too, from the same count, and ahead of the pass: they take
  the places that are free, the nearest to the middle of the view first, and no overview is begun while a map waits
  for a place. An overview that is being cut is finished, unless its continent has left the view, when it is
  stopped.

## What was done

- `limitRegions` counts what is on its way, in every open world: the world's own map, the maps of its nodes, and the
  maps that overviews are cut from. While fewer than half of the cores are, it has the maps begun that the views in
  front call for, and then overviews in the places that are left. A world's document cuts each overview with a generator
  of its own.
- A map that is on its way counts toward the limit on memory for one and a half times what it is taken to need, and so
  does the map that an overview is cut from.
- The row under the map says what it did: how far along the maps that the view calls for are between them, or how many
  overviews are left.

In the app on 2027-01-01, "demo" opened with nothing in the cache, timed by a throwaway headless test from when the
world's own map was there until the view drew by all 189 overviews:

| At once | Both continents | All the overviews | Most memory |
| ------- | --------------- | ----------------- | ----------- |
| 1       | 5.00 s          | 213 s             | 4.36 GB     |
| 8       | 3.06 s          | 36.0 s            | 10.20 GB    |

## Notes and deviations

- The command gained a part, "pass", and an option, `-together`, since the pass of phase 40 was the sum of
  generating a region and cutting from it, one at a time. "all" leaves the part out.
- The places are shared by every open world, and a world's own map takes one of them while it is generated, though
  nothing makes it wait for one.
- An overview that is being cut is stopped once no view in front calls for it. That is when no view shows its continent
  any longer, as decided, and also when the tab of its view goes behind another, since only the views in front are given
  places.
- Not decided with Rich, and of the limit on memory alone: over the limit, the maps that overviews are being cut from
  are the first to go, and no overview is begun while a map that a view calls for waits for the room that those which
  are being cut take. Room is never made for a map by stopping an overview, since the overview would be begun again in
  the room that the map did not get.
- A map that is on its way is now let go over the limit as one that is there. Before, the one that was on its way did
  not count.
- An overview that is cut from a map which a view has asked for takes no place of its own, since one map is generated
  for the two.
- The tests of `ux` have one map generated at a time unless a test has it otherwise, as they have no finer maps
  shown until a test asks. Under the race detector the overviews of several regions at once come faster than a
  picture is drawn, so a session with all of them on their way never goes quiet, and two tests failed
  `./build.sh -a` for it as the first two commits of the app's change left them. The test that generates a world
  again leaves room for a map that is on its way.
