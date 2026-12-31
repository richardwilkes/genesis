# Phase 35: a far view cut from the regions' maps

Status: not started

Goal: once the map of a region has been generated, what a view shows of that region from far out is cut from that
map, so that zooming in adds to the picture and moves nothing in it.

Asked for by Rich on 2026-12-31. See the background in [phase 30](phase-30-parents.md), of which this is problem 5.
It needs the scene of phase 30 and the scales of [phase 33](phase-33-marks.md).

## Why

- A view from far out is drawn from a continent's own map, and a near one from a region's. The two are worked out
  apart, so they differ where the one takes over from the other.
- What differs: where a city is, which the continent's map has to the nearest of its cells, 7.5 km apart, and the
  region's on the best site about that cell; the course of a river between two of the continent's cells; the way
  that a highway takes; the lakes and the hollows; the biomes.
- What does not: the heights at the continent's cells, which a region's map keeps. So the coast and the relief gain
  detail within one of the continent's cells and are otherwise where they were. That sharpening stays after this
  phase. It shows because the levels are eight times apart, and the [backlog](backlog.md) has the levels between.

## Approach

- An overview is a small record cut from the finished map of a region. It holds:
  - The layers that the styles draw, at the continent's cells that the region's map has. They are held as a patch of
    the continent's mesh that is not divided further, so a scene draws an overview as it draws a map, by the rule
    of [phase 30](phase-30-parents.md).
  - The region's cities, where the region's map has them.
  - Its rivers that are large enough to be a river of a continent's, 60 m³/s and 3,000 km² drained, as lines of
    points with what they carry, thinned to what a continent's cell can show. Its stretches of the continent's
    highways, likewise.
  - The names that the readout gives for those.
- It holds no town, village, road, track or lesser river. Those are marked only from the scale at which the
  region's own map is drawn, so they are added on the way in and nothing is taken away.
- An overview is small. A region of the average size has some 20,000 of the continent's cells, so an overview
  should take a megabyte or two, and all 189 of "demo" a few hundred megabytes. The atlas keeps every one that it
  has, and the cache keeps each as a file of its own.
- An overview stands for as long as the map that it was cut from would: it has the identity of that map's last
  tier. `Atlas.Overview` gives the one in memory, or reads the one in the cache, or cuts one from the region's
  map, which it generates or reads if need be and does not keep unless a view calls for it. An atlas that is
  revised keeps the overviews that the change does not bear on.
- A scene takes the overviews of the regions that it has no map of. An overview is drawn over its region in place
  of the continent's map and of the world's, at every scale. Its cities take the place of the continent's cities in
  the region, and its rivers and highways that of the continent's there, as those of a region's map do now.
- The world's document asks for the overview of every region of each continent in view, after the maps that the
  view calls for, the nearest to the middle first and one at a time. The row under the map says how many there are
  to come.
- Until the overview of a region is there, the continent's map stands in, and that region shifts once when it
  arrives. For "demo" that is 189 regions at 0.1 to 2.9 s each, a few minutes after a world is first opened, and
  nothing when it is opened again, since the overviews are in the cache. A change to the spec lets go the overviews
  that it bears on, which are asked for again.
- The readout reads what is drawn, so it reads an overview where one is.
- `-render` gains an option that has it generate the overview of every region in the picture first and draw as the
  app does once all of them are there. Without it, `-render` draws from the node's own map, as now, in seconds. What
  it draws depends on neither the cache nor how much memory the machine has, either way.

## For Rich to decide

Asked through the question dialog once there are times to show.

- Whether the overviews are asked for as soon as a continent is in view, or only when a command asks. Claude would
  ask for them at once, behind everything else that is being generated.
- What the option of `-render` is called, and whether it is on unless turned off. Claude would leave it off.

## Tasks

- [ ] `model/gen`: the overview, cut from a region's map, with `Atlas.Overview`, its file in the cache, and when it
      stands.
- [ ] `model/render`: a scene draws the overviews that it is given, and takes the cities, the rivers and the
      highways of a region from its overview.
- [ ] `ux`: the overviews of the regions in view are asked for, the row under the map tells of them, and the
      readout reads them.
- [ ] `model/render`: the option of `-render`.
- [ ] Figures for "demo": the time to cut every overview afresh and to read them all from the cache, what they take
      in memory and on disk, and the time of a picture of the whole world and of a continent with them.
- [ ] `plan/design.md`: "Pipeline and atlas", "Rendering", "App" and "Command line".

## Done when

- `./build.sh -a` passes.
- Tests in `model/gen` pin that an overview has at each of the continent's cells what the region's map has there,
  and its cities where that map has them; that one read from the cache is the one that was cut; and that a revised
  atlas keeps an overview that the change does not bear on and lets go one that it does.
- Tests in `model/render` pin that a scene with the overview of a region and a scene with its map mark the region's
  cities at the same points, and that each river of the overview lies along the river of the map.
- Pictures of one stretch of "demo" at a ladder of zooms across the handover, with and without overviews, show
  nothing that moves with them.
- A picture of the whole world with every overview takes no more than twice what it takes without. If it takes
  more, a coarser cut at the world's cells is drawn from far out.

## Notes and deviations

None yet.
