# Genesis plan

Genesis is a native Go desktop app, built on unison, that procedurally generates a whole planet and lets you drill down:
world → continents → regions → population centers. Output is reproducible from a seed plus zero or more overrides, and
terrain, climate and biomes drive what gets generated. The feature list is open-ended, so the design keeps adding
stages and override types cheap.

This directory is the tracked plan. [design.md](design.md) holds the architecture, each phase file holds a task
checklist, and [backlog.md](backlog.md) holds ideas that are not yet scheduled.

## Status

| Phase                       | Deliverable                                                     | Status      |
|-----------------------------|-----------------------------------------------------------------|-------------|
| [0](phase-0-scaffold.md)    | Repository, build tooling, an app that opens an empty workspace | done        |
| [1](phase-1-foundations.md) | Enum generator, JSON I/O, seeds, noise, sphere mesh, spec       | done        |
| [2](phase-2-world.md)       | World generation, rendering, the `-render` run mode             | done        |
| [3](phase-3-app.md)         | Workspace, navigator, map and inspector dockables               | done        |
| [4](phase-4-continents.md)  | Continent refinement, regions, major cities                     | done        |
| [5](phase-5-regions.md)     | Region refinement, settlements, roads                           | done        |
| [6](phase-6-streams.md)     | Streams that gather as they run down an even slope              | done        |
| [7](phase-7-roads.md)       | Roads that wander across a plain                                | done        |
| [8](phase-8-highways.md)    | Highways between a continent's cities, held on regions' maps    | done        |
| [9](phase-9-kept-maps.md)   | An edit generates again only the maps and stages it bears on    | done        |
| [10](phase-10-unbroken.md)  | An edit does not interrupt generation, and undo generates none  | done        |
| [11](phase-11-limit.md)     | Regions' maps kept within half of the machine's memory          | done        |
| [12](phase-12-cache.md)     | Generated maps kept on disk, within a limit set in the app      | done        |
| [13](phase-13-north.md)     | A compass on each map whose north can lean                      | done        |
| [14](phase-14-neighbors.md) | Neighbors in view drawn in place of the parent's coarser map    | done        |
| [15](phase-15-arriving.md)  | A tab says while the maps of its neighbors are on their way     | done        |
| [16](phase-16-water.md)     | The maps of regions that meet have the same water where they do | done        |
| [17](phase-17-handover.md)  | A highway is whole across a region whose map is not shown       | done        |
| [18](phase-18-flow.md)      | A river carries as much on either side of a border              | done        |
| [19](phase-19-crossing.md)  | A highway crosses water that the finer land puts in its way     | done        |
| [20](phase-20-islands.md)   | A tab shows its node's islands, and a neighbor's bring its map  | done        |
| [21](phase-21-joining.md)   | A stream carries no more than the river that it joins           | done        |
| [22](phase-22-menu.md)      | The menu on a neighbor's land adds a town or a village too      | done        |
| [23](phase-23-drawing.md)   | Drawing with neighbors takes a quarter of the time it did       | done        |
| [24](phase-24-lines.md)     | Lines drawn through fewer points, and passed over out of sight  | done        |
| [25](phase-25-bands.md)     | The stroke of a long line filled in bands by the canvas library | done        |
| [26](phase-26-abreast.md)   | The lines of each map worked out on a goroutine of its own      | done        |
| [27](phase-27-claims.md)    | A city's mark and its name placed by what is near them alone    | done        |
| [28](phase-28-packaging.md) | An icon, an app bundle and the packaging of a distribution      | done        |
| [29](phase-29-desktop.md)   | Linux and Windows are told of the app, its files and its icons  | done        |
| [30](phase-30-parents.md)   | A picture drawn from the maps of more than one parent           | done        |
| [31](phase-31-flat.md)      | A flat map that is true to shape wherever it is zoomed in       | in progress |
| [32](phase-32-zoom.md)      | The world's tab draws finer maps as it is zoomed in             | in progress |
| [33](phase-33-marks.md)     | Cities, then towns, then villages as a map is zoomed in         | done        |
| [34](phase-34-one-map.md)   | One map to a world in place of a tab to a node                  | in progress |
| [35](phase-35-overviews.md) | A far view cut from the regions' maps, so that nothing shifts   | done        |
| [36](phase-36-units.md)     | A setting that shows measures in US customary units             | done        |
| [37](phase-37-legend.md)    | A legend of distance on a view, turned on from its toolbar      | done        |
| [38](phase-38-between.md)   | Two levels of detail between a continent's map and a region's   | done        |
| [39](phase-39-room.md)      | A world that is opened again generates nothing over again       | done        |
| [40](phase-40-timings.md)   | Timings of generation and of drawing from one command           | done        |
| [41](phase-41-together.md)  | The maps of several regions generated at once                   | done        |
| [42](phase-42-refining.md)  | A mesh refined from its parent's in less time                   | done        |
| [43](phase-43-draining.md)  | The water of a region's map worked out in less time             | done        |
| [44](phase-44-routing.md)   | Roads and highways laid in less time                            | done        |
| [45](phase-45-stages.md)    | The other stages of generation in less time                     | done        |
| [46](phase-46-bytes.md)     | Fewer bytes to a cell, in memory and on disk                    | done        |
| [47](phase-47-mixed.md)     | Lines drawn sooner on the flat map between its projections      | not started |
| [48](phase-48-first.md)     | The first picture of a new map drawn sooner                     | not started |
| [49](phase-49-redraw.md)    | The land and the lines of a picture drawn sooner                | not started |

