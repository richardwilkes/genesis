# Phase 21: a stream that carries no more than the river it joins

Status: done

Goal: on a region's map no river carries less at one cell than at the cell before, so none is drawn narrower as it
runs down.

Taken from the [backlog](backlog.md) on 2026-12-30. See [phase 18](phase-18-flow.md), which took what a course
carries from the continent's map and left this behind.

## Approach

- Where a river narrowed. A course is the way that the water of one of the continent's cells takes to the next, and
  on a region's map it carries what the continent's map says. Off a course the region's map gathers its own water.
  The finer land can bring the water of several of the continent's cells together into one stream of the region's
  own, where the continent's map has each of them run its own way. Such a stream can then carry more than the course
  it runs into, which does not take up its water. Every place where a river carried less than the cell before was
  one of these: a stream that rises on the region's own land, runs some 20 to 80 cells and joins a course.
- The stream is held to the course. A cell off a course now carries no more than the course that its water runs
  into carries where they meet. A stream gathers as before until it carries that much, and no more from there on. A
  lake that the region's map finds on such a stream keeps what reaches it and spills no more than that either. A
  stream whose water reaches a lake or the sea before any course has no limit.
- What follows from the continent's map alone is still all that a course carries, so the maps of regions that meet
  agree as they did.

## Tasks

- [x] `model/gen`: a cell off a course carries no more than the course that its water runs into.

## Notes and deviations

- Rich chose on 2026-12-30: holding the stream to the course, over having the course carry at least what joins it,
  which would have had a river differ again across a border, and over drawing a river no wider than it is farther
  down and leaving the maps alone; and a commit for this phase on main.
- Counted over the first twenty regions of `c1` of the seed "demo" at the usual mesh levels. Before: 38 steps of a
  river that carry less than the step before, among 8,939 rivers of 770,294 cells. After: none, with 8,922 rivers of
  769,838 cells, since a stream that is held below what makes a river is no longer one. There are as many
  settlements, and as many of them stand on a river.
- The same over the 97 regions of `c1` of the seed "hydrology" at a world mesh level of 5, where far more of a
  river is off a course. Before: 2,037 such steps along a river and 17 where one river joins another, among 50,349
  rivers of 796,880 cells. After: none, with 50,160 rivers of 793,253 cells, and 3,415 settlements on a river where
  there were 3,417.
- A lake of the region's own that spills more than the course below it carries is rarer. Over all the regions of six
  worlds that coarse, 2 of the 136 lakes that spill did, by 1.2 against 0.8 m³/s and by 3.9 against 2.8. Neither
  makes a river, but the limit is applied there too, and one of the two is the test's.
- The test of pinned water left out, for a region's map, that no cell carries more than the one below it, since a
  stream could. It asks that of every map again. A region's map still does not account for all of its water.
- A region's map changes only where a stream was held: what it carries, and whether it is a river. The generator's
  version is not raised, since no world has been published.

## Verification

- `./build.sh -a` passes.
- With either taken out, a test fails: the limit on a cell off a course, and the limit on what a lake spills.
