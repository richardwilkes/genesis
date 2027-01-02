# Genesis design

The architecture behind the phases listed in [README.md](README.md). Revise this file whenever the architecture changes.

## Layout

The layout mirrors GCS: `early`, `model/...`, `ux`, `runmode` and `cmd/...` at the top level.

```
main.go                 entry: early.Configure, run-mode dispatch, unison.Start (pattern: ../gcs/main.go)
early/                  app identity (pattern: ../gcs/early)
runmode/                Mode + Factories registry, and what the run modes share (pattern: ../gcs/runmode)
cmd/enumgen/            generates *_gen.go enums from a table (pattern: ../gcs/cmd/enumgen)
cmd/genpkg/             draws the icons and writes packaging.yml (pattern: ../gcs/cmd/genpkg)
cmd/pack/               packages the application with unison's packager (pattern: ../gcs/cmd/pack)
model/enums/...         the generated enums, one package each
model/fmatest           test helper: fails if a package's floating point depends on fused multiply-add
model/jio               JSON load/save, file header and version check (pattern: ../gcs/model/jio)
model/seed              Seed, Derive, own PRNG and distributions
model/noise             seeded 3D simplex, fBm, ridged, domain warp
model/sphere            Vec3, lat/long, icosphere mesh, patches, adjacency, cell areas
model/spec              Spec file: seed + overrides, defaults, validation
model/gen               stage pipeline + stages (one file per stage), Map data, Atlas (node tree + cache), disk Cache
model/naming            seeded phonotactic name generator
model/render            projections, styles, software rasterizer, vector overlays; registers the -render run mode
model/timing            registers the -timing run mode, which times generation, the cache and drawing
model/settings          app preferences
model/memory            how much memory the machine has
ux/                     workspace, navigator, document dock, map dockable, inspector, menus, actions, file types
ux/uxtest               headless workspace helpers for ux tests (pattern: ../gcs/ux/uxtest)
ux/images/              the icons that the application gives its windows and the desktop, written by cmd/genpkg
pkgicons/               the app icon and the document icon that the packaging uses, written by cmd/genpkg
packaging.yml           what the packager goes by, written by cmd/genpkg
plan/                   this plan
AGENTS.md               formatting, comment, source and build conventions (pattern: ../gcs/AGENTS.md)
```

Only `model/render` and `model/settings` import unison; `seed`, `noise`, `sphere`, `spec`, `gen`, `naming` and
`timing` do not.
`cmd/genpkg` and `cmd/pack` use unison's packager and nothing else of it.
Enums with stored keys and display names (level, biome, style, boundary kind, settlement type, system of units) are
generated.

## Conventions

Repository conventions follow GCS:

- Every `.go` file carries the MPL 2.0 header, enforced by the `goheader` linter.
- `build.sh` and `.golangci.yml` are adapted from `../gcs`, and `AGENTS.md` carries the same rules.
- User-visible strings go through `i18n.Text`.
- The module is cgo-free and builds with `GOEXPERIMENT=simd`.
- Dependencies: `github.com/richardwilkes/toolbox/v3 v3.0.0` and `github.com/richardwilkes/unison v0.128.0`. `go.mod`
  also names v0.4.1 of `github.com/richardwilkes/canvas`, the library that unison draws with, which is newer than the
  one that unison asks for.
- Packaging follows GCS. `cmd/genpkg` writes `packaging.yml` from the application's identity and the types of file
  that `ux` opens, and draws the icons: a world that the application generates, as a globe on a black field with
  rounded sides, and the same globe on a page for a `.genesis` file. `cmd/pack` hands `packaging.yml` to unison's
  packager, which makes `Genesis.app` on macOS and the icon and version resources of the executable on Windows, and
  for a distribution a signed and notarized disk image on macOS, a zip on Windows and a tarball on Linux.
- The bundle tells macOS which files are the application's. On Linux and on Windows, where it is given out as a bare
  executable, the application tells the desktop itself each time it starts, for the user who runs it and only where
  something has changed: `ux.UpdateDesktop` writes a desktop entry, the MIME type of a `.genesis` file and the icons
  of both below the user's data directory on Linux, and the class of a `.genesis` file with its icon and the command
  that opens it into the user's registry on Windows. All of it but the two calls into Windows is plain Go that runs
  and is tested on any platform.

## Determinism

- A seed is any text, hashed to 64 bits. Every consumer gets its own stream: `Derive(names...)` for a stage name or
  node ID and `DeriveN(n)` for a vertex ID or reroll count. No stage shares a stream, so adding or reordering stages
  does not disturb others.
- `model/seed` has its own PRNG and distributions rather than the `math/rand/v2` helpers, so a Go upgrade cannot shift
  output. It also satisfies `xrand.Randomizer` from toolbox.
- Nothing depends on map iteration order or goroutine scheduling: parallel work is split by index and is pure. The
  indexes are split into ranges, several to a core, and a goroutine takes the next that is left once it is done with
  one, so that a core which is slower than the rest holds up no more than a range. Which goroutine has a range
  differs from run to run, and what it makes of the range does not.
- `gen.Version` is bumped whenever an algorithm change alters output. It is stored in the spec file, and the app warns
  on a mismatch.
- Guarantee: same spec + same `gen.Version` + same CPU architecture ⇒ identical output. Cross-architecture identity is
  best effort, because FMA fusion and the assembly `math.Exp` differ by an ulp between arm64 and amd64.
- `seed`, `noise` and `sphere` go further and are bit-identical on every architecture, apart from normal draws and
  trigonometry. Each has a test, built on `model/fmatest`, that fails if the compiler fused a multiply into an add.

## Spec and overrides

The document is a small JSON file (`*.genesis`): seed + overrides. Generated data is a cache, never the source of truth.
It is read and written the GCS way: a `file_type` and `version` header checked on load, snake_case keys, and
tab-indented deterministic output through `xos.WriteSafeFile`.

```json
{"file_type": "world", "version": 1, "gen_version": 1, "seed": "my-campaign",
 "world": {"ocean_fraction": 0.6, "plates": 14},
 "nodes": {"c2": {"name": "Ardenmark", "reroll": 1},
           "c2/r5": {"settlements": [{"id": "p1", "name": "Highgate", "lat": 41.2, "lon": -3.5, "type": "city"}]}}}
```

- Every field is optional. Unset values resolve to a default, and some defaults are themselves drawn from the seed.
- Nodes are addressed by path: `""` world, `c2` continent, `c2/r5` region, `c2/r5/s17` settlement, and `c2/r5/p1` for
  a settlement that the spec adds.
- Node seed = `parentSeed.Derive(childID).DeriveN(reroll)`, so overriding or re-rolling one node never changes the
  seeds of its siblings. It does change the land of those that lie beside it, where the two meet: see the mesh below.
- Loading validates: a member Genesis does not know, an enum key it does not know or a value out of range is refused.
- Rule throughout: parents constrain children; children never alter parents.

Initial world parameters:

| Parameter              | Default       | Meaning                          |
|------------------------|---------------|----------------------------------|
| `radius_km`            | 6371          | Planet radius                    |
| `ocean_fraction`       | 0.70          | Share of surface below sea level |
| `plates`               | seeded, 10–18 | Tectonic plate count             |
| `axial_tilt_deg`       | 23.5          | Drives seasons and climate belts |
| `retrograde`           | false         | Reverses prevailing winds        |
| `temp_offset_c`        | 0             | Warmer or colder planet          |
| `moisture`             | 1.0           | Wetter or drier planet           |
| `mesh_level.world`     | 7             | 163,842 cells, about 60 km apart |
| `mesh_level.continent` | 10            | about 7.5 km apart               |
| `mesh_level.region`    | 13            | about 0.9 km apart               |