Phases 0–3 were built first, and Rich reviewed the world-level output on 2026-12-29. Phases 4 and 5 followed, and Rich
has yet to review their continents and regions. The phases from 6 to 29 are items that Rich took from the
[backlog](backlog.md), one to a phase.

Phases 30 to 35 are what Rich asked for on 2026-12-31, having used the app: one map of a world that shows more as it
is zoomed in, in place of a tab for the world, for a continent and for a region. The background to all six is in
[phase 30](phase-30-parents.md). Rich tries the world's tab after phase 33, before phase 34 takes the other tabs away.

The phases from 36 to 38 are again items that Rich took from the [backlog](backlog.md), one to a phase. Phase 39
mends what Rich found on 2027-01-01.

Phases 40 to 49 are what Rich asked for on 2027-01-01, having seen the times of generation and of drawing: each
explores one place where time, memory or room on disk might be saved, and does what proves a clear win. The rules
that they go by and the figures that they start from are in [phase 40](phase-40-timings.md), which comes first, since
the rest measure with it. Phase 42 comes before 46, which goes by what it finds, and 45 is best left until 41 to 44
are done. The rest may be taken in any order.

## Decisions

Made on 2026-12-28.

| Topic       | Decision                                                                                         |
|-------------|--------------------------------------------------------------------------------------------------|
| Stack       | Native Go unison app; UI-free generation packages; command-line rendering as a run mode          |
| World shape | True sphere; maps are projections of it                                                          |
| Drill-down  | Each level is its own finer map, generated on demand, constrained by its parent                  |
| Settlements | Placed sites with type, population, traits, plus roads. Street-level city maps are a later phase |
| Tracking    | The plan lives in `plan/` and is updated as work proceeds                                        |
| Patterns    | GCS (`../gcs`) is the reference for general app patterns; maptics (`../maptics`) only for map UI |
| Git         | Claude commits as work lands. The GitHub remote and every push are Rich's                        |
| Name        | The project and the app are "Genesis"                                                            |

Made on 2026-12-31, once Rich had used the app.

| Topic    | Decision                                                                                              |
|----------|-------------------------------------------------------------------------------------------------------|
| Viewing  | One map of a world that shows more as it is zoomed in, in place of a tab to a node: phases 30 to 35   |
| Levels   | A continent and a region stay what is generated and what an override is for, as "Drill-down" has them |
| Shifting | A far view is cut from the regions' maps once they are generated, so that zooming in moves nothing    |
| Views    | New View opens another view of a world. A tab is called by the world and the place that it shows      |
| Units    | A setting chooses metric or US customary units for what is shown. A world is held in metric ones      |

## Naming

| Item             | Value                                                              |
|------------------|--------------------------------------------------------------------|
| Folder           | `genesis`                                                          |
| Module path      | `github.com/richardwilkes/genesis`                                 |
| App name         | `Genesis` (`xos.AppName`)                                          |
| Command, binary  | `genesis` (`xos.AppCmdName`)                                       |
| App identifier   | `com.trollworks.genesis`                                           |
| Document files   | `*.genesis`                                                        |
| Copyright header | `Copyright (c) 2026-2027 by Richard A. Wilkes`, MPL 2.0, as in GCS |

## Working agreements

- The plan lives here. A task's checklist entry is updated in the same commit as the work.
- GCS is the reference for general patterns: layout, entry point, run modes, JSON files, enums, workspace, dockables,
  menus, tests, build and lint. Maptics is consulted only for map pan and zoom. Both are patterns to follow, not
  imports: Genesis does not depend on the `gcs` module.
- Claude may commit in this repository only, a permission Rich granted on 2026-12-28. Claude never adds a remote,
  pushes, or rewrites committed history. Rich's global rule against committing still holds in every other repository,
  so a new session should have the permission repeated in its opening request.
- One commit per finished checklist task, made only after `./build.sh -t` passes. Messages follow Rich's other
  repositories: an imperative subject, plus a wrapped body when the reason is not obvious.

## How to resume

1. Read this file, then [design.md](design.md), then the first phase file whose status is not `done`. If every phase
   is done, agree with Rich which item of the [backlog](backlog.md) becomes the next phase.
2. Work the phase's tasks in order. Check off each one, and record anything that differed from the plan under that
   file's "Notes and deviations".

## Keeping the plan current

- A phase's status in the table above is `not started`, `in progress` or `done`.
- When the architecture changes, revise [design.md](design.md) in the commit that changes it, and note why in the
  phase file.
- New ideas that are not part of the current phase go into [backlog.md](backlog.md).
