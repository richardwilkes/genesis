# Phase 18: a river as large on either side of a border

Status: done

Goal: a river carries as much in the map of one region as in the map of the region beside it, wherever both have it,
and so is drawn as wide on either side of their border.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 16](phase-16-water.md), which gave the maps of regions
that meet their rivers in the same cells, and left what a river carries to each.

## Approach

- Why they differed. Each map gathered the water of its own cells down its rivers, and took what comes from beyond
  its edge as the continent's map has it. The finer land does not shed quite what the continent's cells do, so the
  map that has a river from its source carried another amount at the border than the map that takes the river up at
  its edge.
- The continent says what a course carries. On a region's map, the way that the water of one of the continent's
  cells takes to the next starts with what the continent's map has leaving the first cell. The continent's map
  already said, by that figure, whether a river runs there. A lake of the continent's spills what it spills there.
  What the region's map gathers along a course is left out of account from there on.
- A course gains as it goes. The cell that a course ends at adds its own water to what reaches it. Each course into
  that cell gains a share of that along its way, as large as its share of what reaches the cell, so a river grows
  evenly from one of the continent's cells to the next and what meets at a cell adds up to what leaves it. All of
  this follows from the continent's map alone, so every map of a region has the same.
- Off a course a map gathers its own water as before, and a continent's map is as it was, since continents meet
  only at sea.

## Tasks

- [x] `model/gen`: what a course carries on a region's map is taken from the continent's map.

## Notes and deviations

- Rich chose on 2026-12-30: the continent's say, which changes what is generated, over drawing a river's width from
  the continent's map and leaving the maps alone; and a commit for this phase on main.
- The gain along a course was not part of that choice. With one figure for the whole of a course, a stream was
  drawn in steps, one at each of the continent's cells, where it had grown evenly before. That showed in a picture
  50 km across of the border between `c1/r9` and `c1/r10` of the seed "demo".
- Measured over the cells with a river in both maps of a pair of regions, within a cell of the continent's of both
  regions. For eight pairs of the seed "demo" at the usual mesh levels, 4,127 cells. Before: 1,853 carrying amounts
  more than a hundredth apart, 391 more than a tenth and 45 more than three tenths, by up to 47%, and 498 that a
  view 300 km across would draw another width. After: none.
- The same for forty pairs of the seed "hydrology" at a world mesh level of 5, 6,428 cells. Before: 2,232, 786 and
  161, and 837 drawn another width. After: 265, 79 and 41, and 85, all of them among the 1,537 cells that are on no
  course. None of the 4,891 on a course differs. A map of the usual size has next to no river off a course.
- A stream that a region's map finds for itself can now join a course that carries less than it does, since the
  course does not take up its water. It is then drawn narrower from there on, and a river may carry less where it
  ends than a river must. That is so for 38 of the 761,355 steps of the rivers of twenty regions of the seed "demo",
  28 of which a view 300 km across would draw narrower, and for 2,037 of 746,531 in the coarser world, where far
  more of a river is off a course. That is in the [backlog](backlog.md).
- A region's map therefore no longer accounts for all of its water. The test of pinned water asks that only of a
  continent's map, and of a region's that a lake spills what the continent's map has it spill.
- Every region's map changes: what its rivers carry, and with that some of its settlements and roads. The
  generator's version is not raised, since no world has been published, and the golden digests are of the world's
  map, which is as it was.
- The `ux` test of settlements took the two smallest villages of a region. The smallest now stands on an island of
  the region that the tab does not show, since a tab is framed on the cap that the region's center and radius
  describe and an island can lie beyond it. The test now takes the two smallest that the tab shows. The framing is
  added to the entry on islands in the [backlog](backlog.md).

## Verification

- `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: a course carrying what the continent's map has, its gain
  along the way, and a lake spilling what the continent's map has it spill.
- Looked at in pictures of the border between `c1/r9` and `c1/r10` of the seed "demo" at the usual mesh levels,
  drawn from both maps before and after: the rivers are where they were and grow as evenly, and a stream starts
  narrower where the continent's map has less water at its head than the region's gathered.
