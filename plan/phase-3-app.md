# Phase 3: the app

Status: done

Goal: the unison app, with a world you can generate, view, edit, save and reopen, and the plumbing for drilling down.

See [design.md](design.md): "App", "Reuse" and "Verification".

## Tasks

Each task is one commit.

- [x] `model/settings`: app preferences, loaded at startup and saved on change.
- [x] `ux`: the workspace window with a navigator area and a document dock, menus and the about window, following
      `../gcs/ux/workspace.go`.
- [x] `ux`: the `.genesis` file type, with New World, Open, Save and Save As.
- [x] `ux`: the map dockable. Draw the rendered map, drag to pan, wheel to zoom, and show the hover readout.
- [x] `ux`: the dockable's toolbar, with the style popup, overlay toggles and zoom.
- [x] `ux`: background generation with a progress display and cancel, returning results through `unison.InvokeTask`.
- [x] `ux`: the navigator, listing open worlds and their continents.
- [x] `ux`: the inspector dockable, with the seed, a randomize button and the world parameters. Edits go through undo
      and regenerate the map.
- [x] `ux`: opening a child node in its own tab. Until phase 4 a continent tab shows the world map framed on that
      continent through the local projection.
- [x] `ux`: Export Image.
- [x] `ux/uxtest` and the headless tests for behavior that needs the real UI.
- [x] `model/render`, `ux`: a globe that can be turned, in every map tab. This was in the backlog and was asked for
      during the review.

## Done when

- Verification steps 1, 4 and 6 in the design pass.
- Rich has reviewed the world-level output, and his feedback is recorded below or in [backlog.md](backlog.md).

## Notes and deviations

- The settings file is `genesis_prefs.json` in the user's application data directory. As in GCS, a `-settings` flag
  names another file to use in its place.
- The about window has no icon, since the app has none yet, and dockables cannot be moved to windows of their own as
  they can in GCS.
- A world that has never been saved goes by its seed, both in its tab and as the file name Save offers. It counts as
  modified until it is saved, so closing it asks first, even if nothing in it has been changed: its seed is drawn at
  random, and closing it would lose it. At first it was closed without asking, as an unchanged new sheet is in GCS.
- Canceling a save prompt while quitting leaves every document open, where GCS may have closed some by then.
- The map's overlays are drawn into the cached picture along with the base layer, on the goroutine that makes it, not
  each time the panel is drawn. Outlining the coasts of a world 2800 pixels wide took a tenth of a second when drawn by
  the CPU, and the panel is drawn each time the mouse moves.
- A new picture is started as soon as the last one is done, even in the middle of a drag, so there is no wait for the
  gesture to pause. Only one is drawn at a time.
- The map stops at the date line, since the projection does. It does not wrap around.
- The readout gives the level of a lake's surface, not of its bed, and names the largest river that crosses the cell
  under the mouse.
- The style and overlays chosen in a toolbar are the defaults for every document opened afterward, whether new or from
  a file. The other documents that are already open keep theirs.
- Progress is shown in the status row below the map. The last map stays up while its replacement is generated, and also
  if that is canceled, in which case the row offers to generate it again.
- A file whose `gen_version` differs from `gen.Version` opens with a notice above the map that can be dismissed. Opening
  it does not count as a change, so closing it asks nothing, but Save is enabled, and any save records the current
  version.
- The navigator lists the worlds in order of their titles rather than of their tabs, and gives each continent's ID in a
  second column. Unison's tables only treat the space bar as a double-click, so the navigator adds the Enter key.
- Selecting a row of the navigator shows what it is for, which Rich asked for once the regions were in. The map of the
  active document is moved, or made smaller, only if it does not already show all of the node, so stepping through the
  rows of a map that is in view moves nothing but the line around what is selected. A row of another world brings that
  world's tab to the front first. The line is drawn each time the map is, not into its cached picture, so it shows at
  once when the view stays as it is. When the view has to change, neither the new view nor the line shows until there is
  a picture of that view, and then both do in the same redraw. At first the line and the old picture, moved to where the
  new one would be, showed at once and the new picture some time later, which Rich found jarring. Where a tab shows a
  coarser map than the one a region's line comes from, such as the world's, the line follows the finer coast and so
  parts from the one drawn.
