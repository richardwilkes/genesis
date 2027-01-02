# Phase 48: the first picture of a new map drawn sooner

Status: done

Goal: a view that is given maps which have not been drawn before shows them in little more than the time of any
other picture.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- The first picture with new maps takes four or five times what the next one does: 565 ms with 57 coarse maps of
  level 11, 426 ms with 25 of level 12 and 418 ms with the maps of 10 regions, against 186, 113 and 105 ms. It is
  what is waited for each time a view is zoomed in a step.
- A map is made ready the first time that it is drawn: how each cell is lit, where its coast and its lakes run, its
  borders, its roads and its rivers as lines, and what of its parent it covers. A scene then works out which of its
  maps draws each triangle.

## What to explore

- What each of those takes for a region's map, for a coarse map and for a continent's, and which run on one core.
- The maps of a scene made ready at once, each on a core of its own, where they are now made ready as the picture
  comes to them.
- A map made ready as it arrives, by what read or generated it and not by the first picture of it, so that the
  picture is not what waits. The work is the same and the view is no longer held up by it.
- Only what the view shows made ready: a coarse map has no rivers or roads, and a view that is far out draws none of
  a region's lesser lines.
- What a scene works out afresh when one map is added to it, which is every time a coarse map or an overview
  arrives.


## Tasks

- [x] The time of each part of making a map and a scene ready, for the three views above.
- [x] What could be done, and what it would save.
- [x] A continent's slopes worked out only at the cells that the mesh of a map below it started with.
- [x] The rows of the base layer handed out a band at a time.
- [x] The maps of a scene shaded at once, and how far each reaches found along the edges of its own mesh.
- [x] The coarse maps of a batch read four at once.
- [x] `plan/design.md`: "Rendering" and "App".

## Done when

- `./build.sh -a` passes.
- The time of the first picture in the three views is recorded here, before and after, with the time from a map's
  arriving to its being shown if that is what changed.
- The pictures are the same.


## What was found

On 2027-01-02, with timers put into a copy of the program that was not kept, and `./genesis -timing drawing -seed
demo`. Phases 42 to 47 had taken time off the pictures since phase 40 measured the figures under "Why": as this
phase began, the first picture took 511, 330 and 260 ms in the three views, against 139, 109 and 98 ms for one after
it.

What is kept with a map, each part worked out for all of a view's new maps, one part after another with nothing else
running: the 57 coarse maps of level 11, the 25 of level 12 and the maps of the 10 regions, and those of the four
continents, which the first picture of the world draws. In milliseconds:

| What is kept with a map                       | 57 of level 11 | 25 of level 12 | 10 regions | 4 continents | Cores |
| --------------------------------------------- | -------------- | -------------- | ---------- | ------------ | ----- |
| How each cell is lit                          | 345            | 191            | 126        | 13           | all   |
| Of that, the slopes of its continent's map    | 317            | 141            | 53         |              | all   |
| Of that, where each cell lies among the first | 11             | 17             | 25         |              | all   |
| Its lakes as a layer                          | 2.9            | 5.6            | 7.8        | 2.5          | one   |
| Its coast and the shores of its lakes         | 69             | 145            | 199        | 104          | one   |
| The most water that a cell carries            |                |                | 7.3        | 2.3          | one   |
| How far it reaches over its parent's cells    | 291            | 153            | 54         | 17           | one   |
| The triangle that each cell started in        |                |                | 77         | 26           | one   |
| Its borders as lines                          |                |                |            | 42           | one   |
| Its roads as lines                            |                |                | 3.5        | 1.2          | one   |
| The caps of its rivers                        |                |                | 4.8        | 3.1          | one   |
| All                                           | 708            | 495            | 479        | 210          |       |
| To a map                                      | 12.4           | 19.8           | 47.9       | 52.6         |       |

- The light of a region's map, coarse or not, leans on the slopes of its continent's map. Those were worked out at
  every cell of the continent's map, each time that a map below it was first drawn: 5.6 ms a map, and most of what
  the first picture took over another.
- How far a map reaches takes 5 ms whatever its level. It goes by the cells of the continent's map that the mesh
  started with, and looked each of the six beside a cell up among them by a search.
