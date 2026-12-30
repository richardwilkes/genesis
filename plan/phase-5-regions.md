# Phase 5: regions and settlements

Status: done

Goal: opening a region generates its own finer map with settlements and the roads between them.

See [design.md](design.md): "Continent and region stages" and "Spec and overrides".

## Approach

- A region's map is to its continent's what the continent's is to the world's: the region's cells of the continent's
  mesh and a halo of three rings of the cells around them, subdivided three more levels to cells about 0.9 km apart.
  The stages that bring the climate down, hold the parent's water to its place and work out the biomes are the
  continent's.
- Unlike a continent, a region has land beyond its edge. A river that enters it brings the water that the continent's
  map has it carrying there.
- The region's settlements include its continent's cities, which keep their names, numbers and populations. The rest
  are placed as the cities were, each smaller than the one before and closer to its neighbors, and numbered after the
  cities. The region's population is the one its continent's map gives it.
- The spec can add a settlement at a latitude and longitude, remove one and rename one.
- Roads join each settlement to those near it by the cheapest way over the land, and the busier a road the higher its
  class.
- The largest region of the seed "demo" has 3.7 million cells and takes a gigabyte, so the app keeps the maps of only
  the regions that are open.

## Tasks

- [x] `model/gen`: a region's map through its biomes: refine its patch from the continent's mesh, bring the climate
      down, and drain it with the continent's lakes, rivers and larger streams held to their places and the water that
      enters from beyond its edge let in. `-render -node c1/r1` draws it.
- [x] `model/gen`: settlements. How many people each cell feeds, from its warmth, water and slope; the tiers of
      settlement, their spacing and their rank-size populations; the continent's cities kept as they are; a type and
      the traits of its site for each.
- [x] `model/spec` and `model/gen`: settlement overrides: add one at a place, remove one and rename one.
- [x] `model/gen`: names for the settlements and for the lakes and rivers that the continent's map lacks.
- [x] `model/gen`: roads between settlements by least-cost path, in classes.
- [x] `model/render`: overlays for the roads and for the settlements and their names.
- [x] `ux`: a region's tab generates its own map, with progress and cancel, and shows it. The readout names the
      settlement under the mouse. Only the regions that are open keep their maps.
- [x] `ux`: settlements in the navigator and the inspector, where one can be added, removed and renamed.
- [x] Visual review: render every style for the regions of several seeds, tune the stages, and record what was changed
      below.

Each task brings its own tests. Among them: a settlement the spec adds appears where the spec puts it, and generating
one region afresh leaves the others as they were.

## Done when

- Verification steps 1, 2, 3, 4 and 6 in the design pass, with step 2 and 3 run for regions through `-node`.
- A region's map shows its continent's coast, lakes, rivers and cities where the continent's map has them, in finer
  detail, along with smaller rivers, settlements at plausible sites and roads that go around what is in their way.
- Generating a region takes seconds, not minutes.

## Notes and deviations

- The stages a region's map starts with are the continent's own, told only which of the parent's cells to refine, what
  counts as a river and which of the parent's flows keep their courses. The largest region of the seed "demo" takes
  0.7 s to refine and 0.6 s to drain.
- Water now enters a map where a course of the parent's crosses its edge. Continents gain from this too, where the
  land of another continent lies against them. A stream from beyond the edge that is too small for a course enters where
  it meets a course or a lake that spills, or at the first of the parent's cells it reaches that is whole on the map if
  it meets neither. In 1,070 regions of small worlds that brought the streams that reach the sea from 0.78 to 1.2
  times the water that the parent's map has there, and changed the courses by 0.01%.
- A river of a region can end where its continent's map has a dry hollow, since the least river of a region is much
  smaller than the least of a continent, and so carries on to where a continent's stream had already given out. Two
  rivers can end in the same such cell.
