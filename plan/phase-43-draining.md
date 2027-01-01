# Phase 43: the water of a region's map worked out in less time

Status: not started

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

- [ ] The time of each part of the stage, for the regions and the continents of "demo".
- [ ] What could be done about each, and what it would save.
- [ ] What is a clear win, done, with the maps of "demo" shown to be the same.
- [ ] `plan/design.md`: "Continent and region stages".

## Done when

- `./build.sh -a` passes.
- The time of the stage for the regions and for the continents of "demo" is recorded here, before and after, with
  what each part takes.
- The tests that pin the water of a map pass as they are: a change that alters any map of "demo" is not made without
  Rich's word.

## Notes and deviations

None yet.
