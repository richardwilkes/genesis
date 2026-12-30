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
- A limit on the regions kept: each open region's tab holds a map of up to a gigabyte, and nothing stops any number
  of them from being open at once.
- Generation that an edit does not interrupt: an edit abandons the stages that are running, even those of a map that
  it does not bear on, and undoing an edit generates again what the edit changed, since only the latest maps are
  kept.
