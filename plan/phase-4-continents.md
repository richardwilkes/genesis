# Phase 4: continents

Status: done

Goal: opening a continent generates its own finer map, split into regions, with its major cities placed.

See [design.md](design.md): "Sphere mesh and refinement" and "Continent and region stages".

## Approach

Detailed on 2026-12-29, when the phase started.

- A continent's map is a patch of the world's mesh: the continent's cells and a halo of the cells around them, refined
  to the continent mesh level. Every stage is a pure function of the world's map, the continent's seed and the spec,
  so generating one continent afresh cannot change another.
- Each vertex of the patch knows the world triangle it lies in and its weights there, which come from the subdivision
  itself rather than from a search. A layer is brought down from the world by blending, with those weights, the planes
  that best fit the layer around each corner of the triangle. That is smooth across the world's edges and gives a world
  vertex the value it has in the world.
- Elevation is the world's, brought down that way, plus detail noise. The noise at the world's vertices is taken off
  before the layer is brought down and the whole of it put back afterward, so only what the world's mesh could not
  show is added and the world's vertices keep their heights. The detail is stronger where the world's relief is, and
  fades out across the halo so that the patch meets the world's map around it without a seam.
- Climate is not simulated again. Temperature is brought down as it would be at sea level and then cooled by the fine
  elevation. Precipitation is brought down and then shifted toward the ground that stands above its surroundings.
- Hydrology is the world's stage run on the patch with the world's lakes and rivers pinned. A world lake covers the
  fine cells nearest its world cells, at its level. Each step of a world river from one world cell to the next becomes
  a course of fine cells that the water must follow, cut down wherever the land along it would rise. Everything else
  drains as the fine terrain says, which is where the smaller rivers come from.
- Regions grow outward from seeds placed across the continent, over a cost that is high up slopes and across large
  rivers, so that their borders settle on ridges and rivers. Cities go to the best sites by fresh water, harbor,
  climate and level ground, kept apart from one another.
- A node is drawn from its own map where that reaches and from its parent's elsewhere.

## Tasks

Each task is one commit. Tests are written with the stage they belong to.

- [x] `model/sphere`: the lineage of a refined mesh, which is the triangle of the mesh it was refined from that holds
      each vertex and the vertex's weights there, and the lookup from a vertex of that mesh to where it was carried
      over.
- [x] `model/gen`: the continent pipeline, `Map.Parent`, and the refine stage, which makes the patch and its elevation.
      Parent values are preserved at shared vertices.
- [x] `model/render`: draw a node from its own map, falling back to its parent's map outside the patch and for a style
      whose layers the node's map lacks. `-render -node` draws a continent from its own map.
- [x] Climate stage: temperature and precipitation downscaled onto the fine elevation.
- [x] Hydrology stage: the world's stage with the world's lakes and rivers pinned in place.
- [x] Biomes stage at the fine resolution.
- [x] Regions stage: regions bounded by ridges, large rivers and coasts, with stable IDs.
- [x] Cities stage: the major cities, each in a region, with a population.
- [x] Names stage: the regions, the cities and the lakes and rivers the world does not have, with the spec's name
      overrides. Re-rolling one continent leaves the others unchanged.
- [x] `model/render`: overlays for the region borders and for the cities and their names.
- [x] `ux`: a continent's tab generates its own map, with progress and cancel, and shows it. The readout names the
      region and the city under the mouse.
- [x] `ux`: regions and cities in the navigator and the inspector, and a region opened in a tab of its own, which until
      phase 5 shows the continent's map framed on it.
- [x] Visual review: render every style for the continents of several seeds, tune the stages, and record what was
      changed below.

## Done when

- Verification steps 1, 2, 3, 4 and 6 in the design pass, with step 2 and 3 run for continents through `-node`.
- A continent's map shows the world's coast, lakes and rivers where the world's map has them, in finer detail, along
  with smaller rivers, regions whose borders follow the terrain, and cities at plausible sites.
- Generating a continent takes seconds, not minutes.

## Notes and deviations

- The detail comes from the continent's own seed, so that generating a continent afresh changes its terrain. The design
  had neighboring patches agree along shared borders, which continents do not have. Regions do, so phase 5 has to
  settle where their detail comes from.
- A layer is not brought down by averaging along the edge a vertex was created on, as the design had it, since that
  leaves the world's triangles showing as facets. Each parent vertex has a say that falls to nothing at its nearest
  neighbor, and a new vertex blends the planes of those with a say in it.
- Detail that puts a cell below sea level without joining it to the sea is taken back to sea level, so that the sea is
  one body, as it is on the world's map.
