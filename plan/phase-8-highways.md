# Phase 8: roads between regions

Status: done

Goal: a continent's cities are joined by highways, and the map of a region has them where the continent's map does,
so that the roads of neighboring regions meet.

Taken from the [backlog](backlog.md) on 2026-12-29. See the notes of [phase 5](phase-5-regions.md), which left a
region's roads to stop at its own settlements.

## Approach

- A continent's pipeline gains a stage, `highways`, after the cities are placed. It joins the cities as a region's
  roads join its settlements: two are joined if no third lies between them, each highway takes the cheapest way over
  the continent's cells, the busiest links are laid first so that the lesser ones join them, and one that would be
  too long for the straight line between its ends is not built. None crosses the sea. Every one of them is a highway.
- A region's roads stage first lays the stretches of those highways that its map shows, which is every step that the
  map has both cells of and the whole of one. A stretch is held at the first and the last of its cells that are dry
  land on the map, and at the cells on either side of each border between regions that it crosses, so the maps of two
  regions agree on where a highway passes from the one to the other. Between those cells it finds its own way over
  the finer land, among the cells that are nearest to a cell of the continent's that the highway runs through or to
  one beside it.
- A highway ends at the settlement that its city is on the region's map, which may be a cell or so from where the
  continent's map has the city.
- The region's own roads are laid after the highways, so they join them where they can. Two of the region's cities
  that a highway already joins get no second road. A stretch of a highway stays a highway whatever it carries within
  the region, and the region's own roads are classed against each other alone.
- A map draws the highways of the continent beyond its own roads, as it draws the continent's land beyond its own.

## Tasks

- [x] `model/gen`: the `highways` stage of a continent, and `Road.Parent`, which says which highway a stretch is of.
- [x] `model/gen`: a region's roads stage holds the continent's highways before it lays the region's own roads.
- [x] `model/render`: the roads overlay draws a continent's highways, and on a region's map draws them from where
      the region's own stretch of each leaves off.
- [x] `ux`: the progress text of the new stage.
- [x] Tests: a continent's highways are checked as a region's roads are, a region's map has a highway at both cells
      of a border it crosses and ends it at the region's city, and the overlay draws the continent's highways beyond
      the region's roads and not over them.

## Notes and deviations

- The continent `c1` of the seed "demo" has 171 cities and 346 pairs to join. 28 of those pairs are parted by the
  sea and 8 more would need too long a way, which leaves 310 highways of 265,000 km between them, the longest of
  2,680 km. Every city can be reached from every other on the same land.
- That does not hold everywhere. The limit on a road's length applies to a highway as it does to a road, so two parts
  of one land that are joined only by a long way around, such as an ice cap, have no highway between them. Nothing
  joins such pieces up, as nothing does for a region's roads.
- The stretch between two cells that it is held at keeps to the cells nearest the highway's own on the continent's
  map and the ones beside those. Should the finer land have water in the way, it may go further afield, and if there
  is still no way that part of the highway is left out. Over the 36 regions `c1/r1` to `c1/r12` of the seeds "demo",
  "alpha" and "tern" neither happened once.
- A stretch is not held at a cell that is under water on the region's map. If that is a cell beside a border, the
  highway crosses the border wherever the way between the cells it is held at takes it.
- The maps of two regions agree on a highway at the border between them, not on the way it takes on either side:
  each map has the land beyond its own region differently from the map of the region whose land that is, as it has
  that land's lakes and rivers differently.
- The traffic that classes a region's own roads goes by the roads that have a settlement at each end. A stretch of a
  highway that leaves the region has none at the far end, so it takes no part.
- Distances inside the search for a road's way are now taken straight through the planet and not over its surface,
  which is never longer, the same to within a part in ten million from one cell to the next, and much quicker to
  work out. The search is about two fifths quicker for it. A road's length is still measured over the surface.
- The `highways` stage takes 0.84 s for the continent `c1` of the seed "demo". A region's roads stage takes 0.87 s
  for `c1/r3` and 0.64 s for `c1/r8`, the highways included, against 1.2 s and 1.05 s before this phase.
- The roads of every region changed, since the highways are laid first and the search measures differently. Nothing
  has been published, so the version of the generator stays as it is.
- The test of a map's roads counted the places that can be reached from the largest against all of the map's places.
  It now counts them against the places on the same land as the largest, since a continent has many lands.

## Verification

- Step 1: `./build.sh -a` passes.
- Steps 2 and 3: `-render` drew the continent `c1` and the regions `c1/r3` and `c1/r8` of the seed "demo", whole and
  close up at the edge of each region's own map. The continent has a web of highways between its cities. On a
  region's map each highway runs on without a break from the region's own stretch of it into the continent's, and
  the region's roads join the highways. Two runs for `c1/r3` give the same file byte for byte.
