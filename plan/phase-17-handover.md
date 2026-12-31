# Phase 17: highways across a region that has no map

Status: done

Goal: a highway that is drawn from the maps of two regions is whole, and drawn once, wherever the one map takes it up
from the other, also where that is in a region between them whose own map is not shown.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 8](phase-8-highways.md), which gave a region's map
its stretch of each of the continent's highways, and [phase 14](phase-14-neighbors.md), which draws a highway from
the maps of neighbors.

## Approach

- Why they did not meet. A region's stretch of a highway finds its own way over the finer land, and was held to the
  continent's cells only at its two ends and on either side of each border that it crosses. A picture draws a
  stretch as far as the first cell it is held at that another map is nearer to. The map of a region reaches three
  cells beyond the region, so the maps of two regions that lie within six cells of each other overlap. Where a third
  region lies between them there, the cell at which the one map becomes the nearer is in that region, where neither
  stretch was held. The first map drew its stretch on to the next cell that it was held at and the second began at
  another, which left a gap between the two.
- Held at every cell beyond. Outside its own region, a stretch now passes through every cell that the continent's
  map has the highway in, but for those that the finer land has under water. Within the region it is held as before,
  at its ends and beside the border. So wherever one map takes a highway up from another, both stretches pass
  through the cell where it does.
- A step from a cell at the rim. No map is the nearest to a cell that none has the whole of, which the first or the
  last cell of a stretch may be. Each map drew the way on from such a cell, so a step that two maps have was drawn
  from both, along two lines. It is now drawn from the map that is nearest to the cell at its other end.

## Tasks

- [x] `model/gen`: a region's stretch of a highway is held at every cell of the continent's outside the region.
- [x] `model/render`: the way on from a cell of a highway that no map has the whole of is drawn from one map.

## Notes and deviations

- Rich chose on 2026-12-30: a stretch held at every cell outside its region, which changes what is generated, and a
  commit for this phase on main.
- The step from a cell at the rim was not part of that choice. It showed once the ends of the parts drawn were
  counted: two lines over one step of the continent's, in the same unshown region.
- Counted over every pair of the regions of `c1` whose maps both have some of a highway, for the seed "hydrology"
  at a world mesh level of 5: 138 pairs, with 302 places where a highway passes from the one map to the other.
  Before: 7 ends of the parts drawn that nothing met, and 9 pairs of parts that shared more than the cell where
  they meet. After: 1 and 6.
- The same for ten groups of twelve regions that lie together, of the 85 of `c1` of the seed "demo" at the usual
  mesh levels: 174 pairs, some of them counted in two groups, with 465 such places. Before: 14 ends that nothing
  met, and 10 pairs of parts that shared more. After: none and 6.
- The end that is left is of a highway to a city on the coast of a region with no map. The neighbor's finer land
  has water around the city's cell, so its stretch cannot reach it and stops a cell short, where it stopped four
  short. That is in the [backlog](backlog.md).
- The pairs that are left share little. A stretch that must pass through a cell may come into it and leave it by
  the same finer cell, and then the two maps that meet there each draw that one step. And a stretch may run back to
  its region's city along the very cells that the neighbor's stretch came by, which draws one line twice. Both were
  so at a border before.
- Outside its own region a stretch now turns at each of the continent's cells, as the continent's own line does,
  where it wandered freely from the border to the edge of the map. That shows on a tab whose neighbors are not
  drawn, and in a region whose map is not loaded.
- Every region's map changes where a highway leaves the region: the stretch, and the region's roads that join it.
  The generator's version is not raised, since no world has been published, and the golden digests are of the
  world's map, which is as it was.
- The roads stage takes as long as it did, for three regions of the seed "demo" run twice each: 672 and 687 ms for
  `c1/r3` against 678 and 692 ms, 1.116 and 1.122 s for `c1/r6` against 1.105 and 1.121 s, and 532 and 530 ms for
  `c1/r34` against 528 and 542 ms.

## Verification

- `./build.sh -a` passes.
- With either part taken out, a test fails: a stretch being held at the cells outside its region, and the way on
  from a cell at the rim going by the cell after it.
- Looked at in pictures of the seed "demo" at the usual mesh levels, drawn from the maps of two regions before and
  after: highway 128 between `c1/r6` and `c1/r30`, which had a gap of a cell in the region between them, and highway
  79 between `c1/r34` and `c1/r54`, which stopped seven cells short of where the second map took it up. Both are
  now whole.
