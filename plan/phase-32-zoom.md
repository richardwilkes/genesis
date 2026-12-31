# Phase 32: the world's tab draws finer maps as it is zoomed in

Status: in progress

Goal: the world's tab asks for the maps of the continents and of the regions that its view shows closely enough to
need them, nearest the middle first and within the limit on memory, draws them in place of the coarser map, and can
be zoomed in as far as the tab of a region can now.

Asked for by Rich on 2026-12-31. See the background in [phase 30](phase-30-parents.md), of which this is problems 3
and 4. It needs the scene of phase 30 and the flat map of [phase 31](phase-31-flat.md).

## Approach

- Which maps a view calls for is worked out in `model/render`, from the view and the maps there are, so that it is
  tested there and the app only carries it out. It gives the paths of the nodes whose maps are wanted, the nearest
  to the middle of the view first.
- A continent's map is wanted while the view shows any of the cap of the continent's mainland or of one of its
  islands, at every zoom. Continents are cheap, 1.1 GB and about a second each for the four of "demo", and the
  cities come from their maps, so cities can be marked from as far out as the whole world.
- A region's map is wanted while the view shows any of its caps and the cells of its continent's map are more than
  so many pixels apart at the middle of the view. How many is set from pictures, and is about three. This takes the
  place of the least width of 48 points that [phase 14](phase-14-neighbors.md) asks of a neighbor.
- A map that is wanted is asked for only if there is room for it within the limit of [phase 11](phase-11-limit.md).
  A region's map is taken to need 208 bytes for each cell that it will have, which its continent's map tells: 64
  for each of the continent's cells that are the region's or in its halo. Maps are asked for one at a time. Where
  the limit is reached, the rest of the view stays as the continent's map has it.
- A map is not let go the moment that it is no longer wanted, or moving a little way back and forth would read the
  same maps again and again. It is let go once the cells of the map above it are fewer than half as many pixels
  apart as it was asked for at, or once it is out of the view by more than half of the view's width. The limit
  still holds: over it, the map that was wanted the longest ago goes first.
- How far in a view can be zoomed goes by the finest mesh, and no longer by how much larger than fitted the map is:
  no further than the cells of a region's map are some tens of points apart, set against what the tab of a region
  reaches now.
- The row under the map says while maps are on their way, with a bar, as the tab of a node does since
  [phase 15](phase-15-arriving.md).
- The readout and the menu go by the map that draws the point, as now, across more than one continent.
- The navigator lists the regions of a continent and the settlements of a region as their maps arrive, as now.
- The tabs of continents and regions are left as they are, and count against the same limit.
- `-render` is left alone: it draws the node's own map. What it draws must not depend on how much memory the
  machine has, which a picture drawn within the limit would. [Phase 35](phase-35-overviews.md) comes back to it.

## For Rich to decide

Asked through the question dialog once there are pictures and figures to show.

- How many pixels apart the cells of a continent's map are when its regions' maps are asked for. Fewer is sharper
  sooner and holds more regions at once. Claude would start at three and show pictures at two, three and four, with
  how many regions each holds in the two windows of [phase 26](phase-26-abreast.md).
- How far in a view can be zoomed.

Rich chose on 2026-12-31, from pictures of "demo" about its largest city and about a village, with the figures
below:

- Three points apart for the maps of regions to take over, with pictures at two, three and four.
- Eight points between the cells of a region's map as the furthest in, with pictures at 4, 8, 16 and 32. A panel of
  1,100 points is then 129 km across.
- A view keeps a map until it is half of the view's width out of view, as planned. He was shown what that can come
  to hold: the last two columns of the second table.

## Tasks

- [x] `model/render`: the maps that a view calls for, by what it shows and at what scale, nearest the middle first,
      and when one that is held is let go.
- [x] `ux`: the world's tab asks for those maps within the limit, shows them, and lets them go.
- [x] `ux`: how far in a view can be zoomed goes by the finest mesh.
- [x] `ux`: the row under the world's map says while maps are on their way, and the readout and the menu serve a
      view of more than one continent.
- [x] Figures for "demo", zooming from the whole world to a village in each of the two windows of phase 26: the
      maps held and the heap at each step, and the time to the first picture and to the last map.
- [x] `plan/design.md`: "App".

## Done when

- `./build.sh -a` passes.
- Tests in `model/render` pin which maps a view calls for: a continent's whenever it is in view, a region's only
  from the scale that is set and only while in view, the nearest to the middle first, and one that is held kept
  until the scale or the place at which it is let go.
- A test in `ux` pins that the world's tab, zoomed in on a region, shows that region's settlements, and that no map
  is asked for that there is no room for.
- The figures above are in this file, and the estimate of problem 4 in phase 30 is replaced by what was measured.
- Rich has zoomed the world's tab of "demo" from the whole world to a village and back.

## What was measured

