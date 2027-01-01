# Phase 41: the maps of several regions generated at once

Status: not started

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

- [ ] The pass timed at each number, and the peak of memory at each.
- [ ] If it is a clear win: the world's document cuts several overviews at once, within the limit on memory.
- [ ] If it is a clear win: the maps that a view calls for, likewise.
- [ ] Tests for what is done, and `plan/design.md`: "App".

## Done when

- `./build.sh -a` passes.
- The time of the pass for "demo" is recorded here for each number tried, with the memory that each took.
- If the app was changed: tests in `ux` pin that a world has no more generated at once than it has room for, that
  what is nearest the middle of the view is begun first, and that a view which moves on stops what it no longer
  calls for.

## Notes and deviations

None yet.