- Only what a view shows is made ready already. Each part is worked out when a picture first asks for it, and a
  coarse map, which has no rivers and no roads, is never asked for theirs.

The first picture by the clock, in milliseconds. "Again" is the picture after it:

| View                | First | Shading the maps | The rows of the base layer | The overlays drawn | Again |
| ------------------- | ----- | ---------------- | -------------------------- | ------------------ | ----- |
| 9.9 km, 57 new maps | 505   | 362              | 74                         | 67                 | 146   |
| 4.9 km, 25 new maps | 321   | 209              | 59                         | 51                 | 114   |
| 2.4 km, 10 new maps | 263   | 159              | 56                         | 46                 | 103   |

- All that the first picture takes over another is the shading of its maps, which is their light. They were shaded
  one after another, each shared out among the cores, before the first row was drawn.
- The rest is worked out beside that, each map on a goroutine of its own, and is done by the time that the rows are:
  the rows and the overlays take what they do in any picture.

What a scene works out, which it does afresh each time that a map or an overview arrives, since that makes a new
scene:

- Which of the maps below a map hold each of its cells: 4 to 6.5 ms on one core for a continent's, once the reach of
  each map below it is known, and every row waits for it.
- Which map draws each of the triangles that a map started with: 0.6 to 0.9 ms a map, on the goroutine that
  outlines the map's coast.
- The rivers of a continent as its overviews have them: 17 to 22 ms on the goroutine that draws them. The biomes
  that the overviews have take 0.1 to 0.3 ms.
- The first picture of a new scene whose maps had all been drawn took 17 to 38 ms more than the one after it: 142
  against 112 ms at 7 km, 125 against 87 at 3.5 km and 72 against 47 at 0.3 km. With all of the above worked out
  beforehand it took within 8 ms of the other.
- That work is 60 ms of one core, which 16 would do in 4 ms. But it was the rows that took longer, 81 ms against 57
  at 7 km. They were shared out in 16 equal parts, one to a goroutine, so a core that has some of a scene's work to
  do as well holds up a sixteenth of the image, and the picture waits for the last part.
- A collection forced before the first picture changed nothing.

In the app, the coarse maps that a zoom step calls for were read one at a time, about 100 ms of them and then a
picture. Reading the 57 of level 11 takes 170 ms and the 25 of level 12 takes 146 ms, which is 3 and 5.8 ms a map.
[Phase 40](phase-40-timings.md) had 13 and 42 ms: the meshes have been refined in less time since phase 42.

| Read at once | 57 of level 11 | 25 of level 12 |
| ------------ | -------------- | -------------- |
| 1            | 170 ms         | 146 ms         |
| 2            | 92 ms          | 87 ms          |
| 4            | 57 ms          | 63 ms          |
| 8            | 49 ms          | 63 ms          |
| 16           | 47 ms          | 63 ms          |

## What could be done

The first picture at 9.9, 4.9 and 2.4 km, in milliseconds. But for the first row, which is of single runs, each
figure is the middle one of seven runs of the copy with the timers, each drawing a picture once, with the rows
above it in the table in place:

| What could be done                                               | What it saves                                       |
| ---------------------------------------------------------------- | --------------------------------------------------- |
| A continent's slopes only at the cells that a mesh started with  | 505 to 203, 321 to 190 and 263 to 202               |
| The rows handed out a band of 8 at a time                        | 203 to 194 and 190 to 187, and from every picture   |
| The maps of a scene shaded at once                               | 194 to 190, 187 to 178 and 204 to 188               |
| How far a map reaches found along the edges of its own mesh      | 194 to 178, 187 to 180 and 204 to 200               |
| Both of those                                                    | 194 to 167, 187 to 162 and 204 to 180               |
| A band of 4, 16 or 32 rows                                       | 4 as 8. 16 and 32 take 2 to 9 ms more               |
| A continent's rivers as the overviews have them, at once         | Nothing once the rows are in bands                  |
| The cells of a map's light handed out in ranges, as the rows are | 6 and 16 ms alone, and nothing with the two above   |
| The light made ready as a map arrives                            | 167 to 163, 162 to 141 and 180 to 141               |
| All that is kept with a map made ready as it arrives             | 167 to 150, 162 to 127 and 180 to 112               |
| A region's light without where each cell lies among the first    | Not tried: 11 to 25 ms of work, for other last bits |
| What of a map's cells the maps below hold, kept between scenes   | Not tried: 4 to 6.5 ms, and another map changes it  |
| The coarse maps of a zoom step read four at once                 | 170 to 57 ms and 146 to 63 ms of reading            |

