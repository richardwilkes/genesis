# Phase 25: the stroke of a long line filled in bands

Status: done

Goal: the canvas library fills the stroke of a long line in a plain color in bands, a goroutine to each, as it does
for a paint with a shader, so that the lines of a picture no longer wait on one core.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 24](phase-24-lines.md), which found that fill to be
most of what was left of drawing with neighbors.

## What was measured

As in phase 24: the region `c1/r1` of the seed "demo" at the usual mesh levels, on 16 cores, a picture being the base
layer and all five overlays. Each time is of the picture alone and then with the neighbors shown. Before is canvas
v0.4.0. After is the checkout of the library at `../canvas` with the change, taken in its place through a workspace
file that is not part of the repository. With v0.4.1, the release that has the change, the four views then took 53 /
111, 75 / 190, 101 / 427 and 52 / 54 ms.

| View                             | Neighbors | Before        | After         |
|----------------------------------|-----------|---------------|---------------|
| 1100 square, density 1           | 13        | 76 / 159 ms   | 52 / 109 ms   |
| 1800 by 1400, density 2          | 15        | 111 / 291 ms  | 74 / 187 ms   |
| The same, zoomed out to a half   | 30        | 188 / 674 ms  | 100 / 421 ms  |
| The same, zoomed in four times   | 3         | 72 / 75 ms    | 50 / 53 ms    |

The parts of the first view, alone and with neighbors:

| Part      | Before      | After       |
|-----------|-------------|-------------|
| Raster    | 22 / 41 ms  | 22 / 41 ms  |
| Coastline | 26 / 32 ms  | 8 / 10 ms   |
| Rivers    | 12 / 34 ms  | 10 / 30 ms  |
| Roads     | 14 / 49 ms  | 9 / 25 ms   |
| Regions   | 11 / 12 ms  | 10 / 8 ms   |
| Cities    | 2 / 5 ms    | 3 / 7 ms    |

The library's own new benchmark strokes lines of 4000 steps in all, three pixels wide, in an image 1024 pixels
square. It took 17.1 ms before on any number of cores. It now takes 17.1 ms on one core, 9.2 ms on two, 5.4 ms on four
and 2.7 ms on sixteen.

## Approach

The work is in the canvas library, `github.com/richardwilkes/canvas`, which unison draws with. Nothing in Genesis
changes but the version of the library that it takes, and nothing in unison.

- A path of 2048 verbs or more that is filled in a plain color under a clip that is a rectangle is filled in the bands
  that a shaded one is: 32 rows or more to a band and up to 64 bands, the same on every machine. A path of fewer verbs
  is filled as before, so the shapes of an interface are drawn the same to the byte.
- Each band is given a path of its own, which holds only the segments of the whole path that come within a row of the
  band. Where a contour leaves the band and comes back, a line joins the two ends. All that the line stands for lies
  above the band or all of it below, so the line does too and adds nothing to the band's rows.
- The bands share the one blitter, which for a plain color has no state but the pixels.

## Tasks

- [x] `../canvas`: the fill of a path of many verbs in a plain color, in bands. The change was left in the working
      tree of that checkout, and Rich committed it.
- [x] Times at the usual mesh levels, before and after.
- [x] `go.mod`: takes canvas v0.4.1, the release that has the change.

## Notes and deviations

- The item is for another repository. Rich named the checkout at `../canvas` as the place for it, committed the
  change there himself and released it as v0.4.1 on 2026-12-31. `go.mod` names that version of canvas itself, since
  unison v0.128.0 asks for v0.4.0 and no release of unison asks for more yet.
- A picture is not the same to the pixel as it was. Of the pixels of the four views, 0.04% to 0.22% differ, none by
  more than 28 of 255. The cuts between bands are where a curve is taken apart differently.
- Rich was not asked how few verbs a path may have. The library's own reference pictures hold no path of more than 214
  verbs in a plain color, so they stand as they are at any number above that. In the first view with neighbors, 150,000
  of the 158,000 verbs that are filled are in the nine paths of more than 2048, and with every path in bands the times
  were the same.
- A band could have been given the whole path, as a band of a shaded fill is. That came to the same times here, but
  each band then turns down every segment of the path for itself: on one core such a fill took from a quarter more to
  twice as long as a fill that is not in bands, and on two cores the same as it for a path of some 2500 verbs. With a
  path of its own for each band, a fill in bands takes on one core what a fill that is not in bands does.
- Where the 109 ms of the first view with neighbors now go: 41 ms to the raster and 21 ms to the canvas for the lines,
  of which 4 ms to work out the outlines of the strokes, 15 ms to fill them, 2 ms of that to share the paths out among
  the bands, and 2 ms to the hairlines. Most of the rest is Genesis working out the lines that it gives the canvas,
  which is now in the [backlog](backlog.md).
- What was found out and not acted on:
  - The library's fill of a path that is not in bands takes more for each segment the more segments a row of pixels
    holds: 2.5 microseconds for each step of a line with 1000 steps in a picture 1100 pixels square, and 6.7 with
    16,000. A row is kept as runs of pixels, and a span that starts to the left of the one before has the runs
    searched from the left edge.
  - A profile of the processor's time is no guide to these pictures on macOS. It put more than two fifths of the
    samples in the runtime making memory ready, under the raster, which makes a sample on the heap for each pixel.
    With one sample kept by each goroutine, and with the image kept from one picture to the next, those samples
    went, others took their place, and the raster took the 41 ms that it did before. The canvas's share above was
    timed by the clock, inside a copy of the library.
- The test that measured the times was not kept. It needs the maps of a world of the usual size, which it kept on
  disk from one run to the next under a tag that does not change with the program.

## Verification

- In `../canvas`, `./build.sh -a` passes, as do the tests with `GOEXPERIMENT=simd` and the library's comparison of
  its 121 reference pictures, which must match to the bit.
- Two new tests there pin what the change promises: that a point of a band is inside the band's path exactly when it
  is inside the whole path, under either rule for filling, and that a path of many verbs drawn in a plain color is
  filled in bands, to the same bytes as the bands filled one after another. An existing test still pins that a path
  of few verbs is not.
- With any one of these put in, a test fails: a contour not closed, a gap left open or made the start of a contour of
  its own, a segment not given to the first band that it reaches or to the last, a curve placed by its ends alone, the
  rule for filling not handed on, two contours run together, the bands turned off, the first band not filled, a band
  given the path of the one before it, and a path of thirty verbs filled in bands.
- `./build.sh -a` passes here with v0.4.1, and `./build.sh -t` passed with the checkout in place of v0.4.0.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
