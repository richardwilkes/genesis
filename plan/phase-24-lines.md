# Phase 24: fewer lines for the canvas to stroke

Status: done

Goal: the coastline, the rivers and the roads of a picture give the canvas fewer lines to stroke, and what is out of
sight costs less to pass over.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 23](phase-23-drawing.md), which left the canvas
stroking the lines in view as most of the time that a picture with neighbors takes.

## What was measured

As in phase 23: the region `c1/r1` of the seed "demo" at the usual mesh levels, on 16 cores, a picture being the base
layer and all five overlays. Each time is of the picture alone and then with the neighbors shown. The third view is
drawn with thirty of the 48 neighbors in view, where phase 23 drew it with fifteen.

| View                             | Neighbors | Before        | After         |
|----------------------------------|-----------|---------------|---------------|
| 1100 square, density 1           | 13        | 102 / 235 ms  | 72 / 158 ms   |
| 1800 by 1400, density 2          | 15        | 141 / 397 ms  | 113 / 293 ms  |
| The same, zoomed out to a half   | 30        | 211 / 887 ms  | 183 / 666 ms  |
| The same, zoomed in four times   | 3         | 86 / 94 ms    | 73 / 79 ms    |

The parts of the first view, alone and with neighbors:

| Part      | Before      | After       |
|-----------|-------------|-------------|
| Raster    | 21 / 39 ms  | 21 / 39 ms  |
| Coastline | 40 / 52 ms  | 24 / 29 ms  |
| Rivers    | 13 / 55 ms  | 9 / 31 ms   |
| Roads     | 18 / 77 ms  | 12 / 44 ms  |
| Regions   | 8 / 8 ms    | 8 / 8 ms    |
| Cities    | 2 / 5 ms    | 2 / 5 ms    |

In that view with neighbors, the canvas was given about 27,000 lines for the coastline, 84,000 lines and curves for
the rivers and 88,000 for the roads. It is now given about 11,000, 25,000 and 13,000 lines.

## Approach

- A pen draws a curve as a straight line where the two are no more than an eighth of a pixel apart. Of the straight
  lines that follow one another, it leaves out each point that the line still passes within an eighth of a pixel of
  when it runs straight from the point before to the one after. A line is so moved by no more than a quarter of a
  pixel, which is how far it was already let stray from the line on the sphere.
- Each run of 32 steps of a coastline or of a river has a cap of the sphere that holds it, kept with the map, and
  each road has one for the whole of its line. A view has its sight, the cap that holds all that the image shows. A
  run or a road whose cap misses the sight is passed over without its points being looked up in the view. Before,
  each of its steps was.

## Tasks

- [x] `model/render`: a pen leaves out the points that a line can do without, and draws straight what is as good as
      straight.
- [x] `model/render`: the runs of a coastline and of a river, and the roads, that are out of sight are passed over.
- [x] Times at the usual mesh levels, before and after.

## Notes and deviations

- Rich was not asked how far a line may be moved. At twice the eighth of a pixel the first view with neighbors took
  about a tenth less again, and at four times a fifth less. The quarter of a pixel in all was kept, as the backlog
  had it.
- A picture is not the same to the pixel as it was. Of the pixels of the four views, 1% to 12% differ, 41 to 361 of
  each view by more than an eighth of the range of a color, and none by more than 73 of 255. Parts of the views
  before and after were looked at side by side and show the same lines.
- The dashed borders of regions, the graticule and a highlight are drawn as before, by a pen with no slack.
- A road has one cap and not one for each run of its steps. After a run that is passed over, the line has to go on
  from the right two points, and a mistake there would show only where a single step reaches from out of sight into
  the image, which no test here could be made to draw. A river looks up the cells of each step by where it is along
  the river, so it has nothing to get wrong there, and the coastline starts again at each step.
- What the caps of a map's rivers and roads take to work out, once for each map, is about 2 ms for a region's map.
- What was found out about the canvas, none of which was acted on:
  - Most of what is left is still the canvas: of the first view with neighbors, about 22 ms of the coastline's 29,
    29 ms of the roads' 44 and 10 ms of the rivers' 31. The coastline and the roads cost it about 2 microseconds for
    each straight piece, on top of what the pixels cost, and the rivers about a fifth of that. Most rivers are thin,
    and the canvas draws a line that is no wider than a pixel as a hairline.
  - Beveled or mitered joins, and flat ends, take off no more than a sixth of the canvas's time.
  - Drawing the lines of each tile of the image as a path of its own, under a clip, took off no more than a fifth of
    the time of any of the three, with tiles from 512 pixels down to 32.
  - The canvas fills a path in bands, a goroutine to each, only for a paint with a shader. A stroke in a plain color
    is filled in one. With a gradient from the color to the same color as the shader of each line's paint, the four
    views with neighbors took 119, 208, 454 and 61 ms. That was not kept: it leans on how the library chooses to
    work, and it changed 3% to 24% of the pixels, some thousands of them by more than an eighth of the range of a
    color. Filling a plain color in bands is for the canvas library to do, and is now what the backlog holds.
- The test that measured the times was not kept. It needs the maps of a world of the usual size.

## Verification

- `./build.sh -a` passes.
- Three new tests pin what the new parts promise: that the line through the points a thinner keeps passes within the
  slack of every point it was given, that the cap of a run holds the points of the run and the two before it, and
  that the sight of a view holds what the image shows and what is within reach of it.
- The test of phase 23 that draws the lines of a region now also looks for the middle of each bend, and its line that
  leaves a view and comes back follows the rows of the mesh, with a turn inside the view after a straight run.
- With any one of these put in, a test fails: a thinner that goes on to a point whatever side it lies to, or to one
  nearer than the last, or that takes its bounds from a point within the slack, a pen with sixteen times the slack,
  a bend drawn straight whatever its curve, a curve that does not start where the line has got to, a pen lifted
  without its last point or not lifted where a river changes width, a cap without the two points before its run or
  without the last of it or of half the radius, a sight that goes by one edge of the image or leaves out the reach,
  a run or a road in sight passed over, and a coastline taken up after a run that was passed over from where it
  stopped before. Those of phase 23 still fail as well.
- Three do not: a sight with nothing allowed for what lies between the points it goes by, which is there for safety,
  and a river or a coastline that passes over one step too many after a run that is out of sight, which would show
  only where a single step reaches from out of sight into the image.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
