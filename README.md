# Genesis

Genesis is a desktop app that procedurally generates a whole planet and lets you drill down from the world to its
continents, regions and population centers. Output is reproducible from a seed plus any overrides you make, and
terrain, climate and biomes drive what gets generated.

Genesis is in early development. The [plan](plan/README.md) tracks what has been built and what comes next.

## Building

Genesis relies on [Unison](https://github.com/richardwilkes/unison) for the UI and OS integration, so its
[prerequisites](https://github.com/richardwilkes/unison/blob/main/README.md) apply here too. Once you have them, build
with `./build.sh`. Add `-h` to see the available options.

`./build.sh -g` also packages what it builds, which on macOS makes `Genesis.app`. `./build.sh -d` makes a
distribution of the release that the `GENESIS_RELEASE` environment variable names: a signed and notarized disk image
on macOS, which needs [create-dmg](https://github.com/create-dmg/create-dmg) and the signing identity that
`packaging.yml` names, a zip on Windows and a tarball on Linux. `./build.sh -p` draws the icons again and writes
`packaging.yml`.

## On Linux and Windows

There is no installer for either. Each time Genesis starts it makes sure that the desktop of the user who runs it
knows of it: its launcher and its icons, and that `.genesis` files are opened with it.

## Drawing a map from the command line

Genesis can write a map of a world to a PNG file without opening a window. The world is either the one a seed
generates or the one saved in a `.genesis` file:

```
./genesis -render world.png -seed "my campaign"
./genesis -render temperature.png -style temperature -size 4096 world.genesis
./genesis -render continent.png -node c2 -overlays rivers,coastline,graticule -stats world.genesis
```

`-style` is one of biome, elevation, temperature, precipitation or plates. `-node` picks out a continent, largest
first from `c1`. `-stats` reports on what was generated. `-refined` draws the map as the application does, from the
maps of the continents in the picture, with the land of their regions as fine as a view that far in has it and their
cities, rivers and highways where the maps of their regions have them, which takes minutes for a whole world in place
of seconds. `./genesis -h` lists every option.

## License

Genesis is licensed under the [Mozilla Public License, version 2.0](LICENSE).
