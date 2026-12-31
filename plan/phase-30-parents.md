# Phase 30: a picture drawn from the maps of more than one parent

Status: done

Goal: a picture is drawn from the world's map and from whichever maps of its continents and of their regions are
given with it, each part from the finest of them that has it, so that the regions of two continents can be drawn in
one picture.

Asked for by Rich on 2026-12-31. This is the first of six phases, 30 to 35, that replace the tabs of a world's nodes
with one map of the world that shows more as it is zoomed in. "Background" below holds what all six rest on.

## Background

Rich's first plan had a world viewed and then drilled into: a tab for the world, one for a continent and one for a
region. Having used that, he asked on 2026-12-31 whether the map could be one continuous view instead, in which
zooming in brings more detail at set points, such as cities, then towns, then villages, and the three kinds of view
go. It can, and this is what was agreed.

What stays as it is:

- The spec, the paths of nodes, the overrides, the atlas, its tiers and the cache. A continent and a region remain
  what is generated and what an override is for. They stop being what a tab is for.
- Everything that is generated. None of these phases changes a map, so none records a golden digest again.
- What phases 14 to 22 built: finer maps drawn in place of a coarser one, asked for by what is in view, kept within
  a limit on memory, and alike where they meet. The continuous map is that, driven by zoom and not by which tab is
  open.

The figures that the design goes by, all of the seed "demo" at the usual mesh levels, from phases 4, 11, 12 and 26:

| What                      | Figure                                                                      |
|---------------------------|-----------------------------------------------------------------------------|
| Cells                     | 60 km apart for the world, 7.5 km for a continent, 0.9 km for a region      |
| The world's map           | 54 MB, generated in 2 s                                                     |
| Its four continents' maps | 1.1 GB between them, about 1 s each                                         |
| Its 189 regions' maps     | 34 to 697 MB each, 265 MB on average, 50 GB between them                    |
| A region's map            | 0.1 to 2.9 s to generate, about 0.1 s to read from the cache                |
| The limit on memory       | Half of the machine's: 8 GB of 16, or 30 regions of the average size        |
| A picture                 | 40 to 80 ms of a region alone, 71 to 243 ms with 13 to 30 neighbors         |

The problems that were found, and the phase that deals with each:

1. A scene has one parent. Drawing leaves out a map whose parent is not that of the scene's own map, so the regions
   of two continents cannot be drawn together. This phase.
2. The flat map. The world's is equirectangular and a node's is Lambert's about the node. One map needs one
   projection that serves at every zoom. [Phase 31](phase-31-flat.md).
3. What can be marked follows what has been generated, and not the zoom alone. Cities come from a continent's map,
   and towns, villages and roads only from a region's, so a town can be marked only once the map of its region is
   there, a moment after the zoom that calls for it. [Phase 32](phase-32-zoom.md) asks for the maps, and
   [phase 33](phase-33-marks.md) sets what is marked at each zoom.
4. A band of zoom that cannot be sharp everywhere. Each level is eight times finer than the one above, and a region's
   map is there whole or not at all. Where a continent's cells are a few pixels apart, a large window can still hold
   more regions than the limit allows. [Phase 32](phase-32-zoom.md) measured it: where the maps of regions take over, a
   window of 1800 by 1400 points calls for 14 to 23 regions of "demo", 3.5 to 7.6 GB, which with the continents' maps is
   just over what a machine with 16 GB allows. The estimate here had been some 35 regions and 9 GB. In that band the
   view fills in from its middle and the rest stays as the continent's map has it. The [backlog](backlog.md) has the
   levels between, which would mend it.
5. A finer map is not a sharper copy of the coarser one. A region's map works out its own water and biomes, has
   rivers from 5 m³/s where its continent's has them from 60, and moves each city from the middle of the continent's
   cell to the best site about it, which can be several kilometers away. So things shift at the zoom where the one
   map takes over from the other. [Phase 35](phase-35-overviews.md).
6. What the tabs gave: two places side by side, and a place kept open while another is looked at.
   [Phase 34](phase-34-one-map.md).

The order is the order of need. Phases 30 and 31 change nothing that is seen and make 32 possible. Phases 32 and 33
make the world's tab the continuous map while the tabs of continents and regions are still there, and Rich tries
that before phase 34 takes those tabs away. Phase 35 can follow 33 or 34.

## What was measured

As in [phase 26](phase-26-abreast.md): the region `c1/r1` of the seed "demo" at the usual mesh levels, on 16 cores, a
picture being the base layer and all five overlays. Each time is of the picture alone and then with the neighbors
shown, and is the best of seven, in the better of two runs. From one run to the next a time moves by a few
milliseconds.

| View                             | Neighbors | Before        | After         |
|----------------------------------|-----------|---------------|---------------|
| 1100 square, density 1           | 13        | 38 / 71 ms    | 38 / 71 ms    |
| 1800 by 1400, density 2          | 15        | 58 / 128 ms   | 58 / 127 ms   |
| The same, zoomed out to a half   | 30        | 78 / 241 ms   | 77 / 243 ms   |
| The same, zoomed in four times   | 3         | 47 / 49 ms    | 46 / 46 ms    |

A search for the point that a pixel shows, timed by itself on one core over every pixel of a view:

| View                             | Before          | After           |
|----------------------------------|-----------------|-----------------|
| The second, alone and with 15    | 76 / 215 ns     | 74 / 210 ns     |
| The third, with 30               | 434 ns          | 431 ns          |
| The fourth, alone and with 3     | 59 / 71 ns      | 55 / 68 ns      |

A view across two continents, which could not be drawn before: the regions `c2/r29` and `c4/r22`, which of all the
regions of different continents lie the nearest to each other, across a strait. It is framed on the two, 1800 by 1400
at density 2, and shows the regions of either continent that are 48 points across or more.