Per-node overrides: `name`, `reroll`, `removed` for a settlement, and for a region the `settlements` to add, each with
an `id` of `p` and a number, a `lat` and `lon`, and optionally a `name`, a `type` (`village`, `town` or `city`) and a
`population`.

- A settlement is numbered before the spec has its say, and the places around it are chosen as if nothing had been
  added or removed, so an override never changes what another override applies to.
- A city that is added or removed is added to or removed from its continent's map. The continent's map keeps the
  cities that were removed to one side, for its regions' maps to be generated around.
- A settlement that is added stands on the land of its region nearest to where it is put, and a generated town or
  village that would stand too near it is left out.

## Sphere mesh and refinement

- Geometry is a subdivided icosahedron. A cell is a vertex and its surrounding hexagon; 12 cells are pentagons. Level L
  has 10·4^L + 2 cells. This was chosen over Voronoi/Delaunay because levels nest exactly, cells have near-equal area,
  and there is no floating-point triangulation to go wrong.
- A vertex ID is a 64-bit hash of its two parent vertex IDs, and the 12 base vertices are 0–11. An ID and its position
  are therefore the same no matter which patch produced them, and so are a whole cell's neighbor order and area.
- The icosahedron has a vertex at each pole. A cell's area is a third of each triangle around its vertex.
- A child node's map is a patch: the parent cells it covers plus a halo of three rings of the cells around them,
  subdivided three more levels. Parent vertices keep their parent values exactly. A layer is brought down to the new
  vertices by blending the planes that best fit it around the parent vertices near each one, which leaves no crease
  along the parent's edges. Only the parent's cells with a say in the patch are looked at, which are those carried over
  and the ones beside them, and a layer that is worked out from the parent's, such as its temperatures as they would be
  at sea level, is worked out at those cells and the ones beside them alone. Elevation then gets detail noise, evaluated
  at each vertex's 3D position, less what the parent's mesh could already show of it. On level ground it is 60 m high
  under a parent mesh of level 7 and six tenths as high for each level finer than that, since land is less rough the
  closer it is looked at.
- The detail around each parent cell comes from the seed of the sibling whose cell it is: the node's own, or a
  neighbor's. A cell that is no sibling's, which is sea, takes after a sibling beside it, or after the parent's seed if
  there is none. Between parent cells of different siblings the detail of the one gives way to that of the other, at
  the roughness that one alone would have. A vertex therefore has the same height in the map of every sibling that
  has it, so the maps of neighbors agree where they meet, and a node's land depends on the seeds of the siblings
  within six parent cells of it. Only in the outermost ring of its halo does a map differ, where the detail fades out
  so that a patch meets its parent's map at its edge.
- Every vertex of a patch knows its lineage: the parent triangle that holds it and its weights there, which follow
  from the subdivision alone. A vertex has them from the two that it lies between, so the vertices of a level are
  shared among the cores once the levels before are done, and what asks for the lineage of a few vertices has each
  by itself, from the vertices that it lies between and those that they do.
- A patch is divided a level at a time, and the vertices that each level adds come after those of the levels before.
  The patch that the same cells and halo give when divided fewer times is therefore the start of this one, vertex for
  vertex, which is what makes a coarse map of a region the start of each layer of the region's own.
- A mesh is divided by how its triangles meet: for each side of each triangle, the side that is the same edge in the
  triangle beyond it. That is worked out once for the triangles a mesh starts with, and for the four that a triangle
  becomes it follows from the triangle's own. The vertex in the middle of an edge is added by the earlier of the
  edge's two triangles, so the vertices come in the order that the triangles first come to their edges, and nothing
  is looked up by a pair of vertices.
- The cells are derived from the triangles as they were before the last level: the cell of a vertex that the last
  level added has the three triangles on either side of its edge, and each of the others is walked around from one
  side to the next. A whole cell's neighbors start from the one with the lowest ID, and its area is a third of each
  triangle around it, summed in that order. A cell on the rim has its triangles in one or more fans, taken in the
  order of the triangles that they start in.
- The triangles of a patch are picked out of the parent's, and the vertices, the triangles, the areas and the cells
  of each level worked out, with the work shared among the cores. A mesh is the same to the last bit however it is
  shared, and a test in `sphere` pins the digest of several.

## Pipeline and atlas

- A level is an ordered list of `Stage{Name, Run(*StageCtx) error}`. `StageCtx` supplies the node's resolved
  parameters, the parent map, a per-stage random stream, progress reporting and a `context.Context` for cancellation.
  A stage does not have the spec. It asks the context what the spec says of a node: the name it gives it, whether it
  removes it, the settlements it adds to it and its seed. Each answer is noted.
- The stages of a tier share what they work out of the map's mesh and not of its layers: the lineage of its
  vertices, and the parent's cells with a say in it along with what brings a layer down from them. The stage that
  refines the mesh works both out, and the climate and the water use them again. It is let go when the tier is
  done, and before that by a stage that has no more use for it and work ahead that takes memory of its own: the
  water before its flood, and the roads and the highways before their searches. A stage that wants the lineage
  after that works it out again, as the regions of a continent do, and the highways that a region holds.
- `Map` = mesh patch + per-cell layers (elevation, plate, temperature, precipitation, flow, biome) + features (rivers,
  lakes, child footprints, settlements, roads) + the parent's map. The map of a region goes without its temperature and
  its precipitation of each season once the stages that make its land have run, since no stage after those reads them
  and nothing draws them: 64 of the 203 bytes that it would take for a cell.
- `Atlas.Node(ctx, path)` generates missing ancestors, then the node, and caches results in memory.
  `Atlas.Forget(path)` lets go of a node's map and of those below it.
- Each stage is of one of three tiers: terrain, which is the land, its climate, its water, its biomes and the
  continents or regions it divides into, then places, which is the cities and highways or the settlements and roads,
  then names. The atlas keeps a node's map as it stood after each tier. The stages of a tier run on a copy of the map
  that the tier before left, which shares its layers and has lists of its own of its features, and they see the
  parent's map as it stood after the parent's stages of the same tier. So a later tier never changes what an earlier
  one made, and an earlier one cannot depend on what a later one makes of the parent. All names are given in the
  names tier.
- `Atlas.Revise(spec)` returns an atlas for a changed spec, which starts from what the other one generated. A tier
  of a node's map stands if the tier before it does, if the parent's map of that tier is the very one it was made
  from, and if the spec gives every answer that was noted for the tier's stages, to which the first tier adds the
  world parameters and the node's seed. Only the tiers that do not stand are run again, so naming a village runs the
  names stage of its region's map and nothing else. `Atlas.Ready(path)` returns a map that has nothing left to
  generate, without generating anything. A generation that is canceled keeps the tiers it finished.
- A tier of a node's map is made on a goroutine of its own, which every atlas revised from the one that started it
  shares. It goes on for as long as a call to `Atlas.Node` is waiting for it, or an atlas has just been revised and
  has yet to be asked for the node, and is stopped when neither is so. A revised atlas keeps a tier going that is
  being made if the spec still gives the answers its stages have had so far and the change bears on neither the tiers
  before it nor its parent's map of the tier, and takes it once it is done if that still holds. So a change to the
  spec does not interrupt what it does not bear on.
- An atlas keeps what the atlas it was revised from had of each node as well as what it has itself, until the node is
  forgotten or it is revised in turn. Going back to the spec as it was before the last change, as undoing or redoing
  it does, therefore generates nothing. What the specs before that one had is let go.
