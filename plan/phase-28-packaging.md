# Phase 28: an icon, an app bundle and the packaging of a distribution

Status: done

Goal: Genesis has an icon, is built into an app bundle on macOS, and can be packaged for distribution on each
platform, as GCS is.

Taken from the [backlog](backlog.md) on 2026-12-31, where it was "App packaging". Rich asked for the icon to be a
world globe on a black squircle.

## Approach

The packaging is GCS's, which is unison's packager with two commands around it.

- `cmd/genpkg` writes `packaging.yml` from the application's identity in `early` and from the types of file that `ux`
  opens, and draws the icons. `./build.sh -p` runs it. What it writes is kept in the repository.
- `cmd/pack` hands `packaging.yml` to the packager. `./build.sh -g`, `-m` and `-a` run it after the build, which on
  macOS makes `Genesis.app` and on Windows the icon and version resources that the executable is linked with.
  `./build.sh -d` builds a release, which `GENESIS_RELEASE` names, and has the packager make what is given out: a
  signed and notarized disk image on macOS, a zip on Windows and a tarball on Linux.
- The icons are drawn by Genesis itself. The app icon is the world of the seed "Genesis" at the usual mesh level,
  in the biome style, as a globe turned to face 12° north and 62° west. It is lit from the upper left, has a rim of
  air that glows a little way into a black field, and the field has the rounded sides of the icons of GCS and
  Maptics. The icon of a `.genesis` file is the same globe on the page that GCS's document icons are drawn on.
  Each is 1024 pixels square, and worked out at sixteen points to a pixel.
- The application gives its windows the app icon, at 256 pixels, and shows it in the about window.

## Tasks

- [x] `cmd/genpkg`: the app icon, the document icon, the icon for the windows and `packaging.yml`.
- [x] `cmd/pack`, and `build.sh`: `-p`, `-d`, and packaging after a build.
- [x] `ux`: the windows and the about window have the icon.
- [x] `README.md`, `AGENTS.md` and [design.md](design.md) say how the application is packaged.

## Notes and deviations

- Rich was not asked which world the globe shows or which way it is turned. The seed is the application's name, and
  the facing is the one of four looked at that shows the most land with an ice cap above it.
- The rounded sides are a superellipse of the power 4.4, the one that fits the icons of GCS and of Maptics best. What
  it covers differs from what they cover by less than half a percent.
- The picture of the page, `cmd/genpkg/page.png`, is a copy of GCS's `cmd/genpkg/doc-1024.png`.
- Who signs a distribution, the notary's profile and the category of the application are those of GCS and Maptics:
  "Richard Wilkes", `gcs-notary` and role-playing games. Rich was not asked.
- A distribution was not made. `./build.sh -d` signs with Rich's identity and sends the disk image to Apple, so it
  is his to run. Without `GENESIS_RELEASE` it stops at once, which is all of it that was run.
- `build.sh` still leaves out the rest of what phase 0 left out of GCS's, such as a target to cross-compile for. It
  also does not stamp a distribution with a version of the macOS SDK, as GCS's does for the sake of the older SDK of
  its build machines, so a distribution has the SDK of the machine that builds it.
- The packager reads and writes `packaging.yml` through toolbox's `xyaml`, which brings `go.yaml.in/yaml/v3` into
  `go.mod`. Rich confirmed that it is the module to use.
- `ux` now exports the types of file that it opens, with the name that each goes by, for `cmd/genpkg`.
- Drawing the icons twice gives the same files on this machine. They are drawn from a world as it is generated now,
  so they change with the generation only when `./build.sh -p` is run again.
- On Linux and Windows the system is told nothing of `.genesis` files, and there is no workflow that builds a
  release. Both are in the [backlog](backlog.md).

## Verification

- `./build.sh -a` passes, and leaves `Genesis.app`.
- The bundle's `Info.plist` passes `plutil -lint`, and names the icon, the identifier `com.trollworks.genesis` and
  the type `com.trollworks.genesis.genesis` with its extension and icon. The application was started from the bundle
  with `open`, ran as "Genesis" from the bundle's path, and quit when told to. Nothing was looked at on screen.
- The icons were looked at as pictures, at their own size and scaled down to 16 pixels, and the about window in a
  picture of a headless session, in a test that was not kept.
- `cmd/genpkg` and `cmd/pack` build for Windows and for Linux. Packaging was not run on either.
- New tests in `cmd/genpkg` pin that the icons written are the ones that `packaging.yml` names and the one for the
  windows, each of its size, that the app icon is a globe on a black field with its corners cut away, also when
  made smaller, that the document icon is the page with the globe on it, and that `packaging.yml` says what the
  application's identity and its types of file now are.
- With any one of these put in, a test fails: the corners not cut away, no globe on the app icon, a field that is
  not black, the air as bright far off as at the rim, the icon for the windows not written or too large, the
  document icons not written, the page opaque everywhere, no globe on the document icon, the whole page in shade,
  the page read from the wrong place, an icon made smaller from its first corner alone, and the type of file, its
  MIME type or the application's identifier changed without `packaging.yml`.
