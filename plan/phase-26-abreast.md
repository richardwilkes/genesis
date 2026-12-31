# Phase 26: the lines of each map worked out on a goroutine of its own

Status: done

Goal: the coastline, the rivers, the borders and the roads of a picture are worked out for each of its maps on a
goroutine of its own, and while the base layer is drawn, so that the lines no longer wait on one core before the
canvas is given them.

Taken from the [backlog](backlog.md) on 2026-12-31. See [phase 25](phase-25-bands.md), which left working out the
lines as the largest part of what the overlays cost.

## What was measured

As in phase 25: the region `c1/r1` of the seed "demo" at the usual mesh levels, on 16 cores, with canvas v0.4.1, a
picture being the base layer and all five overlays. Each time is of the picture alone and then with the neighbors
shown, and is the best of seven. From one run to the next a time moves by a few milliseconds.

| View                             | Neighbors | Before        | After         |
|----------------------------------|-----------|---------------|---------------|
| 1100 square, density 1           | 13        | 52 / 112 ms   | 40 / 71 ms    |
| 1800 by 1400, density 2          | 15        | 72 / 187 ms   | 60 / 126 ms   |
| The same, zoomed out to a half   | 30        | 100 / 421 ms  | 80 / 264 ms   |
| The same, zoomed in four times   | 3         | 54 / 53 ms    | 42 / 46 ms    |

Each overlay drawn by itself with the neighbors shown, with no base layer under it. The time in brackets is the
canvas's share, timed inside a copy of the library:

| Overlay   | First view, before | After           | Third view, before | After            |
|-----------|--------------------|-----------------|--------------------|------------------|
| Coastline | 8.9 (5.4) ms       | 7.7 (5.4) ms    | 28.8 (15.3) ms     | 19.3 (15.7) ms   |
| Rivers    | 26.3 (6.2) ms      | 11.1 (5.9) ms   | 136.1 (28.1) ms    | 40.5 (26.2) ms   |
| Roads     | 22.2 (7.6) ms      | 11.1 (6.9) ms   | 67.8 (26.9) ms     | 31.3 (26.5) ms   |
| Regions   | 5.2 (0.9) ms       | 5.1 (0.9) ms    | 9.1 (4.5) ms       | 9.2 (4.6) ms     |
| Cities    | 3.5 (1.2) ms       | 3.5 (1.2) ms    | 34.9 (6.1) ms      | 34.3 (5.9) ms    |

The base layer of those two views takes 41 and 130 ms. The overlays add less to a picture than they take by
themselves, 30 ms in the first view where they come to 38, since their lines are worked out while the base layer is
drawn.

The first picture of maps that nothing has been drawn of, which also works out what is kept with each map, took 270 ms
in the first view alone and now takes 122 ms. With the thirteen neighbors added it took 1095 ms and now takes 577 ms.

## Approach

- The lines of an overlay are worked out as jobs, one for each of the scene's maps and one for each map above them
  that is drawn from. Each job has a path of its own, or one for each width, and its own pen. The jobs of all the
  overlays are started together, each on a goroutine of its own, before the base layer is drawn.
- What the jobs return is taken in the order of the jobs and not in the order that they are done. The paths of one
  width are joined into one path, a map's after those of the map before it, which is the path that the one goroutine
  made before. The overlays are then drawn in the order that they were, each waiting for its own lines.
- The graticule and the cities are worked out as they were, as they are drawn. The marks and the names of the cities
  are placed one after another, each by what was placed before it.

## Tasks

- [x] `model/render`: the coastline, the rivers, the borders of the regions and the roads of each map are worked out
      on a goroutine of its own, and joined in the order of the maps.
- [x] `model/render`: a picture starts on its lines before its base layer.
- [x] Times at the usual mesh levels, before and after.

## Notes and deviations

- A picture is the same to the byte as it was, in each of the four views, alone and with neighbors.
- The roads of a scene of more than one map went wrong when nothing had been drawn of the scene before: which map a
  stretch of a highway is drawn from goes by how far each map reaches, and only drawing the base layer worked that
  out. The roads now see to it themselves. A picture always drew its base layer first, so the app did not show it,
  but drawing the overlays alone did, and so would starting on the lines before the base layer have done.
- A job is started for every map at once, with no limit on how many run together. With thirty neighbors that is some
  hundred short jobs, which the Go scheduler shares out among the cores.
- The borders of the regions gain nothing in these views, which have the borders of one continent's map and so one
  job. The cities gain nothing either, and with thirty neighbors they are now an eighth of the picture, which is in
  the [backlog](backlog.md).
- Where the 71 ms of the first view with neighbors now go: 41 ms to the base layer, about 20 ms to the canvas for the
  overlays, and the rest to placing the cities, tracing the borders and what of the lines is not done when the base
  layer is.
- The test that measured the times was not kept, as before.

## Verification

- `./build.sh -a` passes.
- The pictures of the four views, alone and with neighbors, were compared byte for byte with those drawn before the
  change.
- Two new tests pin that what the jobs return is in the order of the jobs when they are done in the reverse of it,
  and that paths are joined by their index. The test of a scene's overlays now also draws the roads of a scene that
  nothing has been drawn of, and the lines of the first map of a scene in which it is given second.
- With any one of these put in, a test fails: what the jobs return taken in the order that they are done, a path
  joined at the wrong index, the paths of all but the first job dropped, the coastline of the maps above left out,
  the rivers of all but the first map left out, and the roads not seeing to how far each map reaches.
- The tests of `model/render` pass under the race detector.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
