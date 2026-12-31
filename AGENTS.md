# Genesis Agent Instructions

## Plan

- The tracked plan lives in `plan/`. Start with `plan/README.md`, which holds the status, the decisions and the working
  agreements, then `plan/design.md` for the architecture.
- Update a task's checklist entry in the same change as the work, and record anything that differed from the plan under
  that phase file's "Notes and deviations".

## Formatting

- Wrap comments at a 120-character column limit, not a shorter width.
- Indent continuation lines inside a comment with spaces placed after the comment marker. The marker itself keeps
  whatever tab indentation the formatter gives it.
- Format Go code with `golangci-lint fmt`, which runs gofumpt with this repo's extra rules, never with `gofmt`.
  `./build.sh -f` checks the formatting without changing anything.

## Comments

Any comments you add or edit:

- Should be checked for correctness.
- Should be as concise as possible.
- Exported identifiers always get a doc comment; otherwise omit comments when the code is obvious.

## Source conventions

- Every `.go` file carries the MPL 2.0 copyright header found at the top of any existing source file (generated files
  put their "Code generated" line ahead of it), with a blank line after it so that a package comment does not merge
  into it. The `goheader` linter checks the exact text, including a year or year range that ends in the current year,
  and a root test backstops it for the files lint never loads (generated files and those behind build tags), so copy
  the header into every new file.
- User-visible strings go through `i18n.Text`.
- Only `model/render`, `model/settings` and `ux` may import unison. The generation packages stay UI-free. The
  commands that package the application, `cmd/genpkg` and `cmd/pack`, use unison's packager and nothing else of it.
- Generated output must be reproducible: nothing may depend on map iteration order, goroutine scheduling or
  `math/rand`. Random values come from `model/seed`.
- Tests that start a headless workspace must not call `t.Parallel`: a session owns most of unison's mutable globals
  while it runs.

## Building, testing and linting

Prefer `./build.sh` over calling `go` directly. It exports `GOEXPERIMENT=simd` and, on macOS, the link flags that keep
the binary's deployment target at 11.0. `./build.sh -h` lists every option; the ones that matter day to day are:

- `./build.sh` with no options regenerates the generated sources and builds the application. `-G` only regenerates and
  `-g` only builds, and then packages what it built: on macOS that makes `Genesis.app`.
- `./build.sh -p` draws the icons again and writes `packaging.yml`. Both come from `cmd/genpkg`, so change that and
  run it, never the files themselves. A test fails when `packaging.yml` is behind the application.
- `./build.sh -d` makes a distribution of the release that `GENESIS_RELEASE` names. On macOS it signs the application
  and sends it to Apple to be notarized, so it is Rich's to run.
- `./build.sh -t` runs `go test ./...`. `-r` runs the same tests with the race detector.
- `./build.sh -f` checks the formatting, printing the diff of anything `golangci-lint fmt` would change.
- `./build.sh -l` runs `golangci-lint run` for this machine's GOOS only.
- `./build.sh -a` does all of the above but `-p` and `-d`: generate, build, format check, lint, tests with the race
  detector and packaging.

Every `-f` or `-l` run asks GitHub for the latest golangci-lint release and installs it into `$(go env GOPATH)/bin`
when the local copy differs, so those runs need network access and may upgrade the tool. Set `GOLANGCI_LINT` to the
path of a binary to use it as is. Running `go test` directly on a single package is fine for a quick check.