- The rows in bands take 2 to 11 ms off the land of every picture but the nearest. The first picture of a new scene
  whose maps have been drawn then takes 131 ms at 7 km where it took 142, 102 where it took 125 at 3.5 km and 57
  where it took 72 at 0.3 km.
- Shading the maps at once and the quicker reach are each under a tenth alone and more than one together, 14%, 13%
  and 12%. How far the 57 coarse maps reach is the most work there is in that picture, and it is done while the
  maps are shaded, so the one is held up by the other.
- Making a map ready as it arrives takes no work away. It moves the light, which is 0.6 ms for a coarse map of level
  11, 2.4 ms for one of level 12 and 8 ms for a region, to what reads or generates the map, or all that is kept with
  it, which is 3.3, 11.5 and 38 ms. The figures are for a picture that is given 57, 25 or 10 new maps at once. The
  app gets them a few at a time, and by my reckoning a picture would gain 2 to 16 ms.
- With all that is kept with the maps and all that the scene works out done beforehand, the first picture takes
  137, 109 and 98 ms, which is what any other takes.

## What was done

The slopes of a continent's map are worked out only at the cells that the mesh of a map below it started with, which
are the ones that the light of that map's cells is made from, and no longer at every cell of the continent's map
each time. The light is what it was to the last bit.

The rows of the base layer are handed out a band of eight at a time: a goroutine takes the next band that is left
once it is done with one. A core that is slower than the others, or has a scene's work or the lines of an overlay
to do as well, then holds up a band and not a sixteenth of the image. Every row starts its search afresh, as it did,
so no pixel depends on which goroutine drew it.

The maps of a scene are shaded at once, each on a goroutine of its own, where they were shaded one after another.
How far a map reaches over its parent's cells is found along the edges that joined the cells its mesh started with,
which `sphere.Mesh.Joined` gives from the cells that the first subdivision put midway between them. A cell that the
map has the whole of is joined to each cell that borders it in the map above, so the reach is what it was, and
nothing is looked up by a search.

The app reads the coarse maps of a batch four at once. A batch is still about 100 ms of them, which is now the 57 of
level 11 or the 25 of level 12 in one. Each that is read comes back with the region that it is of, so a batch that
time cuts short has only what it got to.

The ladder by the build before and the build after, with `./genesis -timing drawing -seed demo`, the second run
against the rows of the first. In milliseconds:

| View                  | New maps | First, was | Is  | Again, was | Is  | Land, was | Is |
| --------------------- | -------- | ---------- | --- | ---------- | --- | --------- | -- |
| World, flat           | 5        | 169        | 157 | 123        | 117 | 50        | 39 |
| World, globe          | 0        | 96         | 88  | 83         | 76  | 32        | 26 |
| Continent c1          | 0        | 143        | 128 | 129        | 118 | 49        | 43 |
| Vibosu, 12 km a point | 0        | 128        | 127 | 115        | 103 | 44        | 41 |
| 9.9 km                | 57       | 511        | 163 | 139        | 131 | 70        | 64 |
| 7 km                  | 0        | 142        | 131 | 112        | 108 | 57        | 53 |
| 4.9 km                | 25       | 330        | 166 | 109        | 102 | 62        | 55 |
| 3.5 km                | 0        | 125        | 102 | 87         | 88  | 47        | 44 |
| 2.6 km                | 0        | 92         | 85  | 75         | 73  | 43        | 41 |
| 2.4 km                | 10       | 260        | 189 | 98         | 92  | 53        | 49 |
| 1.2 km                | 0        | 101        | 93  | 76         | 73  | 40        | 37 |
| 0.6 km                | 0        | 75         | 65  | 55         | 52  | 34        | 31 |
| 0.3 km                | 0        | 72         | 57  | 47         | 41  | 30        | 30 |

