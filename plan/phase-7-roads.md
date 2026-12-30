# Phase 7: roads that wander

Status: done

Goal: a road across a plain no longer looks drawn with a ruler.

Taken from the [backlog](backlog.md) on 2026-12-29. See the visual review of [phase 5](phase-5-regions.md), which
left the straight roads alone.

## Approach

- A road takes the cheapest way over the land, and on a plain every way of the same length costs the same. What a
  stretch of road costs now also varies for no reason that the map shows, as the going does for the courses that a
  map's water is held to: in patches of country up to 60 km wide, where it costs up to twice as much again, and from
  one cell to the next, where it costs up to three times as much again. A road bends toward the easier going.
- The same going holds for every road of a region. It comes from the roads stage's seed, so generating a region
  afresh changes it.
- What it costs to cross a river varies with the going as the rest does, so that a road is no readier to cross one
  than it was.

## Tasks

- [x] `model/gen`: the cost of a stretch of road varies from patch to patch and from cell to cell. A test checks that a
      road across level land no longer keeps to the line between its ends.

## Notes and deviations

- A road on a plain was not one straight line but two or three, each along a line of the mesh, with a corner of 60°
  between them: of the ways of equal length the search took one with few turns. That is what made the roads look
  ruled where several met.
- The patches alone made it worse. The cheapest way over cells through going that changes smoothly keeps to the lines
  of the mesh for as long as it can and then turns by 60°, so the roads wandered in straight stretches with sharp
  corners. It is the going that changes from each cell to the next that lets a road leave those lines, and it has to
  be the stronger of the two: at half the strength of the patches the corners still showed.
- The going never makes a stretch cheaper than the land does. The search steers by the least that the rest of the way
  can cost, and that least is as it was.
- A road along a line of the mesh, which was the shortest way there is, is 7 to 15% longer. Counted for the regions
  `c1/r1`, `c1/r3`, `c1/r5` and `c1/r8` of the seed "demo", which have 73 to 396 roads, the roads of a region are 4 to
  6% longer between them, none is lost to the limit on a road's length, and they share about as much of their way as
  they did.
- The roads stage takes a quarter to two fifths longer, 1.2 s against 0.95 s for the region `c1/r3` of the seed "demo"
  and 1.05 s against 0.75 s for `c1/r8`: the search looks further afield, since what the rest of the way costs is
  further above the least it can.

## Verification

- Step 1: `./build.sh -a` passes.
- Steps 2 and 3: `-render` drew the regions `c1/r3` and `c1/r8` of the seed "demo" in the biome style before and
  after, whole and close up. The roads bend as they cross the plains, at every scale down to that of the cells, and
  none runs straight for long. Two runs for `c1/r3` give the same file byte for byte.
