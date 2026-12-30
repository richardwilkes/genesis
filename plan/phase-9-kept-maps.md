# Phase 9: maps that an edit leaves as they were

Status: done

Goal: a change to the spec generates again only what it bears on. Naming a village runs the names stage of its
region's map and nothing else, and the maps of the world and of the continent stay the ones they were.

Taken from the [backlog](backlog.md) on 2026-12-30. See the notes of [phase 3](phase-3-app.md) and
[phase 4](phase-4-continents.md), which left every edit generating the world again, and with it each continent and
region that was open.

## Approach

- An atlas is revised for a changed spec rather than replaced. `Atlas.Revise` returns the atlas for the spec as it is
  now, which starts from what the other one generated.
- The stages of a pipeline are in three tiers. The terrain tier makes the land, its climate, its water and its
  biomes, and divides it into continents or regions. The places tier puts the cities and highways on a continent and
  the settlements and roads in a region. The names tier is the names stage. The atlas keeps a node's map as it stood
  after each tier, and runs a tier's stages again along with those of the tiers after it, never those before it.
- Two rules make that sound. The stages of a tier run on a copy of the map that the tier before left, which shares
  its layers and has lists of its own of its lakes, rivers, regions, cities and other features, so a later tier never
  changes what an earlier one made. And a stage sees the parent's map as it stood after the parent's stages of the
  same tier, so the terrain of a region cannot depend on a name or a city of its continent's map.
- A stage no longer has the spec. It asks the stage context what the spec says: the name it gives a node, whether it
  removes a settlement, the settlements it adds to a region and the seed of a node. Each answer is noted with the
  tier. The first tier of every map also notes the world parameters and the node's own seed.
- A tier of a node's map stands for the revised spec if the tier before it stands, if the parent's map of that tier
  is the very one it was made from, and if the spec gives every answer that was noted for it. Nothing has to say by
  hand which edit bears on which map: what a stage did not ask about cannot change what it made.
- Names are all given in the names tier. A map's own name, the names of the cities on a region's map and the name of
  a settlement that the spec adds were set by earlier stages, which would have had a new name run them again.
- `Atlas.Ready` returns a node's map if nothing of it is left to generate, without generating anything. The world's
  document takes such a map as it is, so a tab whose map an edit leaves alone shows no progress and draws nothing
  again.
- A generation that is canceled, or that an edit interrupts, keeps the tiers it had finished.

## Tasks

- [x] `model/gen`: the tiers of the stages, the questions a stage asks of the spec, and every name given by the
      names stage.
- [x] `model/gen`: the atlas keeps a node's map after each tier, `Atlas.Revise` and `Atlas.Ready`, and a canceled
      generation keeps the tiers it finished.
- [x] `ux`: the world's document revises its atlas on each change to the spec and takes the maps that are ready.
- [x] Tests: for each kind of edit, a revised atlas runs the stages expected and no others, has the maps that a new
      atlas generates for the spec, and leaves the maps it was revised from as they were. An atlas revised from one
      that is still generating starts from what that one had. In the app, naming a village leaves the maps of the
      world and of the continent the ones they were.

## Notes and deviations

- Timed on the seed "demo" with the world, the continent `c1` and the regions `c1/r3` and `c1/r8` generated, which
  takes 6.3 s from nothing:

  | Edit                            | Time   | Stages run again                                             |
  |---------------------------------|--------|--------------------------------------------------------------|
  | Naming a village of `c1/r3`     | 32 ms  | The names of `c1/r3`                                         |
  | Naming a city, a region or `c1` | 60 ms  | The names of each map from the one with that name on it down |
  | Removing or adding a village    | 0.95 s | The places and names of `c1/r3`                              |
  | Removing or adding a city       | 2.6 s  | The places and names of `c1` and of both regions             |
  | Generating `c1/r3` afresh       | 1.8 s  | All of `c1/r3`                                               |
  | Generating `c1` afresh          | 5.7 s  | The world's names, and all of `c1` and of both regions       |
  | Generating `c2` afresh          | 61 ms  | The names of all four maps                                   |

- Generating a continent afresh runs the world's names stage, since the continent's language comes from its seed and
  the world's map names the continent and its lakes and rivers. The world's map is then a new one, so the names
  stage of every map below it runs too.
- A city that is added or removed runs the places tier of every open region of its continent, not only of its own:
  the continent's map of that tier is a new one, and nothing says which of its cities and highways a region's
  settlements and roads were made from.
- A change to a world parameter still generates everything. That includes the mesh level of the regions, which
  neither the world's map nor a continent's depends on: every map records the parameters it was made with, and they
  are compared whole.
- Only the latest maps are kept, so undoing an edit generates again what the edit changed.
- An edit still abandons the stages that are running, even those of a map that it does not bear on, since each
  generation belongs to the atlas of the spec it was started for. The tiers that had finished are kept.
- A settlement that the spec adds is given to the stages that place it without its name, so naming one runs the
  names tier alone.
- The copies cost little: a tier's map is the struct and the lists of its features, and the layers, which are what
  take the memory, are shared. The map that a tab shows until the new one is ready shares its layers with that one.
- A tab still shows the progress row for as long as a names stage takes, which is a blink.
- The test of the refine stage checked that the map had the name its parent's map gives it. The tests of the names
  stages check that now.
- The golden digests of the world's stages are as they were, and so is every map: only when its parts are made has
  changed.

## Verification

- Step 1: `./build.sh -a` passes.
- The timings above come from a test that revised the atlas of "demo" for each edit, which was not kept.
- The app was not run by hand. Its tests cover the document: naming a village, a region and a continent, generating
  a region afresh, changing a world parameter, and adding, changing and removing settlements.