- The detail that refining adds was as high for a region as for a continent, which made a region look like sandpaper.
  It is now six tenths as high for each level finer that the parent's mesh is than level 7, which leaves a continent
  of a world of the default mesh level as it was.
- Bringing heights down overshoots between two cells of a steep shelf, and at the edge of a map, where it has less to
  go on, that had put specks of land that a continent's regions then took as islands. A region no longer takes the
  cells at the edge of its continent's map, which are not whole. A test of the region's map found it: a region could
  not be refined whole.
- A city does not keep the cell that the continent's map has it in. That map is too coarse to say more than which of
  its cells a city is in, and the middle of that cell is often several kilometers from the river or the shore that
  the city is there for. The city takes the best site about that cell or one of those beside it.
- There are no tiers of settlement. A place's size falls smoothly with its rank, and how far it keeps others away
  falls with its size, which gives the same pattern of few large places far apart and many small ones between them
  without a table of tiers. A place is a town from 5,000 people.
- Only the best site about each of the continent's cells can be taken, which makes the choosing take a tenth of a
  second and keeps places a few kilometers apart at the least.
- The towns and villages of the regions looked at hold 5 to 8% of the region's people, and all but a few of them
  stand on a river, a lake or the coast.
- A settlement that the spec adds has an ID of its own kind, `p1` rather than `s1`, which the spec gives it, so that
  adding one renumbers nothing. Its path is valid, but all that the spec says of it is in its region's entry, and an
  entry of its own is refused.
- A name that the spec gives a town or a village replaces the one generated for it, as for a city.
- A region's map keeps the towns and villages that the spec drops to one side, as a continent's does its cities. They
  are named with the rest, in the order of their numbers, so that dropping one cannot hand its name to another.
- Two regions can each have a village of the same name. A region knows the names on its continent's map, not those on
  the maps of the regions beside it.
- Names were kept unique by naming in an order that the spec could add to, so an addition or a name that the spec gave
  could rename something else. One generated name in 16 is now set aside for the places that the spec adds, each of
  which draws from those by its path alone, and a name that the spec gives reserves nothing. Two unnamed additions can
  share a name, and a given name can match another. In worlds that exist already, the generated names that were among
  those set aside, on any map, and the names of unnamed additions have changed once.
- Which settlements a road joins is settled by where they are and not by tiers: the Gabriel graph of the places, in
  which two are joined unless a third is nearer than either to the point halfway. It joins every place to those
  around it and has few crossings. The largest region of the seed "demo" gets 156 roads for its 76 places and the
  most settled one looked at 412 for 216, in 0.2 to 0.9 seconds.
- A road is not built if no way for it stays within 1.7 times the straight distance, plus 12 km. That leaves the odd
  place cut off from the rest, as does an island. Nothing joins such pieces up.
- The class of a road goes by how its traffic ranks among the region's roads, with a floor under each class, and not
  by fixed amounts alone: regions differ so much in how many people they have that fixed amounts made every road of
  one region a highway and every road of another a track.
- Roads stop at the settlements of their own region. Nothing joined a region's roads to the next region's, which
  needs the continent to say where the highways between its cities cross from one region to the next.
  [Phase 8](phase-8-highways.md) added that.
- There is a new overlay for the roads, which is on unless turned off, and none for the settlements: the overlay for
  the cities marks a region's settlements where a region's own map is drawn, in place of the cities that the
  continent's map has there, and the continent's cities around it. A town has a smaller mark than a city and a
  village a smaller one still, with its name in smaller letters.
- The lesser roads are drawn first, so that where roads share the way the busiest shows.
- The relief shading of a region was rougher than that of the continent's map around it, since the same slopes are
  seen closer. The visual review changed it, as below.
- The atlas can now be told to forget a node's map, which the app does when a region's tab is closed. Until then the
  atlas kept every map it had made for as long as the world's spec stayed as it was.
- Canceling a continent's map cancels those of its regions, which cannot be made without it, and generating either
  again generates the other if it had been stopped.
