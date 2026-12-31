# Phase 29: Linux and Windows are told of the application, its files and its icons

Status: done

Goal: on Linux and on Windows, where Genesis is given out as a bare executable, the desktop has the application's
icon and opens a `.genesis` file with it, as macOS does from the bundle.

Taken from the [backlog](backlog.md) on 2026-12-31. See [phase 28](phase-28-packaging.md), which gave the
application its icons and told macOS of its files.

## Approach

GCS tells the desktop of itself each time it starts, and Genesis now does the same, for the user who runs it.

- On Linux, below the user's data directory, which is `$XDG_DATA_HOME` or `~/.local/share`: the application's icon
  and the icon of a `.genesis` file in the `hicolor` theme at 256 pixels, a desktop entry that starts the application
  and names the type of its files, and the type itself, `application/x-genesis`, with the name that such a file
  ends in. The executable is also given the icon as GNOME's file managers show one.
- On Windows, in the user's registry: the class of a file that ends in `.genesis`, with what such a file is called,
  its icon, which is written into the application's data directory, and the command that opens it.
- `main` starts this on a goroutine of its own before the UI, which it needs nothing of. A run mode does not reach
  it, and nor does a headless session.
- `cmd/genpkg` writes the icon of a file at 256 pixels beside the one for the windows.

## Tasks

- [x] `ux`: the desktop entry, the type of the files and the icons on Linux.
- [x] `ux`: the class of the files, its icon and its command on Windows.
- [x] `cmd/genpkg`: the icon of a file at 256 pixels.

## Notes and deviations

- Neither was run. There is no Linux or Windows machine here, and no container to stand in for one. What was done
  instead is under Verification, and the two calls into Windows, which set a value of the registry and tell the
  shell that the types have changed, have been compiled and linted for Windows and no more.
- So that as much as could be is run here, all of it but those two calls is plain Go that is built and tested on
  every platform: the Linux part writes below a directory that it is given and runs the desktop's programs through
  a function that it is given, and the Windows part sets the registry through one.
- What differs from GCS, none of which Rich was asked about:
  - A file is written, and a value of the registry set, only when it differs from what is there. The programs that
    keep the caches of the icons and of the types are run when what they are of has changed or the cache is not
    there, and Windows is told that the types have changed only when they have. GCS does all of it at every start.
  - The path of the executable in the desktop entry is quoted as the entry's specification has it, so that a dollar
    sign, a quote, a backquote, a backslash or a percent sign in it does not break the line.
  - The type is told as a kind of `application/json`, which a `.genesis` file is, so that a text editor is offered
    for one too.
  - The command in the registry has the path as it is, between quotes. GCS's has each backslash of it doubled.
  - An executable that does not go by the application's name tells the desktop nothing on Windows either, where
    GCS has that only on Linux. The name is taken without regard to case and without `.exe`.
  - The application's own entries are in the categories of a game and of role-playing, and not of a utility.
- Nothing takes away what was written when the application is thrown away, as with GCS.
- `cmd/genpkg` imports `ux`, which now holds the icon of a file, so that icon must be there before `cmd/genpkg` can
  be built to write it. It is in the repository, so this only matters to someone who deletes it.

## Verification

- `./build.sh -a` passes.
- `ux`, the application and the commands build, pass `go vet` and pass the linters for Windows and for Linux as
  well as for macOS.
- New tests in `ux` pin the desktop entry (the class of the windows, the types, the quoted path), the type as the
  desktop is told of it, where each file goes on Linux and which programs are then run, the first time, when
  nothing has changed and when one of them fails, what the registry is given on Windows and that giving it again
  changes nothing, and which executables may tell the desktop of themselves.
- With any one of these put in, a test fails: the class of the windows given as the application's name, the path
  not quoted, a dollar sign, a backslash or a percent sign left as it is, an entry that names no types, a type
  with no names that its files end in or that is a kind of nothing, the icon of the files put among those of
  applications, the cache of the icons or of the types made every time or not made when it should be, the
  executable given no icon, a program that fails not reported, the entry not written, a file written whether or
  not it has changed, the name that a file ends in given no class, a command without the file or with the
  executable not quoted, the icon of the files not written or written as a picture of another kind, and an
  executable by any name, or by the application's in other letters, treated wrongly.
