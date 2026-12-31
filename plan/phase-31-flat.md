# Phase 31: a flat map that is true to shape wherever it is zoomed in

Status: not started

Goal: the flat map of the world's tab shows the whole world when it is zoomed out, as now, and what is at the middle
of the view in its true shape when it is zoomed in, at any latitude, with no jump on the way from the one to the
other.

Asked for by Rich on 2026-12-31. See the background in [phase 30](phase-30-parents.md), of which this is problem 2.

## Why

- The world's flat map is equirectangular, which draws land wider than it is by one over the cosine of its latitude:
  twice as wide at 60°. Zoomed in on a region there, the map would show it twice as wide as it is tall.
- The tab of a continent or a region avoids that with Lambert's azimuthal projection about the node. A continuous
  map has no node to be about.
- The globe needs nothing. Its orthographic projection serves at every zoom, and stays as it is.

## Approach

What Claude would build, subject to the choice below.

- A projection in `model/render` that lies between the equirectangular and Lambert's about a point, by a share from
  0 to 1. At 0 it is the equirectangular. At 1 it is Lambert's about the point at the middle of the view, with north
  straight up there.
- The share goes by the scale of the view. It is 0 until the view shows less than the whole turn of the world with
  room to spare, and rises to 1 over the stretch of zoom that follows. So the edge where the equirectangular map is
  cut and the one point that Lambert's cannot show are both out of the picture while the two are mixed. Where the
  stretch starts and ends is set from pictures.
- The plane keeps the equirectangular's own position for the middle of the view. A view is then the longitude and
  latitude at its middle and a scale, at every share, and nothing jumps as the share changes.
- The projection is about the middle of the view, so it changes as the view is dragged. A drag keeps what was
  grabbed under the mouse: the viewport finds the middle that does, as it finds the turn of a globe now. Zooming
  about the mouse does the same. Once the share is above 0 the view can be dragged anywhere, over a pole too.
- Only one of forward and inverse can be direct, and the other is found by steps from a first guess. The base layer
  inverts every pixel, ten million of them in a window of 1800 by 1400 points at two pixels to a point, where the
  overlays project some hundred thousand points. So the inverse is to be the direct one if it can be: take the two
  points of the sphere that the two projections have at a position on the plane, and go the share of the way from
  the one to the other along the great circle between them. The prototype is to show whether that puts each point
  of the sphere in one place over all that a view shows. If it does not, the two are mixed on the plane instead and
  the inverse is found by steps, each pixel starting from the answer of the one before.
- North is straight up at the middle and leans toward the edges once the share is above 0, so the flat map of the
  world gets the compass of [phase 13](phase-13-north.md) from then on.
- The graticule, the joining of a line across the cut of a map, `View.Shows` and the limits on panning are made to
  serve the new projection.
- While a new picture is being drawn, the last one is shown moved and scaled as if the projection had not changed.
  Near the middle of a view that is zoomed in the two differ by little.
- The tabs of continents and regions keep Lambert's about their node until [phase 34](phase-34-one-map.md) takes
  them away. `-render` is left alone.

## For Rich to decide

Asked through the question dialog when the phase starts, with pictures from a prototype: a region at 65° of latitude
and a continent, each drawn each way, and the handover at several zooms.

- How the flat map serves when zoomed in. Claude would take the first.
  1. The mix above.
  2. No mix. The flat map is equirectangular at every zoom, and the globe is what is zoomed in on. Nothing is built,
     and a region far from the equator stays stretched on the flat map.
  3. An equirectangular map whose east-west scale follows the latitude at the middle of the view. North stays
     straight up all over it and both directions are direct, but land away from that latitude is drawn too wide or
     too narrow: a continent of 6,000 km about 60° would be ten times too wide at its northern edge.

## Tasks

- [ ] A prototype and its pictures, and Rich's choice recorded here.
- [ ] `model/render`: the projection, forward and inverse, with its extent, its north and where it is cut.
- [ ] `ux`: the viewport drags, zooms, fits and reveals with a projection that follows the view, and the flat map
      of the world has a compass once north leans.
- [ ] Times of the base layer and the overlays at a share of 0, of a half and of 1, against the equirectangular and
      Lambert's, in the views of [phase 26](phase-26-abreast.md).
- [ ] `plan/design.md`: "Rendering" and "App".

## Done when

- `./build.sh -a` passes.
- Tests pin that forward and then inverse returns the point, at several shares and latitudes and over all that a
  view shows; that a picture at a share of 0 is the equirectangular's and at 1 is that of Lambert's about the
  middle; and that a drag leaves the point that was grabbed under the mouse.
- A picture at a share between 0 and 1 takes no more than half as long again as one of the equirectangular.
- Rich has dragged and zoomed the world's flat map from the whole world to a region near a pole.

## Notes and deviations

None yet.
