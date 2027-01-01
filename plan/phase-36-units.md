# Phase 36: measures shown in US customary units

Status: done

Goal: a setting has what Genesis shows of a world given in US customary units in place of metric ones. A world is
generated, held and saved in metric units whichever is chosen.

Taken from the [backlog](backlog.md) on 2026-12-31, where it was a setting that shows distances in miles.

## Approach

- `model/enums/units` has the two systems, metric and US customary, and how much of each metric unit there is to the
  US customary one that is shown in its place.
- The settings hold the system, which is metric unless another is chosen. The settings window has a popup menu for
  it, above the room for the map cache.
- The inspector goes by it: the planet's radius is in miles, to a thousandth of one, and the warming in degrees
  Fahrenheit. What is typed is turned into kilometers and degrees Celsius, which is what the spec holds.
- The line below a map goes by it: the elevation in whole feet, the temperature in degrees Fahrenheit to a tenth and
  the rainfall in inches a year to two decimal places.
- Choosing a system has the inspector make its controls again, and the row below each map sized again for the
  longest line that the map can give.

## Decided by Rich

Asked through the question dialog on 2026-12-31.

- The setting is a choice between metric and US customary units, and not of miles alone.
- In US customary units a distance is in miles, an elevation in feet, rainfall in inches to two decimal places and a
  temperature in degrees Fahrenheit.

## Tasks

- [x] `cmd/enumgen`, `model/enums/units`: the systems, and the sizes of the US customary units.
- [x] `model/settings`, `ux`: the setting, and its popup menu in the settings window.
- [x] `ux`: the inspector and the line below a map show their measures in the units of the setting.
- [x] Tests: a radius typed in miles is held in kilometers without stray digits, the radius at its limit is not
      refused as it is shown in miles, the radius of the Earth is shown to a thousandth of a mile, a warming typed in
      degrees Fahrenheit is held in degrees Celsius, and the line for a point gives feet, degrees Fahrenheit and
      inches. In the app, choosing US customary units saves the setting, puts the radius in miles in the inspector
      and the US customary units in the line below the map.
- [x] `plan/README.md` and `plan/design.md`: the units.

## Notes and deviations

- The backlog's entry was for distances in miles alone, and only for what is shown. Rich widened it to the choice
  of a system, with elevation, rainfall and temperature going by it too.
- The statistics of `-render -stats` stay metric. The command line loads no settings.
- A world parameter keeps its limits in its own units now, and not as they are shown, since the spec is held to
  them in those. What is typed is brought within them once it has been turned into the parameter's units, so a
  radius typed as the 31,068.56 miles that the limit is shown as is held as 50,000 km and not as a hair more. The
  limits are checked as they are shown, so that a parameter at a limit is not refused as it stands.
- A parameter that is set from a number in other units is rounded to 15 digits. Without that, a radius of 1,234.5
  miles is saved as 1986.7351680000002 km, and about one whole number of miles in four with such digits after it.
- The settings window is in `ux/settings_window.go`, and no longer in `ux/map_cache.go`, now that the map cache is
  not all that it sets.
- The inspector is made again when the units change, and not retitled in place: the title of a parameter is also
  the name of its field, of its reset button and of the edit that undo names.
- No test pins that the row below a map is sized again when the units change: the longest line that a map can give
  is about as long in either system, so a test would have little to tell them apart by.

## Verification

- `./build.sh -a` passes.
- With each of these taken out in turn, a test fails: the rounding to 15 digits, the limits being checked as they
  are shown, the radius in miles being shown to three places, a typed number being brought within the limits in
  the parameter's own units, the inspector being made again, the readout being told the units, and the setting
  being saved.
- Looked at in pictures of a headless session: the settings window with US Customary chosen, the inspector with
  "Radius (mi)" at 3958.756 and "Warming (°F)", and the line below the map with an elevation in feet, a temperature
  in °F and rainfall in in/year. The app was not run by hand.
