# Phase 42: a mesh refined from its parent's in less time

Status: in progress

Goal: the mesh of a continent's or a region's map is made from its parent's in a fraction of the time, and is the
same mesh.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from and the
rules that it goes by.

## Why

- `sphere.Mesh.Refine` takes 176 ms for a region on average and 535 ms for the largest, on one core: 33 s of the
  202 s that the regions of "demo" take, or one part in six.
- It is most of what a coarse map costs to read from the cache, 55 ms at level 12, since a coarse map's file has no
  mesh.
- It is why a region's file has a mesh at all, which is 98 of its 216 bytes a cell. [Phase 46](phase-46-bytes.md)
  can leave the mesh out of the file only if making it again costs little.

## What to explore

- Where the time goes between taking the part of the parent's mesh, subdividing, which looks up every edge in a hash
  map once for each level, and `finish`, which is 99 ms of the 176.
- Subdividing without the hash map: the triangles that a triangle of the parent's becomes after three levels lie on
  a lattice, so the vertex in the middle of an edge can be had by where it is and not by looking it up.
- Subdividing every level at once, and not one at a time.
- `finish` with the vertices shared out among the cores, each of which it works out from its own triangles alone,
  or the neighbors and the areas had from the lattice as the vertices are made.
- The same for `sphere.NewIcosphere`, which makes the world's mesh.
- The mesh must be the one that is made now, with every vertex at the same index: all that is generated goes by the
  order of the cells.

## Tasks

- [x] The time of each part of `Refine`, for the regions of "demo".
- [x] What is a clear win, done, with the mesh of every continent and region of "demo" shown to be the same.
- [x] The figures of [phase 40](phase-40-timings.md) for the mesh, measured again.
- [ ] `plan/design.md`: "Sphere mesh and refinement".

## Done when

- `./build.sh -a` passes.
- The tests of `sphere` pin that a mesh which is refined is the one that it was before this phase, for a part of a
  sphere with a rim, at one level and at several.
- The time to refine the mesh of each region of "demo" is recorded here, before and after, and so is the time of
  the refine stage and of reading a coarse map.

## What was found

On 2027-01-01, by a test that was not kept. It had `Refine` as it was say how long each of its parts took for the
mesh of each of the 189 regions of "demo", which are 1.28 M cells on average and 3.38 M at the most, each divided
three times from some 20,000 cells of a continent's 1.26 M. `Refine` ran on one core.

| Part of `Refine` as it was                      | Mean    | Largest region | All 189 |
| ----------------------------------------------- | ------- | -------------- | ------- |
| The cells and their halo                        | 0.12 ms | 0.29 ms        | 0.02 s  |
| The part of the continent's mesh                | 3.55 ms | 5.74 ms        | 0.67 s  |
| The first level                                 | 2.40 ms | 7.65 ms        | 0.45 s  |
| The second level                                | 10.1 ms | 31.2 ms        | 1.92 s  |
| The third level                                 | 58.4 ms | 201 ms         | 11.0 s  |
| `finish`: the areas of the triangles            | 34.2 ms | 88.4 ms        | 6.46 s  |
| `finish`: each triangle given to its corners    | 11.2 ms | 29.0 ms        | 2.12 s  |
| `finish`: the neighbors and the area of a cell  | 52.4 ms | 137 ms         | 9.89 s  |
| All                                             | 172 ms  | 500 ms         | 32.6 s  |

- The three levels are 71 ms of the 172, and nearly all of that is the hash map, which is asked for each edge of
  each triangle: without it the vertices and the triangles of all three take 15 ms on one core.
- Much of what was left was branches that go by an ID. An ID is a hash, so a branch that compares two is guessed
  wrong half the time: in putting the corners of a triangle in order for its area, in finding which neighbor of a
  cell has the lowest, and in ordering the ends of an edge. With none of the three, the patch of the table of cores
  below, which then took 107 ms on one core, took 77.
