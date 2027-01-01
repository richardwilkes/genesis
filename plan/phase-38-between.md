# Phase 38: the levels between a continent's map and a region's

Status: done

Goal: as a view is zoomed in, what it shows of a region sharpens a level of the mesh at a time, and not by the three
levels that lie between the map of a continent and that of a region all at once.

Taken from the [backlog](backlog.md) on 2027-01-01. See [phase 35](phase-35-overviews.md), which cut from a region's
map what moves when that map takes over and left what sharpens, and [phase 32](phase-32-zoom.md), which has a view
call for the maps of regions.

## Why

- A continent's map has cells 7.5 km apart and a region's has them 0.9 km apart, three levels finer. A view calls for
  the region's map once the continent's cells are 3 points apart, which is 6 pixels on a display of two pixels to a
  point. All that lies within one of those cells comes at once: the shape of the coast, the relief, the lesser lakes
  and the patches of each biome.
- A region's map can take most of a gigabyte. A view that shows more regions than the limit on memory has room for
  shows the rest by the continent's cells, however far in it is.

## Approach

- A coarse map of a region is its finished map cut down to a level between its continent's and its own: the cells of
  that level, with the height, the climate of the year, the lake and the biome that the region's map has at each.
  It has none of the region's rivers, places or roads. The mesh of a region's map starts with the cells of each
  coarser level in turn, so a coarse map is the start of each layer, on the mesh that the same cells and halo of the
  continent's give when divided fewer times. The maps of regions that meet agree at such a cell as they do at any.
- The levels are the two below a region's own that are finer than its continent's: 12 and 11 as the levels are unless
  a spec changes them, with cells 1.9 km and 3.75 km apart and a quarter and a sixteenth as many of them.
- `Atlas.Coarse` gives the coarse map of a region at a level: the one that the atlas has, or the one in the cache,
  or one cut from the region's map, which is generated if need be and let go again as it is for an overview. The
  cache has a file for each level, which holds the layers and not the mesh. Whenever a region's map is generated for
  an overview or for a coarse map, the overview and both coarse maps are cut from it and kept in the cache, so the
  pass that cuts the overviews of a world leaves every coarse map on disk. An atlas keeps one coarse map of a
  region, the last that it was asked for, until it is told to let go of it. A coarse map stands for as long as the
  region's overview does.
- A scene draws a coarse map as it draws any map of a region: the maps below a continent's share out its triangles
  by the same rule. It has the overview of a region that it has a coarse map of, as it does of one that it has no
  map of, so the region's cities, and the continent's rivers and highways across it, are where phase 35 put them.
- A view calls for a coarse map of each region that it shows any of, one level at a time, each when the cells of the
  level before are 0.75 points apart: the coarser from 10 km to a point, the finer from 5 km, and the region's own
  map from 2.5 km as now. What sharpens at each step is then within a cell that is a pixel and a half across. The
  region's own map takes the place of its coarse map when it arrives, and the finer coarse map that of the coarser.
- The coarse maps count toward the limit on memory with the maps of regions, and are let go before those are. A view
  keeps one a little way out of view and a step further out than it calls for it at, as it keeps a region's map.
- The readout reads a coarse map for the land, and the continent's map for the river and for what may be added.
- `-render -refined` draws by the coarse maps that its view calls for.

## Decided by Rich

Asked through the question dialog on 2026-12-31, with the figures under "What was measured", and answered on
2027-01-01.

- The levels take over from further out: 10 and 5 km to a point, with the region's own map from 2.5 km as now. The
  other choice was to put each off, with the region's own map from 0.6 km to a point, which takes far less memory
  but sharpens by three pixels a step and needs the towns and the roads cut into the coarse maps.
- One commit for each task.

## Tasks

- [x] `model/gen`: the coarse map of a region, with `Atlas.Coarse`, its files in the cache, when it stands and how
      much it takes.
- [x] `model/render`: a scene draws a coarse map with the overview of its region, a view says which coarse maps it
      calls for and keeps, and a scene of many maps is no slower to make ready than its maps are to draw.
- [x] `ux`: the coarse maps that a view calls for are asked for, kept within the limit and shown, and the readout
      and the menu go by the continent's map for what a coarse map lacks.
- [x] `model/render`: `-render -refined` draws by coarse maps.
- [x] Figures for "demo": what the coarse maps take on disk and in memory, how long one takes to read, and the time
      of a picture at each step.
- [x] `plan/design.md`: "Sphere mesh and refinement", "Pipeline and atlas", "Rendering", "App" and "Command line".

## Done when

- `./build.sh -a` passes.
- Tests in `model/gen` pin that a coarse map has at each of its cells what the region's map has there, on the mesh
  of its level; that one read from the cache is the one that was cut; that cutting an overview leaves the coarse
  maps in the cache; and that a revised atlas keeps a coarse map that the change does not bear on and lets go one
  that it does.
