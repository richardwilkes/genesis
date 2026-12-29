# Genesis

Genesis is a desktop app that procedurally generates a whole planet and lets you drill down from the world to its
continents, regions and population centers. Output is reproducible from a seed plus any overrides you make, and
terrain, climate and biomes drive what gets generated.

Genesis is in early development. The [plan](plan/README.md) tracks what has been built and what comes next.

## Building

Genesis relies on [Unison](https://github.com/richardwilkes/unison) for the UI and OS integration, so its
[prerequisites](https://github.com/richardwilkes/unison/blob/main/README.md) apply here too. Once you have them, build
with `./build.sh`. Add `-h` to see the available options.

## License

Genesis is licensed under the [Mozilla Public License, version 2.0](LICENSE).
