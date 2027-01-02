# Backlog

Ideas that are not scheduled in any phase. Move an item into a phase file when work on it is agreed.

- City street maps: a generated street-level map for a settlement that matches the terrain around it.
- Political states, cultures and religions, as layers over regions.
- Daily weather: conditions for a given place and date, drawn from the seasonal climate normals, which
  `Atlas.Seasons` gives for a region.
- Ocean currents feeding temperature and rainfall.
- Painted or imported heightmap overrides.
- SVG and PDF export.
- Sea routes.
- Resources.
- A release made by a workflow on GitHub, as GCS has: each platform built and packaged on a runner of its own from a
  tag, with the signing certificate and the notary's key held as secrets.
- The layers of a map in 32 bits and not 64: 48 bytes a cell less of a continent's map, and of a region's 16 in
  memory and 48 on disk, for maps that differ a little. [Phase 46](phase-46-bytes.md) has what would differ. Rich
  kept 64 bits then.
- What only generation reads of a mesh, its IDs, its edges and its areas, let go by a region that is finished: 24
  of its 139.5 bytes a cell. Every tier reads them, so a region whose pins or names are changed would make its mesh
  again first, and a mesh would be whole only at times. [Phase 46](phase-46-bytes.md) has the figures.
- The chart of the flat map about a pole. Near the equirectangular, the chart of where points fall has nothing for
  what lies about a pole, which is up to 45% of a view whose middle is past 40° north or south, and the lines there
  are found by steps, as all were before [phase 47](phase-47-mixed.md). A chart over another plane than Lambert's
  there, or finer cells about the pole, would have them.
