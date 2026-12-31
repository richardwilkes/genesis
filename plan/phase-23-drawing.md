# Phase 23: drawing with neighbors at the usual size

Status: done

Goal: a tab that shows the maps of the regions beside its own draws a world of the usual size fast enough to be
moved about, and the time that it takes is known.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 14](phase-14-neighbors.md), which drew the neighbors
and measured the cost at the least mesh level alone.

## What was measured

The region `c1/r1` of the seed "demo" at the usual mesh levels, where a region's map has 3.4 million cells, on 16
cores. A picture is the base layer and all five overlays. Each time is of the picture alone and then with the
neighbors in view, of which there were 13 to 15.

| View                              | Before          | After         |
|-----------------------------------|-----------------|---------------|
| 1100 square, density 1            | 420 / 1085 ms   | 104 / 244 ms  |
| 1800 by 1400, density 2           | 462 / 1368 ms   | 143 / 403 ms  |
| The same, zoomed out to a half    | 593 / 1964 ms   | 219 / 592 ms  |
| The same, zoomed in four times    | 327 / 498 ms    | 88 / 94 ms    |

The parts of the first view, alone and with neighbors:

| Part      | Before        | After       |
|-----------|---------------|-------------|
| Raster    | 22 / 48 ms    | 22 / 42 ms  |
| Coastline | 304 / 678 ms  | 42 / 54 ms  |
| Rivers    | 57 / 220 ms   | 14 / 57 ms  |
| Roads     | 27 / 132 ms   | 19 / 79 ms  |
| Regions   | 8 / 8 ms      | 8 / 8 ms    |
| Cities    | 2 / 5 ms      | 2 / 5 ms    |

The two searches that a pixel takes were a small part of the time. Most of it went on the lines: the coastline was
looked for in every triangle of every map at each draw, each step of a line was given to the canvas as a line of its
own, and what lay outside the image was given to it as well.

## Approach

- A map's coastline is worked out once and kept with the map, as the chains of steps that follow one another from
  triangle to triangle. A draw goes along the chains and leaves out the steps in triangles that another map draws.
- Of the coastline, the rivers and the roads, a step that is sure to miss the image is left out. It is sure to when
  the box around its points lies further from the image than the box is wide or high, and than the line is wide.
- The steps that follow one another are given to the canvas as one line, which leaves out a point that is within a
  quarter of a pixel of the one before, the distance that a line was already let stray.
- A river step is turned down by the water that it carries before any of it is worked out, and a stretch of a highway
  finds the cells of the continent's road in a sorted list.
- A pixel that is in the same triangle of the parent's cells as the one before it is looked for in that triangle's
  map alone, without the search of the parent's map.

## Tasks

- [x] `model/render`: the coastline kept with its map as chains, and drawn from them.
- [x] `model/render`: the coastline, the rivers and the roads leave out what misses the image, and join their steps.
- [x] `model/render`: the finder searches one map while the points stay in a triangle of the parent's cells.
- [x] Times at the usual mesh levels, before and after.

## Notes and deviations

- Rich was not asked how far to take this. The item asked about the two searches of a pixel, which turned out to
  cost little, so the work went where the time was.
- A picture need not be the same to the pixel as it was, since a point within a quarter of a pixel of the one before
  is no longer bent around. A line whose steps are joined has round joins where it had the round ends of two lines,
  which cover the same. The dashed borders of regions are drawn as before, since where a dash falls goes by the
  length of the whole line.
- What is left is mostly unison's canvas stroking the lines that are in view, of which there are three to four times
  as many with neighbors. Two things were tried against that and taken out again: a straight line in place of a
  curve that is nearly straight made the roads slower, and beveled or mitered joins on the coastline changed its time
  by no more than an eighth.
- The first picture of a new set of maps takes about 580 ms more, once, for the hillshade and the rest of what is kept
  with each map, as it did before. The coastline of a region's map is now among what is kept, and takes 59 ms.
- `River.Flow` is what a river carries where it ends, not the most that it carries, so how far a river may reach from
  its middle goes by the most that any cell of the map carries.
- The test that measured the times was not kept. It needs the maps of a world of the usual size.

## Verification

- `./build.sh -a` passes.
- A new test draws the coastline, a river and the roads of a region in views of all of the map, of a small part of it
  and of far more than the map, and a river and a road that leave a view and come back. It checks that each is drawn
  wherever the view shows it and nowhere else. It passes without the change as well, so the lines are where they
  were.
- With any one of these put in, a test fails: the loops of a coastline not followed, a step left out on the wrong
  side of the image, a point left out that is five pixels from the one before, the last step of a river or of a road
  not drawn, a line taken up after a gap from where it stopped before the gap (for the coastline, a river and a
  road), a triangle given to the wrong map, a river not started again where its width changes, a highway's cells not
  found, and a pixel looked for in the last triangle's map when it has left the triangle.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
