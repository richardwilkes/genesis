# Phase 37: a legend of distance on a view

Status: done

Goal: a view can be given a legend that says how far it is across a length of its map, so that the scale of what is
in view can be told at a glance.

Taken from the [backlog](backlog.md) on 2026-12-31. See [phase 36](phase-36-units.md), whose units the legend is in,
and [phase 13](phase-13-north.md), whose compass it is drawn as.

## Approach

- A view says what legend it has room for: the longest line of no more than a given length that stands for a round
  distance, which is 1, 2 or 5 times a power of ten. The distance is in kilometers, or in miles in US customary units,
  and in meters or feet where it is less than one of those.
- The scale is taken at the middle of the view, from how far apart on the sphere the points are that the image
  shows a pixel to either side of there. That is across the image and not up it, since the legend is a level line,
  and the two differ on the flat map of the world away from the equator.
- A map view draws the legend at its bottom left, over the map: a line of no more than 120 points with its ends
  turned up, and the distance over it, on a face like the compass's. It is drawn each time the panel is, from the
  view as it is, so it follows a zoom without waiting for a picture of the new view.
- The toolbar of a view has a Scale box that turns the legend on and off, beside the Globe box. As with the rest of
  the toolbar, what it is set to is what the next view starts with, and New View starts with what the view in front
  has. A view has none until it is turned on.

## Decided by Rich

Asked through the question dialog on 2026-12-31.

- The legend is in a corner of the view, as the compass is, and not part of the picture.

## Tasks

- [x] `model/render`: `View.Legend`, which gives the length of a legend and the distance that it stands for.
- [x] `ux`, `model/settings`: the legend on a map view, the Scale box of the toolbar and the setting that a new view
      starts with.
- [x] Tests: the legend is the longest round distance that fits, in kilometers or miles by the units and in meters
      or feet for less than one of those, goes by the distance across a pixel and not up it, and is not given where
      the view shows nothing at its middle. In the app, a view has no legend until the Scale box gives it one, the
      legend gives a shorter distance as soon as the view is zoomed in, it is in miles once the settings have US
      customary units, and a view opened later starts with it.
- [x] `plan/README.md` and `plan/design.md`: the legend.

## Notes and deviations

- The legend is not part of the picture of a map, so neither an exported image nor the `-render` run mode has it.
- It is true at the middle of the view. On a globe that is zoomed out, and on the flat map of the whole world, a
  length elsewhere stands for more or for less: the toolbar's tooltip says where it holds.
- It is at the bottom left of the panel, which on the flat map of the whole world is below the map, as the compass
  is above it.
- It is drawn by the map view and is not a panel of its own, as the compass is, so that the mouse over it is still
  the map's: it can be dragged and zoomed through, and the line below the map goes on describing what is under it.
  It therefore has no tooltip.
- The box is called Scale, and not Legend, which could as well be one of what the colors of a style stand for.
- No view gets as far in as a legend of less than a meter or a foot. One would be given as a decimal fraction.
- A change of units marks every map view to be drawn again. Nothing pins that: the window is drawn again in any
  case, since its inspector is made again.

## Verification

- `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: the scale being taken across the image, the legend being of
  the view and not of its picture, the legend going by the units of the settings, and the Scale box being what a
  later view starts with.
- Looked at in pictures of a headless session: "5,000 km" below the flat map of a world as it starts, "2,000 km"
  over the map once it is zoomed in three times, and "2,000 km" at the bottom left of a globe, each of the length
  that the scale of its view comes to. The app was not run by hand.