- Refining the largest continent of the seed "demo" to 1.4 million cells takes a quarter of a second.
- The renderer keeps what it works out from a map to draw it, such as its hillshade, for as long as the map is in use.
  A continent's map is too large to work that out afresh for every picture, as was done for the world's.
- A point is first looked for in the continent's map from where the last one was found, and failing that from the world
  cell that holds it. A search that only walked the continent's mesh could stop on the wrong side of a bay that the
  map does not cover.
- The overlays fall back as the base layer does: the coastline of each part of the world comes from the map that part
  is drawn from, and so do the rivers once a continent has its own.
- `-render -stats` adds the continent and its stages to its report of the world.
- The world's hydrology stage became a function that both levels call, and a continent's passes it what is pinned. The
  world's output is the same, but `River` and `Lake` gained a `Parent`, which the golden digests take in, so those
  were recorded again. `gen.Version` stays as it is.
- Pinning the way down from every world cell, which was tried first, kept every world cell's height and brought each
  river's flow to within 4% of the world's, but drew the world's mesh on the continent: every stream ran along the
  edges between world cells. Only the rivers, what the lakes spill and flows of 150 m³/s or more are pinned now. The
  rest find their own way, the large rivers of the seed "demo" still carry within 6% of what the world has, and a
  world cell that is on no course may be raised a little where the detail leaves it in a hollow.
- A short river can carry much more or less than the world has it carry, since at the world's scale all of a cell's
  runoff goes one way. Rivers of a dozen cells or more agree closely.
- A course wanders by taking the cheapest way over ground that is made to seem easier or harder going in patches about
  four cells wide. It still passes through each world cell, so the larger turns of a river are the world's.
- A stream is a river on a continent's map from 60 m³/s and 3,000 km² of basin, against 400 m³/s and 25,000 km² on
  the world's.
- Working out the water of the largest continent of the seed "demo" takes a fifth of a second.
- The biomes are the world's stage, run on the continent's own layers. The hollows that the detail leaves, once
  leveled, are wetland where the climate is wet enough, which speckles the forests with it.
- A region covers 800,000 km² on average, so the largest continent of the seed "demo" has about 55. That is also the
  size that phase 5 will have to refine: a region of that size has about a million cells at the region mesh level.
- The places that regions grow from are spread over the world's map of the continent, where each try takes a
  moment, and only the last growth runs on the continent's own cells. The first place is drawn from the continent's
  seed, so that generating it afresh gives it other regions.
- The going is made easier or harder from one stretch of country to the next by noise, without which a border across
  a plain ran straight between the two places it lay between.
- A stretch of the continent's land that the sea cuts off has regions of its own from 240,000 km², and is otherwise
  part of the region nearest to it. Land in the map that is another continent's is in no region.
- The test digests no longer count a layer that is empty, so that giving a continent's map a layer does not change
  the world's digests. Those of the stages that leave layers empty were recorded again.
- A continent's map has no winds, since nothing below the world's map moves air about. Ground that stands 300 m above
  the ground around it gets a fifth more rain and snow, and ground that lies as far below it a fifth less.
- A continent has a city for every 400,000 km² of its land, so about two to a region, though the regions where few
  can live have none: 109 cities for the largest continent of the seed "demo", in 44 of its 54 regions. No two are
  within 150 km, and a site within 600 km of a city counts for less the nearer it is, which leaves most about 500 km
  from the next.
- The best land feeds 15 people to the square kilometer, which gives that continent 373 million, about 8.5 to the
  square kilometer. The first city chosen has 50 times the square root of the continent's people, here 940,000, the
  k-th has that over k to the power of 0.8, and none has more than a fifth of its region's. The stage also gives each
  region its population, which phase 5 can spread over the region's own map.
- The people within reach of a site are reckoned on the world's cells, so reach is about two of those, 120 km at the
  default mesh levels.
- The stage takes 70 ms for that continent.
- `kmPerRadian` was a whole number as far as the compiler was concerned, so dividing it by another whole number
  dropped the remainder. The stretches of country that make the going for regions rougher or easier were 80.6 km wide
  rather than 80 for it. It is 6371.0 now.
- A continent's map names nothing on the land of another continent that it happens to show, not even a river that the
  world's map names, since generating that continent afresh renames it and may not change this one's map.
- Land that the world's map has only sea around, which the detail can raise anywhere in the shallows, was taken to be
  the continent's own wherever it lay, so a strip of another continent's coast could end up in a region. It now goes
  with the nearest land that the world's map does have.
- The two new overlays, regions and cities, are on unless turned off, both in the app and for `-render`. A settings
  file from before them lists the overlays it had on, so there they start off.
