# Phase 14: neighbors shown on demand

Status: in progress

Goal: a view of a continent or a region draws the maps of the neighbors that are in view, in place of the parent's
coarser map, and the neighbors agree with it along the borders they share.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 11](phase-11-limit.md), whose limit on the regions
kept the neighbors count against, and [phase 12](phase-12-cache.md), whose cache they are read from.

## Approach

- Generation. The detail that a map adds to its parent's heights comes, around each of the parent's cells, from the
  seed of the sibling whose cell it is, and from the parent's seed around a cell that is no sibling's. A cell
  therefore has the same height in the map of every sibling that has it, and where two siblings meet the detail of
  the one gives way to that of the other. Only the outermost ring of a map's halo differs, where the detail fades out.
  The shores of the parent's lakes and the courses of its rivers follow the parent's seed, so they too come out
  alike. What a map works out for itself, its smaller streams and lakes, may still differ from its neighbor's.
- Drawing. A picture is drawn from a map, the siblings given with it and the maps above. Each part of the parent
  is drawn from the sibling whose own it is or, failing that, from the one that reaches furthest over it.
- The app. A view asks for the maps of the siblings that it shows, nearest the middle first, when the Neighbors
  check box of its toolbar is on. They count against the limit on the regions kept, and none is asked for that
  there is no room for.

## Tasks

- [x] `model/gen`: heights and pinned water that the maps of siblings have alike where they overlap.
- [ ] `model/render`: a picture, its overlays and what is said of a point drawn from a map and its siblings.
- [ ] `ux`, `model/settings`: the siblings in view asked for on demand, within the limit, and the Neighbors check
      box.

## Notes and deviations

- Rich chose on 2026-12-30: that the seeds of neighbors blend in generation, over detail from the parent's seed alone
  and over blending the pictures only; a Neighbors check box in the toolbar that is on to begin with; and a commit
  for each of the three parts.
- Rich also chose that continents blend with the continents near them as regions do, over keeping continents
  independent of one another. Generating a continent afresh therefore generates again each continent within six
  world cells of it, along with its regions, whose borders and numbers may change with their land.
- Every continent's and region's map changes with this, so the worlds of every spec do. The generator's version is
  not raised, since no world has been published.
- A node's map now notes the seed of each sibling whose detail it takes, so a change to one of those seeds has it
  generated again, and the maps kept on disk for it are no longer taken.
- A cell of the sea takes after the sibling beside it, not the parent's seed, so that the detail of a coast is of
  one piece as it was. Only sea with no land beside it follows the parent's seed.
- The detail no longer fades over two rings of the halo but over the outermost one, so that the maps of siblings
  agree over all that either draws. A map is the plain parent's surface there, blended with its own.
- The detail of pinned shores and courses follows the parent's seed, where it followed the node's. Generating a node
  afresh still moves its courses, since they go by its heights.
- With the shores changed, the continent that the tests use had a hollow beside a pinned lake become a lake of one
  cell that spilled straight into the pinned one, which the drainage check refuses. That could happen before this
  phase. Such a hollow is now part of the lake.
- A map from the cache holds again the lists of cells of the lakes and rivers that its names tier names, which the
  generated map shares with its terrain tier. The test of the cache allowed no more memory than the generated map
  takes, and passed only for as long as the slack in the generated map's lists was the larger. It now allows a
  hundredth more.
- Measured on the seed "hydrology" at a world mesh level of 5: over 40 pairs of regions that meet, every height is
  the same in both maps after the refine stage wherever both have the detail in full, and all 119 stretches of the
  continent's rivers near a border run through the same cells in both. After hydrology some heights differ by up to
  a few meters, where each map has filled a hollow to its own level.
- The tests of other packages that relied on what one seed's world happens to hold now choose what they need: a
  region with no islands, a region with another's land beside it, and a village that the tab shows. Those of
  `model/gen` that name a region or a seed name another, which has the lake, the steep land or the roads they check.
- The test of the highways asks that nearly all the cities on the same land as the largest be joined to it by road.
  That does not hold of every continent, before this phase or after it: where a land narrows to a neck, a road
  between cities on either side of it would be too long to build. The test moved to a seed whose continent has it.
- Two choices have no test: that detail blended from more than one sibling is made as rough as that of one alone,
  and that the sea takes after the sibling beside it. Neither bears on whether siblings agree, and a test of either
  would have to work the heights out again as the stage does.

## Verification

- Part 1: `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: the detail of a sibling's cells coming from that sibling's
  seed, the courses of pinned rivers following the parent's seed, the fade in the outermost ring of the halo, a
  hollow beside a pinned lake joining it, and a map noting the seeds of only the siblings with a say in it.
