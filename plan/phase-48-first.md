# Phase 48: the first picture of a new map drawn sooner

Status: not started

Goal: a view that is given maps which have not been drawn before shows them in little more than the time of any
other picture.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The first picture with new maps takes four or five times what the next one does: 565 ms with 57 coarse maps of
  level 11, 426 ms with 25 of level 12 and 418 ms with the maps of 10 regions, against 186, 113 and 105 ms. It is
  what is waited for each time a view is zoomed in a step.
- A map is made ready the first time that it is drawn: how each cell is lit, where its coast and its lakes run, its
  borders, its roads and its rivers as lines, and what of its parent it covers. A scene then works out which of its
  maps draws each triangle.

## What to explore

- What each of those takes for a region's map, for a coarse map and for a continent's, and which run on one core.
- The maps of a scene made ready at once, each on a core of its own, where they are now made ready as the picture
  comes to them.
- A map made ready as it arrives, by what read or generated it and not by the first picture of it, so that the
  picture is not what waits. The work is the same and the view is no longer held up by it.
- Only what the view shows made ready: a coarse map has no rivers or roads, and a view that is far out draws none of
  a region's lesser lines.
- What a scene works out afresh when one map is added to it, which is every time a coarse map or an overview
  arrives.

## Tasks

- [ ] The time of each part of making a map and a scene ready, for the three views above.
- [ ] What could be done, and what it would save.
- [ ] What is a clear win, done, with the pictures compared before and after.
- [ ] `plan/design.md`: "Rendering", and "App" if maps are made ready as they arrive.

## Done when

- `./build.sh -a` passes.
- The time of the first picture in the three views is recorded here, before and after, with the time from a map's
  arriving to its being shown if that is what changed.
- The pictures are the same.

## Notes and deviations

None yet.
