# Phase 22: a town or a village added to a neighbor from the map

Status: done

Goal: the contextual menu of a region's tab offers a village, a town or a city on the land of a region beside the
tab's own whose map is shown, as it does on the tab's own region.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 14](phase-14-neighbors.md), which shows the maps of the
regions beside a tab's own and left the menu as it was, and the notes of [phase 5](phase-5-regions.md), which gave
the menu its rule.

## Approach

- The rule was that the menu offers the kinds of settlement that the map shows where the mouse is, so that nothing
  is added that is not then seen. It went by whether the land is that of the tab's own region, which was the only
  land with towns and villages on it until a tab could show the maps of the regions beside its own.
- It now goes by whether the tab shows the map of the region whose land the mouse is on, be that the tab's own or
  one beside it. Such a region is offered a village, a town and a city. Any other is offered a city alone, as
  before: a region beside the tab's own whose map is not there, which is drawn from the continent's map, and every
  region on the tab of a continent or of the world.
- The region is the one that the continent's map has the point in, whichever map draws the point, as the readout
  has it.

## Tasks

- [x] `ux`: the menu offers every kind of settlement on the land of a region whose map the tab shows.

## Notes and deviations

- Rich was not asked to choose between this and offering every kind on the land of any region beside the tab's own,
  shown or not. The second would add a village that the tab does not then show, which is what the rule of phase 5
  was there to prevent.
- What follows the choice of an item is what followed a city added there, or a village removed: the map of the
  region beside the tab's own is no longer up to date, so it is let go and asked for again as any neighbor is. Its
  land is drawn from the continent's map until it is back, with the new settlement on it. The navigator selects the
  new settlement at once and the map rings where it is to be.
- A town or a village added to a region beside the tab's own has neither the continent's map nor the tab's own
  generated again.
- The rule is the readout's, which a test can ask without a headless session. No test opens the menu on the land of
  a region beside the tab's own. The test of settlements opens it on the tab's own region.

## Verification

- `./build.sh -a` passes.
- With either taken out, a test fails: every kind being offered for a region whose map is beside the tab's own,
  and a city alone for a region that the tab has no map of.
- Looked at in pictures of a headless session of a world of the least mesh level, in a test that was not kept: on
  the tab of `c1/r1` of the seed "world" with three neighbors shown, the menu on the land of `c1/r127` has the three
  items, and choosing the first adds a village `p1` to that region at the cell under the mouse, which the navigator
  selects, the inspector shows and the map rings. The app was not run by hand, and not on a world of the usual
  size.
