# Backlog

Ideas that are not scheduled in any phase. Move an item into a phase file when work on it is agreed.

- The lines of a picture are worked out on one goroutine before the canvas is given them. With the canvas filling
  them in bands, that is the largest part of what the overlays of a world of the usual size cost: of the 109 ms of a
  picture 1100 pixels square with thirteen neighbors, the raster takes 41 ms, the canvas 21 ms and working out the
  coastline, the rivers and the roads about 45 ms, most of it for the rivers. The maps of a scene could each be gone
  through on a goroutine of its own.
- City street maps: a generated street-level map for a settlement that matches the terrain around it.
- Political states, cultures and religions, as layers over regions.
- Daily weather: conditions for a given place and date, drawn from the seasonal climate normals.
- Ocean currents feeding temperature and rainfall.
- Painted or imported heightmap overrides.
- SVG and PDF export.
- Sea routes.
- Resources.
- App packaging.
