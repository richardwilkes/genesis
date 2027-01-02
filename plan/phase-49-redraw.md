# Phase 49: the land and the lines of a picture drawn sooner

Status: in progress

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

- [x] The time of the parts of the land and of each overlay, for the views of the ladder.
- [ ] What could be done, and what it would save.
- [ ] The colors of the biomes taken from a table, and the sea's color worked out once for a pixel.
- [ ] One sample kept by each goroutine of the base layer, and not one made for every pixel.
- [ ] A pixel that is well inside the triangle of the one before it placed without a search.
- [ ] The outline of a line that is wider than a pixel worked out with the line, beside the base layer.
- [ ] A globe drawn with all of its pixels while it is turned: `turningPixels` and what `shown` does with it in
      `ux/map_view.go` gone. If the times do not allow it, they are put to Rich, as "What Rich has ruled" has it.
- [ ] `plan/design.md`: "Rendering" and "App".

## Done when

- `./build.sh -a` passes.
- The times of the ladder are recorded here, before and after.
- The pictures are the same, or what differs is shown to Rich and agreed.
- No view is drawn more coarsely while it is dragged or turned than once the mouse is let go, or Rich has seen the
  times and agreed that one must be.

## What was found

On 2027-01-02, with timers and counters put into copies of the program that were not kept, and `./genesis -timing
drawing -seed demo`: pictures of 2,200 by 1,400 pixels at two pixels to a point, on 16 cores. A picture took 43 to
134 ms as the phase began, and its land alone 27 to 62 ms. Both are under "What was done".

The land, on one core, in nanoseconds a pixel, and how many pixels in a hundred are in the triangle that the pixel
before them in the row was in:

| View         | Projection inverted | Found in the maps | Colored | All | In the same triangle |
| ------------ | ------------------- | ----------------- | ------- | --- | -------------------- |
| World, flat  | 8                   | 86                | 43      | 137 | 36                   |
| World, globe | 3                   | 86                | 38      | 127 | 29                   |
| Continent c1 | 9                   | 96                | 55      | 161 | 38                   |
| 12 km        | 12                  | 91                | 47      | 150 | 33                   |
| 9.9 km       | 12                  | 153               | 52      | 217 | 23                   |
| 7 km         | 3                   | 125               | 51      | 179 | 16                   |
| 4.9 km       | 3                   | 125               | 52      | 180 | 15                   |
| 3.5 km       | 3                   | 104               | 47      | 154 | 19                   |
| 2.6 km       | 3                   | 92                | 46      | 141 | 24                   |
| 2.4 km       | 3                   | 106               | 50      | 160 | 16                   |
| 1.2 km       | 3                   | 83                | 45      | 131 | 12                   |
| 0.6 km       | 3                   | 67                | 44      | 113 | 46                   |
| 0.3 km       | 3                   | 56                | 43      | 102 | 70                   |

- Finding a pixel is half to two thirds of it. A pixel is looked for in 1.04 to 1.59 meshes, the walk to the nearest
  cell takes 1.3 to 2.3 steps, and 3.5 of the triangles about that cell are tried.
- A triangle holds one to three pixels of a row in every view but the two nearest, so a row is not made of runs
  that are worth working out the ends of.
- The coloring was a fifth to a third of a pixel's time, which was not expected. A sample was made on the heap for
  every pixel, which a profile had at a fifth of the loop with the collector's work beside it, and the color of a
  biome was looked up in a map and turned from bytes to shares for each of a pixel's three cells.
- The arithmetic of a row, which is all that several pixels at a time would quicken, is 3 to 12 ns of it.

A whole picture, in milliseconds. The land takes longer here than alone, since the lines are worked out on the same
cores meanwhile:

| View        | All | Land | Coast | Rivers | Borders | Roads | Cities | The rest |
| ----------- | --- | ---- | ----- | ------ | ------- | ----- | ------ | -------- |
| World, flat | 117 | 50.5 | 22.4  | 10.1   | 12.9    | 10.1  | 3.2    | 7.3      |
| 9.9 km      | 133 | 68   | 15.6  | 20.6   | 5.5     | 14.7  | 1.4    | 7.2      |
| 0.3 km      | 41  | 26   | 1.3   | 3.9    | 0       | 2.1   | 0.3    | 7.4      |

- Each overlay's figure is what the canvas took to draw its lines, which is done once the land is there, one overlay
  after another. Working the lines out is done beside the land and is over before it.
- The rest is copies of the picture's pixels. In the world's flat map it is 2.0 ms for the image made from the
  pixels of the land, 1.6 ms for that image drawn onto the canvas, and 3.7 ms for what unison does to make an image
  of the drawing.

The lines of the world's flat map, in milliseconds: how long working them out took by the clock, how much work that
was over all the cores, what the canvas took to draw them, and how many points they have:

| Overlay | By the clock | Work | The canvas | Points |
| ------- | ------------ | ---- | ---------- | ------ |
| Coast   | 7.2          | 21.9 | 22.9       | 52,000 |
| Rivers  | 40.6         | 91.0 | 9.8        | 76,000 |
| Borders | 6.2          | 12.6 | 13.6       | 65,000 |
| Roads   | 8.3          | 15.2 | 10.2       | 15,000 |
| Cities  |              |      | 2.8        |        |

- The rivers are the most work: 8,469 of them, with 565,000 steps looked at and 1.73 million points placed for the
  76,000 that are drawn. They are done by the time the land is.
- The canvas draws a line that is no wider than a pixel as a hairline. It draws a wider one by working out the
  outline of its stroke and filling that, and the outline is worked out on the goroutine that draws, while 15 cores
  wait. Timed apart, the outline of the coast took 5.9 ms and filling it 14.8, that of the borders, with their
  dashes, 7.8 and 4.7, and that of the roads 1.9 and 7.8. The rivers of that view are hairlines.
- The fill is shared out over the cores in bands by the canvas, for a path of 2,048 verbs or more. All the outlines
  of that view take 45.5 ms of work to fill, 38% of it in the loop that blends a row of one color.

The globe of the world, which is 1,400 pixels across in that window and was pictured 700 across at one pixel to a
point while it was turned:

| The globe           | Before the phase | After |
| ------------------- | ---------------- | ----- |
| With all its pixels | 76 ms            | 60 ms |
| As it was turned    | 47 ms            | 41 ms |

- A quarter of the pixels took three fifths of the time, since the lines are as much work at any size.
- The flat map of the world, which has always had all its pixels while it is dragged, takes 92 ms.

## Notes and deviations

None yet.
