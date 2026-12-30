# Phase 13: a sign of which way north is

Status: done

Goal: a map shows which way north lies wherever that may be other than straight up, which it may on a globe that has
been turned and, away from its middle, on the flat map of a continent or a region.

Taken from the [backlog](backlog.md) on 2026-12-30.

## Approach

- A view says which way north lies at a position in its image: the direction, clockwise from straight up, of a short
  step along the meridian there, or that the position is a pole, where there is no such direction. A pole counts as
  being at a position when the image shows it within two points of there.
- A map view has a compass at its top right, a child panel 52 points across. Its needle points the way north lies
  at the middle of the view, with an N beyond the red half that points north. With a pole at the middle there is no
  needle, and an N or an S in its place.
- The compass is of the picture that the view shows. While a globe is turned, the picture is a step behind the view,
  and the compass stays with the picture, as the highlight does.
- Every globe has a compass, and so does the flat map of a continent or a region. The flat map of the world has
  none, since north is straight up all over it.
- A click on the compass of a globe turns the globe about the point that faces the viewer until north is straight up
  there. The zoom stays as it is. A flat map does not turn, so a press on its compass is the map's, which it moves.

## Tasks

- [x] `model/render`: `View.NorthAt`, which says which way north lies at a position in an image, and `NorthIsUp`,
      which says whether a projection has north straight up everywhere.
- [x] `ux`: the compass on a map view, and the turn of a globe until north is straight up at its middle.
- [x] Tests: north is straight up on a flat map of the world and at the middle of any other map as it starts, lies
      along the meridian at the middle of a globe however it is turned, lies in no direction at a pole, and leans
      toward the middle meridian to either side of it on a flat map of a continent. A globe that is turned upright
      keeps what faces the viewer. In the app, a flat map of the world has no compass, a globe has one that follows
      it as it is dragged, and a click on it turns north back up.

## Notes and deviations

- Rich chose on 2026-12-30: a compass in a corner of the map, over marks at the poles and a line of text under the
  map; shown wherever north can lean, over every map, only while north leans, and globes only; and that a click on
  it turns a globe until north is up.
- The compass is not part of the picture of a map, so neither an exported image nor the `-render` run mode has it.
- North at the middle of a flat map of a continent leans by no more than a few degrees however far the map is
  moved, and by less on a region's. The compass is there all the same, so that it does not come and go.
- A globe that a click has turned upright is no longer taken to be zoomed to fit, even if it is as it started, so it
  keeps its size when the panel is resized. Fit puts that back.
- The compass has no setting to hide it.

## Verification

- Step 1: `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: the sense in which the angle is measured, the step south where
  one north leaves the globe, the check for a pole, the flat world map being one whose north is straight up, the
  turn upright keeping the middle, the turn upright leaving north up, and the map view showing its compass.
- Looked at in pictures of a headless session: on a globe as it starts, on one that drags have turned and zoomed
  in on, and on the flat map of a continent. The app was not run by hand.
