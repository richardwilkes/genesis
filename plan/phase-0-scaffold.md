# Phase 0: scaffold

Status: in progress

Goal: a repository with the build tooling and conventions in place, and an app that opens an empty workspace window.

See [design.md](design.md) for the layout and conventions.

## Tasks

Each task is one commit.

- [x] Confirm `go.mod` declares `module github.com/richardwilkes/genesis`, run `git init` on `main`, and commit
      `go.mod` with `plan/`. Save the working agreements from [README.md](README.md) to Claude's project memory.
- [x] Add `.gitignore` (built binary, `go.work`, `go.work.sum`, logs, `issues*.md`), `LICENSE` (MPL 2.0, as
      `../gcs/LICENSE`) and a short `README.md`.
- [x] Add `AGENTS.md`, adapted from `../gcs/AGENTS.md`: formatting, comments, source conventions and build commands,
      plus a pointer to `plan/`.
- [x] Add `.golangci.yml` and `build.sh`, adapted from `../gcs`. Keep the generate, build, format, lint, test and race
      options; leave out packaging and translation extraction.
- [x] Add `early` (`Configure` sets the names in the README's naming table), `runmode` (`Mode`, `Factories`) and a
      `main.go` that dispatches run modes and otherwise opens an empty workspace window with the standard menus.
- [ ] Get `./build.sh -a` clean.

## Done when

- `./build.sh -a` passes.
- `./genesis` opens an empty window and quits cleanly; `./genesis -version` prints the version.
- `git status` is clean.

## Notes and deviations

- Rich initialized the repository, made the first commit (`go.mod`, `LICENSE` and `plan/`) and added the GitHub remote
  himself. The "`git remote -v` is empty" criterion was therefore dropped here and from the design's verification list.
  Claude still never pushes.
- `build.sh` keeps only the options the task lists. Beyond packaging and translation extraction, it also leaves out
  GCS's cross-compilation target, distribution build, headless API build and `go.work` handling. `-r` runs the whole
  suite under `-race` instead of GCS's `TestRace` wrappers, and the generate step is skipped until `cmd/enumgen` exists.
- `ux` holds just enough for an empty window: `StartOptions`, `SetupMenuBar` with unison's standard menus and
  `InitWorkspace` with an empty dock. About is disabled and files named on the command line are ignored until phase 3
  adds the about window and the `.genesis` file type.
- The copyright header's year is checked with goheader's `{{YEAR-RANGE}}`, so from 2027 on new and edited files carry
  `2026-<current year>`.