- The inspector is docked to the right of the documents. A saved layout from before it existed is dropped for the
  default one.
- The inspector follows the document that last had the focus, so it stays put while the focus is in the inspector or
  the navigator. A document becoming active selects its row in the navigator, unless one of its continents already is,
  and the selected row decides which node's overrides the inspector shows.
- Text typed into the inspector becomes an edit with the Enter key, when its field loses the focus, and before a save
  or close. Until then, Undo discards it. A number out of range is brought to the nearest limit.
- A parameter given its default value has its override removed. Plates are the exception, since their default changes
  with the seed.
- The levels of detail offered are those that work with any continent and region levels the file gives, which the
  inspector does not show.
- Each edit holds a copy of the seed and overrides from before and after it. The rest of the spec is about the file, so
  undoing past a save does not bring back an older `gen_version`.
- Any edit regenerates the whole world, including a new name for a continent, which changes nothing else.
- The world's own name can be overridden in the file, but is not shown anywhere, so the inspector leaves it out.
- Until phase 4, generating a continent afresh only changes the names on it.
- A continent's tab starts with the style and overlays its world has at the time, and is placed after the world's tab
  and those of the world's other continents.
- Double-clicking opens a continent only from the world's own map, not from the tab of another continent.
- When its world is generated again, a continent's tab keeps its pan and zoom unless the continent's center or radius
  changed.
- Tabs for continents are not restored, so if one was active when the app was closed, its world is active the next time.
- Going back to a continent's tab from another part of the workspace selects the continent in the navigator again.
- A continent's center and radius, which frame its tab, now describe its mainland alone. With its islands counted, a
  continent that has a far-off island was framed so widely that its tab showed most of the globe.
- An exported image is transparent where there is no map, such as around the globe of a continent's tab. The name the
  dialog offers is the title of the tab.
- The headless tests write screenshots of what they are doing to the directory that `GENESIS_HEADLESS_CAPTURE_DIR`
  names, if it is set. What only the tests need from `ux` is in `ux/export_test.go`.
- Close acts on the active document, as Save does, so it works while the focus is in the navigator or the inspector.
- The line below the map goes on to further lines, broken between its parts, where its tab is too narrow for it. The
  row is as tall as the longest line the map could give needs, so the map does not change size as the mouse moves. While
  a generation's progress is shown beside it, the line has less room and may lose its last lines.
- The notice that a world is from another version of the generator also goes on to further lines in a narrow tab,
  broken between words.
- The Globe box in a tab's toolbar shows its map on a globe, in the orthographic projection, in place of the flat map.
  The choice is the default for documents opened afterward, as the style is, and a continent's tab starts as its world
  is.
- Dragging a globe turns it freely, by the shortest way that keeps what was grabbed under the mouse, so north may end
  up anywhere. Where the globe ends up depends on where the mouse is, not on the way it took. Dragging from beside the
  globe takes hold of its edge, which rolls it about the line of sight.
- A globe stays in the middle of its tab, so the wheel and the zoom buttons zoom about its middle rather than the mouse.
- Fit puts a globe back as it started, which for a world is facing where the equator crosses longitude 0, and for a
  continent is facing the continent and zoomed to it. Going from the flat map to the globe or back also starts afresh.
- A globe is drawn with an outline, which Export Image includes. While it is being dragged it is drawn with no more
  than a million pixels and stretched to fit, and drawn sharply once the mouse is let go.

## Verification

- Step 1: `./build.sh -a` passes.
- Step 4: the headless tests in `ux/workspace_test.go` do each thing the step lists, in a session without a screen. The
  application itself was run only to see that it starts, shows a world and quits cleanly.
- Rich finished his review on 2026-12-29. What it asked for, the globe and the wrapping of the lines above and below
  the map, is in the tasks and notes above.
- Step 6: `git status` is clean.
