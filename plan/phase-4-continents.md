# Phase 4: continents

Status: not started

Goal: opening a continent generates its own finer map, split into regions, with its major cities placed.

See [design.md](design.md): "Sphere mesh and refinement" and "Continent and region stages".

This is an outline. Detail the tasks when the phase starts, using the feedback from phase 3.

## Tasks

- [ ] Refine the continent's patch from the world mesh: interpolated parent values plus band-limited detail noise.
- [ ] Downscale climate onto the fine elevation.
- [ ] Recompute hydrology with the world's rivers pinned in place.
- [ ] Recompute biomes at the fine resolution.
- [ ] Split the continent into regions bounded by ridges, large rivers and coasts, with stable IDs and names.
- [ ] Place major cities.
- [ ] Render a continent from its own map, falling back to the world map outside the patch.
- [ ] Show regions and cities in the navigator, the map dockable and the inspector.
- [ ] Tests: parent values are preserved at shared vertices, and re-rolling one continent leaves the others unchanged.

## Done when

To be set when the phase is detailed.

## Notes and deviations

None yet.
