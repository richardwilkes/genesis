# Backlog

Ideas that are not scheduled in any phase. Move an item into a phase file when work on it is agreed.

- A river as wide on either side of a border: the maps of neighbors have a river in the same cells, but each
  gathers the water that it carries for itself, and takes what comes from beyond its edge as the continent's map has
  it, so a river can be drawn a little wider on one side of a border than on the other.
- Highways across a region that has no map: a highway is drawn from each region's map as far as where the next
  map's stretch starts. Where a region between two that are shown has no map loaded, their stretches of a highway
  that crosses it need not meet.
- Neighbors with islands: a neighbor is asked for when the view shows any of the cap that its center and radius
  describe. A region with islands reaches beyond that cap, so its map may not be asked for while only an island of
  it is in view.
- The contextual menu on a neighbor's land: it offers only a city there, not a town or a village as it does on the
  tab's own region, though it offers to remove a town or a village that is shown there.
- The speed of drawing with neighbors on a world of the usual size: a pixel takes two searches where a map alone
  needs one, and the cost has been measured only at the least mesh level, where a picture 1100 pixels square took
  38 ms alone and 150 ms with thirty neighbors.
- City street maps: a generated street-level map for a settlement that matches the terrain around it.
- Political states, cultures and religions, as layers over regions.
- Daily weather: conditions for a given place and date, drawn from the seasonal climate normals.
- Ocean currents feeding temperature and rainfall.
- Painted or imported heightmap overrides.
- SVG and PDF export.
- Sea routes.
- Resources.
- App packaging.
