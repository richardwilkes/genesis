# Phase 2: world generation and rendering

Status: done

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
- [x] Visual review: render every style for several seeds, tune the stages, and record what was changed below.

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
  or to a lake along which the elevation never rises. A cell whose height it changes is cooled or warmed to suit, and
  a lake's water balance, and whether it thaws, are judged at the height of its surface.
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

### Visual review

Every style was rendered for the seeds "demo", "gamma" and "alpha" at each step, and the stages were tuned as they
landed rather than in one pass at the end. What the review changed:

- Tectonics: plates grow at closer rates and against rougher resistance, so that no plate engulfs its neighbors, and a
  boundary's class comes from the motion across a wider stretch of it, so that it no longer flickers from cell to cell.
- Elevation: peaks above 4,000 m are squeezed toward 5,000 m, which brought the highest from 10–14 km to 6–7 km.
- Temperature: the difference between equator and pole was raised and its curve steepened, since the middle and high
  latitudes were too cold.
- Precipitation: the rates at which air takes up and drops moisture were halved, so that it carries twice as far
  inland, the storm track was widened toward the poles, and the air's capacity for moisture was made to grow more
  slowly with warmth. Together these wet the continental interiors and the high latitudes, which had been deserts.
- Hydrology: rivers need a drainage basin as well as a flow, as noted above.
- Biomes: the sea is shown as frozen where it averages below -9 °C rather than -5 °C, which moved the edge of the ice
  from about 65° of latitude to about 72°.

What the review left as it is, for Rich to judge:

- The sea's temperature and rain depend almost only on latitude, since there are no ocean currents. The edge of the
  sea ice is therefore nearly straight.
- Rivers cross leveled plains in straight runs, and radiate from the wettest peaks.
- A world has 4 to 9 continents, some of them small, because the plates break the land up more than Earth's do.
- Generating a world at mesh level 7 takes about half a second, against the two seconds the design allowed.
