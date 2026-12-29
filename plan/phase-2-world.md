# Phase 2: world generation and rendering

Status: in progress

Goal: a complete world-level map, written to PNG from the command line.

See [design.md](design.md): "Pipeline and atlas", "World stages", "Rendering", "Command line" and "Verification".

## Tasks

Each task is one commit. Rendering comes early in the order so that every later stage can be looked at as it lands.

- [x] `model/gen`: `Stage`, `StageCtx`, `Map` and its layers, `Version`, and `Atlas.Node` with an in-memory cache,
      progress reporting and cancellation.
- [ ] Tectonics stage: plates, crust type, Euler poles, boundary classes.
- [ ] `model/render`: the `Projection` interface, equirectangular and Lambert azimuthal equal-area.
- [ ] `model/render`: the software rasterizer and the style enum, starting with the plates style.
- [ ] The `-render` run mode, registered through `runmode.Factories`.
- [ ] Elevation stage: crust base level, boundary uplift and trenches, warped fBm, hotspots, sea level by percentile,
      light erosion. Add the elevation style with hillshade.
- [ ] Climate: temperature per season. Add the temperature style.
- [ ] Climate: prevailing winds per season.
- [ ] Climate: precipitation per season, with orographic rain and rain shadow. Add the precipitation style.
- [ ] Hydrology stage: depression filling, flow, accumulation, rivers, lakes.
- [ ] `model/render`: overlays for rivers, coastline and graticule.
- [ ] Biomes stage: the biome enum and lookup table, elevation zones, ice and wetland rules. Add the biome style.
- [ ] Partition stage: landmasses and continents with stable IDs.
- [ ] `model/naming` and the names stage: one phonology per continent.
- [ ] Determinism tests, a golden hash per stage, and the invariants listed under "Tests" in the design.
- [ ] Visual review: render every style for several seeds, tune the stages, and record what was changed below.

## Done when

- Verification steps 1, 2, 3 and 5 in the design pass.
- The rendered maps show plausible continents, mountain belts along plate boundaries, deserts in rain shadows and the
  subtropics, and rivers reaching the sea.

## Notes and deviations

None yet.
