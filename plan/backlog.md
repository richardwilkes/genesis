# Backlog

Ideas that are not scheduled in any phase. Move an item into a phase file when work on it is agreed.

- City street maps: a generated street-level map for a settlement that matches the terrain around it.
- Political states, cultures and religions, as layers over regions.
- Daily weather: conditions for a given place and date, drawn from the seasonal climate normals.
- Ocean currents feeding temperature and rainfall.
- Painted or imported heightmap overrides.
- An on-disk cache of generated maps.
- SVG and PDF export.
- Sea routes.
- Resources.
- App packaging.
- Streams that meet sooner: the world's hydrology sends each cell's water to its lowest neighbor, so the streams of an
  even slope run side by side, and a continent's map inherits their courses. A fix changes every world, so it needs a
  new generator version. See the notes of [phase 4](phase-4-continents.md).
- Roads between regions: highways between a continent's cities, laid on the continent's map and held to their place
  on the regions' maps as the rivers are, so that the roads of neighboring regions meet.
- Maps that an edit leaves as they were: every change to the spec generates the world again, and with it each
  continent and region that is open, even when all that changed is the name of a village.
- A limit on the regions kept: each open region's tab holds a map of up to a gigabyte, and nothing stops any number
  of them from being open at once.
- Roads that wander: on a plain a road is a straight line between two places.
