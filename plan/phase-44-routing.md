# Phase 44: roads and highways laid in less time

Status: not started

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

- [ ] The searches of the regions and the continents of "demo" counted and timed.
- [ ] What could be done about them, and what it would save.
- [ ] What is a clear win, done, with the roads of "demo" shown to be the same.
- [ ] `plan/design.md`: "Continent and region stages".

## Done when

- `./build.sh -a` passes.
- The time of both stages for "demo" is recorded here, before and after.
- Every road and highway of "demo" has the cells that it had. A search that finds another way of the same cost is a
  change to what is generated, and is put to Rich.

## Notes and deviations

None yet.