- Every region whose tab is open is generated again, all at once, whenever the spec changes, as the continents are.
  With several large regions open that takes a gigabyte or more for each. Nothing limits how many tabs can be open.
- A region's map does not say which region its land beyond the region's own is part of, so the readout asks the
  continent's map for the region and the continent under the mouse.
- No test cancels the map of a region or of a continent in the app: the worlds that the tests use are generated too
  quickly to cancel. The generator that both use has a test of its own for it.
- A region's row in the navigator holds the settlements on the region's own map while its tab is open, and the cities
  that the continent's map has in it otherwise. The settlements that the spec adds are listed whether or not a map has
  them yet, so that one added to a region whose tab is closed can still be found, and so are those that the spec
  removes, marked as removed, so that they can be put back.
- A settlement is also added and removed from a menu on the map, which the plan did not ask for: typing a latitude
  and a longitude is a poor way to say where a village goes. The menu of a region's own map offers a village, a town
  or a city where the mouse is, and the menu of the rest only a city, since no other map would show less. The
  inspector's button for a region adds a village at the middle of the region.
- The inspector shows different rows for a continent, a region, a settlement that was generated and one that the spec
  adds. Only the last has a type, a population and a place to edit, since the spec says nothing else of the others.
- A region's map now says which of the towns and villages it keeps aside the spec removes, as opposed to those that
  an added place stands in the way of. Without it the navigator lost one for a moment when it was put back.
- A region can now be generated afresh from the inspector, which was held back until it had a map of its own.

### Visual review

Eleven regions of the seeds "demo", "alpha" and "gamma" were drawn in the biome style, and one of them in the other
four: deserts, a polar coast, an archipelago, river plains and mountains.

- Changed: a region is now shaded by the slopes of its continent's map, with only 35% of what its own map adds to
  them. Shaded in full, the detail between cells under a kilometer apart looked like sandpaper, and set the region
  off from the land around it as a darker, rougher patch. The heights themselves are as they were.
- Left alone: the settlements and the roads read well at the size a tab opens at, with the highways, the roads and
  the tracks told apart and the names of the larger places kept where they crowd.
- Left alone: on a plain a road runs dead straight between two places, since nothing there costs it anything. It
  looks drawn with a ruler where several meet. [Phase 7](phase-7-roads.md) changed it.
- Left alone: a road may run for a way on the land of the next region, where that is the easier ground. A border is
  no wall.
- Left alone: zoomed far in, a low coast is a lace of small bays and points, each a few cells across. That is the
  detail the region's map adds to a shore that is nearly level, and it is not seen at the size a tab opens at.
- Left alone: the plates style draws a region from the world's map, as it does a continent, which leaves nearly all
  of one region a single color.

## Verification

- Step 1: `./build.sh -a` passes.
- Steps 2 and 3: `-render` with `-node c1/r3` drew a region of the seeds "demo" and "alpha" twice in each of the five
  styles, and the two files of each pair are the same byte for byte. A world file with only the seed gives the file
  that `-seed` does, and so does one that generates another region afresh. One that generates the region itself
  afresh, one that adds a town to it, one that removes its largest city and one that changes the world's share of
  ocean each give a different one.
- Step 4: the headless tests in `ux/workspace_test.go` open a region's tab, wait for its map, read the line below it,
  rename the region, generate it afresh, close its tab and open it again, and add, change and remove settlements
  from the map's menu and the inspector, in a session without a screen. The application itself was not run for this
  phase.
- Step 6: `git status` is clean.
- A region of the seed "demo" of 2.8 million cells generates in about two seconds once its continent has: refining it
  takes 0.55 s, its climate 0.07 s, its hydrology 0.43 s, its settlements 0.13 s and its roads 0.9 s. The largest, of
  3.7 million cells, takes 0.75 s to refine and 0.2 s for its roads.
