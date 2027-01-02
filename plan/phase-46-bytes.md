# Phase 46: fewer bytes to a cell, in memory and on disk

Status: done

Goal: the map of a region takes less memory and less room in the cache than 216 bytes a cell, with its seasonal
layers kept.

Asked for by Rich on 2027-01-01. See [phase 40](phase-40-timings.md) for the figures that this starts from, among
them the table of what a cell takes, and the rules that it goes by.

## Why

- A region's map takes 0.25 GB on average and up to 0.7 GB, so the limit on memory of [phase 11](phase-11-limit.md)
  has room for few of them, and the cache for few more.
- The mesh is 98 of the 216 bytes and the seasonal layers are 64. Nothing is compressed, by the choice made in
  [phase 12](phase-12-cache.md), so that a map is as quick to read as the disk allows, and that stays.
- The seasonal layers stay too: daily weather and street maps will read them.

## What to explore

In memory and on disk alike:

- The layers as 32-bit numbers, which halves the 96 bytes of heights, flows and climate. Generation would work in
  64 bits as now and round what it keeps, so the maps change a little and `gen.Version` is raised. What of a map
  then differs, and whether any stage is thrown by it, is to be shown.
- The way down from a cell as which of its neighbors it is, in one byte and not four.
- The mesh's positions and areas as 32-bit numbers, and its table of neighbors in fewer bytes.

In memory only:

- The seasonal layers of a region's map left in its file until something reads them. Nothing that draws a map does,
  so a map that is only looked at would take 64 bytes a cell less.
- A map's file mapped into memory and not read into it. The layers are the bytes of the file already. What that does
  to the time to open a map, to the limit on memory, to the files that the cache deletes and on Windows is to be
  found out.

On disk only:

- The mesh left out of a region's file and refined again when the file is read, as it is for a coarse map. That is
  98 bytes a cell, or 34 for only what `finish` derives. Since [phase 42](phase-42-refining.md) a region's mesh is
  refined again in 12 ms on average and 40 ms at the most, where it is read in 6.6 ms and 23 ms, and what `finish`
  derives is 7.4 ms of the 12. Before it, the two were 169 ms and 97 ms more to read a region.
- The temperature and the precipitation of the year, which are the sum of the seasons but for the cells that a
  region's map takes from its continent's.

Asked for by Rich on 2027-01-02, when the phase began:

- Whether a file compressed by something fast is after all the sooner read, as it was when disks turned.
- Whether a slice to each field, and not a record of them to each cell, would be the better for what reads them.

## Tasks

- [x] What each of these saves for "demo", in bytes a cell, and what it costs in time to generate, to read and to
      draw.
- [x] The choices that trade one thing for another put to Rich with those figures.
- [x] What is a clear win, done: the checksum of a file worked out in parts, among the cores.
- [x] What was chosen, done: the mesh left out of every map's file and made again when it is read.
- [x] What was chosen, done: the seasons of a region's map left in a file, for the atlas to give when asked.
- [x] The estimate of what a map takes, which the limit on memory goes by, brought up to date.
- [x] `plan/design.md`: "Pipeline and atlas", and "Sphere mesh and refinement" if the mesh changes.

## Done when

- `./build.sh -a` passes.
- The bytes a cell of a region's map, in memory and on disk, and the time to read one, are recorded here before and
  after.
- Tests pin that a map read from the cache is the map that was kept, for whatever is left out of its file.

## What was found

