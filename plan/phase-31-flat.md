# Phase 31: a flat map that is true to shape wherever it is zoomed in

Status: in progress

Goal: the flat map of the world's tab shows the whole world when it is zoomed out, as now, and what is at the middle
of the view in its true shape when it is zoomed in, at any latitude, with no jump on the way from the one to the
other.

Asked for by Rich on 2026-12-31. See the background in [phase 30](phase-30-parents.md), of which this is problem 2.

## Why

- The world's flat map is equirectangular, which draws land wider than it is by one over the cosine of its latitude:
  twice as wide at 60°. Zoomed in on a region there, the map would show it twice as wide as it is tall.
- The tab of a continent or a region avoids that with Lambert's azimuthal projection about the node. A continuous
  map has no node to be about.
- The globe needs nothing. Its orthographic projection serves at every zoom, and stays as it is.

## Approach

What Claude would build, subject to the choice below.

- A projection in `model/render` that lies between the equirectangular and Lambert's about a point, by a share from
  0 to 1. At 0 it is the equirectangular. At 1 it is Lambert's about the point at the middle of the view, with north
  straight up there.
- The share goes by the scale of the view. It is 0 until the view shows less than the whole turn of the world with
  room to spare, and rises to 1 over the stretch of zoom that follows. So the edge where the equirectangular map is
  cut and the one point that Lambert's cannot show are both out of the picture while the two are mixed. Where the
  stretch starts and ends is set from pictures.
- The plane keeps the equirectangular's own position for the middle of the view. A view is then the longitude and
  latitude at its middle and a scale, at every share, and nothing jumps as the share changes.
- The projection is about the middle of the view, so it changes as the view is dragged. A drag keeps what was
  grabbed under the mouse: the viewport finds the middle that does, as it finds the turn of a globe now. Zooming
  about the mouse does the same. Once the share is above 0 the view can be dragged anywhere, over a pole too.
- Only one of forward and inverse can be direct, and the other is found by steps from a first guess. The base layer
  inverts every pixel, ten million of them in a window of 1800 by 1400 points at two pixels to a point, where the
  overlays project some hundred thousand points. So the inverse is to be the direct one if it can be: take the two
  points of the sphere that the two projections have at a position on the plane, and go the share of the way from
  the one to the other along the great circle between them. The prototype is to show whether that puts each point
  of the sphere in one place over all that a view shows. If it does not, the two are mixed on the plane instead and
  the inverse is found by steps, each pixel starting from the answer of the one before.
- North is straight up at the middle and leans toward the edges once the share is above 0, so the flat map of the
  world gets the compass of [phase 13](phase-13-north.md) from then on.
- The graticule, the joining of a line across the cut of a map, `View.Shows` and the limits on panning are made to
  serve the new projection.
- While a new picture is being drawn, the last one is shown moved and scaled as if the projection had not changed.
  Near the middle of a view that is zoomed in the two differ by little.
- The tabs of continents and regions keep Lambert's about their node until [phase 34](phase-34-one-map.md) takes
  them away. `-render` is left alone.

## For Rich to decide

Asked through the question dialog when the phase starts, with pictures from a prototype: a region at 65° of latitude
and a continent, each drawn each way, and the handover at several zooms.

- How the flat map serves when zoomed in. Claude would take the first.
  1. The mix above.
  2. No mix. The flat map is equirectangular at every zoom, and the globe is what is zoomed in on. Nothing is built,
     and a region far from the equator stays stretched on the flat map.
  3. An equirectangular map whose east-west scale follows the latitude at the middle of the view. North stays
     straight up all over it and both directions are direct, but land away from that latitude is drawn too wide or
     too narrow: a continent of 6,000 km about 60° would be ten times too wide at its northern edge.

Rich chose the first on 2026-12-31, from pictures of the world "demo": a region at 65° north, a continent about 42°
north and one that lies over the north pole, each drawn the three ways, and the handover at seven zooms. He was also
asked where the handover is to run, and took it as the prototype had it: see the notes.

## Tasks

- [x] A prototype and its pictures, and Rich's choice recorded here.
- [x] `model/render`: the projection, forward and inverse, with its extent, its north and where it is cut.
- [x] `ux`: the viewport drags, zooms, fits and reveals with a projection that follows the view, and the flat map
      of the world has a compass once north leans.
