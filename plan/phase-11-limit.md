# Phase 11: a limit on the regions kept

Status: done

Goal: the maps of the regions that are kept take no more than half of the machine's memory between them, however
many regions have tabs open.

Taken from the [backlog](backlog.md) on 2026-12-30. See the notes of [phase 5](phase-5-regions.md), which had the app
keep the map of every region whose tab is open, with nothing to limit how many that is.

## Approach

- The limit is half of the memory the machine has, and never less than 2 GB. It is for the regions of every open
  world together. `model/memory` asks the system how much memory there is.
- The atlas says how much it holds for a node: its map, and what it keeps of the map from before the spec was last
  changed, with what the two share counted once. The world's document asks for that each time a region's map is
  generated.
- A region whose tab is in front of the others it is stacked with is always kept. While the regions take more than
  the limit between them, the others are let go, starting with the one whose tab was in front the longest ago.
- A region that is let go keeps its tab. The world's document no longer keeps its map up to date, the atlas forgets
  it, and the tab shows the continent's map framed on the region, as a tab does that has just been opened. When the
  tab is next in front, the map is generated again.
- The limit is applied whenever a document is opened or closed or a map is generated, and whenever the keyboard
  focus moves, which it does when a tab is brought to the front.

## Tasks

- [x] `model/memory`: how much memory the machine has, for macOS, Linux and Windows.
- [x] `model/gen`: `Atlas.Size`, which says how much the atlas holds for a node.
- [x] `ux`: the regions in front are kept, the others are let go while the limit is exceeded, and a map view lets
      go of the map that its last picture was of.
- [x] Tests: the atlas counts once what a node's maps share. Of three regions with tabs open and room for two, the
      one that was in front first is let go and nothing still holds its map, the one in front is kept though it
      alone is over the limit, and a tab whose region was let go has its map again once it is in front.

## Notes and deviations

- Rich chose the limit on 2026-12-30: half of the machine's memory, never less than 2 GB. An eighth of it, 2 GB,
  4 GB and a count of four regions were offered. He also chose that a region over the limit keeps its tab, over
  closing the tab and over refusing to open another.
- Measured on the seed "demo": its four continents have 189 regions, whose maps take 34 to 697 MB each and 265 MB
  on average, which is 208 bytes a cell, and 50 GB between them. With its continent's map there, a region takes
  0.1 to 2.9 s to generate. The limit on this machine, which has 128 GB, is 64 GB, so every region of "demo" can be
  kept. On a machine with 16 GB it is 8 GB, which is about 30 regions of the average size or 11 of the largest.
- `Atlas.Size` gives 697 MB for `c1/r1`, the same after the region is renamed, and 1,395 MB after it is generated
  afresh, when the map from before is kept for undo. Each figure matches the growth of the heap, and takes 0.2 ms to
  work out.
- In the app, with "demo" open along with `c1` and its three largest regions, the heap is 2,493 MB. With the limit
  set to 1 GB and the world's tab brought to the front, the two regions that were in front first are let go and the
  heap is 1,117 MB. Bringing the tab of `c1/r1` back to the front shows its map again 3.5 s later.
- Not counted: the maps of the world and of its continents, which are kept as before and take 54 MB and 1.1 GB for
  "demo", a map that is still being generated, the pictures, and what drawing works out for a map, which is 16 bytes
  a cell.
- The regions in front are kept whatever they take, so several panes that each show a large region can exceed the
  limit.
- The towns and villages of a region that is let go leave the navigator, and its cities stay, as for a region that
  has never been opened.
- A tab whose region was let go shows its last picture when it comes back to the front, then the continent's map,
  then the region's own once that is generated.
- A map view kept the map that its last picture was of until it drew another, which a view behind another tab does
  not do. The test for a map that is let go found it, and `MapView.SetMap` now lets go of that map.
- A region whose generation was canceled and that still has an older map can be let go like any other, and is then
  generated again when its tab is next in front.
- `memory.Physical` was run on macOS only. For Linux and Windows it was built and vetted, not run. Where the system
  does not say how much memory there is, the limit is 2 GB.
- `golang.org/x/sys`, which was an indirect dependency, is now a direct one.
- The limit is not a setting.

## Verification

- Step 1: `./build.sh -a` passes.
- The measurements above come from tests that were not kept. They generated every region of "demo" in turn, and
  compared what the atlas said each took with the growth of the heap.
- The app was not run by hand.