- `Atlas.Size(path)` returns how much memory the atlas holds for a node, with what its maps share counted once.
- `Atlas.SetCache(cache)` has an atlas keep what it generates in a `Cache`, a directory of files, and look there before
  it generates. Each tier of a node's map has a key, which stands for the node, the tier before it, the parent's tier,
  its stages and what it is told to begin with, and an identity, which stands for the key and all that its stages were
  told. The file of a tier is named for its identity, in a folder named for its key and for a hash of the program's
  file, so only the build that wrote a map reads it. A file is taken if the spec gives the answers it records. It holds
  a layer as the bytes that hold it in memory, and only says so where a tier shares a layer with the one before. Of a
  mesh it holds nothing: the mesh of a map is made again from the parent's map while the layers are read, which takes no
  longer than reading it would, though four times the work, and it was half of a file. A file ends with a checksum: the
  CRC of the CRCs of its megabytes, which the cores work out between them while the file is read or written further,
  where a CRC of all its bytes is one core's work and was most of what a file took to read. A file's name goes on to
  mark the program that wrote it and to say whether it is spare, which the map of a region is: it takes much room for
  what it saves. Once the files take more than the cache's limit, those that another program wrote are deleted first,
  then the program's spare ones, then the rest, and of each kind those that were used the longest ago. So the maps of
  the world and of its continents, and what was cut from the maps of its regions, outlast the maps of the regions
  themselves. A region's map that is generated only to be cut from, for an overview or a coarse map, is not kept at all:
  the cache is given what was cut, and the map once `Atlas.Node` is asked for it.
- `Atlas.Overview(ctx, path)` gives the overview of a region: what the region's finished map has otherwise than its
  continent's map does of what a view from far out shows. That is where the continent's cities stand, the way that each
  of the continent's rivers and highways takes from one of the continent's cells to the next, less the points that the
  line through the rest passes within a sixteenth of the distance between those cells of, and what covers the few cells
  that the region's map has another biome for. At the continent's cells a region's map has the heights, the climate and
  the water of the continent's, so an overview holds no layers. It is cut from the region's map as the places tier
  leaves it, which is generated if need be and let go again unless it was asked for through `Atlas.Node`, and it holds
  no names. An atlas keeps every overview that it has cut, 25 MB for the 189 of "demo", and its cache has each as a
  file, kept under what the region's map was made from and named for what its stages were told. A revised atlas keeps
  the overviews that the change does not bear on, each without the map of its continent if that is another now, and
  `Atlas.ReadyOverview` gives the one that stands without generating anything.
- `Atlas.Seasons(ctx, path)` gives the temperature and the precipitation of each season of a node's map. Those of the
  world and of a continent are in the map. Those of a region are in a file of the cache beside its map's, kept under
  what the region's land was made from when the cache is given the map as it is generated, and are read from there, or
  failing that generated again by the stages that make the land, 0.24 s for a region of "demo" on average, and given to
  the cache then. Nothing asks for them yet: daily weather and street maps are to.
- `Atlas.Coarse(ctx, path, level)` gives a coarse map of a region: the region's finished map cut down to one of the
  mesh levels that `CoarseLevels` gives, which are the two below a region's own that are finer than its continent's. It
  is a `Map`, which `Map.Coarse` tells from the region's own, on the mesh that the region's cells and halo of the
  continent's give when divided that far. At each cell it has the height, the climate of the year, the biome and the
  lake that the region's map has there, and it has none of the region's rivers, places or roads. It is the one that the
  atlas has, or the one in the cache, or one cut from the region's map, which is generated and let go again as for an
  overview. Whenever a region's map is generated for an overview or for a coarse map, the overview and the coarse maps
  of both levels are cut from it and kept in the cache, so the pass that cuts the overviews of a world leaves every
  coarse map on disk. A file holds the layers and not the mesh, which is made again from the continent's: 29 bytes a
  cell, which for the 189 regions of "demo" is 0.4 GB at level 11 and 1.7 GB at level 12, each read in 13 ms and 44 ms
  on average. In memory a coarse map takes 133 bytes a cell, most of it the mesh. An atlas keeps the last coarse map
  that it was asked for of a region until `Atlas.DropCoarse` has it let go or the region's continent is forgotten. A
  revised atlas keeps those that the change does not bear on, `Atlas.ReadyCoarse` gives the one that stands without
  generating anything, and `Atlas.CoarseAtHand` says whether one is to be had without generating the region's map.

## World stages (phase 2)

1. Tectonics: seeded plate growth by noisy flood fill, oceanic or continental crust, an Euler pole and spin per plate,
   and boundaries classed convergent, divergent or transform from relative motion.
2. Elevation: crust base level + uplift and trenches by distance from each boundary type + warped fBm + hotspots. Sea
   level is set by percentile to hit `ocean_fraction`, followed by a light erosion pass.
3. Climate, computed for four seasons and then averaged, as three stages:
   - temperature from latitude, tilt, elevation lapse and distance to sea;
   - prevailing winds from the three-cell circulation model with seasonally shifting pressure belts;
   - precipitation by carrying moisture downwind over the mesh, with orographic rain and rain shadow.
4. Hydrology: depression filling, flow to a lower neighbor, accumulation weighted by rainfall, rivers above a flux
   threshold, lakes in closed basins. Shallow basins are leveled, and a deep one holds a lake as large as the runoff it
   gathers can keep against evaporation, which may leave it without an outlet. The lower neighbor is picked at random,
   likelier the steeper the way to it and the more water already runs there, so that the streams of an even slope
   gather rather than run side by side.
5. Biomes: table lookup on temperature and precipitation, with elevation zones and ice and wetland rules.
6. Partition: landmasses by connectivity. Large ones become continents with stable IDs, largest first, and islands
   attach to the nearest. A continent's center and radius describe its mainland. It also has a cap for each island, and
   an extent, which is a cap that holds all of its land: the mainland's if no island lies beyond that, and otherwise
   near the smallest that does.
7. Names: one generated phonology per continent, which names the continent and its lakes and rivers.

What each stage searches the whole of the world's mesh for is found in a fraction of the stage's time:

- How far a cell is from the edge of a plate, from the edge of the shelf, from the sea and from a mainland, and the
  growing of the plates, are searches that take the nearest cell first. Each takes its cells from a queue in bands,
  as the flood of a map's water does, and puts a cell in the queue only with a distance that is no greater than the
  least it is waiting with, since a greater one would be passed over when the queue came to it.
- Sea level, and how much of the crust is continental, go by the cells in the order of their values. They are
  sorted by the digits of those values, 16 bits at a time, which leaves cells of the same value in the order of
  their indexes, as the sums that follow need.
- The moisture of the four seasons is carried a step at a time for all of them together, since no season has
  anything to do with another, which gives the cores four times as much to share between one step and the next.

"Weather" in this design means climate: seasonal normals. A per-day weather generator built on those normals is in the
backlog.

## Continent and region stages (phases 4–5)

- Continent: refine the patch, downscale climate onto fine elevation, recompute hydrology with the world's rivers pinned
  in place, recompute biomes, split into regions bounded by ridges, large rivers and coasts, place major cities and
  join them by highways.
- Pinned water, here for a continent under the world: a world lake covers the fine cells nearest its world cells, at
  its level. The way the world's water runs from one world cell to the next is kept for its rivers, for what its lakes
  spill and for any flow of 150 m³/s or more, as a course of fine cells between the two. A course finds its own way
  within the two world triangles beside the edge that joins its ends, is cut down wherever the land along it would
  rise, and is the only way that water may reach its cells. The world's rivers therefore keep their cells, their
  heights there, where they meet, and about what they carry. Smaller flows are left to the fine relief, and each river
  and lake records the parent's that it is. The detail of the shores and the wandering of the courses follow the
  parent's seed, so the maps of siblings have the same shores and courses where they overlap. A hollow beside such a
  lake that the lake's water fills is part of the lake.
- A region's water is pinned to its continent's in the same way, but the course from every cell of the continent's
  land is kept, whatever it carries. Off a course, a cell's water then has no further to go than the next course, a
  lake or the sea, so the maps of regions that meet fill their hollows to the same heights and drain them the same
  way. Water also runs off the edge of a region's map only from the land beside it: from the cells nearest to the
  cell of the continent's that a cell at the edge is nearest to, or to one beside that. What lies further in drains
  to what the map shows, as it does in the map of a neighbor, which has no edge there.