- The rest of a cell's time is memory. A walk around a vertex through the triangles of the finished mesh reads six
  of them from 60 MB, and each read waits for the one before. Three vertices in four were added by the last level,
  and the cell of one of those is the three triangles on either side of its edge, which are known without a walk.
  The others can be walked around in the triangles as they were before the last level, which are a quarter as many.
  That took the 77 ms to 62.
- To pick the part of the continent's mesh, every triangle that the continent has is looked at, 2.5 M of them, for
  3.5 ms. That is 2% of the 172, but three tenths of what the mesh of a coarse map of level 11 takes, and it would
  have been a quarter of what was left.
- Nothing is lost to allocation: making the slices of the finished mesh takes 0.3 ms.
- The areas are what is left that one core cannot do sooner: some 18 ms of the 62, of which 7 are the arctangent.
  They are the same areas only if they are worked out in the same way.

## What was done

- `subdivide` goes by how the triangles meet, which is worked out once for the triangles that a mesh starts with and
  follows for each level from the one before. A vertex is added by the earlier of the two triangles of its edge,
  which is the order that the hash map gave.
- `finish` derives the cells from the triangles as they were before the last level, as above, and a cell on the rim
  from the sides that have no triangle beyond them.
- Nothing branches on an ID.
- The triangles of the part are picked out abreast, and the vertices that are kept are held as bits, a word to 64.
- The new vertices, the triangles, the areas and the cells of each level are shared among the cores. A mesh is the
  same however they are shared, which the test pins.
- A mesh has no more room than it fills. One that is refined had 5 bytes a cell to spare.

The same test then had `Refine` as it was and as it is make each mesh, which were the same in every part to the
last bit: the 4 continents, the 189 regions at each of one, two and three levels, and the whole sphere at levels 0
to 7. On all 16 cores:

| Mesh                            | Cells, mean | Was, mean | Is, mean | Was, largest | Is, largest |
| ------------------------------- | ----------- | --------- | -------- | ------------ | ----------- |
| A continent's                   | 1.26 M      | 170 ms    | 11.8 ms  | 272 ms       | 18.1 ms     |
| A region's coarse, of level 11  | 80,561      | 12.0 ms   | 2.30 ms  | 26.7 ms      | 4.99 ms     |
| A region's coarse, of level 12  | 320,596     | 40.3 ms   | 4.04 ms  | 107 ms       | 9.25 ms     |
| A region's                      | 1.28 M      | 172 ms    | 11.7 ms  | 500 ms       | 31.0 ms     |

Where the time of a region's mesh goes, which is 2.2 s for all 189, from a run in which the mean was 11.6 ms:

| Part of `Refine` as it is                           | Mean    |
| --------------------------------------------------- | ------- |
| The cells and their halo                            | 0.13 ms |
| The part of the continent's mesh                    | 0.83 ms |
| How its triangles meet                              | 0.82 ms |
| The vertices of the three levels                    | 1.39 ms |
| Their triangles, and how those meet                 | 1.04 ms |
| The areas of the triangles                          | 2.55 ms |
| The slices of the cells, and the cells walked       | 2.98 ms |
| The cells of the vertices that the last level added | 1.72 ms |
| The cells on the rim                                | 0.13 ms |

A patch of 1.27 M cells, divided three times from a sphere of level 9, by the number of cores. As it was, it took
173 ms on any number.

| Cores | 1       | 2       | 4       | 8       | 16      |
| ----- | ------- | ------- | ------- | ------- | ------- |
| Time  | 63.0 ms | 34.4 ms | 20.2 ms | 12.6 ms | 11.1 ms |

The figures of [phase 40](phase-40-timings.md), with `./genesis -timing generation,cache -seed demo` before and
after, the second run against the rows of the first. All 194 maps were the same to the last bit.