- [x] Times of the base layer and the overlays at a share of 0, of a half and of 1, against the equirectangular and
      Lambert's, in the views of [phase 26](phase-26-abreast.md).
- [x] `plan/design.md`: "Rendering" and "App".

## Done when

- `./build.sh -a` passes.
- Tests pin that forward and then inverse returns the point, at several shares and latitudes and over all that a
  view shows; that a picture at a share of 0 is the equirectangular's and at 1 is that of Lambert's about the
  middle; and that a drag leaves the point that was grabbed under the mouse.
- A picture at a share between 0 and 1 takes no more than half as long again as one of the equirectangular.
- Rich has dragged and zoomed the world's flat map from the whole world to a region near a pole.

## What was measured

The views of phase 26 are of a region, and so are all at a share of 1, where the map is Lambert's. The times are
therefore for the two windows of those views, about the middle of the same region, `c1/r1` of the world "demo" at
9° south, at the scales that give the three shares. Each is drawn from the world's map and its four continents',
which is what the world's tab has until [phase 32](phase-32-zoom.md), with the coastline, the rivers, the borders,
the roads and the cities. The equirectangular and Lambert's are at the same scale about the same point. Times are
the best of seven, in ms, on Rich's machine.

| Window                 | Share | Base: mix | equirect. | Lambert's | Picture: mix | equirect. | Lambert's |
| ---------------------- | ----- | --------- | --------- | --------- | ------------ | --------- | --------- |
| 1,100 square, 1 px/pt  | 0     | 20        | 18        | 21        | 58           | 60        | 61        |
| 1,100 square, 1 px/pt  | 0.5   | 21        | 19        | 19        | 69           | 56        | 53        |
| 1,100 square, 1 px/pt  | 1     | 18        | 19        | 16        | 46           | 47        | 46        |
| 1,800 × 1,400, 2 px/pt | 0     | 112       | 115       | 107       | 211          | 207       | 201       |
| 1,800 × 1,400, 2 px/pt | 0.5   | 120       | 112       | 109       | 218          | 196       | 186       |
| 1,800 × 1,400, 2 px/pt | 1     | 101       | 114       | 106       | 172          | 186       | 174       |

- At a share of 0 and of 1 the mix is the other projection, and takes its time. The times differ by what two runs
  of the same picture do.
- Halfway, the base layer takes 1.07 times as long as the equirectangular's and the picture from 1.11 to 1.24
  times, against the half as long again that was allowed. All of what the overlays add is in finding where each
  point falls.
- About a region at 65° north, `c3/r5`, the picture halfway took 37 ms in the small window and 175 ms in the large,
  against 37 and 170 for Lambert's. The equirectangular cannot be moved that far north at that scale.
- Before the overlays went on from the last point's landing and stopped once near enough for a picture, the small
  window's picture halfway took 78 ms: 1.42 times the equirectangular's.

## Notes and deviations

- The first two tasks are one commit. The prototype is the projection, and only its pictures and the scans below
  were thrown away.
- The two projections are mixed on the sphere, as hoped: `Mixed.Inverse` takes the point that each has at a position
  and returns the point in the direction of their weighted mean. That is direct, so the base layer costs little
  more than the equirectangular's. `Forward` is found by steps.
- The plane has the middle of the view at its origin, as Lambert's has, and not at the equirectangular's own
  position for it. A view of the flat map is then a projection about its middle with `X` and `Y` of 0, and
  `render.Flat` makes one from a longitude, a latitude, a scale and the size of the image. At a share of 0 the
  pixels are those of the equirectangular to the bit, and at 1 those of Lambert's about the middle.
- The handover runs by how much of the world a view shows, not by its zoom, which means nothing without the shape of
  the window. The map is equirectangular while a view shows half of the way around the world (π of longitude) or
  1.8 radians of latitude, or more. It is Lambert's once a view shows 60% of both or less, and the share between
  follows a smooth step of the logarithm. In a window of three by two that is from 2.3 to 3.9 times the size at
  which the whole world fits. Rich took this as prototyped. A slower handover, ending when a view shows a quarter of
  the way around, was the other choice.
- It cannot start sooner. More than a quarter of the way around from the middle, the equirectangular's share runs
  the other way near a pole than Lambert's, and the map folds there: some of the world is shown twice.
- Between the two, the map uses only a part of the plane: 5% more each way than the largest view that the handover
  allows. Further out a point of the sphere can fall at a second position, and Lambert's has no point at all for a
  position 2 from the middle. `Inverse` shows nothing outside that part and `Forward` reports a point that falls
  outside it as not shown. No view that `Flat` returns reaches it.
