# Phase 16: water that meets across a border

Status: done

Goal: the maps of regions that meet have the same water near where they do: their hollows filled to the same
heights, and their rivers in the same cells.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 14](phase-14-neighbors.md), which gave the maps of
neighbors the same heights and the same courses of their continent's rivers, and left the rest of their water to
each.

## Approach

- Why they differed. A region's map kept the way that the continent's water runs from one of its cells to the next
  only for a flow of 20 m³/s or more. The rest drained over the finer relief, which in flat country is a mass of
  small hollows. A flood fills a hollow to its lowest way out, wherever that leads, and each map's flood ends at the
  map's own edge, where every cell is a way out. So two maps filled the same hollow to different heights and sent
  its water different ways, and a stream that one of them had as a river the other might not.
- Every course is kept. A region's map keeps the course from every cell of the continent's land, whatever it
  carries. Off a course, a cell's water then has no further to go than the next course, a lake or the sea, all of
  which both maps have alike.
- The parent says where a river runs. Each map gathers its own water, and takes what comes from beyond its edge as
  the continent's map has it, so two maps do not have quite the same flow in a cell. On a course, whether there is a
  river now goes by what the parent's map has leaving the cell that the course starts from. Off a course it goes by
  the map's own water as before, and a river runs on down whatever it joins.
- Only the land beside the edge drains off it. The water that rises from a cell at the edge of a region's map
  reaches no further than the cells nearest to the continent's cell that it is nearest to, or to one beside that.
  What lies further in drains to what the map shows. Should that leave land that only the edge could have drained,
  a second flood drains it to what lies between.

## Tasks

- [x] `model/gen`: a region's map keeps every course of its continent's, a river on a course goes by the parent's
      map, and only the land beside the edge of a region's map drains off it.

## Notes and deviations

- Rich chose on 2026-12-30: every course kept, over courses kept from 5 m³/s up, which is what makes a river on a
  region's map and would have left the hollows to fill as they did; and a commit for this phase on main.
- The rule for the edge was not part of that choice. With every course kept and nothing more, the pair of regions
  that the test has still filled a plain to 131.6 m in one map and to 135.3 m in the other: the edge of the first
  lay beyond the plain, across the ring of its halo where the detail fades, and drained it.
- Measured near the borders of every pair of the regions of `c1` that meet, for the seed "hydrology" at a world
  mesh level of 5, over 283,912 cells that both maps of a pair have within a cell of the continent's of both
  regions. Before: 7,502 at different heights, by up to 10.7 m, 3,019 draining to a different cell, and 1,187 of
  17,251 cells with a river having it in one map only. With every course kept: 436, by up to 3.7 m, 427, and 385 of
  17,662. With the parent's say as well: 124 of 21,844 for the rivers. With the rule for the edge too: 31, by up to
  3.7 m, 156, and 87 of 21,826, of which 82 are off any course.
- The same for six pairs of regions of the seed "demo" at the usual mesh levels, over 67,103 cells. Before: 4,457
  at different heights, 2,129 draining to a different cell, and 81 of 1,448 river cells in one map only. After: 1,
  by half a meter, 8, and none of 1,395.
- No lake differed near a border before or after, among 837 cells of lakes in the first measure.
- A map of the usual size has next to no river off a course: 45 of the 50,424 cells of the rivers of `c1/r3` of the
  seed "demo", and none of those of `c1/r8`. A world as coarse as the tests use has more, since there is more land
  between its courses, and those are most of what still differs there.
- How much a stream carries still differs: in 15,729 of the 283,912 cells by more than a hundredth. A river can
  therefore be drawn a little wider on one side of a border. That is in the [backlog](backlog.md).
- Keeping all water near where it fell was tried, with the water of every course, lake and stretch of coast held to
  the cells about it as that of the edge is. It left cells that nothing could reach, and the flood that then
  reached them filled land by up to 54.5 m in one map and not in the other.
- Every region's map changes, and with its rivers its settlements and roads. A continent's map changes a little,
  since the parent's say on a course holds for it too. The generator's version is not raised, since no world has
  been published, and the golden digests are of the world's map, which is as it was.
- A region's hydrology stage takes longer: 713 ms for `c1/r3` of the seed "demo", against 472 ms. The wandering of
  a course is now worked out once for a cell and not at each step of each search, without which it took 1.1 s.
- The test of pinned water asked that no river carry less than a river must. A river on a course may now, if the
  parent's map has enough where it starts.
- Rivers at the usual mesh levels look much as they did, in pictures of `c1/r3` before and after: the same
  network, with the smaller rivers taking other ways between the same places.

## Verification

- `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: every course being kept, the parent's say on a course, a
  river running on down what it joins, water from the edge being kept to the land beside it, the second flood, and
  that flood being free to go anywhere.
- Looked at in pictures of the border between `c1/r1` and `c1/r13` of the seed "demo" at the usual mesh levels,
  drawn from both maps before and after: a river that stopped at the border now runs on across it into the rivers
  of the other map, and one that ended in open country now reaches them.
