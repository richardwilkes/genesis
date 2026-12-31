# Phase 20: a tab that shows its node's islands, and neighbors found by theirs

Status: done

Goal: the tab of a continent or a region shows all of its land to begin with, islands and all, and the map of a node
beside it is asked for when the view shows an island of that node, not only when it shows its mainland.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 14](phase-14-neighbors.md), which shows the maps of the
nodes beside a tab's own.

## Approach

- What was missing. A continent and a region each had one cap, a center and a radius, that describes the mainland
  alone. A tab was framed on it, and a node beside the tab's own counted as in view when the view showed any of it.
  An island beyond the cap was therefore outside what its own tab showed to begin with, and brought no map when it
  was all of a neighbor that was in view.
- A cap for each island. A continent and a region now also have a cap for each of their islands, which holds the
  whole of the island. A node beside a tab's own is in view if the view shows the cap of its mainland or of one of
  its islands at 48 points across or more, as the mainland alone had to be. An island smaller than that brings no
  map, since the map would add nothing that the one above it does not show.
- An extent. A continent and a region also have an extent, a cap that holds all of their land. It is the mainland's
  cap if no island lies beyond that, and otherwise close to the smallest cap that holds every cell: its middle starts
  at the mainland's and is moved 256 times, a shorter way each time, toward whichever cell is then farthest from it.
  A tab is framed on the extent, selecting a node in the navigator brings the extent into view, and the `-render` run
  mode frames a node on it.

## Tasks

- [x] `model/sphere`: a cap, and the cap that encloses a set of points.
- [x] `model/gen`: a continent and a region have a cap for each island and an extent.
- [x] `ux`: a tab is framed on its node's extent, and a neighbor is in view by its mainland or an island.
- [x] `model/render`: the `-render` run mode frames a node on its extent.

## Notes and deviations

- Rich chose on 2026-12-30: a tab frames all of its node's land, over taking in islands only up to twice the
  mainland's frame and over leaving the frame on the mainland; and a commit for this phase on main.
- Counted before, over the worlds of the seeds "demo", "hydrology" and "roads" at the usual mesh levels: 163 of 568
  regions and 15 of 16 continents had land outside what their tab framed. For `c4/r11` of "demo" that was 7,868 of
  its 15,170 cells, since the region is a group of islands.
- Counted after, over "demo" and "roads": no cell of any continent or region lies outside its extent, and no extent
  is more than 0.2% wider than the smallest that a search 80 times as long finds. The extents of the 11 continents
  are 1.02 to 1.80 times as wide as their mainland's cap. Of the 379 regions, 238 keep the cap of their mainland.
  Of the rest, 42 have an extent that is narrower than it by 1% or more, and by as much as 15%, 5 have one within
  half a percent of it, and 94 have a wider one: 43 by more than half, 24 by more than double, and the widest by 5.9
  times, for an island 5,000 km from the middle of a mainland that reaches 460 km from there.
- The dialog said that 71% of regions would open as they did. It is 63%, since an island that lies beyond the cap of
  the mainland but within the margin that a tab frames around it counted there as inside. Such a region now has an
  extent of its own, most often a narrower one.
- A neighbor may now be asked for that was not, which takes time and counts against the limit on the memory of
  regions' maps, as any neighbor does.
- The golden digests of the partition and names stages are recorded again, since a continent holds more. The
  generator's version is not raised, since no world has been published.
- The test of settlements again clicks the region's two smallest, as it did before [phase 18](phase-18-flow.md),
  when the smallest came to stand on an island outside what the tab framed and the test was changed to pick two that
  were shown.

## Verification

- `./build.sh -a` passes.
- With each taken out, a test fails: the islands' caps in the view of neighbors, the least width that an island must
  have there, the caps of a continent's and a region's islands, an extent that holds the islands, an extent that is
  the mainland's cap when nothing lies beyond it, the search for the smallest cap, and a tab framed on the extent.
- Looked at in pictures of the map of `c4/r11` of the seed "demo", framed as before and as now: before, the picture
  showed the largest island of the group and little else, and now it shows them all, out to one some 3,700 km to the
  south-east.