- What a course carries on a region's map is taken from the continent's map, whatever the region's map gathers along it.
  A course starts with what the continent's map has leaving the cell that it starts from, and gains along its way a
  share of what the cell that it ends at adds to the water that reaches it, as large as its share of that water. A lake
  of the continent's spills what it spills there. A river is therefore as large in the maps of regions that meet as it
  is in the continent's. A stream that a region's map finds for itself carries no more than the course that its water
  runs into does where they meet, so no river carries less farther down, and a lake on such a stream spills no more than
  that. There is no such limit on a stream that reaches a lake or the sea first.
- A river counts from 60 m³/s and 3,000 km² drained on a continent's map, and from 5 m³/s and 200 km² on a region's.
  On a course that goes by what the parent's map has leaving the cell that the course starts from, so that the maps
  of siblings have a river in the same cells, and elsewhere by what the map itself gathers. A river runs on down
  whatever it joins.
- What a map works out for itself may still differ from its neighbor's where they overlap: a stream that is on no
  course and what it carries, a hollow whose way out leads through the outermost ring of one map's halo, and a hollow
  by the sea, which is sea in the map that finds it joined to the sea and land in one that does not.
- Where a course starts at the edge of a map, on land that the map does not show, the water that the parent's map has
  running there enters the map with it, less what the map itself gathers there, and is recorded as one of the map's
  inflows along with the area it has drained. What is too little there for a course enters where it meets one within the
  map, or, if it meets neither a course nor a lake that spills, at the first of the parent's cells it reaches that the
  map shows whole. A lake that spills is given what reaches it from beyond the edge, less what it loses to the air
  there, in the same way. A river that rises beyond a region therefore carries what it should within it. A river may
  also leave by the edge of the map, or end in a hollow that the parent's map has as dry.
- The courses are laid in order, the rivers first, and a course goes by those laid before it. But it is sought only
  among the cells between its two ends, and laying it changes only those, its ends and the lake that it leaves, so
  two courses with neither an end nor such a lake in common have nothing to do with each other. The courses are
  therefore taken in waves, each in the wave after the last course before it that it has one in common with. Those of
  a wave are sought at once, shared among the cores, and then laid in their order, which gives the map that seeking
  and laying each in turn would.
- The flood that fills the hollows takes the lowest cell it has reached, and is never given one lower than the last
  it took. Its queue sorts the cells by height into 65,536 bands, from the sea to the highest land of the map, and
  keeps only those of the lowest band that has any in order, by height and then by index. The order in which a flood
  takes its cells is the order in which the flows are summed, so a queue must give them up in that order exactly.
  The search for a road takes its cells from the same kind of queue, in bands of what the way so far costs, and
  so does the growing of a continent's regions, in bands of how far the going has been.
- Regions: each grows from one place over the land around it until it meets its neighbors, by distances that count high
  ground, climbs, lakes and the crossing of a large river as further than they are, so that the borders settle on ridges
  and rivers. The largest is `r1`. Islands too small for a region of their own join the nearest. A region has a cap for
  each island and an extent, as a continent does.
- Cities: the land feeds as many people as its warmth, its water and its slope allow, which gives each region its
  population. A site is worth the people within reach of it, times what a river, a lake shore, the coast and level
  ground add. The best site is taken first, and each city after it is the best of the sites far enough from those
  chosen. Populations follow a rank-size curve from the continent's total. A city is numbered within its region,
  largest first, so the largest city of `c2/r5` is `c2/r5/s1`.
- Highways: two of a continent's cities are joined if no third lies between them, by a highway that takes the cheapest
  way over the continent's cells as a region's road does over the region's, below. None crosses the sea.
- Names: regions, cities and the lakes and rivers that the world's map lacks are named in the continent's language. A
  lake or river of the world's keeps its name. Whatever the map shows of another continent goes unnamed. A region's
  towns and villages, and the lakes and rivers that its continent's map lacks, are named the same way, in the same
  language, with no generated name that the continent's map takes up. A lake or river that a region's map has on land
  that is not the region's goes unnamed, since the map of the region whose land it is has that land differently. Nothing
  that the spec names, adds or removes changes any name but its own. What is generated takes up a name that depends on
  the seed alone, even if the spec gives it another or removes it. One name in 16, by a hash of the name, is set aside
  for the places that the spec adds: one added without a name takes the first of those drawn from its own path, and
  nothing that is generated takes any. A name that the spec gives is used as given and is not kept from anything else.
  Two unnamed additions can therefore share a name, about one pair in 600 on a continent, and a given name can match
  another.
- Region: refine again and fit the climate, water and biomes as for a continent, then place the settlements. The
  continent's cities that are in the region come first, with the names, numbers and people they have there. The
  continent's map places a city only to the nearest of its cells, so each takes the best site about that cell or one
  beside it, which is on its river or shore. Towns and villages follow, sized by a rank-size curve from the region's
  population that starts below its smallest city and stops at about 1,000 people or 300 places. Each takes the best
  site left, worth what a city's site is worth but drawing on the people within some 25 km, and keeps other places
  8 to 30 km away, the further the larger it is. The people within reach are summed and evened out over the cells of
  the continent's map that the region's map carried over and the two rings of cells around those, which is as far as
  the evening out brings anything, and not over the whole of the continent's map. A place of 5,000 people is a town.
  Each records whether its site is on the coast, a lake or a river.
- Roads: two of a region's settlements are joined if no third lies between them, which is to say nearer than either
  to the point halfway. Each road takes the cheapest way over the land, by a search over the region's cells in which
  a slope, wetland or ice and the crossing of a river cost more than level ground, the sea and the lakes cannot be
  crossed, and a cell that already has a road costs a third of what it would. What a stretch costs also varies for no
  reason that the map shows, from one patch of country to the next and from cell to cell, so that a road across a
  plain wanders rather than running straight. A road may be no longer than 1.7 times the straight line between its
  ends plus 12 km: where the cheapest way is longer, the road takes a shorter way that costs more, and it is not built
  if there is none. The busiest links are laid first, so the lesser roads join them. What two places have to do with
  each other, the product of their populations over the road distance between them, is then sent the shortest way by
  road, and a road is a track, a road or a highway by how much it carries, against the region's other roads.
- Held highways: before its own roads, a region's map lays the stretches of the continent's highways that it shows.
  A stretch passes through the cells that the continent's map has it in at each end, on either side of the region's
  border and everywhere outside the region, so the maps of two regions agree on where a highway is wherever the one
  takes it up from the other, be that at their border or in a third region that both show a part of. It ends at the
  settlement that its city is on the region's map. Between those cells it finds its own way among the cells nearest to
  the highway's own on the continent's map or to the ones beside those. Where the finer land has water in the way,
  it may go further afield, and if no way over land is short enough for a road it crosses the water among those
  cells, where there is the least of it. The region's roads join the highways, two cities that a highway already
  joins get no other road, and a stretch of a highway is a highway whatever it carries.
- The roads of a region and the highways of a continent are laid in the order of their links, and each goes by
  those laid before it. But a search keeps to the cells through which a road of the length allowed could run, which
  lie within a ball about the point halfway between the road's ends, and of any other cell it reads only those beside
  them. A road therefore has nothing to do with one whose ball is further from its own than any two neighboring cells
  are apart. Each road is sought as soon as every road before it whose ball reaches its own has been laid, at the same
  time as others, which gives the roads that seeking and laying each in turn would. A search keeps what it reads of
  a cell in one record, and works out what each neighbor of a cell would cost to reach before it compares any of
  them with what that neighbor costs already.

## Rendering

