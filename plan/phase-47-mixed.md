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
- [x] What is a clear win, done, with the pictures of the ladder compared before and after.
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

## What was done

A projection between the equirectangular and Lambert's has a chart: where it has the points fall that Lambert's
about the same point has at the corners of a grid of 64 cells each way over its plane. Lambert's has a point's
place directly, so the point's place on the map is had from the sixteen corners around that, by a cubic each way,
with no steps at all.

- A corner has its point where `forward` finds it, so the chart says what the steps say. The corners beyond the
  part of the plane that is used, a quarter as far again, are found by steps from the corner beside them, so that a
  point that falls a little way outside is had as not shown, at once.
- A cubic through four corners is furthest out midway between the middle two. The chart is tried there, along each
  side of each cell, and a cell is taken to be out by half as much again as the most along its sides one way and
  the most along those the other way come to. Over 180 views, of three shapes at twelve shares and five latitudes,
  with 100,000 points in each asked for to within four distances, no point was further out than 0.66 of what was
  asked.
- A spotter asks the chart for a point to within a hundredth of a pixel, which is what it asked of the steps, and
  goes by steps where the chart is not that good. Near Lambert's the chart has every point that a view shows. Near
  the equirectangular it has none about a pole, where the equirectangular has all of a line at one point.
- A chart is worked out when a projection is first asked where a point falls, in 0.9 ms on average, and takes
  84 KB. A view that is moved has a new projection, and so a new chart.

How much of a view of 2,200 by 1,400 pixels the chart has to within 0.00001 of a radian, which is about a
hundredth of a pixel there, by the share of the way to Lambert's and the latitude of the middle of the view, which
near the equirectangular cannot be far north:

| Share | At the equator | At 34° | Furthest north            |
| ----- | -------------- | ------ | ------------------------- |
| 0.001 | 75%            | 59%    | 54% at 39°                |
| 0.05  | 83%            | 62%    | 54% at 42°                |
| 0.11  | 90%            | 65%    | 55% at 44°                |
| 0.24  | 99.7%          | 74%    | 60% at 48°                |
| 0.41  | 100%           | 91%    | 70% at 58°                |
| 0.66  | 100%           | 100%   | 93% at 83°, 90% at a pole |
| 0.78  | 100%           | 100%   | 100% at a pole            |

The points of the two views again. Those of the coast and the rivers that the chart does not have were each
ruled out at once, and none took a placing. The borders and the roads have lines far from the view, and some of
their points are still followed from where Lambert's has them:

| View, overlay   | Points  | From the chart | By steps | Placings |
| --------------- | ------- | -------------- | -------- | -------- |
| 12 km, coast    | 140,510 | 133,817        | 6,693    | 0        |
| 12 km, rivers   | 972,415 | 943,725        | 28,690   | 0        |
| 12 km, regions  | 233,450 | 175,272        | 58,178   | 63,187   |
| 12 km, roads    | 352,796 | 279,392        | 73,404   | 196,702  |
| 9.9 km, coast   | 207,095 | 207,095        | 0        | 0        |
| 9.9 km, rivers  | 831,168 | 831,168        | 0        | 0        |
| 9.9 km, regions | 161,221 | 157,351        | 3,870    | 0        |
| 9.9 km, roads   | 243,853 | 243,085        | 768      | 0        |

The two views and those to either side, with `./genesis -timing drawing -seed demo` by the build before and the
build after, the second run against the rows of the first. In milliseconds:

| View         | First, was | Is  | Again, was | Is  | Coast, was | Is | Rivers, was | Is | Regions, was | Is | Roads, was | Is |
| ------------ | ---------- | --- | ---------- | --- | ---------- | -- | ----------- | -- | ------------ | -- | ---------- | -- |
| Continent c1 | 148        | 138 | 126        | 129 | 31         | 30 | 29          | 28 | 19           | 18 | 20         | 18 |
| 12 km        | 222        | 131 | 196        | 116 | 21         | 17 | 127         | 38 | 19           | 14 | 31         | 22 |
| 9.9 km       | 509        | 534 | 187        | 145 | 19         | 24 | 83          | 32 | 12           | 13 | 24         | 20 |
| 7 km         | 135        | 141 | 112        | 116 | 19         | 16 | 27          | 24 | 7            | 8  | 20         | 18 |