- Tests in `model/render` pin that a scene with a coarse map of a region draws the region's land from it and marks
  the region's cities where its overview has them, and which coarse maps a view calls for and keeps at each step.
- Tests in `ux` pin that a view is given the coarse map that it calls for, that the region's own map takes its
  place, and that a coarse map is let go once no view keeps it.
- Pictures of one stretch of "demo" at a ladder of zooms, with and without the levels between, show the coast
  sharpen a step at a time.

## What was measured

All of the world "demo", on Rich's machine, by tests that were not kept. It has 4 continents and 189 regions, which
have 3,177,067 of their continents' cells between them, and 3,845,599 with the halo of each.

What a view calls for at each step, with its middle at the middle of each continent in turn:

| View, in points | Step             | Regions, mean and most | Cells, mean and most |
| --------------- | ---------------- | ---------------------- | -------------------- |
| 1,400 by 900    | 10 km to a point | 54 and 77              | 4.5 M and 6.4 M      |
| 1,400 by 900    | 5 km to a point  | 29 and 40              | 10.3 M and 15.0 M    |
| 1,400 by 900    | 2.5 km, as now   | 12 and 14              | 20.1 M and 25.9 M    |
| 2,200 by 1,300  | 10 km to a point | 91 and 113             | 7.4 M and 9.1 M      |
| 2,200 by 1,300  | 5 km to a point  | 44 and 59              | 15.2 M and 21.1 M    |
| 2,200 by 1,300  | 2.5 km, as now   | 22 and 28              | 32.0 M and 44.7 M    |

What the coarse maps of all 189 regions take, and how long one takes to read from the cache, which includes making
its mesh from the continent's:

| Level | Cells      | On disk  | In memory | Read, mean and most |
| ----- | ---------- | -------- | --------- | ------------------- |
| 11    | 15,226,123 | 421 MB   | 1,927 MB  | 13 ms and 31 ms     |
| 12    | 60,592,558 | 1,677 MB | 7,643 MB  | 44 ms and 125 ms    |

That is 29 bytes a cell on disk and 133 in memory, which is mostly the mesh. A view is asked to make room for 160.

A picture of 1,100 by 700 points, at two pixels to a point, about the city of Vibosu, in the Biome style with the
coastline, the rivers, the regions, the roads and the cities, as the best of six. "Without" is the same view drawn
from the maps of the continents alone, as it was before this phase:

| Km to a point | Coarse maps                  | Their memory | Picture | Without |
| ------------- | ---------------------------- | ------------ | ------- | ------- |
| 12            | none                         |              | 194 ms  | 185 ms  |
| 9.9           | 57 of level 11               | 619 MB       | 168 ms  | 164 ms  |
| 7             | 38 of level 11               | 458 MB       | 115 ms  | 85 ms   |
| 4.9           | 25 of level 12               | 1,290 MB     | 104 ms  | 69 ms   |
| 3.5           | 16 of level 12               | 810 MB       | 83 ms   | 59 ms   |
| 2.6           | 11 of level 12               | 531 MB       | 69 ms   | 52 ms   |
| 2.4           | none: the maps of 10 regions |              | 108 ms  | 106 ms  |

The 57 were read in 0.8 s and the 25 in 1.4 s, on one goroutine. The first picture with maps that have not been drawn
before takes longer, since each is shaded once: 564 ms with the 57 and 435 ms with the 25, against 429 ms with the maps
of the 10 regions. Finding the map that draws a point took 285 ns with the 57 before a scene had its index of the maps
that hold each cell, takes 194 ns with it, and 94 ns in the scene without them.

## Notes and deviations

- A coarse map is a `gen.Map`, which `Map.Coarse` tells from a region's own, and not a type of its own: a scene, the
  finder and the readout take it as they take any map of a region. It has the region's path, and the continent's map
  as its parent.
- A region has both coarse maps only where its own map is three levels finer than its continent's or more. It has
  one where that is two levels, and none where it is one.
- A scene shares out the triangles of a map among the maps below it through an index of the maps that hold each of
  its cells, which it builds the first time that it is asked, where it went through every map below for each
  triangle. That took the raster of a picture of "demo" with 57 coarse maps from 126 ms to 77 ms.
- Under the limit on memory the maps of regions are let go before the coarse maps, and not after them as planned. A
  view that has no room for all that it calls for then still has the land of each region finer than its
  continent's map has it, and a coarse map frees little.
- A world reads the coarse maps that are at hand, which are those that its atlas or the cache has, off the UI thread
  and about 100 ms of them at a time, and shows each batch as it comes. One that is not at hand is cut by the cutter
  that cuts the overviews, ahead of the overviews that are left, along with the overview of its region. A world with
  no cache so gets its coarse maps a region at a time, as it gets its overviews.
- The row under the map counts a region that lacks a coarse map among those that are left in "Refining the far
  view".
- A picture that was being drawn when a coarse map came is shown until there is one with it, as phase 35 has it for
  an overview. Without that a view would show no new picture until the last batch had been read.
