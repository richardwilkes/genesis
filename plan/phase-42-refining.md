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
- [ ] What is a clear win, done, with the mesh of every continent and region of "demo" shown to be the same.
- [ ] The figures of [phase 40](phase-40-timings.md) for the mesh, measured again.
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

## Notes and deviations

- The time of each part of `Refine` is not a figure of the command. It was had from a copy of the old code and from
  timers in the new, neither of which was kept.