- A border is drawn through the middles of the edges between cells of different regions, with its corners rounded
  off, as dashes. The line is stroked with a dash effect and butt ends, so that a dash stops where the border does.
- Borders, marks and names keep their size in points up to the scale at which a continent about fills a window, and
  grow slowly beyond it as the coastline and the rivers do. `render.View` gained the display's density for that,
  which the app fills in. A picture drawn for a file has a density of 1.
- A name goes to the right of its city's mark, or failing that to its left, above it or below it, and is left out
  if it would cover a mark or a name already placed there.
- A continent's tab shows the world's map, framed on the continent, until the continent's own is ready, and its own
  from the last time while a newer one is on its way. Canceling the world's generation cancels that of its
  continents too, and a tab's own Generate button starts the world's again if that was stopped.
- It is the world's document that generates the map of a continent, from the first time a tab asks for it. The
  tabs of the continent and of its regions only show it, and the navigator lists its regions and cities from it.
  A continent that has been opened once is generated again each time the world is, whether or not it still has a
  tab, so that its regions and cities stay in the navigator, and its map stays in memory until the world is closed.
  The largest continent of the seed "demo" takes roughly 300 MB.
- Changing anything in the spec still generates the world again, and then each continent that has been opened.
  Generating one continent afresh does not need the rest redone, but the atlas does not yet keep what a change
  leaves as it was.
- The readout names a city when the mouse is within 6 points of it. `render.Finder`, which finds a point in a map
  and the maps above it as the rasterizer does, is exported for the readout to use.
- A city whose mark would touch that of a larger city is left out, so that a map of a small scale shows the largest
  cities rather than a crowd of marks. The line below the map still names it.
- A region opens from the navigator or by double-clicking it on its continent's map. Activating a city in the
  navigator goes to its region's tab, since a city has no map of its own before phase 6.
- The inspector gives a region or a city a name, and shows how many people a continent, a region or a city has.
  Generate Afresh is only on for a continent, since nothing about a region or a city comes from its own seed yet.
- A region's cities start out folded away in the navigator, as the largest continent of the seed "demo" has 54
  regions and 109 cities.
- The visual review rendered the two largest continents of the seeds "demo", "alpha" and "tern" in the biome,
  elevation, temperature and precipitation styles, whole and close up. What it changed:
  - A stretch of wetland now has to cover 1,000 square kilometers. The finer relief is full of hollows of a cell or
    two that the water levels, which speckled the forests with wetland: nine in ten of the stretches on the largest
    continent of "demo" were smaller than that. No cell of a world's map at the default level is that small, so the
    world's maps are as they were.
  - Each point of a region's border is moved toward the two beside it four times before it is drawn, which takes out
    the steps that following the cells gave it. The ends of a border stay put, so borders still meet.
  - A region or a city that the spec names still takes up the name it would have had, so that naming one cannot
    change the name of anything else.
- What the review found and left alone:
  - The streams of an even slope run side by side for a long way before they meet. The world's hydrology sends the
    water of each cell to its lowest neighbor, which on such a slope is the same way for every cell, and a
    continent's map follows the world's for every stream of 150 cubic meters a second or more. Drawn with only the
    world's rivers held to their courses, a continent's own streams wander as they should. Letting the water of a
    continent's cells stray toward any lower neighbor was tried and changed little, since the courses held are the
    ones that show. Holding fewer of them was tried too: with a limit of 400 or more, or a least basin, a continent's
    rivers carry as little as a third of the world's flow, against no less than half now. The cure is in the world's
    hydrology, which changes every world and so needs a new generator version. It is in the backlog.
  - The relief shading is grainy when a continent's map is drawn at many times the scale that fills a window.
- While this phase was being built, a draft of the search that gives islands to regions never ended for land that no
  region reaches, and took the machine's memory with it. The search as committed cannot do that, and now also
  returns at once when there is no region.

## Verification

- Step 1: `./build.sh -a` passes.
- Steps 2 and 3: `-render` with `-node c1` drew the largest continent of the seeds "demo" and "alpha" twice in each of
  the five styles, and the two files of each pair are the same byte for byte. A world file with only the seed gives the
  file that `-seed` does. One that generates the continent afresh, and one that changes the world's share of ocean,
  each give a different one.
- Step 4: the headless tests in `ux/workspace_test.go` open a continent's tab, wait for its map, read the line below
  it and open a region from it, in a session without a screen. The application itself was not run for this phase.
- Step 6: `git status` is clean.
- The largest continent of the seed "demo", of 1.4 million cells, generates in about a second once its world has:
  refining it takes 260 ms, its climate 40 ms, its hydrology 200 ms, its regions 400 ms and its cities 70 ms.