| Figure                                       | Was     | Is      |
| -------------------------------------------- | ------- | ------- |
| The world's mesh, "the rest" of its map      | 18 ms   | 1.8 ms  |
| The refine stage, 4 continents               | 891 ms  | 298 ms  |
| The 4 continents                             | 4.52 s  | 4.08 s  |
| The refine stage, 189 regions                | 42.4 s  | 13.0 s  |
| The 189 regions, one at a time               | 194 s   | 166 s   |
| A region, mean                               | 1.03 s  | 878 ms  |
| A region's mesh refined again, mean          | 167 ms  | 12 ms   |
| The same, largest                            | 511 ms  | 40 ms   |
| A region's mesh read as it is kept, mean     | 6.5 ms  | 6.6 ms  |
| A coarse map of level 11 read, mean          | 12 ms   | 2.8 ms  |
| The same, at the most                        | 27 ms   | 6.3 ms  |
| A coarse map of level 12 read, mean          | 41 ms   | 5.4 ms  |
| The same, at the most                        | 106 ms  | 13 ms   |
| A region's map as it is generated, a cell    | 208.0 B | 203.2 B |
| A coarse map in memory, a cell               | 132.7 B | 127.8 B |

The refine stage keeps 7.6 cores busy where it kept 2.7. No other stage changed by more than the spread.

The pass that cuts the overview of every region, with `./genesis -timing pass -seed demo -together 8,1`, by the
build before and the build after:

| At once | Was    | Is     | Refine stage by the clock, was | Is     | Most memory, was | Is       |
| ------- | ------ | ------ | ------------------------------ | ------ | ---------------- | -------- |
| 8       | 32.7 s | 29.1 s | 65.9 s                         | 32.7 s | 12.10 GB         | 12.18 GB |
| 1       | 202 s  | 170 s  | 44.2 s                         | 13.2 s | 4.16 GB          | 3.79 GB  |

With eight at once the cores are nearly all busy, so the pass gains what `Refine` no longer has to do, and little
from sharing it out.

## What was looked at and left

- Every level at once, on a lattice. A level at a time now takes 2.4 ms of the 11.6 for all three, and it is what
  puts the vertices in the order that they have.
- The neighbors and the areas had as the vertices are made. That is what is done for the vertices of the last
  level. Those of the levels before still have their cells walked, since it is the last level that says which
  triangles a cell has.
- The triangles of the continent's mesh found from the cells, and not by looking at each. It needs the triangles
  around each vertex of every mesh that is refined from, 24 bytes a cell, to save 0.8 ms.
- The slices that are only used while a mesh is made, kept for the next. Making them costs nothing that shows.
- The areas by another formula, which would be other areas.
- What [phase 46](phase-46-bytes.md) asked: a region's mesh made again takes 12 ms on average and 40 ms at the
  most, against 6.6 ms and 23 ms to read the 98 bytes a cell of it that a file holds. What `finish` derives is
  7.4 ms of the 11.6.

## Notes and deviations

- The subdivision moved to a file of its own, `model/sphere/subdivide.go`.
- `TestSubdivisionIsPinned` holds the digest of seven meshes as `Refine` and `NewIcosphere` made them before this
  phase, for arm64 alone, as `TestGoldenWorld` holds its own: a part of a sphere with a rim that is not divided,
  divided once and three times, one with a cell that is in two parts on the rim, and the whole sphere. Each is made
  again on one core. The code was broken in seven ways that leave a mesh whole but other than it was, and the test
  failed for each: the fans of a cell in the other order, which only the cell in two parts shows, a ring from
  another neighbor or walked the other way, an area summed backward, on the rim and off it, the vertices numbered
  from the later triangle, and the ends of an edge not in the order of their IDs.
- A side is held as the index of its triangle times four and its corner, in 32 bits, so a mesh has under 2^29
  triangles, which is 268 M cells. A map of that many would take over 50 GB.
- `TestCache` allowed a map that is read from the cache 1% more memory than the same map generated, for the lists
  of a lake's and a river's cells that it holds twice. It now allows 3%. The map of the test's continent takes 1.9%
  more read than generated, and it was the room that a refined mesh had to spare that hid it: as generated it took
  4,115,110 bytes and now takes 4,032,662, against 4,109,554 read. For a region of "demo" the difference is 0.15%.
- The time of each part of `Refine` is not a figure of the command. It was had from a copy of the old code and from
  timers in the new, neither of which was kept.