- The first picture with new maps takes 163, 166 and 189 ms where it took 511, 330 and 260, which is 32, 64 and 97
  ms more than the one after it where it was 372, 221 and 162 more. What is left is the light of the new maps, 35,
  59 and 82 ms of work, and what the scene works out.
- A second run of the build after had each first picture within 7 ms of the first run's and each picture after it
  within 3 ms.
- All 13 pictures of the ladder are the same to the last bit, and so is the land of all 13.

The time from a map's arriving to its being shown, in the app: a headless session with a window of 1,200 by 800
points at two pixels to a point, so a picture of 1,128 by 1,226 pixels, eight maps generated at once, and "demo"
with its overviews cut and its coarse maps in the cache. The view is about the largest city of the largest
continent. It is zoomed at a stroke from 25 km to a point to 9.9 km, which calls for 36 coarse maps of level 11,
and from 12 km to 4.9 km, which leaves it with 35 coarse maps. The time is from the zoom to the end of the picture
that has them all, the middle one of nine:

| The app                                   | 25 to 9.9 km | 12 to 4.9 km | Pictures |
| ----------------------------------------- | ------------ | ------------ | -------- |
| Before this phase                         | 525 ms       | 422 ms       | 3        |
| With the pictures drawn as above          | 297 ms       | 299 ms       | 3        |
| Two coarse maps read at once              | 212 ms       | 214 ms       | 2        |
| Four at once, which is what the app does  | 191 ms       | 205 ms       | 2        |
| Eight at once                             | 187 ms       | 201 ms       | 2        |

- The nine runs of a row are within 35 ms of one another, but for one at 4.9 km with four at once, which drew a
  picture more and took 240 ms.
- The first picture after a zoom has none of the new maps, since it is begun before any is read, and takes 70 to 85
  ms. The second now has all of them.

## Notes and deviations

- The task "What is a clear win, done" became three, one to a change, so that each is a commit of its own.
- The figures under "Why" are those of phase 40. The first pictures took 511, 330 and 260 ms when this phase began.
- The rows in bands take time off every picture, which is the subject of [phase 49](phase-49-redraw.md). It was done
  here because it is what keeps a new scene's work from holding up the scene's first picture. That phase starts from
  the figures above.
- `Mesh.Joined` has the case of a mesh that was never subdivided, which no map's mesh is: a map is at least a level
  finer than the one above it. It is there so that the method is true of any mesh.
- A map is not made ready as it arrives. Rich was asked through the dialog on 2027-01-02 with the figures under "What
  could be done", and left it: the work only moves from the picture to what reads or generates the map, and the app
  seldom has a picture with ten new regions in it.
- Nothing was done about what a scene works out afresh when a map is added to it. It is 60 ms of one core for a
  scene of 38 coarse maps, it no longer holds the rows up by more than a band, and the first picture of a new scene
  takes 12 to 23 ms more than the one after it, where it took 17 to 38.
- The coarse maps read at once were not in the plan, which is about the picture. That they were read one at a time
  was found while looking at what a zoom step waits for, and Rich, asked through the dialog on 2027-01-02 with the
  figures, had it made a task of this phase and not an entry in the backlog.
- The timers, the variants that were timed and the headless test that timed the zoom step were not kept.

## Verification

- `./build.sh -a` passes.
- `TestJoined` holds `Mesh.Joined` to the cells that border each whole cell in the mesh that a patch was refined
  from, for a patch that was divided and for one that was not. It fails with an edge put in one way only, and with
  the neighbors of another cell given for one that was not divided.
- The tests that were there fail for the rest of what could go wrong: `TestSceneOverlays` with a reach that goes no
  further than a node's own cells, and `TestRegionRelief` with the slopes of another cell than the one that a
  region's cell started from.
- The bands, the shading at once and the reading at once change no result, so no test was added for them. The
  pictures are compared by their digests above, and `TestWorldTabDrawsByCoarseMaps` reads the coarse maps of its
  view four at once under the race detector.