- A `Projection` interface with forward and inverse: equirectangular for a picture of the whole world, Lambert azimuthal
  equal-area for continents and regions, orthographic for either on a globe, and for the flat map of a view in the app
  one that follows what the map is zoomed in on.
- The flat map of a view in the app is drawn about the middle of the view. It is the equirectangular while the view
  shows half of the way around the world or 1.8 radians of latitude, or more, and Lambert's about its middle once the
  view shows 60% of both or less, so that what is there has its true shape at any latitude. Between the two, the point
  shown at a position is the one in the direction of the weighted mean of the points that the two have there. That is
  direct, so the base layer costs little more than the equirectangular's. Where a point falls is found by steps: from
  between where the two have it, and from where Lambert's has it as the share falls from 1 when that fails. The mix
  cannot start in a wider view, where it would fold near a pole and show some of the world twice, and it uses only the
  part of the plane that such a view can reach. How far a view can be moved grows with the share, from the edges of the
  equirectangular to anywhere, and stops short of the fold past a pole, so that the map never jumps as it is zoomed.
- The overlays look for a million points in such a view, so a projection between the two has a chart for them, worked
  out in about a millisecond when it is first asked where a point falls: where the steps put the points that Lambert's
  has at the corners of a grid of 64 cells each way over its plane, and a little way beyond the part of the plane that
  is used. Lambert's has a point's place directly, and a cubic each way through the sixteen corners around that gives
  its place on the map. The chart is tried against the steps midway along each side of each cell, where such a cubic is
  furthest out, and an overlay takes a point from it wherever that shows it to be within a hundredth of a pixel. Near
  Lambert's that is everywhere. Near the equirectangular it is not about a pole, and there, as anywhere that the chart
  is not good enough, a point is found by steps from where the last such point fell. A picture of such a view then
  takes what one of the equirectangular or of Lambert's does.
- Base layer: an own software rasterizer fills an RGBA buffer pixel by pixel. It inverts the projection, finds the mesh
  triangle that holds the point by walking from the previous pixel's cell, and colors it with continuous values
  interpolated, the coastline at the interpolated sea-level contour, and hillshade. Outside a patch it falls back to
  the parent map, so a continent is never drawn in a void, and so do the overlays. A style whose layers a node's map
  lacks, such as the plates, is drawn from the nearest map above it that has them. The rows of the image are handed
  out to the cores a band of eight at a time, so that a core which is slower than the others, or has the lines of an
  overlay to work out as well, holds up a band and not a sixteenth of the image.
- A pixel that is well inside the triangle which held the one before it in a mesh is placed there with no search:
  `sphere.Mesh.LocateNear` keeps that triangle and the normals of its sides, and a point that is not clearly on the
  inside of all three is looked for by the walk. The cells and the weights are those that the walk gives, to the last
  bit. From 12 to 70 pixels in a hundred are placed so, the most in the views from nearest in.
- A picture is drawn from a scene: the maps of any of the nodes of a world, and the maps above each of them. The maps of
  a scene that were refined from the same parent share out the triangles of the parent's cells. Each triangle is drawn
  from the map that is nearest to it, going by the steps from the map's own cells to the triangle's three corners, and
  from the parent's map if none of them has it. The parent's map is in turn one of those below the map above it. So a
  point is looked for in the world's map, then in the map of the continent that draws it there, then in the map of the
  region that draws it there. A map has a triangle if it has the whole of one of its cells, so a map that is the only
  one of the scene below its parent is drawn wherever it has such a triangle, and a triangle at the rim of the parent's
  map that it has the whole of no cell of is drawn from the parent's map however many maps the scene has below that one.
  A map is left out of a scene that already has another map of its node, or of a node above it, as one made before its
  parent was last generated would bring. The coastline goes by the same triangles, and a stretch of a river by the map
  that draws the cell it bends around. Each map has all of the roads between its own places and all of its settlements.
  The stretches of a highway on the maps of two regions go the same way only through the continent's cells that it runs
  through outside both regions or beside the border of either, so a map has its stretch as far as the first of those
  cells that another map is nearer to, where that map's stretch takes the highway up. From such a cell that no map has
  the whole of, the way on is drawn from the map that is nearest to the next. A scene has, for each map with maps below
  it, which of those hold each of its cells and how many steps away, worked out when it is first asked, so the map of a
  triangle is found among the few that reach it however many the scene has.
- A scene may be given overviews, by `render.NewSceneOver`. It takes each that is of a continent's map which it has and
  of a region which it has no map of. Over such a region the continent's map is drawn with the region's cities where the
  overview has them, with the steps of its rivers and highways that leave the region's cells along the overview's ways,
  and, in the Biome style, with its cells covered as the overview has them. The map of a region beside it gives a
  highway up at the first cell of the region with the overview, as it does to the map of a region that is nearer. So
  what a view from far out shows of a region is where the region's own map has it, and nothing moves when that map takes
  over: it adds the land between the continent's cells, the towns, the villages, the roads and the lesser rivers.
  `render.OverviewCalls` says which overviews a view calls for: that of every region of each continent that it shows any
  of, the nearest to its middle first.
- A scene may have a coarse map of a region in place of the region's own. It draws the region's land from it as from
  any map of a region, and keeps the region's overview, so the region's cities, and the continent's rivers and highways
  across it, are where the overview has them. `render.CoarseCalls` says which coarse maps a view calls for: one of each
  region that it shows any of, at the level below the region's own once the cells of the continent's map are 1.5 points
  apart at its middle, and at the level below that from 0.75. As the levels are, that is from 5 and from 10 km to a
  point, with the region's own map from 2.5. The land then sharpens by a step of two at each handover, where it went
  from cells 7.5 km apart to cells 0.9 km apart at once, and what changes is within a cell that is a point and a half
  across. `render.CoarseKeeps` says which a view keeps, as `render.Keeps` does the maps: a step further out, and half
  of its width out of view.
- A pixel that is in the same triangle of the parent's cells as the one before it is looked for in that triangle's
  map alone. A map's coastline is worked out once and kept with it, as chains of steps from triangle to triangle. Of
  the coastline, the rivers and the roads, what is sure to miss the image is left out, and the steps that follow one
  another go to the canvas as one line, less each point that is within a quarter of a pixel of the one before. Their
  pen draws a curve straight where the two are within an eighth of a pixel, and leaves out a point that the line then
  passes within an eighth of a pixel of. Each run of 32 steps of a coastline or of a river, and each road, has a cap
  of the sphere that holds it, and is passed over when that misses the cap that holds what the image shows.
- What a picture needs of a map beyond what the map holds is worked out the first time that a picture asks for it,
  and kept for as long as the map is: how each cell is lit, its lakes as a layer, its coastline, how far it reaches
  over the cells of the map above, and its borders, its roads and the caps of its rivers for the overlays. Nothing is
  worked out that no picture has asked for. A picture has the maps of its scene shaded at once, each on a goroutine of
  its own. The light on a cell of a region's map leans on the slopes of its continent's map, which are worked out only
  at the cells that the region's mesh started with. How far a map reaches is found along the edges that joined those
  cells, which `sphere.Mesh.Joined` gives from the cells that the first subdivision put midway between them. The first
  picture with 57 coarse maps that have not been drawn takes 163 ms where the next takes 131, and that with the maps
  of 10 regions 189 ms against 92, most of which is their light. A map is not made ready before it is drawn: that
  would take the light off the picture and put it on what reads or generates the map, a few maps at a time.
- A region's roads are drawn in three widths, and its settlements in place of the continent's cities that are in it.
  A continent's highways are drawn on its own map and, on a region's, beyond the region's own stretch of each.