- How far a view can be moved changes with the share, so that nothing jumps. At 0 the view is kept within the
  equirectangular, as now. Side to side, it may cross the date line by the share of half its width, and at 1 it goes
  all the way around. Toward a pole, the equirectangular's share is the wrong way round past the pole, and folds the
  map once it outweighs Lambert's: where the map is as wide as it may be, that is about the square of the share over
  what is left of 1, in radians past the pole. A view may reach a third of that past a pole, and no further than
  puts the pole at its middle. Above a share of about a half that is no limit at all.
- The scans that showed this were thrown away with the prototype. They took 126 shapes of view, each at the limit of
  where it may be moved and at ten latitudes short of it, at shares from 0.001 to 0.999: no fold, and every one of
  82,533 positions of each found again by `Forward`. `TestFlatShowsEachPointOnce` keeps a smaller scan of the same
  kind.
- `Forward` starts between where the two projections have the point and takes the step that would bring it there
  if the map were straight, halved while it does not bring it nearer. Near a pole at a low share the guess can be
  too far off, and near the edge of the part that is used the steps can find the second position. The point is then
  followed from where Lambert's has it, as the share falls from 1 to the one wanted. A point costs about 180 ns that
  way.
- Three things keep the overlays near the equirectangular's time. A spotter looks for each point from the landing of
  the last one, if that is near: where it fell and how the map lies there, which saves working that out again. It
  stops once a step is shorter than a hundredth of a pixel, after which the point is far nearer than that, since
  each step leaves about the square of what the last one did. And a grid over the plane of Lambert's marks where
  the points that the map shows can fall, so that a point outside what a view can show is ruled out at once.
  Without the grid such a point was followed all the way, and a picture at a low share took 2.7 times as long as
  the equirectangular's.
- A view's sight goes by positions around the image, and a little way outside it. Just past the start of the
  handover those are outside the part of the plane that is used, which made the sight the whole sphere and left
  nothing out. They are now brought in to the edge of that part.
- The test that measured the times was not kept, as before.
- The viewport keeps the point of the sphere that was grabbed, as it does for a globe, and finds the middle that
  shows it under the mouse. While the map is equirectangular that is a subtraction. After that it is found by steps
  that go by how the point under the mouse moves with the middle, a stretch of the way at a time when the mouse has
  gone far, since the steps can end short of a middle that is far off. A middle that a limit holds back one way is
  moved the other way alone.
- North stays straight up at the middle, so the map cannot be dragged on over a pole, as the approach had it. A drag
  toward a pole ends with the pole at the middle of the panel, and a drag to the side then turns the map about it.
  Every part of the world can still be brought to the middle.
- So the compass of the flat map, which shows north at the middle, has only two things to show: a needle straight
  up, or the N or S of a pole. It is there once the map has left the equirectangular, as the task asks, where it
  says that north is not straight up everywhere.
- Until there is a picture of the map about its new middle, the last one is moved, turned and scaled to put what
  was at its middle, and what was a little way to the right of that and below it, where the view now shows them.
  Without the turn, a map dragged around a pole stood still until its new picture came.
- Two views that show the same thing have to be equal, since that is how a map view knows that its picture is still
  good. A view of the flat map made afresh has a projection of its own, so the viewport keeps the one that it has
  when the new one is the same.
- Halfway through the handover, the map of a large continent that fills the view is still partly equirectangular:
  a continent of 9,700 km across is 3% of the way to Lambert's when it fits a window of three by two, and one of
  7,600 km over the pole is 60% of the way.

## Verification

- `./build.sh -a` passes.
- With any one of these put in, a test fails: more allowed past a pole than the map can show without folding, the
  equirectangular end found without its middle, a point not followed from Lambert's when the first steps miss it, a
  handover that starts with more of the world in view, positions outside the part of the plane that is used taken for
  the sight, and the last picture not taken to stand in for one of a flat map about another middle.
- A picture halfway through the handover with every overlay was drawn three times, with two processors and with all of
  them, and was the same byte for byte.
- The app was driven off screen, not by hand: its pictures were looked at when fitted, halfway through the handover,
  with a pole at the middle, turned about the pole, and zoomed back out to the whole world. The item of "Done when"
  that is Rich's is open, so the phase stays in progress.
