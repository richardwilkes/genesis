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
| [0](phase-0-scaffold.md)    | Repository, build tooling, an app that opens an empty workspace | not started |
| [1](phase-1-foundations.md) | Enum generator, JSON I/O, seeds, noise, sphere mesh, spec       | not started |
| [2](phase-2-world.md)       | World generation, rendering, the `-render` run mode             | not started |
| [3](phase-3-app.md)         | Workspace, navigator, map and inspector dockables               | not started |
| [4](phase-4-continents.md)  | Continent refinement, regions, major cities                     | not started |
| [5](phase-5-regions.md)     | Region refinement, settlements, roads                           | not started |

Phases 0–3 are built first. Phases 4–5 are designed so the foundations fit them, and are built after the world-level
output has been reviewed.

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
| Git         | Local repository; Claude commits as work lands. No remote and no push: those are Rich's          |
| Name        | The project and the app are "Genesis"                                                            |

## Naming

| Item             | Value                                                         |
|------------------|---------------------------------------------------------------|
| Folder           | `genesis`                                                     |
| Module path      | `github.com/richardwilkes/genesis`                            |
| App name         | `Genesis` (`xos.AppName`)                                     |
| Command, binary  | `genesis` (`xos.AppCmdName`)                                  |
| App identifier   | `com.trollworks.genesis`                                      |
| Document files   | `*.genesis`                                                   |
| Copyright header | `Copyright (c) 2026 by Richard A. Wilkes`, MPL 2.0, as in GCS |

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

1. Read this file, then [design.md](design.md), then the first phase file whose status is not `done`.
2. In the first session after this directory was written, save the working agreements above to Claude's project
   memory. They were kept here because memory is keyed by the folder path and the folder was renamed afterward.
3. Work the phase's tasks in order. Check off each one, and record anything that differed from the plan under that
   file's "Notes and deviations".

## Keeping the plan current

- A phase's status in the table above is `not started`, `in progress` or `done`.
- When the architecture changes, revise [design.md](design.md) in the commit that changes it, and note why in the
  phase file.
- New ideas that are not part of the current phase go into [backlog.md](backlog.md).
- The task lists for phases 4 and 5 are outlines. Detail them when those phases start.
