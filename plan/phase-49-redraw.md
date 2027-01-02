# Phase 49: the land and the lines of a picture drawn sooner

Status: not started

Goal: a view that is moved, turned or zoomed is drawn again in less time, from the maps that it already has, and
with all of its pixels while it is.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by, and phases [23](phase-23-drawing.md) to [27](phase-27-claims.md), which last took time out of
a picture.

## Why

- A picture of 2,200 by 1,400 pixels takes 50 to 200 ms, which is 5 to 20 pictures a second while a view is
  dragged.
- The land is 33 to 77 ms of it on 16 cores. Each pixel is found in the maps of the scene, which takes 94 ns with
  the maps of the continents and 194 ns with 57 coarse maps, as [phase 38](phase-38-between.md) measured, and that
  is most of what a pixel costs.
- The lines are the rest. The coast takes 30 ms from far out and 7 to 15 ms from near, the rivers 8 to 29 ms but
  for the two views of [phase 47](phase-47-mixed.md), the borders 4 to 25 ms and the roads 7 to 32 ms, each worked
  out afresh for every picture.
- [Phase 48](phase-48-first.md) has since handed the rows of the land out a band of eight at a time, which took 2
  to 11 ms off it. The figures to start from are those of its ladder.
- A globe that is being turned is drawn with no more than a million pixels and stretched to fit, as
  [phase 3](phase-3-app.md) left it. Its lines thicken while it turns and go back once the mouse is let go, which
  Rich finds very distracting.

## What Rich has ruled

Said on 2027-01-02, before the phase was started.

- A view is not drawn with fewer pixels, or more coarsely in any other way, while it is dragged. A picture that
  changes as the mouse is let go draws the eye away from the map.
- The same goes for a globe while it is turned, so the smaller picture that it has now is to go.
- A coarser picture is the last resort, for a flat map and for a globe alike. It is taken up only if nothing else
  brings dragging to a speed that can be used, and then Rich is shown the times that are left and decides.

## What to explore

The land:

- How much of a pixel's time is finding it and how much is coloring it, and how often a pixel is in the triangle
  that the one before it was in.
- A row drawn a run at a time: where a row leaves the triangle that it is in can be worked out, and the pixels up to
  there need no search.
- The triangles of the maps drawn onto the picture, and not each pixel looked up, where a view is near enough in
  for a triangle to cover many pixels.
- The arithmetic of a row done several pixels at a time, which the build's `simd` experiment allows.
- What a globe costs with all of its pixels while it is turned, beside a flat map of the same size, and what of the
  above brings it to the speed that the smaller picture has now.

The lines:

- Which part of an overlay's time is working out its lines and which is the canvas filling them.
- The lines of a map kept from one picture to the next at the same zoom, where only the middle of the view has
  moved.
- The lines of a map kept at a few levels of detail, so that a view from far out goes through fewer points than
  [phase 24](phase-24-lines.md) left it.

## Tasks

- [ ] The time of the parts of the land and of each overlay, for the views of the ladder.
- [ ] What could be done, and what it would save.
- [ ] What is a clear win, done, with the pictures of the ladder compared before and after.
- [ ] A globe drawn with all of its pixels while it is turned: `turningPixels` and what `shown` does with it in
      `ux/map_view.go` gone. If the times do not allow it, they are put to Rich, as "What Rich has ruled" has it.
- [ ] `plan/design.md`: "Rendering".

## Done when

- `./build.sh -a` passes.
- The times of the ladder are recorded here, before and after.
- The pictures are the same, or what differs is shown to Rich and agreed.
- No view is drawn more coarsely while it is dragged or turned than once the mouse is let go, or Rich has seen the
  times and agreed that one must be.

## Notes and deviations

None yet.
