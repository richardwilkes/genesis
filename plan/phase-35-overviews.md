# Phase 35: a far view cut from the regions' maps

Status: in progress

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

## Decided by Rich

Asked through the question dialog on 2026-12-31, with the times below.

- The overviews are asked for at once, as soon as the maps of the continents in view are there, behind every map
  that the view calls for.
- The option of `-render` is `-refined`, and is off unless given.

## Tasks

- [x] `model/gen`: the overview, cut from a region's map, with `Atlas.Overview`, its file in the cache, and when it
      stands.
- [x] `model/render`: a scene draws the overviews that it is given, and takes the cities, the rivers and the
      highways of a region from its overview.
- [x] `ux`: the overviews of the regions in view are asked for, the row under the map tells of them, and the
      readout reads them.
- [x] `model/render`: the option of `-render`.
- [ ] Figures for "demo": the time to cut every overview afresh and to read them all from the cache, what they take
      in memory and on disk, and the time of a picture of the whole world and of a continent with them.
- [ ] `plan/design.md`: "Pipeline and atlas", "Rendering", "App" and "Command line".

## Done when

- `./build.sh -a` passes.
- Tests in `model/gen` pin that an overview has its cities where the region's map has them, and a way for each step
  of a river or of a highway of the continent's that leaves one of the region's cells, by way of the cells that the
  region's map has the line in; that one read from the cache is the one that was cut; and that a revised atlas
  keeps an overview that the change does not bear on and lets go one that it does.
- Tests in `model/render` pin that a scene with the overview of a region and a scene with its map mark the region's
  cities at the same points, and that a river or a highway drawn from the overview lies along the one of the map.
- Pictures of one stretch of "demo" at a ladder of zooms across the handover, with and without overviews, show
  nothing that moves with them.
- A picture of the whole world with every overview takes no more than twice what it takes without. If it takes
  more, a coarser cut at the world's cells is drawn from far out.

## Notes and deviations

- An overview holds no layers, only the biomes that differ. The approach took a region's map to differ from its
  continent's at the continent's cells, in its water and its biomes. It all but does not. Counted over the 3,177,067
  cells that the 189 regions of "demo" own, a region's map has another height at 2 of them, another temperature at
  the same 2, another flow at 45, a lake at the very cells where the continent's has one, and another biome at
  17,980, which is 0.57% of them and 3.9% in the region with the most. Nearly all of those are a wetland in the one
  map and a forest in the other, since a region's map finds its wetlands from its own water. They show: a patch of
  wetland some cells across comes or goes when the region's map takes over. What shifts then is that, and what lies
  between the cells: where a city stands, and the way that a river or a highway takes from one cell to the next. So
  an overview is the sites of the region's cities, those ways, and what covers each of the region's cells that its
  map has another biome for, and a picture has them drawn over the continent's own map. It is not a patch of the
  continent's mesh, and a scene has no more maps for it.
- A way is the points of the cells that the region's map has the line in, less those that the line through the
  rest passes within a sixteenth of the distance between the continent's cells of. A river's way runs on from one
  of the continent's cells to the next, since a region's map keeps the way on from every such cell. A highway's
  runs between two of the continent's cells that the region's stretch passes through, which need not be neighbors.
  An overview has the ways that start at the region's own cells, so that those of two regions share out a line
  between them with none of it twice.
- An overview is cut from a region's map as the stages that put people on the land leave it, and holds no names:
  a city has the name that the continent's map gives it. So it stands through a change of any name, and is then
  handed out as one of the continent's map by its new names.
- What says whether an overview stands is what its region's map was made from, which is the continent's map of
  each of those tiers, and what the stages that made it were told of the spec. Its file in the cache is kept under
  the first and named for the second, as a map's is.
- `Atlas.ReadyOverview` gives the overview that an atlas has without generating anything, as `Atlas.Ready` does a
  map.
- The region's map that an atlas generates for an overview alone is let go as soon as the overview is cut. One
  that was asked for through `Atlas.Node` is kept until it is forgotten.
- An atlas keeps an overview whatever becomes of the maps, and an overview has the map of its continent. So one
  that the atlas keeps lets go of that map when the atlas forgets the continent, or is revised to a spec that gives
  the continent another map, and is given the map that there then is when it is next asked for. The map of a
  continent would otherwise stay for as long as the overview of one of its regions did.
- `render.NewSceneOver` makes a scene with overviews. One is left out unless it is of a continent's map that the
  scene has and of a region that the scene has no map of.
- The Biome style draws a cell of a continent's map by the biome that an overview has for it, and `Scene.Biome`
  gives the readout the same. The other styles draw nothing of an overview.
- A river needs no rule for who draws it. The maps of regions that meet have a river of the continent's take the
  same way where they overlap, so a step of it is the same line whether it is drawn from the continent's map by
  the overview's way or from the map of a region that reaches there.
- A highway does, since each region's map has its own way for one between the cells where the maps agree. The
  overview's way from a cell of its region is drawn whatever other map has that cell, and the map of a region
  beside it gives the highway up at the first such cell, as it does to the map of a region that is nearer.
- `render.OverviewCalls` says which overviews a view calls for: that of every region of each continent that it shows
  any of and that there is a map of, the nearest to its middle first, whether it shows the region or not.
- The world's document has overviews cut for the view of the world's own tab, while that tab is in front. The tab of
  a continent or of a region draws by the overviews that the world has, so that every tab of a world has a city in
  one place, and asks for none.
- An overview is cut only while nothing else is being generated for a view, and a map that a view calls for waits
  for the overview that is being cut, so a world generates one thing at a time for its views. Nothing is let go to
  make room for the map that an overview is cut from: it is cut once there is room, and a region's map that the
  world keeps is cut from as it is.
- A picture that was being drawn when an overview came is shown until there is one with the overview. A picture had
  to be of the very scene that the view has, so a tab would have shown no new picture for as long as overviews came
  faster than pictures are drawn.
- The row under the map says "Refining the far view: 37 regions to go…", with a bar and no button, while an
  overview is being cut and no map that the view calls for is on its way.
- A city that is selected is ringed where the overview of its region has it, as it is drawn.
- A change to the spec stops the overview that is being cut, which is asked for again if it is still wanted. The
  overviews of a continent's regions are brought up to date as soon as the continent's map is, by
  `Atlas.ReadyOverview`, so those that still stand are not taken away and put back.
- `-render -refined` draws from the maps of the continents that the picture shows any of as well as from the node's
  own, as the tab of a world does, since a picture of the world from the world's map alone has nothing that an
  overview bears on. It cuts the overviews of the regions that the picture shows any of, and no others. Its report
  counts all of that as generated, and lists the stages of the node's own map alone.
