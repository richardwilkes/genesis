# Phase 33: cities, then towns, then villages as a map is zoomed in

Status: done

Goal: what a map marks goes by how far it is zoomed in: cities from far out, then towns, then villages, and
highways, then roads, then tracks, on every tab and whichever maps it has.

Asked for by Rich on 2026-12-31, as the example of what a continuous map should do. See the background in
[phase 30](phase-30-parents.md), of which this is the second half of problem 3.

## Why

- A region's map marks all of its settlements at any zoom, the largest first wherever there is room. The third view
  of [phase 27](phase-27-claims.md), zoomed out with thirty neighbors, has 2,276 places in view and marks 1,632.
- With [phase 32](phase-32-zoom.md), which regions of a view have their maps varies: one has arrived and the next
  has not, or the limit on memory has left it out. Marked by what is there, the view would be thick with villages
  in one region and bare in the next.
- Marked by zoom, the view is even. Nothing that only a region's map has is marked from further out than the scale
  at which regions' maps are asked for, so a region with its map and one without mark the same kinds until both are
  due theirs.

## Approach

- A kind of place and a kind of road each have a scale, in kilometers to a point at the middle of the view, from
  which they are marked. A scale in points is the same on a display of any density. They are constants in
  `model/render`, beside those that size the marks.
- Cities and highways are marked at every scale. They are a continent's, and are there from the whole world in.
- Towns and roads are marked from one scale, and villages and tracks from a nearer one. The first is no further out
  than the scale at which phase 32 asks for a region's map. Both are set from pictures.
- A name goes with its mark, wherever there is room for it, as now.
- The readout names only what is marked. The menu offers to remove only a place that is marked, and to add only a
  kind that the view marks where the mouse is. That carries on the rule of [phase 22](phase-22-menu.md), that
  nothing is added that is not then seen.
- A settlement that the navigator has selected is ringed whether it is marked or not.
- Rivers are left alone: one too narrow to see at the view's scale is left out already.
- The Cities and Roads overlays turn all of their kinds on and off, as now.

## For Rich to decide

Asked through the question dialog, with pictures of one stretch of "demo" at a ladder of zooms.

- The two scales.
- Whether the borders of a continent's regions are also held back until its regions are large enough to tell
  apart. From the whole world, the borders of 189 regions are a net over the land. Claude would hold them back until
  the continent's cells are a pixel or so apart, and show both.
- Whether the scales are fixed or a setting. Claude would fix them.

Rich chose on 2026-12-31, from pictures of "demo" about its largest city at 2.5, 1.75, 1.25, 0.9, 0.6, 0.4, 0.2 and
0.117 km to a point, each as it would be with cities and highways alone, with towns and roads, and with villages
and tracks too, and from pictures of the whole world and of views at 20, 15, 7.5 and 3.75 km to a point, each with
the borders of regions and without:

- Towns and roads from 2.5 km to a point, which is as soon as a region's map is there. A panel of 1,100 points is
  then 2,750 km across, and every town has room for its mark and its name.
- Villages and tracks from 1.25 km to a point, where the panel is 1,375 km across. The view is full there, but
  nearly every village has its mark and its name. At 1.75 many have a mark and no name, and at 2.5 the land is
  dotted with marks that have none. At 0.9 there is room to spare.
- The borders of regions are drawn from any scale, as they were. From the whole world they are thin lines, lighter
  than the cities and highways over them, and not the net that was expected. From a continent in they are what
  tells its regions apart, and held back until a continent's cells are a point apart they would be missing from
  views 8,000 to 40,000 km across, where a region is tens of points across. Claude advised against its own proposal
  once there were pictures.
- The scales are fixed.

## Tasks

- [x] `model/render`: places and roads are left out by kind beyond the scale for each.
- [x] `ux`: the readout and the menu go by what is marked.
- [x] Pictures at a ladder of zooms, and Rich's choices recorded here.
- [x] `plan/design.md`: "Rendering" and "App".

## Done when

- `./build.sh -a` passes.
- Tests in `model/render` pin that a view further out than a kind's scale marks none of that kind and one nearer
  marks them, for the places and for the roads, and that cities and highways are marked at both.
- A test pins that the menu offers a village only where the view marks villages.
- Rich has set the scales from the pictures.

## Notes and deviations

- `render.Marked` gives the least kind of place and of road that a view marks, which is what a picture goes by.
  A map view asks it for the view that it shows each time it describes a point, so the readout and the menu go by
  it too.
- A view that shows the cells of a region's map 4 points apart or more marks all that the map has, whatever its
  scale. A view goes no further in than 8 points apart, and a world with large cells, such as one of a coarse mesh
  or of a large planet, has more kilometers to a point there than the scale for villages: 2.9 for a world of the
  least mesh and a radius of 20,000 km. Without this its villages would never be marked.
- Nothing but cities and highways is marked until a continent's cells are 3 points apart, which is when phase 32
  asks for the maps of regions. Towns are thus never marked from further out than that, as the approach has it, on
  a world of any size. On "demo" that is 2.5 km to a point.
- The tab of a region marks by its scale as every tab does, so one that frames a large region has no villages
  until it is zoomed in. The pictures of `-render` go by the same rule.

## Verification

- `./build.sh -a` passes.
- With any one of these put in, a test fails: a picture that marks a kind of place, or draws a kind of road, whatever
  its view marks; a scale for towns or for villages that is off by 1%; all of a region's map marked only from the
  scale for villages in; towns marked before a view calls for the maps of regions; a map view that names a place, or
  offers a kind, that its view does not mark; and a map view that goes by pixels and not by points.
- The pictures that Rich chose from were drawn off screen from "demo" with the maps that the tab of a world would
  hold at each scale.
