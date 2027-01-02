# Phase 46: fewer bytes to a cell, in memory and on disk

Status: not started

Goal: the map of a region takes less memory and less room in the cache than 216 bytes a cell, with its seasonal
layers kept.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from, among
them the table of what a cell takes, and the rules that it goes by.

## Why

- A region's map takes 0.25 GB on average and up to 0.7 GB, so the limit on memory of [phase 11](phase-11-limit.md)
  has room for few of them, and the cache for few more.
- The mesh is 98 of the 216 bytes and the seasonal layers are 64. Nothing is compressed, by the choice made in
  [phase 12](phase-12-cache.md), so that a map is as quick to read as the disk allows, and that stays.
- The seasonal layers stay too: daily weather and street maps will read them.

## What to explore

In memory and on disk alike:

- The layers as 32-bit numbers, which halves the 96 bytes of heights, flows and climate. Generation would work in
  64 bits as now and round what it keeps, so the maps change a little and `gen.Version` is raised. What of a map
  then differs, and whether any stage is thrown by it, is to be shown.
- The way down from a cell as which of its neighbors it is, in one byte and not four.
- The mesh's positions and areas as 32-bit numbers, and its table of neighbors in fewer bytes.

In memory only:

- The seasonal layers of a region's map left in its file until something reads them. Nothing that draws a map does,
  so a map that is only looked at would take 64 bytes a cell less.
- A map's file mapped into memory and not read into it. The layers are the bytes of the file already. What that does
  to the time to open a map, to the limit on memory, to the files that the cache deletes and on Windows is to be
  found out.

On disk only:

- The mesh left out of a region's file and refined again when the file is read, as it is for a coarse map. That is
  98 bytes a cell, or 34 for only what `finish` derives. Since [phase 42](phase-42-refining.md) a region's mesh is
  refined again in 12 ms on average and 40 ms at the most, where it is read in 6.6 ms and 23 ms, and what `finish`
  derives is 7.4 ms of the 12. Before it, the two were 169 ms and 97 ms more to read a region.
- The temperature and the precipitation of the year, which are the sum of the seasons but for the cells that a
  region's map takes from its continent's.

## Tasks

- [ ] What each of these saves for "demo", in bytes a cell, and what it costs in time to generate, to read and to
      draw.
- [ ] The choices that trade one thing for another put to Rich with those figures.
- [ ] What is a clear win, or chosen, done.
- [ ] The estimate of what a map takes, which the limit on memory goes by, brought up to date.
- [ ] `plan/design.md`: "Pipeline and atlas", and "Sphere mesh and refinement" if the mesh changes.

## Done when

- `./build.sh -a` passes.
- The bytes a cell of a region's map, in memory and on disk, and the time to read one, are recorded here before and
  after.
- Tests pin that a map read from the cache is the map that was kept, for whatever is left out of its file.

## Notes and deviations

None yet.