| View                             | Regions          | The first alone | All of them |
|----------------------------------|------------------|-----------------|-------------|
| Framed on the two                | 3 of c2, 2 of c4 | 47 ms           | 64 ms       |
| The same, zoomed out to a half   | 17 of the two    | 45 ms           | 108 ms      |

## Approach

- A scene is the world's map, the maps of any of its continents and the maps of any of their regions. The maps that
  share a parent are a group. Within a group the rule is the one there is now: each triangle of the parent's cells
  is drawn from the map of the group that is nearest to it, and from the parent's map if none of them has it. The
  parent's map is itself one of the group above, which may in turn leave a triangle to the world's map.
- A region's map is left out unless the scene has the very map of its continent that it was refined from, and a
  continent's unless it has the world's, as a map made before its parent was last generated is left out now.
- The finder looks a point up in the world's map, then in the map of the continent that draws the triangle it is in
  there, then in the map of the region that draws the triangle it is in there. That is up to three searches for a
  pixel, where there are two now. The shortcut of [phase 23](phase-23-drawing.md), a pixel in the same triangle of
  the parent's cells as the one before it, holds at each step.
- The coastline, the rivers, the roads and the borders are worked out for each map as now, and a parent's are left
  out wherever a map of the group below it draws, at both levels. A continent's highways are drawn beyond the own
  stretch of each of its regions that the scene has, for every continent of the scene. The places are the cities of
  each continent, less those in a region whose map the scene has, and the settlements of each such region.
- A style whose layers a map lacks is drawn from the nearest map above it that has them, as now, which for the
  plates is the world's.
- `NewScene` takes the maps in any order. A scene is no longer of one map with others beside it, so the callers of
  `Scene.Map` are given what they use it for.
- The app asks for nothing new. The tabs and the readout make the scenes that they make now, through the new
  constructor.

## Tasks

- [x] `model/render`: a scene of the maps of any nodes of a world, in groups by parent, with the map that draws each
      triangle worked out group by group.
- [x] `model/render`: the finder, the base layer and each overlay drawn from such a scene.
- [x] `ux`: the tabs and the readout make their scenes through it, with nothing changed in what they show.
- [x] Times before and after, of the four views of [phase 26](phase-26-abreast.md) and of a view across two
      continents with regions of each.
- [x] `plan/design.md`: "Rendering" and "Tests".

## Done when

- `./build.sh -a` passes.
- The pictures of the four views of phase 26, alone and with neighbors, are the same to the byte as before.
- Tests pin that a scene with regions of two continents draws each region from its own map and the land between
  them from the continents' maps or the world's, and that a point of either region is found in its map.
- A picture takes no longer than it did, give or take the few milliseconds that a time moves from run to run.

## Notes and deviations

- The first two tasks are one commit. What draws from a scene does not build against half of one.
- A scene takes in the maps above each map that it is given, so the map of a region brings its continent's and the
  world's with it. The first map given is always part of the scene. Any other is left out unless it is below the same
  topmost map, each map that it brings is of a node of its parent's, going by their paths, and the scene has no other
  map of that node. That last is what leaves out a map made before its parent was last generated: its parent would be
  a second map of the same continent.
- Both of the rules for what a map draws are kept, since every picture there was had to stay the same. A map that is
  the only one below its parent is drawn wherever it holds the point. Several below one parent share its triangles
  out. So the map of a region that is drawn alone gives up the triangles at its rim when a second is drawn beside
  it, as it did before. [Phase 32](phase-32-zoom.md) has the maps of a view arrive one at a time, where that will
  show more than it does now.
- The maps of a scene are kept in one order, each after the maps below it, and those in the order they came in. For
  the scenes there were, that is the order they were drawn in before. It matters: the lines of an overlay are joined
  in it and the places are sorted from it.
- A finder starts each search below the map that it last went down from, and tries the maps below a map that it
  found the point in by another way. For the scenes there were, it makes the searches that the finder made before,
  in the same order.
- What a search finds is kept in the finder. Handed back from call to call as the triangle and its weights, a
  search of the second view alone took 104 ns a point where it had taken 76, and a picture 4 to 11 ms longer. Kept
  in the finder it takes 73 ns.
- Two continents that lie against each other each draw the border between them, as [phase 14](phase-14-neighbors.md)
  noted. That is now so of any two in a scene.
- The lines of an overlay are filled together, so the edge of a line can come out lighter or darker when the scene
  has more lines elsewhere: by up to 5 of 255 where it was looked at. Two scenes that draw the same line therefore
  cannot be compared pixel for pixel. The new test compares the base layers exactly, and for each overlay asks only
  that a pixel which one scene draws a line through has something of it in the other.
- `Scene.Map` is gone. A scene is not of one map, but a view is: the map of its tab's node, which it gives its
  scene first. `MapView.Map` and the readout take the first of `Scene.Maps`, and nothing else in `ux` changed. A tab
  gives its scene the maps that it gave it before, so no test was added for it.
- The test that measured the times was not kept, as before. It is the one of phase 26, with the search timed by
  itself and the view across two continents added.
- The pictures of the view across two continents were looked at: the land, the coasts, the roads and the names of
  both sides of the strait are those of the regions' maps, with no seam between the maps of either continent.

## Verification

- `./build.sh -a` passes.
- The pictures of the four views of phase 26, alone and with their neighbors, were compared byte for byte with those
  drawn before the change, and are the same.
- With any one of these put in, a test fails: a finder that does not try the maps below a map that it found the
  point in by another way, the rivers of only the first maps of a scene drawn, the cities of a region whose map is
  there kept among those of the second continent, a second map of a node taken into a scene, and nothing hidden by
  the maps below a map.
- The times above are of pictures drawn off screen in a test. The app was not run by hand.
