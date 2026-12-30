# Phase 14: neighbors shown on demand

Status: done

Goal: a view of a continent or a region draws the maps of the neighbors that are in view, in place of the parent's
coarser map, and the neighbors agree with it along the borders they share.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 11](phase-11-limit.md), whose limit on the regions
kept the neighbors count against, and [phase 12](phase-12-cache.md), whose cache they are read from.

## Approach

- Generation. The detail that a map adds to its parent's heights comes, around each of the parent's cells, from the
  seed of the sibling whose cell it is, and from the parent's seed around a cell that is no sibling's. A cell
  therefore has the same height in the map of every sibling that has it, and where two siblings meet the detail of
  the one gives way to that of the other. Only the outermost ring of a map's halo differs, where the detail fades out.
  The shores of the parent's lakes and the courses of its rivers follow the parent's seed, so they too come out
  alike. What a map works out for itself, its smaller streams and lakes, may still differ from its neighbor's.
- Drawing. A picture is drawn from a scene: a map, the maps of the siblings given with it and the maps above them.
  Each triangle of the parent's cells is drawn from the map that is nearest to it, and from the parent's map if none
  of them has it.
- The app. A view asks for the maps of the siblings that it shows, nearest the middle first, when the Neighbors
  check box of its toolbar is on. They count against the limit on the regions kept, and none is asked for that
  there is no room for.

## Tasks

- [x] `model/gen`: heights and pinned water that the maps of siblings have alike where they overlap.
- [x] `model/render`: a picture and its overlays drawn from a map and its siblings, and a finder of the map that a
      point is drawn from.
- [x] `ux`, `model/settings`: the siblings in view asked for on demand, within the limit, what is said of a point of
      one, and the Neighbors check box.

## Notes and deviations

- Rich chose on 2026-12-30: that the seeds of neighbors blend in generation, over detail from the parent's seed alone
  and over blending the pictures only; a Neighbors check box in the toolbar that is on to begin with; and a commit
  for each of the three parts.
- Rich also chose that continents blend with the continents near them as regions do, over keeping continents
  independent of one another. Generating a continent afresh therefore generates again each continent within six
  world cells of it, along with its regions, whose borders and numbers may change with their land.
- Every continent's and region's map changes with this, so the worlds of every spec do. The generator's version is
  not raised, since no world has been published.
- A node's map now notes the seed of each sibling whose detail it takes, so a change to one of those seeds has it
  generated again, and the maps kept on disk for it are no longer taken.
- A cell of the sea takes after the sibling beside it, not the parent's seed, so that the detail of a coast is of
  one piece as it was. Only sea with no land beside it follows the parent's seed.
- The detail no longer fades over two rings of the halo but over the outermost one, so that the maps of siblings
  agree over all that either draws. A map is the plain parent's surface there, blended with its own.
- The detail of pinned shores and courses follows the parent's seed, where it followed the node's. Generating a node
  afresh still moves its courses, since they go by its heights.
- With the shores changed, the continent that the tests use had a hollow beside a pinned lake become a lake of one
  cell that spilled straight into the pinned one, which the drainage check refuses. That could happen before this
  phase. Such a hollow is now part of the lake.
- A map from the cache holds again the lists of cells of the lakes and rivers that its names tier names, which the
  generated map shares with its terrain tier. The test of the cache allowed no more memory than the generated map
  takes, and passed only for as long as the slack in the generated map's lists was the larger. It now allows a
  hundredth more.
- Measured on the seed "hydrology" at a world mesh level of 5: over 40 pairs of regions that meet, every height is
  the same in both maps after the refine stage wherever both have the detail in full, and all 119 stretches of the
  continent's rivers near a border run through the same cells in both. After hydrology some heights differ by up to
  a few meters, where each map has filled a hollow to its own level.
- The tests of other packages that relied on what one seed's world happens to hold now choose what they need: a
  region with no islands, a region with another's land beside it, and a village that the tab shows. Those of
  `model/gen` that name a region or a seed name another, which has the lake, the steep land or the roads they check.
- The test of the highways asks that nearly all the cities on the same land as the largest be joined to it by road.
  That does not hold of every continent, before this phase or after it: where a land narrows to a neck, a road
  between cities on either side of it would be too long to build. The test moved to a seed whose continent has it.
- Two choices have no test: that detail blended from more than one sibling is made as rough as that of one alone,
  and that the sea takes after the sibling beside it. Neither bears on whether siblings agree, and a test of either
  would have to work the heights out again as the stage does.