- Where a coarse map is drawn, the readout names a river as the continent's map has it there, and only a city may
  be added from the menu, as where the continent's own map is drawn.
- A view goes by points, so in a world whose continents are coarse enough a view of all of it calls for coarse maps.
  That is so of the world that the tests of `ux` use, whose continents are at level 7. The helper that leaves them
  room for the maps of the continents alone now abandons what was being cut when the room ran out, which before
  came all the same.
- `-render -refined` has no limit on memory as the app has, and holds every coarse map that its view calls for at
  once. A picture of all of "demo" calls for none at 2,048 pixels, for that of every region at level 11 at 4,096 and
  at level 12 at 8,192, which have 15 M and 62 M cells between them.
- A call to `Atlas.Coarse` that is canceled leaves the atlas with no coarse map, so that a world which gives up on
  one does not have its atlas keep a map that it knows nothing of.
- A coarse map that cannot be read is not asked for again until the world is generated again, as an overview that
  cannot be cut is not. Nothing pins that, since no test has a region whose map cannot be generated.
- The year turned while this phase was under way. Lint has since wanted the copyright header of every source file to
  end in 2027, as [phase 0](phase-0-scaffold.md) foresaw, and fails on each that says 2026 alone. The files that this
  phase added say 2026-2027. Every other one was brought to that for `./build.sh -a` to pass, which is not a task of
  this phase.

## Verification

- `./build.sh -a` passes, with the copyright year of every source file brought to 2026-2027.
- With any one of these put in, a test fails. In `model/gen`: an overview cut without the coarse maps going to the
  cache; a revised atlas that carries every coarse map, or that leaves one with the map of a continent which is another
  now; a coarse map that stands whatever it was cut from; a halo of two rings. In `model/render`: the overview of a
  region left out of a scene that has a coarse map of it; every level called for from as far out; coarse maps kept no
  further out of view, or no further out, than they are called for; `-refined` without them. In `ux`: a view that is
  not given a coarse map; one that is kept though no view keeps it, or though the world has the region's own map;
  nothing read of those that are at hand, or what was read not taken; coarse maps that do not count toward the limit,
  or that go after their continent's map; a river looked for in the coarse map; a town or a village offered where one
  is drawn; a picture thrown away for lacking a coarse map that came while it was drawn.
- Nothing pins four of the rules by which a scene shares out the cells of a map among the maps below it, none of which
  this phase changed: that a map draws a triangle only where it has the whole of each cell, which of two maps that are
  as near draws it, and that only such a map hides a line of the parent's. So what the scene's index gives was
  compared with the search through every map that it took the place of, for every triangle and every cell of three
  scenes of "demo": one with 38 coarse maps, one with the maps of 10 regions, and the world with its 4 continents. None
  differed.
- Those four rules have been pinned since, each by a test of `model/render` that fails with the rule changed. A point
  as near to two maps is found in the one that came into the scene first. A highway of the continent's is hidden
  neither at a cell that a map has not the whole of, nor by a map that has no roads. That a map must have the whole of
  a cell to draw a triangle shows only at the rim of its continent's map, the one place where a map has a triangle and
  the whole of none of its cells: everywhere else such a map has nothing of the triangle to draw. A scene of several
  regions draws such a triangle from the continent's map, whose lines nothing hides there, which the test has a
  continent of two cells for, since few regions of a generated world reach the rim of their continent's map.
- A scene of one region drew such a triangle from the region's map, since a finder asked the only map below a
  continent's for a point before the continent's, and drew the region's lines there beside the continent's, which
  nothing hid. Rich chose, on 2027-01-01, that the continent's map draws it however many maps the scene has. So a map
  that is the only one below its parent now goes by the rule that several do, and the same test has a scene of the one
  region. A finder still asks such a map first when every triangle that it has is drawn from it, which holds for all but
  a map that reaches the rim of its parent's. This takes the place of what [phase 30](phase-30-parents.md) kept, that a
  map alone is drawn wherever it holds the point.
- The test of the tab has a world with one small continent whose maps are at levels 8 and 10, so that a view of all of
  it is too far out to keep a coarse map. In the world that the other tests of `ux` use, such a view calls for them.
- Looked at in pictures drawn off screen from "demo", about Vibosu at 12, 9.9, 7, 4.9, 3.5, 2.6 and 2.4 km to a point,
  each with and without the coarse maps. At 12 the two are the same. From 9.9 the shore of the lake by Vibosu has the
  bays that the continent's map lacks, and the edges of the biomes are finer. From 4.9 the shore, the islands, the
  relief and the patches of each biome are all but those of the region's own map, so that between 2.6 and 2.4, where
  that map takes over, the towns, the roads and the lesser rivers arrive and little else changes. Without the coarse
  maps the land is that of the continent's cells down to 2.6 and changes all at once at 2.4. The app was not run by
  hand.
