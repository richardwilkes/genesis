# Phase 6: streams that meet sooner

Status: done

Goal: the streams of an even slope gather into rivers as they go down it, on the world's map and on the maps below it.

Taken from the [backlog](backlog.md) on 2026-12-29. See the notes of [phase 4](phase-4-continents.md), which found
the fault and what does not cure it.

## Approach

- The fault is in the world's hydrology. The flood that fills the hollows sends each cell's water to its lowest
  neighbor. On an even slope that is the same way for every cell, so the streams run side by side to the bottom, and a
  continent's map holds every stream of 150 m³/s or more to the world's course.
- Once the flood has given every cell its level, the cells are taken from the highest to the lowest, as they already
  are to gather the runoff, and each one's water is sent to one of the neighbors that stand lower than it. The neighbor
  is picked at random from the stage's seed and the cell's number. Its chance grows with the square of the slope down
  to it, so that the water still follows a valley, and with the square of one plus the flow that already runs there
  over the flow the cell brings, so that a stream draws in the smaller ones that come down beside it.
- A cell with no lower neighbor, which is one of a leveled hollow, keeps the way the flood gave it. So do the cells of
  a map that has a parent: a continent's and a region's own relief has detail enough to bring their streams together,
  and their larger streams are the world's.

## Tasks

- [x] `model/gen`: the world's hydrology picks each cell's way down as above, also within a hollow that holds a lake
      with no outlet. A test checks that the streams of an even cone meet.

## Notes and deviations

- `gen.Version` stays 1, where the backlog had the change need a new one. Rich decided that on 2026-12-29: no world
  made with the old streams has been published. The golden digests were recorded again from the hydrology stage on.
- Picking the lower neighbor that already carries the most water, with nothing left to chance, was tried first. It
  leaves half as many streams side by side, but those still run straight down the slope. Chance alone, the steeper
  way being the likelier, makes them wander and meet as real streams do, and drawing them toward the water that is
  already there makes them meet sooner. The slope counts by its square because with the slope itself a river turned
  by 41° from one cell to the next on average, against 35° now and 26° before.
- Counted on the world's maps of the seeds "demo", "alpha" and "tern", among the cells that carry 150 m³/s or more:
  for every 100 of them there were 63 to 69 pairs of neighbors that neither run into each other nor meet in the next
  cell, and there are now 35 to 38. On an even cone, among the cells that drain as much land as four cells have, it
  is 16 to 21 pairs where it was 128 to 154.
- A world's map has about a sixth more rivers, 656 against 557 for "demo", since a stream that gathers its neighbors
  drains the 25,000 km² that a river needs sooner. A world has as many lakes as it had, give or take two, and the
  largest river of "demo" carries 46,200 m³/s against 47,700.
- The stage takes 10 ms for a world at level 7, against 8 ms.
- Three tests leaned on what one seed's world happened to hold, and were given others: the region that the stages
  shared by every map with a parent are tested on is `c1/r10`, which has lakes of its continent's and steep ground,
  the names are tested on `c1/r4`, and the longest readout on the seed "longest line", whose world has a lake.

## Verification

- Step 1: `./build.sh -a` passes.
- Steps 2 and 3: `-render` drew the world and the largest continent of the seeds "demo" and "alpha" in the elevation
  style before and after. The combs of streams down the flanks of the mountains are gone from both maps, and the
  rivers branch. Two runs for the continent of "demo" give the same file byte for byte.
- A continent's hydrology takes as long as it did, 380 ms for the largest of "demo".