The land takes what it did: 45 ms at 12 km, 71 to 73 ms at 9.9 km and 56 to 59 ms at 7 km. The view at 9.9 km
has 57 coarse maps where the one at 12 km has none and the one at 7 km has 38, so the view to set it beside is the
one at 9.5 km in the table below, which is Lambert's with 55 coarse maps: 135 ms, against its 141 ms.

A ladder across the whole of the handover, put in place of the other for these runs alone, by the build before
and the build after. The share is how far the map is from the equirectangular to Lambert's:

| View    | Share  | Again, was | Is  | First, was | Is  | Rivers, was | Is | Roads, was | Is |
| ------- | ------ | ---------- | --- | ---------- | --- | ----------- | -- | ---------- | -- |
| 17 km   | 0      | 116        | 110 | 131        | 135 | 30          | 28 | 19         | 19 |
| 16 km   | 0.006  | 192        | 116 | 213        | 132 | 121         | 35 | 27         | 23 |
| 15 km   | 0.08   | 192        | 114 | 215        | 128 | 124         | 33 | 25         | 26 |
| 14 km   | 0.23   | 195        | 112 | 221        | 130 | 130         | 29 | 40         | 24 |
| 13 km   | 0.43   | 201        | 117 | 221        | 132 | 130         | 34 | 36         | 26 |
| 12 km   | 0.66   | 195        | 110 | 217        | 129 | 131         | 37 | 36         | 23 |
| 11 km   | 0.88   | 206        | 118 | 233        | 128 | 135         | 33 | 35         | 21 |
| 10.5 km | 0.95   | 195        | 119 | 223        | 131 | 128         | 35 | 34         | 24 |
| 9.9 km  | 0.9994 | 181        | 141 | 527        | 502 | 85          | 33 | 25         | 20 |
| 9.5 km  | 1      | 134        | 135 | 150        | 163 | 30          | 38 | 20         | 20 |

At 16 km the chart has 889,078 of the 1,067,472 points of the rivers, and the rest take 484,724 placings by steps.

The pictures, by the digests of the two runs and then pixel by pixel:

- Eleven of the thirteen pictures of the ladder are the same to the last bit, and so is the land of all thirteen.
- At 12 km, 8,090 of the 3,080,000 pixels differ, 0.26%: 755 by more than 1 of 255, 49 by 8 or more, and the most
  is 43. At 9.9 km, 46 differ, 9 by more than 1, and the most is 3.
- A point is where it was to within a hundredth of a pixel, which changes a pixel by 2 or 3 of 255 at the most. The
  pixels that differ by more must be where that tipped a choice of the pen: a point left out, or a curve drawn
  straight, which moves a line by up to the eighth of a pixel that it may.
- Rich was shown the two pictures of before and after, the six places that differ the most at ten times their
  size, and where the pixels that differ are, and took the chart on 2027-01-02.

## Notes and deviations

- The plan had a grid give a nearer first guess for the steps. The chart gives the place itself, and the steps are
  left for where it is not good enough. It is one to a projection and not to a view, since it covers all of the
  plane that any view of the projection can show.
- The pictures of the two views are not the same to the last bit, and could not be: see "What could be done". Rich
  was asked through the dialog, with the figures and the pictures, and chose the chart of 64 cells that is good to a
  hundredth of a pixel over one of 128 cells that is good to a thousandth, which left 1,358 pixels differing at
  12 km, the most by 20, and took 153 ms for the first picture of a view where the other takes 131.
- How near is near enough is therefore what it was: `spotWithin`, a hundredth of a pixel, which the chart is now
  held to as the steps were.
- Lines out of the view are not passed over any sooner. With the chart that would save about 3 ms of a picture.
- Near the equirectangular and about a pole the chart has nothing, and the points there go by steps as before. The
  view at 16 km, where a sixth of the rivers' points do, takes what the view at 17 km does. A view that far out
  whose middle is further north would gain less: that is in the [backlog](backlog.md).
- The step that brings a point nearer is now `landing.step`, which the search and the chart both take.
- The counters, the ladder across the handover and the test that measured the chart were not kept.

## Verification

- `./build.sh -a` passes.
- `TestFlatShowsEachPointOnce` holds the chart to where each point of a view falls, wherever it has the point, and
  to having every point of a view that is nearly Lambert's. With any one of these put in, it fails: a cell taken to
  be good whatever was found along its sides, a cell judged by one of its sides alone, the chart tried against a
  straight line between two corners, the weights of the rows given to the columns, and a chart that is never asked.
