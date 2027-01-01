# Phase 12: an on-disk cache of generated maps

Status: done

Goal: a map that has been generated is kept on disk, so that it is read from there the next time it is wanted and
not generated again, within a limit on the room it takes that is set in the app.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 11](phase-11-limit.md), which lets go of the maps of
regions that it then has to generate again, and [phase 9](phase-9-kept-maps.md), whose tiers and noted answers the
cache is built on.

## Approach

- What a stage is told of the spec is now data: what was asked of which node, and the answer as text. It was a
  function that compared another spec's answer. The atlas compares the text, and the cache keeps it.
- Each tier of a node's map has a key, which stands for what it is made from: the node, the tier before it, the
  parent's tier, the stages that make it and what it is told to begin with. It also has an identity, which stands
  for what was made: the key and all that its stages were told. The tier before and the parent's tier enter a key
  by their identities, so a key changes whenever anything above it does.
- A cache is a directory with a folder for each key and, in it, a file for each identity. Before an atlas runs the
  stages of a tier, it looks in the folder for a file whose answers are those that its spec gives, and reads the map
  from it. Otherwise it runs the stages and, once nothing is waiting for the map, writes it.
- A file holds what the stages were told, then the fields of the map, then a checksum. A layer is written as the
  bytes that hold it in memory. Where a tier shares a layer or the mesh with the tier before it, the file only says
  so, and reading it shares them again, so a map from the cache takes the memory of one that was generated.
- The name of each folder takes in a hash of the program's own file, so a map is only ever read by the build that
  wrote it. The generator's version is not raised while nothing is published, so it cannot say that two builds
  generate the same.
- The files may take so many bytes between them. When they take more, those that were used the longest ago are
  deleted, where reading a map counts as using it. The limit is a setting, in gigabytes, which a new settings window
  shows and changes. Setting it to 0 deletes them all and keeps none.

## Tasks

- [x] `model/gen`: what a stage is told of the spec as data, and the key and identity of each tier.
- [x] `model/gen`, `model/sphere`, `model/naming`: a map written to a file and read back, with its mesh and the
      languages of its continents.
- [x] `model/gen`: the cache, which an atlas looks in before it generates and writes to after, and which keeps
      within its limit.
- [x] `model/settings`, `ux`, `main`: the setting, the settings window, the `-cache` flag for the directory, and the
      app's atlases using the cache.
- [x] Tests: maps from the cache are those that are generated, take no more memory, and serve to generate the maps
      below them. A change to the spec generates again only what it bears on. Maps kept by another build and
      damaged ones are not taken. The files used the longest ago go first, reading counts as use, 0 keeps none and
      what is not the cache's own is left alone. A mesh is saved and loaded as it was. The settings window sets the
      limit, also when it is closed with a number typed. A map whose texts are short is taken. A program's tag
      follows what its file holds, and there is none for a file that changed after the program started.

## Notes and deviations

- Rich chose on 2026-12-30 that the limit be a setting that the UI controls, 32 GB unless set, over the fixed
  limits and the share of the disk that were offered, and that any new build of the app makes the kept maps stale,
  over a hash of the generator's sources and over the generator's version alone.
- Timed on the seed "demo". The world takes 0.53 s to generate and 0.009 s to read, `c1` 2.14 s and 0.062 s, and
  `c1/r1` 2.83 s and 0.094 s. The three take 1,163 MB on disk, as they do in memory. A world at the finest mesh
  level takes 15.1 s to generate and 0.12 s to read, and 856 MB.
- A map takes as much on disk as in memory, which for "demo" is 50 GB for all of its regions. Nothing is
  compressed, which keeps a map as quick to read and to write as the disk allows.
- Every tier that is generated is written, including those of each variation that is tried and of each world
  parameter that is changed. That is as many bytes written as are generated, and it is what makes going back more
  than one change quick. The maps that are never wanted again are the first to be deleted.
- The file of a map is in the form that this build holds it in memory, so it is of no use to another build or
  another kind of machine, which is another reason for a hash of the program to be in its folder's name. The files
  of other builds stay until room is needed.
- A file that does not hold what was written to it, or whose checksum is wrong, is deleted and its map generated.
  One that cannot be opened is left. A cache that cannot be written to is reported once in the log and generation
  goes on without it.
- The program's file is hashed when the cache is opened. If the file has changed since the program started, as when
  the app is built again while it runs, there is no hash and that run keeps nothing.
- The cache is in the user's cache directory, `com.trollworks.genesis/maps`, unless `-cache` names another. An
  empty `-cache` keeps nothing. The tests of the app keep nothing unless they ask to.
- The `-render` run mode does not use the cache, so that the times it prints are those of generating.
- The settings window is opened by the standard Preferences item, which was hidden until now. It has the one
  setting.
- `naming.Language` now remembers its seed, which is what a file keeps of it.
- In the dialog for phase 11, I said that a region can be 16 times larger at the finest mesh level. It is 4 times:
  the level goes from 13 to 14.
- A sub-agent reviewed the change before it was committed. Three of its findings were defects, each fixed with a
  test that fails without the fix:
  - The program's file was hashed when a map was first wanted, so a run that outlived a rebuild could keep and take
    maps under the new build's name.
  - The check of a list's length against what is left of the file took each text or list in it to be as long as it
    is in memory, so a map with many short texts was written and then deleted as damaged.
  - A limit that was typed into the settings window and not entered was lost when the window was closed.
- Four lesser findings were fixed without tests, which cannot arrange them: a file that could not be opened was
  deleted as if it were damaged, a count of the bytes in use could be replaced by one made before it, a folder could
  be deleted as empty just before a file was made in it, and a name was taken to be the cache's by its length alone.
- [Phase 39](phase-39-room.md) has since changed two things here. A region's map that is generated only to be cut
  from is not written, and when room is needed the files of other builds go first, then the maps of regions, then
  the rest, each kind by when it was last used.

## Verification

- Step 1: `./build.sh -a` passes.
- With each of the three fixes above taken out in turn, its test fails. So do the tests of the cache with sharing
  between tiers, the check of what a file's stages were told, the checksum, the marking of a file as used, the mesh
  or the program's tag taken out.
- The timings above come from a test that was not kept, which generated the maps with an empty cache and then
  twice more with what that left.
- The app was not run by hand. A test opens the settings window and changes the limit.
