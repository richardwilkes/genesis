# Phase 19: a highway that crosses water in its way

Status: done

Goal: a region's stretch of one of its continent's highways is whole wherever the map shows the highway, also where
the finer land has water in its way, so that a highway reaches a city on the coast of a region whose own map is not
shown.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 17](phase-17-handover.md), which holds a stretch at
every cell of the continent's outside its region, and left this end short.

## Approach

- Why it stopped short. The continent's map has land in both of two cells that a highway runs through, and the finer
  land can have a channel of the sea between them, one or two cells wide, that reaches far inland. A stretch went
  from the one cell to the other among the cells near the highway, and failing that by any way over land that is no
  longer than a road may be. Around such a channel there is none, so the stretch was left out from there on. The
  city of the backlog's entry stands on an island of the finer land, 28 km from the highway's cell before it and 134
  km by land.
- It crosses. Where there is no such way over land, a stretch now crosses the water, among the cells near the
  highway. A kilometer of water costs it twenty times what one of level ground does, so it crosses where there is
  the least of it. A region's own roads cross no water, as before.

## Tasks

- [x] `model/gen`: a region's stretch of a highway crosses water that it cannot get around.

## Notes and deviations

- Rich chose on 2026-12-30: crossing the water, which changes what is generated, over having a picture draw the
  continent's line for a step that no map's stretch has; and a commit for this phase on main.
- The same channels cut highways within their own region, which was not in the backlog's entry. There the whole
  stretch between two of the region's cities was missing from the region's map, though the continent's map has the
  highway, since a stretch is held only at its ends within its region and the way around was 1,333 km for the one
  and 1,012 km for the other.
- Counted over the maps of all 97 regions of `c1` of the seed "hydrology" at a world mesh level of 5: 708 ends of
  highways at a cell that a map has the whole of. Before: 6 that no stretch reaches, 2 at the city of the backlog's
  entry, where two highways end, and 4 that are the two ends each of the two highways cut within their region.
  After: none. The four stretches that now cross water do so for one or two cells each.
- It has only been seen in a world that coarse. At the usual mesh levels, none of the 697 such ends of `c1` of the
  seed "demo", the 455 of "hydrology" or the 635 of "roads" was short before, and no stretch of theirs crosses water
  after, so those maps are as they were.
- A region's map changes only where a stretch was missing: the stretch, and what the region's roads make of it. Two
  cities that the stretch now joins get no other road. The generator's version is not raised, since no world has
  been published.
- The test of roads asked that no road have a cell under water. It asks that of the roads that are not a stretch of
  a highway.

## Verification

- `./build.sh -a` passes.
- With either taken out, a test fails: a stretch crossing water that it cannot get around, and water costing more
  than land.
- Looked at in pictures of the map of `c1/r26` of the seed "hydrology" at a world mesh level of 5, around the city
  of `c1/r55` that the backlog's entry is about, before and after: the highway from the south-west ended on the
  shore of the mainland, a cell of the continent's short of the city on its island, and now crosses the channel
  between them to the city.
