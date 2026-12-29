# Phase 1: foundations

Status: in progress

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
- [ ] `model/sphere`: the icosphere at a given level, with vertex IDs, neighbor lists, triangles and cell areas.
- [ ] `model/sphere`: patch refinement. A set of parent cells plus a halo ring is subdivided further, and each new
      vertex records the parent edge it came from.
- [ ] `model/spec`: `Spec`, world parameters with defaults and resolution from the seed, node overrides by path,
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
- Noise gradients come from a hash of the lattice point rather than a permutation table, so the pattern never repeats
  however high the frequency, and each octave has its own lattice.
