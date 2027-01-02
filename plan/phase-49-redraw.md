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
- [x] What could be done, and what it would save.
- [x] The colors of the biomes taken from a table, and the sea's color worked out once for a pixel.
- [x] One sample kept by each goroutine of the base layer, and not one made for every pixel.
- [x] A pixel that is well inside the triangle of the one before it placed without a search.
- [x] The outline of a line that is wider than a pixel worked out with the line, beside the base layer.
- [x] A globe drawn with all of its pixels while it is turned: `turningPixels` and what `shown` does with it in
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

## What could be done

What each saves of a picture, over the 13 views of the ladder, in milliseconds. Each of the first four is the middle
of three runs of a build with all four against the middle of three of a build without that one:

| What could be done                                                 | What it saves                                  |
| ------------------------------------------------------------------ | ---------------------------------------------- |
| The biomes' colors from a table, the sea's worked out once a pixel | 1 to 8 ms, and 3 to 8 ms of the land alone     |
| One sample to a goroutine, not one made for every pixel            | 1 to 5 ms, and 2 to 8 ms of the land alone     |
| A pixel in the triangle of the one before it placed with no search | 0 to 4 ms, and 0 to 3 ms of the land alone     |
| The outline of a wide line worked out with the line                | 2 to 17 ms                                     |
| A straight stretch of a line stepped without a closure             | Nothing                                        |
| The walk to the nearest cell as a tournament of the neighbors      | Nothing: 78 ns a pixel against 75              |
| 2, 4 or 8 rows drawn in turn by a goroutine, a pixel of each       | Nothing, so a search does not wait for memory  |
| The rivers of a map traced in up to eight parts                    | Rivers alone 22 to 13 ms, a picture nothing    |
| The lines drawn as an image of their own, beside the land          | The table below                                |
| The sines of a flat map's rows and columns from tables             | Not tried: 10 ns a pixel in four views         |
| A row drawn a run at a time                                        | Not tried: a run is one to three pixels        |
| The triangles of the maps drawn onto the picture                   | Not tried: the same, but for two views         |
| The arithmetic of a row several pixels at a time                   | Not tried: it is 3 to 12 ns of 102 to 217      |
| The lines of a map kept from one picture to the next               | Not tried: each picture has another projection |
| The lines of a map kept at a few levels of detail                  | Not tried: it changes the pictures             |
| Fewer copies of a picture's pixels                                 | Not tried: up to 7.4 ms, in unison             |
| A quicker fill                                                     | Not tried: it is in the canvas library         |

- The colors are a tenth or more of the land in every view and the sample in seven of them. With the table, the
  coloring of a pixel went from 43 ns to 19.
- Placing a pixel without a search is a tenth of the land or more only in the three nearest views, where it is 3 ms
  of the 28, 21 and 18 that the land takes without it. Further out it is 0 to 2 ms of 21 to 50.
- The outlines are about a tenth of a picture or more in the nine views from 2.6 km out, and 2 to 6 ms nearer, where
  less of a picture is lines.
- The rivers in parts would also not be the same to the last bit in a view between the two projections, where a
  point that the chart does not have is found by steps from the last such point.
- A flat map is drawn about its middle, and so is a globe, so a view that is dragged has another projection for each
  picture, and a line worked out for the last one is of no use to the next.
- Lines at a few levels of detail would take work off the cores, which the far views are short of, but not off the
  canvas, which fills by the pixel.

The lines drawn onto an image of their own while the land is drawn, in milliseconds: as it is now, with the app
given two images to draw one over the other, and with the two put together into one:

| View         | As it is | Two images | Put together |
| ------------ | -------- | ---------- | ------------ |
| World, flat  | 90.3     | 84.7       | 91.6         |
| World, globe | 61.8     | 59.4       | 63.8         |
| Continent c1 | 92.5     | 84.3       | 91.2         |
| 12 km        | 87.3     | 93.4       | 100.3        |
| 9.9 km       | 106.2    | 98.4       | 105.3        |
| 7 km         | 84.0     | 73.4       | 80.6         |
| 4.9 km       | 79.4     | 70.2       | 78.8         |
| 3.5 km       | 64.2     | 55.5       | 62.6         |
| 2.6 km       | 52.1     | 45.0       | 51.9         |
| 2.4 km       | 76.2     | 64.6       | 72.9         |
| 1.2 km       | 58.2     | 49.4       | 57.8         |
| 0.6 km       | 37.2     | 27.4       | 34.4         |
| 0.3 km       | 28.1     | 18.5       | 25.7         |

- Two images save 2 to 12 ms in twelve views and cost 6 ms in one. They save the most where a picture is already
  the quickest, and 2 to 8 ms of the three from furthest out, which are the slowest.
- The edge of a line would differ by about one part in 255 of a color, since a line is then blended onto nothing
  and the whole onto the land. The app would draw two images wherever it draws one, and a picture that is written
  to a file would be put together first.

## What was done

The color of a biome comes from a table that has the three shares of each, a place for every value that a byte can
hold, and the color of the open sea at a pixel is worked out once and not once for each of the pixel's cells that
is open sea.

Each goroutine of the base layer has one sample, which the search fills in for a pixel and the shader reads. One
was made on the heap for every pixel, since it was handed to a shader that the compiler cannot see into.

A pixel that is well inside the triangle which held the pixel before it in the same mesh is placed there with no
search: `sphere.Mesh.LocateNear` keeps the triangle and the normals of its sides in a `sphere.Fix`, and three dot
products say which side of each a point is on. A point that is not clearly inside is looked for as it was. The
cells come back in the order and with the weights that `Locate` gives, to the last bit. A row still starts its
search afresh.

The outline of a line that is wider than a pixel is worked out where the line is, on the goroutine of its map and
beside the base layer, with `unison.Paint.FillPathWithCull` and the rectangle that the canvas would give it. The
outlines of the maps are joined as the lines were, and the canvas fills them. That goes for the coast, the rivers,
the borders and the roads. A line that is no wider than a pixel is left to the canvas, which draws it as a hairline.

A globe is pictured with all of its pixels while it is turned. `turningPixels` and what `shown` did with it are
gone, and with them the redraw as the mouse is let go.

## Notes and deviations

None yet.