On 2027-01-02, for "demo". What a region's map takes to begin with is from `./genesis -timing generation,cache -seed
demo`. The rest is from tests and a program that were not kept, over the ten regions that the command reads back,
which have 1.47 M cells and 285 MB each on average, with the best of several runs taken. The world has 189 regions
and 242 M cells between them, so a byte a cell is 0.24 GB of its cache.

### Where it starts

| A region's map | In memory | On disk  | To write | Most   | To read | Most  |
| -------------- | --------- | -------- | -------- | ------ | ------- | ----- |
| Mean of ten    | 285.0 MB  | 285.0 MB | 61 ms    | 151 ms | 42 ms   | 94 ms |
| A cell         | 203.5 B   | 203.4 B  |          |        |         |       |

The parts are those of [phase 40](phase-40-timings.md), less the room to spare that [phase 42](phase-42-refining.md)
took from the mesh: the mesh 98 bytes a cell, the seasons 64, the other layers of real numbers 32, the way down and
the lake 4 each, the biome 1 and the rest 0.3. A region takes 364 ms to generate on average, and its mesh 6.6 ms to
read against 8.9 ms to refine again, 22 ms against 24 ms for the largest.

### Most of a file's time is its checksum

The three files of a region written and read back in other forms, none of which the program has. A file is written
without waiting for the disk, as the cache writes it.

| The form of the files                      | Bytes a cell | To write | To read | Of which the mesh made again |
| ------------------------------------------ | ------------ | -------- | ------- | ---------------------------- |
| As they are                                | 203.4        | 48.9 ms  | 40.4 ms |                              |
| With no checksum                           | 203.4        | 28.3 ms  | 15.3 ms |                              |
| The checksum in parts, among the cores     | 203.4        | 28.7 ms  | 18.5 ms |                              |
| No mesh                                    | 105.4        | 25.1 ms  | 30.5 ms | 9.4 ms                       |
| No mesh, the checksum in parts             | 105.4        | 15.6 ms  | 19.4 ms | 9.4 ms                       |
| No seasons                                 | 139.4        | 34.1 ms  | 28.0 ms |                              |
| No seasons, the checksum in parts          | 139.4        | 20.0 ms  | 12.8 ms |                              |
| No mesh, no seasons                        | 41.4         | 10.5 ms  | 18.0 ms | 9.3 ms                       |
| No mesh, no seasons, the checksum in parts | 41.4         | 6.9 ms   | 13.8 ms | 9.4 ms                       |

- The checksum is 25 ms of the 40 ms that a region takes to read and 21 ms of the 49 ms that it takes to write. It
  is a CRC of the whole file, which one core works out at 11 GB a second, while the system hands over a file that
  it holds in memory at 20 GB a second.
- Cut every megabyte, with a CRC to each part and the checksum the CRC of those, the parts of a layer can be
  shared among the cores. It is the same work, and finds the same damage.
- With the mesh left out and refined again, a region is read in 30.5 ms and not 40.4 ms as things are: the 98
  bytes a cell that are not read and summed cost more than the 9.4 ms of refining. Once the checksum is in parts it
  is 19.4 ms against 18.5 ms.
- Refining is shared among the cores, so it costs more when they are busy. The ten regions read several at once,
  by the clock:

| The form of the files          | 1 at once | 2      | 4      | 8      |
| ------------------------------ | --------- | ------ | ------ | ------ |
| As they are                    | 404 ms    | 231 ms | 147 ms | 105 ms |
| No mesh                        | 317 ms    | 183 ms | 124 ms | 127 ms |
| The checksum in parts          | 190 ms    | 110 ms | 75 ms  | 56 ms  |
| No mesh, the checksum in parts | 202 ms    | 126 ms | 100 ms | 94 ms  |

- By the clock a mesh is made again as soon as it is read, since every core works on it. It is the work that is
  more, four times what reading and summing it is, or some 50 ms of one core for each region that is read: a
  twentieth of the work of generating the region. On all 16 cores, and then on one:

| The mesh of          | Cells   | Read and summed | Its work | Made again | Its work | One core, read | Made again |
| -------------------- | ------- | --------------- | -------- | ---------- | -------- | -------------- | ---------- |
| The world            | 163,842 | 1.5 ms          | 2.3 ms   | 1.4 ms     | 8.8 ms   | 1.9 ms         | 7.0 ms     |
| A continent, of four | 1.26 M  | 8.6 ms          | 20 ms    | 8.0 ms     | 74 ms    | 16 ms          | 57 ms      |
| A region, of the ten | 1.47 M  | 9.7 ms          | 23 ms    | 9.3 ms     | 89 ms    | 19 ms          | 70 ms      |
| The largest region   | 3.38 M  | 21 ms           | 53 ms    | 20 ms      | 206 ms   | 45 ms          | 162 ms     |

### The disk, and a file that is compressed

The machine's own disk writes 5.4 GB a second and reads a file that the system does not hold at 6.3 GB a second,
which is 41 ms for a region. One that it holds is read at 20 GB a second, 14 ms.

| Compressed by       | Share of the size | To pack | To unpack |
| ------------------- | ----------------- | ------- | --------- |
| lz4, one core       | 0.864             | 120 ms  | 27 ms     |
| lz4, all cores      | 0.864             | 21 ms   | 11 ms     |
| s2, one core        | 0.864             | 126 ms  | 61 ms     |
| s2, all cores       | 0.864             | 19 ms   | 26 ms     |
| zstd at its fastest | 0.802             | 266 ms  | 85 ms     |
| The same, all cores | 0.802             | 199 ms  | 55 ms     |

- A file that is an eighth smaller is read from the disk 6 ms sooner at the most, and then takes 11 to 27 ms to
  unpack. Compression loses time whether or not the system holds the file, as Rich supposed: the disk is as fast as
  one core unpacks.
- What it saves is the mesh's tables of indexes and little else. By layer, with lz4: the triangles 0.63 of their
  size, the neighbors 0.74, the edges 0.59, the way down 0.82, the lake and the biome next to nothing, the heights
  0.93, the flows 0.89, and the positions, the areas, the IDs and every layer of climate 1.00. With the mesh out of
  the file there would be 7 bytes a cell in it.
- With the bytes of each number put together first, the first of every number and then the second, lz4 gets the
  whole to 0.65 and zstd to 0.62, at the cost of a pass over the file that was not timed.

### A file that is mapped

| A region's file, 285 MB              | Held by the system | Not held |
| ------------------------------------ | ------------------ | -------- |
| Read into memory, with no checksum   | 14 ms              | 41 ms    |
| Mapped, and a byte of each page read | 6.7 ms             | 237 ms   |
| Mapped, and all of it read           | 19 ms              | 324 ms   |
| All of it read, once it is in memory | 8.7 ms             |          |

- Mapping costs nothing until a page is read, and a page that is never read takes no memory: drawing reads about
  half of a map, and no seasons.
- A page that the system does not hold comes in at a sixth of the speed that the file is read at.
- A mapped file is not checked against its checksum unless all of it is read, which is what mapping was to spare.
- Memory that is mapped is no part of what Go keeps track of. A map would have to be unmapped once nothing holds
  it or any slice of its layers, and a slice that outlives that stops the program. The maps that are generated and
  not read would stay as they are unless each is written and then mapped in its place.
- On Windows a file that is mapped cannot be deleted, so the cache could not make room from the maps in use.

### The layers in 32 bits

Every layer of real numbers rounded to what 32 bits hold once the stage that makes it is done, in the world's map,
the continents' and 40 regions of 55.5 M cells, against the same maps as they are:

| What differs in the 40 regions  | Count | Of     |
| ------------------------------- | ----- | ------ |
| The biome of a cell             | 1,970 | 55.5 M |
| The way down from a cell        | 6,243 | 55.5 M |
| The course of a river           | 64    | 15,938 |
| A lake, or the cells of one     | 0     | 17     |
| The cell of a city or a village | 0     | 2,454  |
| The cells of a road             | 0     | 4,282  |

- No stage is thrown by it. The tests that fail are the golden world and those that work a value out again in 64
  bits and expect the very same: a height at the edge from the parent's, the year as the sum of its seasons, a
  temperature and a rainfall from their formulas. Those of the water where maps meet, of the roads, of the places,
  of the pictures and of the app pass.
- Generation took 21.0 s against 20.7 s with the rounding as an extra pass over each layer, which is within the
  spread.
- It is 48 bytes a cell, in memory and on disk. 232 lines of the program and 221 of its tests name a layer that
  would hold other numbers, since Go converts nothing by itself.

### The lesser ones

- The way down from a cell is always one of its neighbors: all 12.9 M of those of the ten regions. A byte would do,
  for 3 bytes a cell less, and each reading of it would then read the cell's neighbors too.
- The precipitation of the year is the sum of the seasons at every cell of the ten regions, to the last bit. The
  temperature of the year is not at 6% of them, since a lake cools a cell's year and its seasons each by itself. So
  8 bytes a cell could be left out of a file as things are and 16 only with other maps, and either has the seasons
  read whenever a map is.
- The mesh's positions and areas in 32 bits are 16 bytes a cell and the neighbors in three bytes each 6 more. A
  position that is rounded moves every vertex below it, so every map is another, and 747 lines name a position.
- What only generation reads of a mesh, its IDs, its edges and its areas, is 24 bytes a cell that a map which is
  only looked at holds for nothing. They come back with the mesh refined again, 9 ms.

### A slice to a layer or a record to a cell

A map already has a slice to each layer and not a record to each cell. A region of 1.32 M cells read both ways,
with the record 112 bytes of every layer of a cell, in nanoseconds a cell:

| What is read                                       | A slice to a layer | A record to a cell |
| -------------------------------------------------- | ------------------ | ------------------ |
| One layer of every cell in turn                    | 0.57               | 0.89               |
| Seven layers of every cell in turn, as the biomes  | 1.44               | 1.09               |
| Every layer of every cell in turn                  | 3.64               | 1.29               |
| One layer of the cells in no order                 | 0.61               | 2.89               |
| Four layers of the cells in no order, as a picture | 2.78               | 9.14               |
| The height of each neighbor, the cells in no order | 8.60               | 27.43              |
| The height of each neighbor, the cells in turn     | 3.44               | 7.59               |

- Slices are the sooner read wherever a few layers are, in turn or not: a layer of a region is 10 MB, which the
  processor keeps near, and the records are 148 MB. Records win only where most of the layers of every cell are
  read in turn, which is what writing a file does and no stage.
- The differences are a millisecond or two of a region that takes 364 ms. Where the layout did count it was found
  and dealt with: [phase 44](phase-44-routing.md) gave the search for a road a record to a cell of all that it
  reads there, for 12% of the stage.
- A slice to a layer is also what lets a tier share the layers of the one before, a coarse map be the start of
  each layer, a file hold a layer as its bytes, and the seasons be left out of any of these.

## What could be done about each

| What could be done                        | What it saves                          | What it costs                  |
| ----------------------------------------- | -------------------------------------- | ------------------------------ |
| The checksum in parts, among the cores    | To read 22 ms of 40, to write 20 of 49 | Nothing                        |
| The mesh left out of the files            | 98 bytes a cell of disk, 13 ms a write | 1 to 4 ms more to read         |
| A region's seasons left in its file       | 64 bytes a cell of memory, 6 ms a read | A read when they are asked for |
| A file mapped and not read                | The read, and the pages never read     | No check, slow from the disk   |
| The layers in 32 bits                     | 48 bytes a cell, of memory and of disk | Other maps, and 450 lines      |
| Only the seasons in 32 bits               | 32 bytes a cell                        | Other maps, and some 40 lines  |
| The way down as a byte                    | 3 bytes a cell                         | The neighbors read with it     |
| The year's precipitation out of a file    | 8 bytes a cell of disk                 | The seasons read with each map |
| The mesh's positions and areas in 32 bits | 16 bytes a cell of memory              | Other maps, and 750 lines      |
| The neighbors in three bytes each         | 6 bytes a cell of memory               | Every call that asks for them  |
| The mesh's IDs, edges and areas let go    | 24 bytes a cell of memory              | 9 ms when a stage wants them   |
| The files compressed                      | 14% of the disk, 20% at the most       | 11 to 85 ms more to read       |
| A record to a cell                        | Nothing                                | Time, if few layers are read   |

The first is a clear win. The next five are what [phase 40](phase-40-timings.md) has put to Rich: each trades one
thing for another, or makes other maps. Of the rest, the mesh's IDs, edges and areas are 24 of a region's 203.5
bytes, which is over a tenth, and were wrongly counted here with those that are under it: they were put to Rich
when the phase was closed. The others save less than a tenth, or lose.

## What Rich chose

On 2027-01-02, through the dialog, with the figures above:

- The mesh is left out of the file of every map, the world's and the continents' with the regions', and made again
  when a map is read. He first took it on condition that making a mesh again takes no time to speak of, and asked
  for that to be told. Given the table of its work under "Most of a file's time is its checksum", he judged it of
  no account.
- The seasons of a region's map stay in a file and are no part of the map in memory. The atlas gives them when
  something asks, from the file, or by generating them again if the file is gone. The world's map and the
  continents' keep theirs, which the stages of the maps below them read. Mapping the files was the other way
  offered.
- The layers stay in 64 bits, so no map changes. It can be taken up later.
- One commit to a task, on main.

When the phase was closed, through the dialog again:

- The mesh's IDs, edges and areas let go by a region that is finished go to the [backlog](backlog.md), with the
  figures under "What was looked at and left". It would change what a mesh is for every stage, so it is better
  agreed as work of its own.

## What was done

### The checksum in parts

A file of the cache ends with the CRC of the CRCs of its megabytes, and not with the CRC of all its bytes. The
megabytes that lie whole within a layer are shared among the cores, and the checksum is the same however the bytes
are handed over. With `./genesis -timing generation,cache -seed demo` before and after, all 194 maps the same to
the last bit:

| Kept            | To write, was | Is     | Most, was | Is     | To read, was | Is     | Most, was | Is     |
| --------------- | ------------- | ------ | --------- | ------ | ------------ | ------ | --------- | ------ |
| World's map     | 10 ms         | 8.7 ms | 10 ms     | 8.7 ms | 7.8 ms       | 6.9 ms | 7.8 ms    | 6.9 ms |
| Continent's map | 48 ms         | 33 ms  | 77 ms     | 51 ms  | 39 ms        | 24 ms  | 62 ms     | 37 ms  |
| Region's map    | 61 ms         | 38 ms  | 151 ms    | 69 ms  | 42 ms        | 25 ms  | 94 ms     | 49 ms  |

A coarse map and an overview take what they took, to within the spread. A write waits for the parts of each layer
before it goes on to the next, which is 4 ms of the 25 that a region takes to read.

### The mesh left out of the files

The file of a map says that the map has a mesh of its own and no more. Reading it makes the mesh again from the
parent's map, as the stage that refines it does, on a goroutine of its own while the layers are read, so the two
take the longer of them and not their sum. A mesh with other cells than the layers are of has the file taken for
damaged. With the mesh gone, nothing but the map's own reader and writer touch a file, so the parts of a checksum
are now summed while the file is read or written further, and are only waited for at its end: a region is read in
14 ms, where it is 17 ms if each layer waits for its parts.

With the same command, against the figures that the phase began with, all 194 maps the same to the last bit:

| Kept            | A cell on disk, was | Is    | To write, was | Is     | Most, was | Is     |
| --------------- | ------------------- | ----- | ------------- | ------ | --------- | ------ |
| World's map     | 327.1               | 229.1 | 10 ms         | 5.6 ms | 10 ms     | 5.6 ms |
| Continent's map | 215.3               | 117.4 | 48 ms         | 18 ms  | 77 ms     | 28 ms  |
| Region's map    | 203.4               | 105.4 | 61 ms         | 19 ms  | 151 ms    | 40 ms  |

| Kept            | To read, was | Is     | Most, was | Is     |
| --------------- | ------------ | ------ | --------- | ------ |
| World's map     | 7.8 ms       | 5.5 ms | 7.8 ms    | 5.5 ms |
| Continent's map | 39 ms        | 15 ms  | 62 ms     | 25 ms  |
| Region's map    | 42 ms        | 14 ms  | 94 ms     | 32 ms  |

- The 189 regions of "demo" would take 25.5 GB in the cache, where they took 49.2 GB.
- The mesh of a region is made again in 8.8 ms by the clock and 80 ms of work on average, and that of the largest
  in 23 ms and 215 ms, which the command now reports in place of what the mesh took to read.
- Ten regions read through an atlas several at once, by the clock: 122 ms one at a time, 95 ms with two, 89 ms
  with four and 88 ms with eight. Read as they were, with nothing of the atlas's timed, they took 404, 231, 147
  and 105 ms.

### The seasons of a region left in a file

Once the stages that make a region's land have run, its map gives up the temperature and the precipitation of each
season, which no stage after those reads and nothing draws. The cache keeps them in a file of their own beside the
map's, under what the land was made from, and `Atlas.Seasons` gives them: those that a map has just given up while
the cache is being handed them, or the ones in the file, or failing both the land's stages run again for them, 0.24 s
for a region on average, after which the cache has them. The maps of the world and of the continents keep their
seasons, which the climate of the maps below is brought down from, and `Atlas.Seasons` gives those as they are there.

With the same command, against the figures that the phase began with. Each region's digest is taken of its map
with the seasons that the atlas gives for it, and all 194 maps are the same to the last bit:

| Of a region, on average of ten | Was      | With no mesh in the file | Is       |
| ------------------------------ | -------- | ------------------------ | -------- |
| Its map in memory              | 285.0 MB | 285.0 MB                 | 195.4 MB |
| A cell                         | 203.5 B  | 203.5 B                  | 139.5 B  |
| Its map on disk, a cell        | 203.4 B  | 105.4 B                  | 41.4 B   |
| Its seasons on disk, a cell    |          |                          | 64.0 B   |
| To write its map               | 61 ms    | 19 ms                    | 8.1 ms   |
| To write its seasons           |          |                          | 9.6 ms   |
| To read its map                | 42 ms    | 14 ms                    | 12 ms    |
| The same, at the most          | 94 ms    | 32 ms                    | 23 ms    |
| To read its seasons            |          |                          | 6.6 ms   |

- A region's map is read in the time that its mesh takes to make again, which is now most of it.
- The largest region of "demo", of 3.38 M cells, takes 0.47 GB, where it took 0.69 GB.
- A region takes 370 ms to generate on average where it took 364 ms, which is within the spread.
- What a region holds while it is generated is what it was, since its seasons are part of it until its land is
  made. With the collector kept close behind (`GOGC=10`), in bytes a cell of the finished map:

| Region | Cells  | At the most while generated, was | Is  | Once done, was | Is    |
| ------ | ------ | -------------------------------- | --- | -------------- | ----- |
| c1/r1  | 3.38 M | 338                              | 333 | 203.2          | 139.1 |
| c1/r19 | 1.90 M | 347                              | 347 | 203.6          | 139.6 |
| c4/r8  | 1.87 M | 417                              | 417 | 203.4          | 139.4 |
| c2/r10 | 1.64 M | 384                              | 387 | 203.2          | 139.1 |
| c1/r57 | 1.15 M | 444                              | 475 | 203.2          | 139.2 |

### What the limit on memory goes by

- A region's map is taken to need 148 bytes for each cell that its continent's map says it will have, where it
  was 216: the 139.5 that it takes, and as much to spare as the 216 had over 203.5. A continent's stays at 216,
  since its map is what it was, 215.4 bytes a cell.
- A region that is on its way counts for two and a quarter times that, 333 bytes a cell, where it counted for half
  as much again, 324. What it holds while it is generated has not changed, as the table above has it, so what it
  counts for has not either. A continent that is on its way counts for half as much again, as before.
- A coarse map is still taken to need 160 bytes a cell. It takes 127.8, which this phase did not change.

### The pictures

`./genesis -timing drawing -seed demo` by the build from before the phase and by this one: all 13 pictures are the
same to the last bit, and so are those of the land alone. Each view is first drawn and drawn again in what it took,
to within the spread: the view of ten regions first in 255 ms where it was 263 ms, and that of 57 maps of level 11
in 520 ms where it was 531 ms.

## What was looked at and left

- The files compressed, which Rich asked after. It loses time whether or not the system holds the file, and most
  of what it saved was the mesh's tables, which are no longer in a file: some 7 of the 105 bytes a cell are left
  to it.
- A record to a cell in place of a slice to a layer, which Rich asked after. A map has had a slice to each layer
  from the first, and that is the sooner read by all but a pass over every layer of every cell.
- A file mapped and not read. The seasons are most of what a map that is only drawn never reads, and left in a
  file they give that memory with the map's file still checked, and with none of what mapping costs: a page a
  sixth as fast from the disk, memory that Go keeps no track of, and on Windows files that cannot be deleted.
- The layers in 32 bits, all of them or the seasons alone. Rich kept 64 bits, so that no map changes. With the
  seasons out of a region's map it would now be 16 bytes a cell of a region in memory and 48 on disk, and 48 of
  a continent's in both. It is in the [backlog](backlog.md).
- The mesh's IDs, edges and areas let go by a region that is finished, 24 of its 139.5 bytes a cell: the region
  of the mean size would take 162 MB and not 195 MB. Every tier reads them, so a region whose pins or names are
  changed would make its mesh again first, 9 ms by the clock and 80 ms of work, and a mesh would be whole only
  at times. Rich put it in the [backlog](backlog.md).
- The way down as a byte, 3 bytes a cell, and the neighbors in three bytes each, 6. Each is under a tenth, and has
  every reading of it do more.
- The year's precipitation left out of a file, 8 bytes a cell. A map's file would then want the seasons read with
  it, which are in a file of their own so that they need not be.
- The mesh's positions and areas in 32 bits, 16 bytes a cell. Every map would be another, and 747 lines name a
  position.

## Notes and deviations

- Rich added two things to explore when he began the phase: compression, and a slice to each field. Both are under
  "What was found".
- The checksum was not among what the phase set out to explore. It was found in telling what a file costs to read.
- `TestPartSum` pins that the checksum goes by the bytes alone. With a part cut from where a call's bytes start,
  and with every part of a call given the sum of its first, the test fails.
- The marks that start a file of the cache went from 1 to 2, for the checksum, and that of a map's file to 3, for
  the mesh.
- `sphere.LoadMesh` and its test are gone, since nothing reads a mesh. `Mesh.Save` is `Mesh.WriteAll`, which the
  digest of a map and the pinned digests of the meshes are taken of, so both are what they were.
- `TestCache` already held a map that is read against the one that was generated, mesh and all. With the mesh of a
  region made a level coarser than it was, the test fails.
- The timing command no longer writes a mesh to a file of its own to time it read, which is a form of file that
  the program no longer has. It gives the work of making a mesh again beside the time.
- A region's map has its seasons in the cache only if the cache was given the map when it was generated. One that
  is generated only to be cut from is not kept, and neither are its seasons, and one that is asked for after that
  is kept without them. Either has them generated again when they are first asked for.
- Nothing asks for the seasons of a region yet but the tests and the timing command. Daily weather and street maps
  are to.
- The digest of a region's map no longer takes in its seasons, since the map no longer holds them. The timing
  command takes each region's digest of the map with its seasons put back, so that `-against` still says whether
  all that is generated is the same, and a digest is what it was before this phase. So that this costs nothing,
  its atlas keeps the seasons that each map gives up until the map is forgotten, which `Atlas.HoldSeasons` has it
  do. `Atlas.KeepSeasons` has a cache given the seasons as `Atlas.Keep` has it given a map, and the report has a
  row for them.
- The tests that work the climate of a region out again, for the year as the sum of its seasons and for what a
  cell's land loses to the air, are given the map with its seasons put back.
- `TestCache` pins that the seasons which an atlas reads from the cache are those that one with no cache generates
  again, and that nothing is generated for them. With the seasons not given to the cache, and with the two layers
  read into each other's place, the test fails.
- The estimate of what a region's map takes went from 216 to 148 bytes a cell with this, since `TestChildSizes`
  holds the estimate to within a quarter of what a map takes. A continent's stays at 216.
- The mark that starts a map's file went to 4, and a file of seasons starts with a mark of its own.
- `TestMapsAreGeneratedSeveralAtOnce` holds what a region on its way counts for. With a region counted as a
  continent is, the test fails.
- The mesh's IDs, edges and areas were counted in "What could be done about each" with what saves under a tenth,
  which they do not. That was found when the phase was closed, and Rich was asked then.
