# Phase 1: foundations

Status: done

Goal: the UI-free building blocks every generation stage depends on.

See [design.md](design.md): "Determinism", "Spec and overrides", "Sphere mesh and refinement" and "Tests".

## Tasks

Each task is one commit and includes the tests named for its package in the design.

- [x] `cmd/enumgen`: a table and template that write `*_gen.go` files, run by `./build.sh -G`. First enum: level
      (world, continent, region, settlement).
- [x] `model/jio`: `Header`, `NewHeader`, `CheckHeader`, `LoadFromFile`, `SaveToFile`, following `../gcs/model/jio`.
- [x] `model/seed`: a seed from any text, `Derive(parts...)`, an own PRNG, and the distributions the stages need
      (float, bounded integer, normal, shuffle). It satisfies `xrand.Randomizer`.
- [x] `model/noise`: seeded 3D simplex noise, fBm, ridged noise and domain warp, with kernels written so FMA fusion
      cannot change results.
- [x] `model/sphere`: `Vec3`, lat/long conversion and great-circle distance.
- [x] `model/sphere`: the icosphere at a given level, with vertex IDs, neighbor lists, triangles and cell areas.
- [x] `model/sphere`: patch refinement. A set of parent cells plus a halo ring is subdivided further, and each new
      vertex records the parent edge it came from.
- [x] `model/spec`: `Spec`, world parameters with defaults and resolution from the seed, node overrides by path,
      validation, and load and save through `model/jio`.

## Done when

- `./build.sh -a` passes.
- A refined patch yields the same vertex IDs and positions as subdividing the whole sphere.
- A spec file round-trips, and a file with a newer `version` or the wrong `file_type` is refused.

## Notes and deviations

- Generated enums each get a package of their own under `model/enums`, as GCS does, so the first is
  `model/enums/level`. Unlike GCS's, `UnmarshalText` refuses a key it does not know, so that a typo in a hand-edited
  spec is reported rather than read as the default.
- `model/jio` has one loader: `LoadFromFile` always checks the header before decoding, and a missing `file_type` or
  `version` is refused, since Genesis has no older headerless files to stay compatible with.
- `seed.Derive` takes names only, and `seed.DeriveN` takes a number, instead of one `Derive(parts...)` over mixed
  types. Both are type-checked and neither allocates, which matters for per-vertex streams. A node's seed is
  `parent.Derive(id).DeriveN(reroll)`. The generator is SplitMix64.
- Go fuses a multiply into an add wherever the source allows it, including across statements and after rewriting `2*x`
  as `x+x`, so writing kernels to avoid it by eye was not reliable. `model/fmatest` compiles a package for arm64 and
  fails its test if a fused instruction was emitted. `noise`, `seed` and `sphere` all pass it, so noise values, random
  draws and vertex positions are bit-identical on every architecture; only the normal distribution (`math.Log`) and
  the trigonometry behind latitude, longitude, angles and areas are not.
- Noise gradients come from a hash of the lattice point rather than a permutation table, so the pattern never repeats
  however high the frequency, and each octave has its own lattice.
- The icosahedron is oriented with a vertex at each pole, which puts two of the twelve pentagons under the ice caps. A
  finer sphere starts with the vertices of a coarser one, so a cell's index survives a change of level as well as its
  ID.
- A cell's neighbors are listed counter-clockwise from the one with the lowest ID, and its area is summed in that
  order, so both are identical in a patch and in the whole sphere, not just IDs and positions.
- `Mesh.Refine` does not yet say which parent cell each fine cell belongs to. Phase 4 needs that to tell a node's own
  cells from its halo; the nearest carried-over vertex can be handed down from the two ends of each new vertex's edge.
- The spec holds `name` and `reroll` overrides. Settlement overrides wait for phase 5, which defines the settlement type
  enum they need. A spec file with a member Genesis does not know is refused, as is a `reroll` on anything but a
  continent or a region: for the world, change the seed instead. A mesh level that is not given keeps its default
  distance from the level above it, and each level must be one to four levels finer than the one above. No continent's
  map may be finer than level 11 and no region's than level 14, which bounds the memory a map takes, and a level that
  is not given stops there: the finest world, of level 9, has its continents at 11 and its regions at 14. Where
  `ocean_fraction` is below 0.6, one continent can cover most of the planet, so the limit for continents is 10.
