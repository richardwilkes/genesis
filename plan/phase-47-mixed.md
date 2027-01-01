# Phase 47: lines drawn sooner on the flat map between its projections

Status: not started

Goal: a picture of the flat map takes no longer where the map is between the equirectangular and Lambert's than it
does to either side.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by, and [phase 31](phase-31-flat.md), which made the flat map.

## Why

- The two slowest pictures of the ladder are at 12 and 9.9 km to a point: 197 ms and 186 ms, where the views to
  either side take 119 to 126 ms.
- The rivers are why. They take 129 ms and 85 ms there, and 15 to 29 ms in every other view. The roads take 32 ms
  against about 20.
- Those are the views in which the flat map is part of the way from the one projection to the other. Where a point
  falls is then found by steps from a guess, each of which works out the point that a position shows, and failing
  that by following the point from where Lambert's has it. The land is drawn the other way round, from a position to
  its point, and takes no longer there.

## What to explore

- How many steps a point takes in those views, how many points take the long way round, and how many of a line's
  points are looked for from the one before it, which is the quick way and is already there.
- A first guess that is nearer: from a grid of positions worked out once for a view, or from the point before on
  every line and not only on some.
- How near is near enough. A line may stray a quarter of a pixel, and a point is found far closer than that.
- Lines that are out of the view passed over before any point of them is looked for.
- The land is to stay as it is, and a line where it was to within what a line may stray now.

## Tasks

- [ ] The steps counted, for the rivers and the roads of the two views.
- [ ] What could be done, and what it would save.
- [ ] What is a clear win, done, with the pictures of the ladder compared before and after.
- [ ] `plan/design.md`: "Rendering".

## Done when

- `./build.sh -a` passes.
- The times of the two views are recorded here, before and after, with those of the views to either side.
- The pictures of every view of the ladder are the same, or differ by no more than a line may stray, which is then
  shown to Rich.

## Notes and deviations

None yet.