- What a picture marks goes by the scale of its view, in kilometers to a point at its middle, which is the same on a
  display of any density. `render.Marked` says which kinds: cities and highways from any scale, towns and roads from 2.5
  km to a point in, and villages and tracks from 1.25. A picture is then no thicker with marks from far out than from
  near. Nothing but cities and highways is marked until a continent's cells are 3 points apart, which is when the maps
  of regions are called for, so the land of a region whose map is there is marked as that of one whose map is not until
  both are due theirs. A view that shows the cells of a region's map 4 points apart marks all that the map has, since a
  world of large cells is never seen from as near as those scales. The borders of regions are drawn from any scale.
- Overlays are drawn as paths on a `*unison.Canvas`: rivers by flux, the coastline, the graticule, the borders of a
  continent's regions as dashed lines, and its cities as marks with their names, largest first, wherever a name fits
  without covering another. What is placed is noted in the squares of the image that it comes into, so that a mark or
  a name is looked at against what is near it alone. A view carries the density of the display it is for, which sizes
  what has no size on the map, such as the letters of a name.
- The coastline, the rivers, the borders and the roads are worked out for each map of the scene, less what the maps
  below it cover, on a goroutine of its own, while the base layer is drawn. What each comes to is joined in the order
  of the maps, each after those below it, and not in the order that they are done, so a picture does not depend on
  which was done first.
- The canvas draws a line that is no wider than a pixel as a hairline, and a wider one by filling the outline of its
  stroke, which it works out on the goroutine that draws. So the outline of a wider line is worked out with the line,
  by `unison.Paint.FillPathWithCull` with the rectangle that the canvas would give it, and the canvas is handed the
  outline to fill, which gives the same pixels.
- Styles: biome, elevation, temperature, precipitation, plates.
- One renderer serves the app and the command line. Off screen it uses `unison.NewImageFromDrawing`, which is CPU-only
  (see `../unison/image.go`), and `Image.ToPNG`. If that turns out to need a running app, it falls back to
  `unison.StartHeadless`.

## Command line

There is no second binary. As GCS does for `-convert` and `-sync`, `model/render` appends a factory to
`runmode.Factories` from `init`, and `main` dispatches to it instead of starting the UI:

```
genesis -render out.png [-seed text | file.genesis] [-node c2] [-style biome]
        [-overlays rivers,coastline,regions,roads,cities] [-size 2048] [-stats] [-refined]
```

A picture is drawn from the node's own map and those above it. With `-refined` it is drawn as the tab of a world draws
it: from the maps of the continents that the picture shows any of as well, by the overviews of the regions that it
shows any of, and from the coarse map of each of those regions that a view as far in calls for, all of which are
generated first. That takes three and a half minutes for the whole of "demo", against a second and a half without.
Either way, what is drawn depends on neither the cache nor the memory that the machine has: `-refined` holds every
coarse map that it draws from at once, which for a picture of all of "demo" is none at 2,048 pixels, 2 GB at 4,096 and
8 GB at 8,192.

`model/timing` registers a second run mode, which measures what the performance phases go by. It shares `-seed`
with `-render` through `runmode.SeedFlag`, since a flag can be registered only once:

```
genesis -timing all|generation|cache|drawing|pass[,...] [-seed text | file.genesis] [-regions n]
        [-together n[,...]] [-rows file] [-against file] [-keep dir] [-pictures dir]
```

- Generation: the map of the world three times, for the quickest of them, then that of each continent and of each
  region, one at a time on an atlas with no cache. A stage is timed from the progress that the atlas reports, by the
  clock and by the processor time of the whole program, and the second over the first is how many cores the stage
  keeps busy. From the map of each region the overview and the coarse maps are then cut and written as the app's
  pass over a world leaves them, and the map is let go. `-regions` takes that many regions, spread evenly over all
  that the world has.
- Cache: the maps of the world, of the continents and of ten of the regions are written too, with the seasons of those
  regions, and a second atlas, which has the cache, reads all of it back as the app does. The report has what each kind
  takes in memory and on disk, by the cell, and to write and to read, then what each field of a region's map takes, and
  what the mesh of a region takes to make again from the continent's, which reading its map does, by the clock and in
  work.
- Drawing: the world as a flat map and as a globe, the largest continent, and ten views about that continent's
  largest city, from 12 km to a point down to 0.3, each a picture of 2,200 by 1,400 pixels at two to a point in the
  Biome style. The scene of each is what the app's is once all that the view calls for has arrived: the maps that
  `Calls` gives, a coarse map for each of `CoarseCalls` whose region has no map, and the overviews of
  `OverviewCalls`, which the second atlas reads from the cache or generates. The report has the first picture of
  the scene, the best of seven after it with the five overlays, the best of seven of the land alone, and what each
  overlay adds to that by itself.
- The pass, which "all" leaves out: the pass that the app makes over the regions of a world, on an atlas with a
  cache of its own, which gives the overview of each region from as many goroutines as `-together` says, once for
  each number that it lists. The report has the time of each pass, how many cores it kept busy, the most memory
  that the program held during it, and how long each stage took by the clock, which grows as the stages wait for
  one another.
- `-rows` writes every figure to a file, a row to each with tabs between its part, subject, measure, value and
  unit, and with them a digest of each map and of the pixels of each picture. `-against` takes such a file from an
  earlier run and adds each figure as it was, as it is and by how much it changed, and which maps and pictures
  differ. `-pictures` writes the pictures as PNG files.
- What the cache and the drawing parts use is kept in a temporary directory, which is deleted, or in the one that
  `-keep` names, which is left for the next run. Its cache is one from `gen.OpenSharedCache`, whose files any build
  reads that holds a map in the same form, so a run that only draws takes seconds once the directory is full. It
  has to be deleted by hand when a change alters what is generated.

`model/gen` has what this needs of it and nothing else uses: `Map.Digest`, `Map.Parts`, `Map.Refined`,
`Overview.Size`, and `Atlas.Keep` and `Atlas.KeepCuts`, which write to a cache at once what an atlas that has one
writes in its own time.

## App

One workspace window, as in `../gcs/ux/workspace.go`: a navigator, a document dock and an inspector, side by side.

- Navigator: open worlds, each expanding to continents → regions → settlements as they are generated. Selecting a row
  brings what it is for into view on the map of the active document, which moves or shrinks only if it has to, and draws
  attention to it on every view of its world: a continent or a region by a line around it in a color no style uses, and
  a settlement by a ring. A new view and the line show together, once there is a picture of that view. Activating a row
  opens its node. The navigator selects the row of a world when one of the world's tabs comes to the front, unless
  something in that world is selected, and the inspector goes by what is selected.
- One map to a world. The tab of a world shows a view of it at whatever zoom it is given, and a continent or a region
  has no tab of its own. Opening a node has the view in front show all of it as large as there is room for, in or out:
  by activating its row in the navigator, or by a double-click on the map, which also selects the row. A double-click
  opens the continent under the mouse, and the region once the view shows that continent as large as fits or larger. A
  settlement has no extent, so opening one shows its region. A tab is called by the world and by the smallest node that
  holds all of the land in view, going by a grid of points across the view: "demo", "demo: Aldmere", "demo: Vibosu
  Reach". The name changes as the view is moved.
- New View, in the File menu, opens another view of the active world in a tab of its own, which starts out showing what
  the view in front does and can be dragged beside it. Each view has its own place, zoom, style, overlays, legend and
  choice of flat map or globe. They share the world's document: its spec, its maps, undo and saving. Closing the
  world's own tab closes its other views, which are not put back when the workspace is restored.
- A view: drag to pan, wheel to zoom, hover readout (lat/long, elevation, temperature, rainfall, biome, river or lake,
  city, town or village, region, continent), and a menu that adds a settlement where the mouse is or removes the one
  there. It offers a village, a town or a city on the land of a region whose own map the view shows, and only a city
  elsewhere. The readout and the menu go by the map that draws the point, and by what the view marks there: a place is
  named, or can be removed, only if the view marks its kind, and only a kind that it marks can be added, so that nothing
  is added that is not then seen. A view zooms out until all of the world fits and in until the cells of a region's map,
  0.9 km across, are 8 points apart at its middle. Pan and zoom handling borrows from `../maptics/internal/battlemap`.
