# Phase 42: a mesh refined from its parent's in less time

Status: not started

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

- [ ] The time of each part of `Refine`, for the regions of "demo".
- [ ] What is a clear win, done, with the mesh of every continent and region of "demo" shown to be the same.
- [ ] The figures of [phase 40](phase-40-timings.md) for the mesh, measured again.
- [ ] `plan/design.md`: "Sphere mesh and refinement".

## Done when

- `./build.sh -a` passes.
- The tests of `sphere` pin that a mesh which is refined is the one that it was before this phase, for a part of a
  sphere with a rim, at one level and at several.
- The time to refine the mesh of each region of "demo" is recorded here, before and after, and so is the time of
  the refine stage and of reading a coarse map.

## Notes and deviations

None yet.