All of the world "demo", on Rich's machine, by a test that was not kept. It carried out what the app does: it called
for maps as `render.Calls` has it, let go of those that `render.Keeps` leaves out, and drew each picture with the
coastline, the rivers, the borders, the roads and the cities.

The walk is from the whole world to the village Nebirmire, at 12.7° north and 16.5° east, the scale doubling at each
step until the limit. "Cells apart" is how far apart the view shows the cells of a continent's map. What is called
for and what is held are continents, and then regions. A step's first picture is of the maps that it starts with,
and its last of those that it ends with. The maps were read from the cache. Afresh, the four continents' took 4.7 s
between them and the twelve regions' 18.4 s.

| Window                 | Across    | Cells apart | Called for | Held     | Heap   | First  | Maps  | Last   |
| ---------------------- | --------- | ----------- | ---------- | -------- | ------ | ------ | ----- | ------ |
| 1,100 square, 1 px/pt  | 40,030 km | 0.2 points  | 4          | 4        | 1.2 GB | 18 ms  | 0.2 s | 60 ms  |
|                        | 20,015 km | 0.4         | 4          | 4        | 1.2 GB | 68 ms  |       | 67 ms  |
|                        | 10,008 km | 0.8         | 3          | 4        | 1.2 GB | 74 ms  |       | 67 ms  |
|                        | 5,004 km  | 1.6         | 1          | 4        | 1.2 GB | 37 ms  |       | 37 ms  |
|                        | 2,502 km  | 3.3         | 1 and 12   | 4 and 12 | 5.4 GB | 31 ms  | 0.8 s | 91 ms  |
|                        | 1,251 km  | 6.6         | 1 and 7    | 4 and 12 | 5.4 GB | 62 ms  |       | 54 ms  |
|                        | 625 km    | 13          | 1 and 3    | 4 and 7  | 3.8 GB | 37 ms  |       | 35 ms  |
|                        | 313 km    | 26          | 1 and 3    | 4 and 3  | 2.4 GB | 28 ms  |       | 28 ms  |
|                        | 156 km    | 53          | 1 and 3    | 4 and 3  | 2.2 GB | 22 ms  |       | 21 ms  |
|                        | 129 km    | 64          | 1 and 3    | 4 and 3  | 2.2 GB | 19 ms  |       | 20 ms  |
| 1,800 × 1,400, 2 px/pt | 40,030 km | 0.3         | 4          | 4        | 1.2 GB | 126 ms | 0.2 s | 227 ms |
|                        | 20,015 km | 0.7         | 4          | 4        | 1.3 GB | 244 ms |       | 225 ms |
|                        | 10,008 km | 1.3         | 2          | 4        | 1.3 GB | 223 ms |       | 192 ms |
|                        | 5,004 km  | 2.7         | 1          | 4        | 1.3 GB | 148 ms |       | 144 ms |
|                        | 2,502 km  | 5.4         | 1 and 12   | 4 and 12 | 5.2 GB | 138 ms | 0.7 s | 260 ms |
|                        | 1,251 km  | 11          | 1 and 7    | 4 and 11 | 5.0 GB | 177 ms |       | 178 ms |
|                        | 625 km    | 22          | 1 and 3    | 4 and 7  | 3.8 GB | 145 ms |       | 139 ms |
|                        | 313 km    | 43          | 1 and 3    | 4 and 3  | 2.4 GB | 126 ms |       | 124 ms |
|                        | 211 km    | 64          | 1 and 3    | 4 and 3  | 2.2 GB | 119 ms |       | 117 ms |

- The heap is at its most just after the maps of the regions take over, and falls from there, since a view that is
  further in holds fewer regions and lets go of the rest. The walk doubles its scale, so the large window passes
  the three points at which the regions take over and meets them at 5.4, where it shows half as much. The next
  table has the worst of it.
- A picture of the whole world with the maps of the four continents takes 3.3 times as long as one from the
  world's map alone in the small window, and 1.8 times in the large. A picture with twelve regions takes up to half
  as long again as that.
- The app, driven off screen through the same zooms in a panel of 564 by 613 points, had the four continents in
  4.9 s afresh and four regions in 8.7 s, and held 3.5 GB.

What a view holds where the maps of regions first take over, about the largest city of each of three continents.
The memory is what the maps are taken to need before they are asked for, which is 7% to 12% more than they take.
The four continents' maps take another 1.1 GB. The last two columns are the most that a view can come to hold at
that scale by being dragged about, since it keeps a map until that is half of its width out of view.