- Dragging the flat map of the world, or zooming it about the mouse, keeps the point of the sphere that is under the
  mouse there, as turning a globe does. The map is drawn about its middle, so the viewport finds the middle that does
  so. North stays straight up at the middle: a drag toward a pole ends with the pole in the middle of the panel, and a
  drag to the side then turns the map about it. Until there is a picture of the new view, the last one is shown moved,
  turned and scaled to match. A picture has every pixel of the panel while a map is dragged or a globe is turned too:
  one that is sharper once the mouse is let go draws the eye to the change and away from the map.
- Toolbar on each view: style popup, a toggle between the flat map and a globe that dragging turns, a toggle for the
  legend, overlay toggles and zoom.
- Compass at the top right of the map: a needle that points the way north lies at the middle of the view, or an N or an
  S in place of the needle when a pole is there. Every globe has one. The flat map has one once it is zoomed in far
  enough to be drawn about its middle, and none before that, when north is straight up all over it. A click on a globe's
  compass turns the globe about its middle until north is up.
- Legend at the bottom left of the map, if the view's toolbar has it on: a line of no more than 120 points and the
  round distance that it stands for, which is 1, 2 or 5 times a power of ten kilometers or miles, by the units of the
  settings, or meters or feet for less than one of those. `View.Legend` takes the scale from how far apart the points
  are that the view shows side by side at its middle, so the legend is true there. It is drawn from the view as it
  is, and so follows a zoom without waiting for a picture. Like the compass it is not part of the picture, so neither
  an exported image nor `-render` has it.
- Inspector dockable: seed with a randomize button, world parameters, the selected node's overrides. A region can have a
  settlement added, a settlement that was generated can be removed, and one that was added can be given a type, a
  population and a place. Edits go through undo, as GCS settings dockables do.
- File menu: New World, New View, Open, Save, Save As (`.genesis`, registered in `ux/file_types.go`), Export Image,
  which writes what the view in front shows.
- Settings window, from the standard Preferences item: the units that measures are shown in, and how many gigabytes
  of disk the generated maps that are kept may take, which is 32 unless set and keeps none at 0. They are kept in the
  user's cache directory, or in the one that the `-cache` flag names.
- Units: metric, or US customary if the settings say so. A world is generated, held and saved in metric units, and
  `model/enums/units` has what turns them into the others where they are shown: the planet's radius in miles and the
  warming in degrees Fahrenheit in the inspector, which turns what is typed back, the elevation in feet, the
  temperature in degrees Fahrenheit and the rainfall in inches in the line below a map, and miles or feet in a
  view's legend. The statistics of the command line stay metric.
- Generation runs on a goroutine with progress and cancel; results return through `unison.InvokeTask`. A change to the
  spec revises the world's atlas, so only what the change bears on is generated again, and a map that it leaves alone is
  taken as it is, with no generation started for it. What is being generated when the change is made goes on if the
  change does not bear on it, with its progress shown as it was, and undoing or redoing the last change shows the maps
  there were at once. The maps of the continents and the regions that the change bears on stay, and are generated again
  where they are once the world's own is there, as many at once as below: first those that a view in front calls for,
  then the others that it keeps. The atlas thus keeps what each was made from, and a region that is renamed does not
  have its continent generated from nothing. The map of a region waits for that of its continent.
- A view draws finer maps as it is zoomed in, in place of the world's coarser one. `render.Calls` says which it calls
  for: the map of each continent that the view shows any of, going by the caps of its mainland and its islands, and the
  map of each region that it shows any of once the cells of that continent's map are 3 points apart at the middle of the
  view. That is in points, so a window calls for the same maps on any display. The world's document asks for those maps
  for a view whose tab is in front, the continents first and of each kind the nearest to the middle of the view first,
  or reads them from the cache. `render.Keeps` says which the view keeps: every continent's, and a region's until those
  cells are half as far apart or the region is half of the view's width out of view, so that a view moved a little way
  and back has no map made again. The row under the map says while any is on its way, with a bar and no button to
  cancel.
- The open worlds generate as many maps at once between them as half of the machine's cores, counting the world's own
  and those that overviews are cut from. The maps of regions do not depend on one another, but the stages that share
  their own work out among the cores wait for one another past that: with 8 at once on 16 cores the 189 regions of
  "demo" take 18.6 s where one at a time takes 71 s, and with 16 at once 19.1 s for 21 GB in place of 12. The places go
  first to the maps that the views in front call for, in the order above, and what is left to the overviews, so no
  overview is begun while such a map waits for a place. A map that a view no longer keeps is let go while it is on its
  way as once it is there, which stops it.
- A view draws the maps of continents by the overviews of their regions. The world's document has the overview of every
  region of each continent in view cut, the nearest to the middle of the view first, or read from the cache, several at
  once in the places that the maps which the views call for leave. A region's map is generated for that and let go
  again, so an overview is cut only while there is room for that map under the limit below, and nothing is let go to
  make the room. One that is being cut is finished, unless no view in front shows its continent any longer, when it is
  stopped. A region shifts once as its overview arrives, and the row under the map says how many are to come, with a bar
  and no button. For "demo" that is 19 s the first time a world is opened, on 16 cores, where one at a time takes 71 s,
  and a tenth of a second from the cache after that. A picture that lacks an overview which has come since is shown
  until the next is drawn, so the map goes on being drawn while they arrive. A city that is selected is ringed where its
  overview has it. A change to the spec lets go the overviews that it bears on, which are cut again.
- Between a continent's map and a region's, a view draws a region from a coarse map of it. The world's document reads
  those that `render.CoarseCalls` gives for a view in front from its atlas or from the cache, off the UI thread, four
  at once and about 100 ms of them at a time, the nearest to the middle of the view first, and the view shows each
  batch as it comes, over the picture that it has until there is one with them. Reading one refines its mesh, which
  keeps several cores busy, so the 57 of a step in take 57 ms four at once where one at a time takes 170 and eight at
  once 49, and the step is shown whole 0.2 s after the zoom. A coarse map that neither has is cut by what cuts
  the overviews, along with the overview of its region and ahead of the overviews that are left, so a world whose
  overviews have been cut has every coarse map in the cache. The region's own map takes the place of its coarse map
  when it comes, and a finer coarse map that of a coarser. A view keeps the coarse maps that `render.CoarseKeeps`
  gives, and one that no view keeps is let go at once. Where a coarse map is drawn, the readout names a river as the
  continent's map has it and the menu offers only a city.
- A region's map can take half a gigabyte, so the maps of the continents and the regions of every open world may take no
  more than half of the machine's memory between them, or 2 GB if that is more. The limit goes by the views whose tabs
  are in front of the others they are stacked with. A map that no view of its world keeps any longer is let go at once,
  going by what each view kept when it was last in front. While the limit is exceeded, more are let go: first the ones
  that no view in front calls for, the one called for the longest ago first, then the furthest from the middle of the
  view that calls for it, and a continent's after those of its regions. So a map that only a view behind another calls
  for goes first, and is generated again when that view is next in front. A map that a view calls for is asked for only
  if there is room for what the map above it says it will take, 216 bytes for each cell that a continent's will have and
  148 for each of a region's, which the maps that are kept and no longer called for give up first. Where there is no
  room, the rest of the view stays as the coarser map has it. A continent's map that is on its way counts for half as
  much again, and a region's for two and a quarter times as much, which is what the largest region of "demo" holds at
  its peak against what its finished map takes once it has given up its seasons, and so does the map that an overview is
  cut from. Those are the first to go over the limit, which stops the cutting, and no overview is begun while a map that
  a view calls for waits for the room that those which are being cut take. The coarse maps count toward the limit, and
  one is read only if there is room for 160 bytes for each of its cells. Of what a view in front calls for, the maps of
  regions are let go before the coarse maps, which take far less and leave the view with each region finer than its
  continent's map has it, and a continent's map after both.

