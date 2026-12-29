# Phase 5: regions and settlements

Status: not started

Goal: opening a region generates its own finer map with settlements and the roads between them.

See [design.md](design.md): "Continent and region stages" and "Spec and overrides".

This is an outline. Detail the tasks when the phase starts.

## Tasks

- [ ] Refine the region's patch from the continent mesh, then recompute climate, hydrology and biomes.
- [ ] Score cells for habitability: fertility, fresh water, harbors, river crossings, slope.
- [ ] Derive the region's population from its carrying capacity.
- [ ] Place settlements by tier with minimum spacing and a rank-size population curve, honoring the continent's cities.
- [ ] Apply settlement overrides: add, remove and rename.
- [ ] Give each settlement a name, type, population and site traits.
- [ ] Route roads between settlements by least-cost path.
- [ ] Render roads, markers and labels.
- [ ] Show settlements in the navigator and the inspector, with their overrides editable.
- [ ] Tests: pinned settlements appear where specified, and re-rolling one region leaves its siblings unchanged.

## Done when

To be set when the phase is detailed.

## Notes and deviations

None yet.