- Which map draws a triangle of the parent's cells goes by the steps from each map's own cells to its three
  corners, taken together, and the map given first where two are as near. So the map of the view draws its own
  region and the nearer half of what lies between it and a neighbor, and a neighbor that is given draws the rest in
  place of the view's own halo.
- The finder looks a point up in the parent's map first when there are siblings, to learn which map draws it, and
  then in that map: two searches for a pixel, where a map alone needs one. A picture 1100 pixels square with every
  overlay took 38 ms of a map alone and 150 ms with thirty neighbors, on a world of the least mesh level.
- A highway is the one thing drawn from a map beyond the triangles that are its own: as far as the continent's cell
  where the next map's stretch starts, since the two stretches meet only there. Where a region between two others
  has no map in the scene, their two stretches of a highway that crosses it need not meet.
- A continent's map draws the border between its land and that of another continent that lies against it, so two
  such continents side by side each draw that border.
- `sphere.Mesh.Roots` gives the triangles that a mesh started with, each of which is a run of its triangles. What
  a map of a scene draws is worked out for those, not for each of its triangles, so a scene that gains or loses a
  map costs little to draw again. A cell on the line between two of them goes with the first.
- A scene leaves out a map that does not have the parent that its own map has, as a map made before the parent was
  last generated would be.
- A node beside the tab's own is in view if the image shows any of the cap that its center and radius describe,
  which `render.View.Shows` tells by the middle of the cap, sixteen points around its edge, and the middle and
  corners of the image. A region with islands reaches beyond that cap, so its map may not be asked for while only
  an island of it is in view.
- A node shown at less than 48 points across is not asked for. Zoomed all the way out, a view of a world of the
  usual size has most regions that small, which keeps a tab from asking for all the regions of a continent.
- The maps beside a tab's own are generated one at a time in a world, so a tab that comes to the front fills in
  around its own map over some seconds. Nothing shows that one is on its way.
- A map kept only to be shown beside another counts against the limit whatever it is of, so the map of a continent
  that has no tab does too, where that of a continent that has one is kept however much it takes.
- A map that is in view beside a tab in front is still let go before the map of a region whose tab is behind.
- A map beside a tab's own is let go once no open tab has it in view, so that closing a tab or unchecking its box
  frees what it had around it. Moving away from a region and back therefore reads its map from the cache again.
- The navigator lists the settlements of a region as soon as the world has its map, so it lists those of the
  regions that are shown beside another.
- The world's own tab has no Neighbors box, since nothing lies beside a world. A new tab starts with what the box
  was last set to in any tab.
- The headless tests start with Neighbors off, so that a test that opens a region does not have the regions around
  it generated. The test of the neighbors turns it on by the box.
- The contextual menu still offers only a city for the land of a region beside the tab's own, though it offers to
  remove a town or a village that is shown there.

## Verification

- Each of the three parts: `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: the detail of a sibling's cells coming from that sibling's
  seed, the courses of pinned rivers following the parent's seed, the fade in the outermost ring of the halo, a
  hollow beside a pinned lake joining it, and a map noting the seeds of only the siblings with a say in it.
- Likewise for the drawing: the nearest map drawing a triangle, the steps that say which is nearest, the coastline
  and the rivers going by what a map draws, a highway stopping where the next map's stretch starts and nowhere
  before, the settlements and the cities of every map being among the places, the parent's map being left out
  where any of the maps is drawn, a map of another parent being left out, and the numbering of the triangles that
  a mesh started with.
- Looked at in pictures of a region of the least mesh level alone, with one neighbor and with thirty: the land, the
  coast and the rivers run on from one map to the next with no seam to be seen.
- Likewise for the app: a view going by the edge of a part of the sphere and by its own corners, the readout
  naming the region of a village on a map beside the tab's own, the maps in view being let go when over the limit,
  none being asked for without room, the box saving its choice, the least width, a node out of view not being
  asked for, a tab letting go of a map that the world has dropped, the view telling of a change and of the box,
  a map that no tab has in view being let go, the box being off, and the setting being saved when off and on
  unless set.
- Looked at in pictures of a headless session of a world of the least mesh level: a region's tab with its box
  checked shows the settlements and roads of the three regions in view around it, and without it the continent's
  cities alone. The app was not run by hand, and not on a world of the usual size.
