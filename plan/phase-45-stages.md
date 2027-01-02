# Phase 45: the other stages of generation in less time

Status: not started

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
