# Phase 47: lines drawn sooner on the flat map between its projections

Status: in progress

Goal: a picture of the flat map takes no longer where the map is between the equirectangular and Lambert's than it
does to either side.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by, and [phase 31](phase-31-flat.md), which made the flat map.

## Why

- The two slowest pictures of the ladder are at 12 and 9.9 km to a point: 197 ms and 186 ms, where the views to
  either side take 119 to 126 ms.
- The rivers are why. They take 129 ms and 85 ms there, and 15 to 29 ms in every other view. The roads take 32 ms
  against about 20.
- Those are the views in which the flat map is part of the way from the one projection to the other. Where a point
  falls is then found by steps from a guess, each of which works out the point that a position shows, and failing
  that by following the point from where Lambert's has it. The land is drawn the other way round, from a position to
  its point, and takes no longer there.

## What to explore

- How many steps a point takes in those views, how many points take the long way round, and how many of a line's
  points are looked for from the one before it, which is the quick way and is already there.
- A first guess that is nearer: from a grid of positions worked out once for a view, or from the point before on
  every line and not only on some.
- How near is near enough. A line may stray a quarter of a pixel, and a point is found far closer than that.
- Lines that are out of the view passed over before any point of them is looked for.
- The land is to stay as it is, and a line where it was to within what a line may stray now.

## Tasks

- [x] The steps counted, for the rivers and the roads of the two views.
- [x] What could be done, and what it would save.
- [ ] What is a clear win, done, with the pictures of the ladder compared before and after.
- [ ] `plan/design.md`: "Rendering".

## Done when

- `./build.sh -a` passes.
- The times of the two views are recorded here, before and after, with those of the views to either side.
- The pictures of every view of the ladder are the same, or differ by no more than a line may stray, which is then
  shown to Rich.

## What was found

On 2027-01-02, with counters put into a copy of the program that was not kept, and `./genesis -timing drawing -seed
demo`. At 12 km to a point the map is 0.66 of the way from the equirectangular to Lambert's, and at 9.9 km it is
0.9995 of the way. A placing is one working out of the point that a position shows and of how that point moves
with the position, which is what a step takes.

| View, overlay   | Points  | From the one before | Found so | Afresh | Ruled out at once | Followed from Lambert's | Placings  | A point |
| --------------- | ------- | ------------------- | -------- | ------ | ----------------- | ----------------------- | --------- | ------- |
| 12 km, coast    | 140,515 | 127,944             | 124,959  | 15,556 | 8,294             | 7,091                   | 351,741   | 2.50    |
| 12 km, rivers   | 972,396 | 891,992             | 887,745  | 84,651 | 48,657            | 33,446                  | 2,191,106 | 2.25    |
| 12 km, regions  | 233,452 | 176,983             | 172,441  | 61,011 | 50,116            | 10,775                  | 485,567   | 2.08    |
| 12 km, roads    | 352,793 | 277,461             | 271,799  | 80,994 | 56,623            | 24,004                  | 859,412   | 2.44    |
| 9.9 km, coast   | 207,095 | 206,162             | 205,695  | 1,400  | 0                 | 1,216                   | 416,699   | 2.01    |
| 9.9 km, rivers  | 831,168 | 807,317             | 804,885  | 26,283 | 0                 | 24,106                  | 1,694,628 | 2.04    |
| 9.9 km, regions | 161,221 | 155,005             | 153,704  | 7,517  | 3,870             | 3,549                   | 321,830   | 2.00    |
| 9.9 km, roads   | 243,853 | 235,967             | 234,626  | 9,227  | 768               | 8,172                   | 497,214   | 2.04    |

- The rivers are a million points, since the pen looks for the middle of each step and for three more to bend
  around each cell. Each takes two placings and more, where the other views have a point's place directly.
- Nine points in ten are looked for from the one before, and all but one in two hundred of those are found so, in
  two steps: the second is shorter than a hundredth of a pixel, which is what ends the search. The rest are the
  first of a line or of a stretch of one.
- No point that was followed from where Lambert's has it was found. Each was one that falls outside the part of
  the plane that the map uses, in a cell of the grid that could not rule it out, and took about 12 placings to give
  up on: 18% of the placings of the rivers at 12 km.
- Of the points of the rivers, about one in eighteen is shown more than 8 pixels outside the image, in both views,
  and at 12 km one in thirty-four more is not shown at all. The caps of the runs and the sight of the view pass
  over the other lines that are out of the view.
- Every view from 16 km to a point to 10 km is as slow, and not the two of the ladder alone: with a ladder across
  the handover in place of the other, the picture takes 192 to 206 ms all the way, against 116 ms at 17 km, where
  the map is still the equirectangular, and 134 ms at 9.5 km, where it is Lambert's.

## What could be done

| What could be done                                          | What it saves                                               |
| ----------------------------------------------------------- | ----------------------------------------------------------- |
| A chart of where the points of a grid fall, and no steps    | Rivers 127 to 38 ms and 83 to 32 ms, a picture 196 to 116   |
| One step from the point before, and no second to end on     | Rivers 127 to 84 ms and 83 to 42 ms, a picture 196 to 152   |
| A nearer first guess for a point that is looked for afresh  | Little: one point in eleven, and one in thirty of those     |
| The point before taken on every line                        | Nothing: it is already, on all but the first of a stretch   |
| Lines out of the view passed over before a point is sought  | At most one point in twelve, which with the chart is 3 ms   |
| A chart of 128 cells each way, good to 0.001 pixel          | Fewer pixels that differ, for 22 ms more to a new view      |

- Of the rivers' points that are looked for afresh at 12 km, 2,548 of 84,651 are shown: the rest fall outside the
  part of the plane that is used, and it is giving up on them that takes the placings.
- One step was timed with the search told to stop at two pixels. Nothing then says how near a point is but how far
  apart the points of a line are, so it was not taken further.
- Nothing that finds a point sooner leaves the two pictures the same to the last bit. Where a point is found to
  fall by steps depends, in its last bits, on where the steps start, which is the point before. So passing over a
  line moves the next one too.

## Notes and deviations

None yet.