| Apart    | Window                 | Across   | Regions called for | Memory         | Kept at most | Memory          |
| -------- | ---------------------- | -------- | ------------------ | -------------- | ------------ | --------------- |
| 2 points | 1,100 square, 1 px/pt  | 4,120 km | 14 to 21           | 3.5 to 7.1 GB  | 31 to 58     | 8.6 to 15.3 GB  |
| 3        | 1,100 square, 1 px/pt  | 2,750 km | 9 to 13            | 2.4 to 4.1 GB  | 21 to 34     | 5.5 to 10.1 GB  |
| 4        | 1,100 square, 1 px/pt  | 2,060 km | 5 to 9             | 1.5 to 2.6 GB  | 14 to 21     | 3.5 to 7.1 GB   |
| 2        | 1,800 × 1,400, 2 px/pt | 6,740 km | 21 to 38           | 5.5 to 11.7 GB | 53 to 94     | 14.0 to 25.3 GB |
| 3        | 1,800 × 1,400, 2 px/pt | 4,500 km | 14 to 23           | 3.5 to 7.6 GB  | 30 to 61     | 8.1 to 16.4 GB  |
| 4        | 1,800 × 1,400, 2 px/pt | 3,370 km | 11 to 17           | 2.7 to 5.9 GB  | 23 to 44     | 5.8 to 12.7 GB  |

- At the three points that Rich chose, the large window calls for 14 to 23 regions where phase 30 had estimated
  35, and 3.5 to 7.6 GB where it had 9 GB. With the continents' 1.1 GB, the most of that is just over the 8 GB that
  a machine with 16 GB allows, so there the furthest few regions of such a view stay as the continent's map has
  them until it is zoomed in a little.
- On Rich's machine the limit is 64 GB, so nothing is left out, and a view that has been dragged about at that
  scale can hold 16 GB.

## Notes and deviations

- How far apart the cells of a continent's map are is counted in points and not in pixels, so that a window calls
  for the same maps on a display of any density. In pixels, a window on a display of two pixels to a point would
  call for the regions of four times the area that the same window does on one of a single pixel to a point, and
  hold four times the maps.
- How far apart that is goes by the direction in which it is the least at the middle of the view, which matters
  only while the flat map is still partly equirectangular.
- A continent's map is not let go for being out of view, only for want of room. A globe that shows the whole world
  has the continents of its far side out of view, and turning it would have each of them read again as it came
  round.
- What a map is taken to need before it is asked for is 216 bytes for each cell that it will have, counting the
  rim of its halo whole, of which it has only a part. Against what the maps of "demo" then take, that is 3% to 7%
  over for the four continents and 7% to 12% over for nine regions from the largest to the smallest, and it is
  never under. `Map.ChildSizes` works it out, for a continent's map as for a region's.
- A map that is asked for takes the room of maps that are kept and no longer called for, the one called for the
  longest ago first. Without that, a view that had been moved about would keep what it had left behind and leave
  what it now shows undrawn.
- When the limit is passed, a continent's map is let go after those of its regions that are held for a view, since
  the atlas forgets a region's map along with its continent's.
- A test starts with the world's tab showing the world's map alone, as it starts with no neighbors shown, and sets
  `ux.FinerMaps` if it is about the finer maps.
- A view can be zoomed in until the finest cells that it has to show are 8 points apart at its middle: those of a
  region's map for the tab of a world or of a region, and those of a continent's for the tab of a continent. It was
  64 times the scale at which the whole of the projected sphere fits, which went by the size of the window: the
  cells of a region's map 2.6 points apart in the tab of a region 1,100 points square, and 1.7 in the tab of a
  world. That is far less than the tens of points that the approach took the tab of a region to reach, and at 16
  and at 32 the pictures showed only a blur with a village or two.
- The readout found whose land a point of a region's map is on only in the tab of a region. It now does for a
  region's map in any scene, by the map of that region's continent, so the tab of a world names the region and
  offers every kind of settlement there.
- The line that the row under a map is sized for went by the map that the view is of and the maps above it. It now
  goes by every map of the scene, and what each adds to it is worked out once and handed on to the readout of the
  next scene, since a view of a world gets a new scene with each map that arrives.
- Of two nodes, the nearer to the middle of a view is the one whose cap the middle is less far outside, and of two
  that hold the middle the one whose own middle is nearer. Going by the edge of the cap alone, as the tab of a node
  does for its neighbors, a large region beside the one at the middle of the view could come before it.

## Verification

- `./build.sh -a` passes.
- With any one of these put in, a test fails: how far apart cells are counted in pixels, a region's map let go the
  moment that it is out of view or that the view is further out than calls for it, the regions called for in no
  order, every continent called for whether in view or not, a map asked for with no room for it, every map kept
  once the view is zoomed out, the maps not handed to the view, nothing said while maps are on their way, whose
  land a point is on looked for only in the tab of a region, and the row sized for the first map of a scene alone.
- The app was driven off screen through "demo", not by hand, from the whole world to as far in as it goes and back:
  the pictures were looked at where the regions' maps arrive and at the limit, and the maps held fell back to the
  four continents' when it was zoomed out. The item of "Done when" that is Rich's is open, so the phase stays in
  progress.