## Reuse

| Need                       | Use                                                                            |
|----------------------------|--------------------------------------------------------------------------------|
| Entry point and run modes  | `../gcs/main.go`, `../gcs/runmode`, `../gcs/model/gurps/datasync/run_modes.go` |
| App identity               | `../gcs/early`                                                                 |
| JSON files and versioning  | pattern of `../gcs/model/jio` (`Header`, `CheckHeader`, `SaveToFile`)          |
| Generated enums            | pattern of `../gcs/cmd/enumgen` (table + `enum.go.tmpl`, `./build.sh -G`)      |
| Workspace and dockables    | `../gcs/ux/{workspace,document_dock,navigator,toolbar,startup}.go`             |
| File types, menus, actions | `../gcs/ux/{file_types,menus,actions}.go`                                      |
| Image-style dockable       | `../gcs/ux/img_dockable.go` as the starting shape for the map dockable         |
| Headless ux tests          | pattern of `../gcs/ux/uxtest`                                                  |
| Build, lint, agent rules   | `../gcs/build.sh`, `../gcs/.golangci.yml`, `../gcs/AGENTS.md`                  |
| Map pan and zoom           | `../maptics/internal/battlemap`                                                |
| Flags, errors, logging     | `toolbox/v3/xflag`, `xos`, `errs`, `xslog`, `i18n`                             |
| Test assertions            | `toolbox/v3/check`                                                             |
| 2D geometry                | `toolbox/v3/geom`                                                              |
| Drawing, images, PNG       | `unison.Canvas`, `Path`, `NewImageFromPixels`, `Image.ToPNG`                   |
| Randomizer interface       | `toolbox/v3/xrand.Randomizer`; `rpgtools/names` can plug in later              |

The GCS and maptics packages are patterns to follow, not imports.

## Tests

Each test pins a stated guarantee:

- `seed`: fixed inputs give fixed outputs. A changed mixer would silently change every world.
- `sphere`: cell and neighbor counts per level; cell areas sum to 4π; a refined patch yields the same vertex IDs and
  positions as full subdivision; the lineage of a vertex that is asked for by itself is what the lineage of the whole
  mesh has for it; a layer that is given as a function has the gradient of the same layer given as values; the cap
  that encloses a set of points holds them all and is little larger than the smallest that does.
- `jio`, `spec`: JSON round trip; a newer `version` or wrong `file_type` is refused; defaults resolve; bad values are
  rejected.
- `gen`: the same spec twice gives identical layer hashes, including under a different `GOMAXPROCS`; a golden hash per
  stage for one seed; changing one node's `reroll` leaves unchanged a sibling that lies apart from it, and changes one
  beside it only near where they meet; the maps of two regions that meet have the same heights and the same courses of
  the continent's rivers where they overlap, which carry the same in both, and near where they meet fill their hollows
  alike and have their rivers in the same cells; a region's stretch of a highway runs through the continent's cells of
  it outside the region, and crosses water that it cannot get around; the ocean share matches `ocean_fraction`; rivers
  only run downhill and end in sea or lake; on a region's map no cell carries more than the one below it, and a lake of
  the region's own spills no more than the course below it carries; every land cell belongs to exactly one continent; a
  continent's or a region's land lies in the cap of its mainland or of one of its islands, and all of it in its extent;
  an atlas revised for an edit runs only the stages the edit bears on and has the maps that a new atlas generates; a
  stage that is running when an atlas is revised goes on if the edit does not bear on it; going back to the spec before
  the last change generates nothing; an atlas counts once the memory that a node's maps share; maps taken from a cache
  are those that are generated, mesh and all, and only what a change to the spec bears on is generated again; the
  checksum of a file goes by its bytes however they are handed over; the seasons that the map of a region goes without
  are read from the cache as they are generated again without it; the overview of a region has its cities where the
  region's map has them, a way for each step of a river or of a highway of the continent's that leaves one of the
  region's cells, by way of the cells that the region's map has the line in, and what covers each cell that the region's
  map has another biome for; an overview read from the cache is the one that was cut, and a revised atlas keeps one that
  the change does not bear on; a coarse map has at each of its cells what the region's map has there, on the mesh of its
  level, one read from the cache is the one that was cut, cutting an overview leaves the coarse maps in the cache, and a
  revised atlas keeps a coarse map that the change does not bear on; a cache is not given the map of a region that is
  generated only to be cut from, is given one that is asked for meanwhile, and deletes what another program kept and
  then the maps of regions before the rest; what `Keep` and `KeepCuts` write is read in place of being generated; the
  parts of a map take all of its memory; cells of the same value are taken in the order of their indexes when they are
  sorted by their values, a zero of either sign among them; a layer that only the cells carried over have anything of is
  smoothed at those cells as it is when the whole of the parent's map is.
- `timing`: the report of a small world has a row for each stage of each level, for each kind of thing that the cache
  keeps and for each view; a second run has the maps and the pictures of the first; a map whose digest is another is
  named.
- `render`: projection forward then inverse returns the input; a view of the flat map shows each point of the sphere
  once, the right way round, wherever it may be moved and however far it is from the equirectangular to Lambert's, is
  the one or the other to the pixel at either end, and does not jump as it is zoomed; north at the middle of a globe
  lies along the meridian there however the globe is turned, and in no direction at a pole; a scene of two regions' maps
  is drawn from each where its own cells are, and shows nothing of one where the other is drawn; a scene of regions of
  two continents is drawn from each region's map where that region is, and a point is found in the map that it is drawn
  from whichever map the point before it was in; a step of a highway that both have is drawn from one of them; a view
  shows a part of the sphere that reaches into its image; a view calls for the map of a continent that it shows any of
  and for a region's only once it shows the cells of the continent's map 3 points apart, the nearest to its middle
  first, and keeps a region's until those are half as far apart or the region is half of its width out of view; a view
  marks towns and villages, and draws roads and tracks, only from the scale for each in, and a picture has a kind of
  place or of road only where its view marks that kind; a scene with the overview of a region marks the region's cities
  where a scene with its map does, draws the continent's rivers and highways there along the ways that the region's map
  has them take, and covers a cell as the overview has it; a view calls for the overview of every region of each
  continent that it shows any of, the nearest first; a scene with a coarse map of a region draws the region's land from
  it and keeps the region's overview; a view calls for a coarse map of each region that it shows any of, a level
  coarser for each halving of how far apart it shows the cells of the continent's map, and keeps one a step further
  out.

Model behavior is tested in `model`. `ux` tests start a headless workspace through `ux/uxtest` only where the behavior
needs the real UI, and never call `t.Parallel`.

## Verification

1. `./build.sh -a`: generate enums, build, format check, lint, tests with `-race`.
2. `./genesis -render <dir>/demo-biome.png -seed demo -style biome -size 2048`, repeated for each style and several
   seeds. Inspect the PNGs for plausible continents, mountain belts along plate boundaries, deserts in rain shadows and
   the subtropics, and rivers reaching the sea.
3. Run step 2 twice and compare the SHA-256 of the output. Change one world override and confirm the output changes.
4. `./genesis`: generate, pan and zoom, switch styles, check the hover readout, edit the seed and parameters, save and
   reopen a `.genesis` file, export an image, open a region from the navigator, and hold two views of a world side by
   side.
5. Timing: `./genesis -timing all -seed demo` gives the times that `plan/phase-40-timings.md` records.
6. `git status` is clean at the end of each phase.
