# Phase 45: the other stages of generation in less time

Status: not started

Goal: what is left of generation after phases 41 to 44 has been looked over, and what was worth doing is done.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The world's map takes 0.56 s, which is what is waited for first when a world is opened and after every change to
  its parameters. Precipitation, elevation and tectonics are seven tenths of it, and partition and temperature keep
  one core busy or little more.
- Of a continent's stages, regions takes a quarter, 1.17 s for the four of "demo", on 1.3 cores.
- Of a region's, settlements takes 10 s of the 202 s, the climate 7 s and the names 3 s, and the refine stage takes
  12 s beyond its mesh.
- Nothing has yet measured what the collector costs generation, which allocates every layer of every map afresh.

## What to explore

- Each of those stages, as phases 43 and 44 explore theirs: where its time goes, what of it runs on one core and
  need not, and what it allocates.
- The share of generation that is the collector's, and what it is with the collector told to run less often while
  maps are generated.
- `parallel` starts a goroutine for every core at each call. Whether that costs anything where it is called for
  little work, or where several maps are generated at once after [phase 41](phase-41-together.md).

## Tasks

- [ ] The time of each part of the stages above, and the collector's share.
- [ ] What could be done about each, and what it would save.
- [ ] What is a clear win, done, with the maps of "demo" shown to be the same.
- [ ] `plan/design.md`, where what was done changes it.

## Done when

- `./build.sh -a` passes.
- The time of the world's map, of the continents and of the regions of "demo" is recorded here, before and after,
  along with what was looked at and left.

## Notes and deviations

None yet.
