# Phase 27: a mark and a name placed by what is near them

Status: done

Goal: the mark of a place and its name are looked at against what is near them in the image alone, where each was
looked at against all that were placed before it.

Taken from the [backlog](backlog.md) on 2026-12-31. See [phase 26](phase-26-abreast.md), which left placing the
cities as an eighth of a picture with thirty neighbors.

## What was measured

As in phase 26: the region `c1/r1` of the seed "demo" at the usual mesh levels, on 16 cores, a picture being the base
layer and all five overlays. Each time is of the picture alone and then with the neighbors shown, and is the best of
seven. From one run to the next a time moves by a few milliseconds, so only the third view shows a change that is
more than that.

| View                             | Neighbors | Before        | After         |
|----------------------------------|-----------|---------------|---------------|
| 1100 square, density 1           | 13        | 40 / 75 ms    | 39 / 71 ms    |
| 1800 by 1400, density 2          | 15        | 60 / 131 ms   | 60 / 126 ms   |
| The same, zoomed out to a half   | 30        | 79 / 273 ms   | 79 / 243 ms   |
| The same, zoomed in four times   | 3         | 47 / 45 ms    | 46 / 46 ms    |

The parts of the cities overlay with the neighbors shown, timed inside it:

| View   | Places in view | Marks | Names | Placing the marks | Placing the names | Drawing |
|--------|----------------|-------|-------|-------------------|-------------------|---------|
| First  | 398            | 393   | 151   | 0.3 to 0.1 ms     | 1.5 to 0.1 ms     | 1.8 ms  |
| Second | 634            | 610   | 133   | 0.8 to 0.1 ms     | 2.6 to 0.1 ms     | 3.3 ms  |
| Third  | 2276           | 1632  | 266   | 9.2 to 0.3 ms     | 18.0 to 0.4 ms    | 7.2 ms  |

Gathering the places of the scene's maps and measuring the names take 0.7 ms more in the third view, as before.

## Approach

- The image is divided into squares of 32 points, and each mark and each name that is placed is noted in every square
  that its rectangle comes into. What lies off the image counts as in the squares along the nearest edge.
- A name is looked at against what is noted in the squares that its own rectangle comes into. A mark is looked at
  against the marks in the squares that its own square comes into when it is grown by the space that marks keep and a
  pixel more.
- Which marks are near enough to keep one out, and which rectangles a name may not cover, are decided as they were.

## Tasks

- [x] `model/render`: the marks and the names of the cities overlay are placed by the squares of the image.
- [x] Times at the usual mesh levels, before and after.

## Notes and deviations

- A picture is the same to the byte as it was, in each of the four views, alone and with neighbors.
- Rich was not asked how large a square is. At 32 points a square is about three times as tall as a name, and the
  third view has three marks to a square.
- What is left of the overlay is the canvas drawing it: 6.2 ms for the 1632 marks of the third view, each a circle
  filled and a circle stroked, and 0.9 ms for the names. The marks drawn as three paths, one filled and one stroked in
  each of the two widths, took 4.6 ms there, but longer than before in every picture without neighbors, and from
  0.01% to 1.6% of the pixels of a picture then differed by up to 48 of 255. That was not kept.
- Nothing pinned that a name does not cover a mark, or that a name does not cover another: a defect put into either
  passed every test. The first is now pinned in a picture, and the second where a rectangle is taken.
- The test that measured the times was not kept, as before.

## Verification

- `./build.sh -a` passes.
- The pictures of the four views, alone and with neighbors, were compared byte for byte with those drawn before the
  change.
- Two new tests pin that a rectangle is taken unless it intersects one taken before it, for rectangles on the edges
  of squares, across several squares and off the image, and that a circle is left out when one before it is nearer
  than the space and only then, around the edges of squares. The test of a continent's overlays now also pins that no
  name covers the middle of a mark.
- With any one of these put in, a test fails: the last column or the last row that a rectangle comes into left out
  when it is noted or when it is looked for, what is off the image not brought to the edge on either side, a
  rectangle taken to end where it starts, rows taken for columns, a rectangle that is taken not noted, a circle that
  looks no further than its own square, a circle that is too near added, the space left out of the distance, the
  square of a circle not noted, a mark placed whether or not there is room, and a name placed whether or not there
  is.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
