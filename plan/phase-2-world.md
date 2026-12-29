# Phase 2: world generation and rendering

Status: in progress

Goal: a complete world-level map, written to PNG from the command line.

See [design.md](design.md): "Pipeline and atlas", "World stages", "Rendering", "Command line" and "Verification".

## Tasks

Each task is one commit. Rendering comes early in the order so that every later stage can be looked at as it lands.

- [x] `model/gen`: `Stage`, `StageCtx`, `Map` and its layers, `Version`, and `Atlas.Node` with an in-memory cache,
      progress reporting and cancellation.
- [x] Tectonics stage: plates, crust type, Euler poles, boundary classes.
- [x] `model/render`: the `Projection` interface, equirectangular and Lambert azimuthal equal-area.
- [x] `model/render`: the software rasterizer and the style enum, starting with the plates style.
- [x] The `-render` run mode, registered through `runmode.Factories`.
- [x] Elevation stage: crust base level, boundary uplift and trenches, warped fBm, hotspots, sea level by percentile,
      light erosion. Add the elevation style with hillshade.
- [x] Climate: temperature per season. Add the temperature style.
- [x] Climate: prevailing winds per season.
- [x] Climate: precipitation per season, with orographic rain and rain shadow. Add the precipitation style.
- [x] Hydrology stage: depression filling, flow, accumulation, rivers, lakes.
- [x] `model/render`: overlays for rivers, coastline and graticule.
- [x] Biomes stage: the biome enum and lookup table, elevation zones, ice and wetland rules. Add the biome style.
- [x] Partition stage: landmasses and continents with stable IDs.
- [x] `model/naming` and the names stage: one phonology per continent.
- [x] Determinism tests, a golden hash per stage, and the invariants listed under "Tests" in the design.
- [ ] Visual review: render every style for several seeds, tune the stages, and record what was changed below.

## Done when

- Verification steps 1, 2, 3 and 5 in the design pass.
- The rendered maps show plausible continents, mountain belts along plate boundaries, deserts in rain shadows and the
  subtropics, and rivers reaching the sea.

## Notes and deviations

- The rasterizer works from the image back to the map rather than filling projected mesh triangles. For each pixel it
  inverts the projection and finds the triangle that holds that point with `Mesh.Locate`, which walks from the
  previous pixel's cell. That needs no special cases for triangles that cross the date line or cover a pole, draws
  only the pixels a view shows however far it is zoomed in, and takes about 10 ms for a 2048-pixel world map.
- `-render` gained its `-node` option with the partition stage, since there were no continents to name before then.
  Until phase 4 a continent is drawn as the part of the world's map it covers, in the local projection.
- A landmass is a continent if it covers 5 million km², and the largest always is. The rest are islands, each of the
  continent that is the shortest way from it over the mesh.
- Precipitation is its own stage, and it retuned the winds stage: the pull of warm land on the wind is weaker than it
  first was, since at full strength it emptied the continental interiors of moisture.
- Hydrology changes the elevation layer. A hollow less than 150 m deep is leveled to its rim, as if filled with
  sediment, and a lake cell holds the height of the lake's surface, so that every land cell has a way down to the sea
  or to a lake along which the elevation never rises.
- A lake is the outcome of a water balance. A deep hollow that gathers more runoff than its surface would evaporate
  fills to its rim and spills. One that gathers less holds a smaller lake with no outlet, or stays a dry hollow if it
  gathers almost nothing.
- `-render` has an `-overlays` option, which the design did not list. It takes the overlays to draw as a list, and
  defaults to the rivers and the coastline.
- A river needs a drainage basin of 25,000 km² as well as a flow of 400 m³/s. Flow alone gave every cell of a
  rain-soaked mountainside a short, straight river of its own.
- The base layer draws the lakes, so that they show whether or not the coastline overlay is on.
- The names stage also names the world, the lakes and the rivers. A lake or river is named in the language of the
  continent it starts on, from that continent's seed and the ID of its first cell, and a name is only kept unique
  within one continent, so that re-rolling a continent cannot rename anything on another.
- `model/naming` rejects names that hold one of a short list of crude English words. About one name in 750 did.
- `StageCtx` carries the spec, which the names stage reads the name overrides and node seeds from.
- The invariants were written with the stages they belong to: the drainage checks with hydrology, one continent for
  every land cell with partition, and the effect of a reroll with names, which is all a continent's reroll changes
  until phase 4. The golden digests are recorded for arm64 only, and the test skips on an architecture that has none.
