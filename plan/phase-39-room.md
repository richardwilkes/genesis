# Phase 39: a world that is opened again generates nothing over again

Status: done

Goal: a world whose overviews have all been cut is opened again in seconds, however little of its regions' maps the
cache has room for.

Not from the [backlog](backlog.md): Rich found on 2027-01-01 that a world which had been left to generate to the end
generated it all again when it was opened again. See [phase 12](phase-12-cache.md), which keeps every map that is
generated, and [phase 35](phase-35-overviews.md), which has the map of every region generated for its overview and
says that opening the world again then takes nothing.

## Why

- The overview of a region is cut from the region's map, and the cache was given that map along with the overview
  and the coarse maps: a quarter of a gigabyte for 10 MB that is wanted again. For the 194 regions of the world
  "Genesis" that is 48 GB, into a cache that is allowed 32 GB.
- The cache deleted what was used the longest ago, which is what was written first: the maps of the world and of its
  continents, and the overviews and the coarse maps of the regions nearest the middle of the view.
- The world opened again cuts its overviews in the same order. It generates those first regions again, and what that
  writes has the rest deleted before the pass comes to them. Opened three times in a row, each time generated the
  world, its 5 continents and all 194 regions, in three and a half minutes, and read nothing.

## Decided by Rich

Asked through the question dialog on 2027-01-01, with the figures above.

- Both of the changes that were offered: a region's map is kept only once it is asked for itself, and the maps of
  regions are the first of a program's files to be deleted.

## Approach

- An atlas gives its cache the map of a region only once a call to `Atlas.Node` wants it. One that `Atlas.Overview` or
  `Atlas.Coarse` has generated to cut from is not kept, and the overview and the coarse maps that are cut from it are,
  as before. The maps above it are kept either way. A map that is asked for while it is being generated to be cut from
  is kept, the tiers of it that were done by then too.
- The name of a file of the cache goes on, after what stands for what it holds, to mark the program that wrote it and
  to say whether it is spare, which the map of a node below a continent is.
- When the files take more room than they may, those that another program wrote are deleted first, then the
  program's spare ones, then the rest, and of each kind those that were used the longest ago. A file whose name says
  nothing of who wrote it is one that a build from before this phase wrote, and counts as another program's.

## Tasks

- [x] `model/gen`: an atlas keeps in its cache only the maps that are wanted for themselves.
- [x] `model/gen`: the cache's files say who wrote them and which are spare, and are deleted in that order.
- [x] Tests: the cache of an atlas that cut an overview, or a coarse map, has the maps above the region's and not the
      region's, and has every tier of one that was asked for meanwhile; with room for no more than the maps of the
      world and of a continent, those are what is left, though they were used the longest ago.
- [x] `plan/design.md`: "Pipeline and atlas" and "Tests".

## What was measured

The world "Genesis", which has 5 continents and 194 regions, on Rich's machine, by a test that was not kept: an atlas
with a cache of its own is asked for the maps of the world and of its continents and then for the overview of every
region, in the order that the app asks for them, and the same is done again with a new atlas and a new cache on the
same directory.

| Cache           | Opening                                       | Generated                   | Took       | Cache then |
| --------------- | --------------------------------------------- | --------------------------- | ---------- | ---------- |
| 32 GB, before   | First                                         | All of it                   | 3 min 24 s | 32.0 GB    |
| 32 GB, before   | Second, and third                             | All of it                   | 3 min 27 s | 32.0 GB    |
| 8 GB, with this | First                                         | All of it                   | 3 min 26 s | 3.1 GB     |
| 8 GB, with this | Second, then the maps of 40 regions asked for | Nothing, then those 40 maps | 43 s       | 8.0 GB     |
| 8 GB, with this | Third                                         | Nothing                     | under 1 s  | 8.0 GB     |

- Before, the cache held what the last 129 regions had written after each opening, and never the maps of the world
  and of the continents.
- With this, the first opening leaves 3.1 GB: the maps of the world and of the continents, 194 overviews and 388
  coarse maps. The maps of 40 regions take the cache past 8 GB, and what goes is the older half of those maps.
  Every overview and coarse map is still there for the third opening, and so are the maps of the world and of the
  continents.

## Notes and deviations

- What a cut costs an edit: a change that bears on a continent's places, such as a city added or removed, has the
  overview of each of its regions cut again. Before, the first tier of a region's map was read from the cache where
  the cache still had it, and only the later tiers ran. Now every tier runs, unless the region's map had been asked
  for. For "demo" the later tiers are 38% of the time that a region's map takes.
- The first view that goes in on a region after a world is opened again has the region's map generated, in one to
  three seconds, where the cache used to give it in 50 ms if it still had it. The coarse map of the region is shown
  until then.
- Other programs' files go before the program's own, and not only before its lasting ones as the choice put to Rich
  had it. Without that, what every earlier build had cut would stay for as long as any map of a region did, which for
  someone who builds often would soon leave no room for those maps.
- A file says who wrote it in its name, and not the folder it is in, so that the files of one key stay in one
  folder and those of a build from before this phase are told by their names having no such mark. No build reads
  another's files, so nothing is lost by the names being new.
- Nothing gives the cache a map that a call to `Atlas.Overview` generates for a node which was asked for through
  `Atlas.Node` earlier and whose stages were stopped, until `Atlas.Node` asks again. The atlas has such a map in
  memory in the meantime.
- Whether the maps above a map that is lent are themselves lent makes no difference: `Atlas.Overview` and
  `Atlas.Coarse` ask for them first, for themselves.

## Verification

- With any one of these put in, a test fails: every map that is generated kept; nothing kept that was done before it
  was wanted; the map of a region not marked as spare; spare files deleted along with the rest; another program's
  files deleted along with the program's own; a name with no mark taken for none of the cache's.
- The app was not run by hand.
