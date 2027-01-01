// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/enums/settlement"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xstrings"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/behavior"
	"github.com/richardwilkes/unison/enums/check"
)

var _ KeyedDockable = &Inspector{}

// InspectorDockKey is the key the Inspector is recorded under in the workspace's layout.
const InspectorDockKey = "inspector"

const inspectorColumns = 3

// nodeKind says what the node being edited is, which decides what there is to edit.
type nodeKind int

const (
	noNode nodeKind = iota
	continentNode
	regionNode
	// generatedNode is a settlement that was generated, and placedNode one that the spec adds.
	generatedNode
	placedNode
)

// inspectorRow holds the panels of a row of the inspector: its title, its control and what follows that.
type inspectorRow struct {
	title   *unison.Label
	control unison.Paneler
	extra   unison.Paneler
}

// Inspector is the part of the workspace that edits the seed and parameters of the active world, and the overrides of
// the node of it that is selected in the navigator. It is empty when there is no such world.
type Inspector struct {
	unison.Panel
	scroll  *unison.ScrollPanel
	content *unison.Panel
	world   *WorldDockable // nil if there is none
	// path is that of the node being edited, or of the world if there is none.
	path      spec.Path
	seedField *inspectorField
	fields    []*inspectorField
	// syncers bring each of the controls for the world up to date.
	syncers   []func(s *spec.Spec, params *spec.Params, force bool)
	nodeTitle *unison.Label
	nodeKind  nodeKind // What kind of node the content has rows for
	// nodeRows holds the rows for each kind of node, in the order they are shown.
	nodeRows map[nodeKind][]inspectorRow
	// nodeShown holds the panels that are only part of the content while a node of the kind they are for is edited.
	nodeShown   []unison.Paneler
	nameField   *inspectorField
	nameReset   *unison.Button
	population  *unison.Label
	variation   *unison.Label
	rerollReset *unison.Button
	removed     *unison.CheckBox
	kind        *unison.PopupMenu[settlement.Kind]
	peopleField *inspectorField
	peopleReset *unison.Button
	latField    *inspectorField
	lonField    *inspectorField
}

// NewInspector creates a new Inspector.
func NewInspector() *Inspector {
	i := &Inspector{
		scroll:  unison.NewScrollPanel(),
		content: newInspectorPanel(),
	}
	i.Self = i
	i.content.SetBorder(unison.NewEmptyBorder(unison.StdInsets()))
	i.addWorldControls()
	i.addNodeControls()
	i.scroll.SetContent(i.content, behavior.HintedFill, behavior.Fill)
	i.scroll.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.Fill,
		VAlign: align.Fill,
		HGrab:  true,
		VGrab:  true,
	})
	i.SetLayout(&unison.FlexLayout{Columns: 1})
	installSaveHandlers(i.AsPanel(), activeWorld)
	return i
}

func newInspectorPanel() *unison.Panel {
	p := unison.NewPanel()
	p.SetLayout(&unison.FlexLayout{
		Columns:  inspectorColumns,
		HSpacing: unison.StdHSpacing,
		VSpacing: unison.StdVSpacing,
	})
	return p
}

func (i *Inspector) addWorldControls() {
	addInspectorHeading(i.content).SetTitle(i18n.Text("World"))

	seedTitle := i18n.Text("Seed")
	i.seedField = i.newField(seedTitle, i18n.Text("Any text. Everything random in the world comes from it."), nil,
		func(text string) { i.edit(seedTitle, func(s *spec.Spec) { s.Seed = text }) })
	randomizeTitle := i18n.Text("Randomize Seed")
	randomize := unison.NewButton()
	randomize.SetTitle(i18n.Text("Randomize"))
	setUpInspectorButton(randomize, randomizeTitle, i18n.Text("Choose another seed at random"), func() {
		i.commit()
		i.edit(randomizeTitle, func(s *spec.Spec) { s.Seed = seed.RandomText() })
	})
	addInspectorRow(i.content, seedTitle, i.seedField.Field, unison.NewPanel())
	addInspectorRow(i.content, "", randomize, unison.NewPanel())
	i.syncers = append(i.syncers, func(s *spec.Spec, _ *spec.Params, force bool) { i.seedField.show(s.Seed, force) })

	for _, p := range numberParams(settings.Global().Units) {
		field := i.newField(p.title, p.tip, p.problem,
			func(text string) { i.edit(p.title, func(s *spec.Spec) { p.change(s, text) }) })
		i.addParam(p.title, field.Field, p.isSet, func(w *spec.World) { p.set(w, nil) })
		i.syncers = append(i.syncers, func(_ *spec.Spec, params *spec.Params, force bool) {
			field.show(p.text(params), force)
		})
	}

	retrogradeTitle := i18n.Text("Retrograde")
	retrograde := unison.NewCheckBox()
	retrograde.Accessibility.Name = retrogradeTitle
	retrograde.Tooltip = unison.NewTooltipWithText(
		i18n.Text("Whether the planet spins the other way, which reverses the prevailing winds"),
	)
	retrograde.ClickCallback = func() {
		on := retrograde.State == check.On
		i.commit()
		i.edit(retrogradeTitle, func(s *spec.Spec) { setRetrograde(s, on) })
	}
	i.addParam(retrogradeTitle, retrograde, func(w *spec.World) bool { return w.Retrograde != nil },
		func(w *spec.World) { w.Retrograde = nil })
	i.syncers = append(i.syncers, func(_ *spec.Spec, params *spec.Params, _ bool) {
		retrograde.State = check.FromBool(params.Retrograde)
		retrograde.MarkForRedraw()
	})

	detailTitle := i18n.Text("Detail")
	detail := unison.NewPopupMenu[meshLevel]()
	detail.Accessibility.Name = detailTitle
	detail.Tooltip = unison.NewTooltipWithText(
		i18n.Text("How finely the world's map is divided. Each level takes four times as long to generate as the last."),
	)
	detail.ChoiceMadeCallback = func(_ *unison.PopupMenu[meshLevel], _ int, level meshLevel) {
		i.commit()
		i.edit(detailTitle, func(s *spec.Spec) { setMeshLevel(s, level) })
	}
	i.addParam(detailTitle, detail, func(w *spec.World) bool { return w.MeshLevel.World != nil },
		func(w *spec.World) { w.MeshLevel.World = nil })
	var levels []meshLevel
	i.syncers = append(i.syncers, func(s *spec.Spec, params *spec.Params, _ bool) {
		if now := meshLevels(s); !slices.Equal(now, levels) {
			levels = now
			detail.RemoveAllItems()
			detail.AddItem(levels...)
		}
		detail.Select(meshLevel(params.WorldMeshLevel))
	})
}

func (i *Inspector) addNodeControls() {
	i.nodeTitle = newInspectorHeading()

	nameTitle := i18n.Text("Name")
	rename := func(name string) {
		path := i.path
		i.edit(nameTitle, func(s *spec.Spec) { s.SetName(path, name) })
	}
	i.nameField = i.newField(nameTitle, i18n.Text("Replaces the generated name"), nil,
		func(text string) { rename(strings.TrimSpace(text)) })
	i.nameReset = newInspectorResetButton(nameTitle, func() {
		i.commit()
		rename("")
	})
	name := newInspectorRow(nameTitle, i.nameField.Field, i.nameReset)

	i.population = unison.NewLabel()
	i.population.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
	populationTitle := i18n.Text("Population")
	population := newInspectorRow(populationTitle, i.population, unison.NewPanel())

	afreshTitle := i18n.Text("Generate Afresh")
	afresh := unison.NewButton()
	afresh.SetTitle(afreshTitle)
	setUpInspectorButton(afresh, afreshTitle, i18n.Text("Generate another variation of this, leaving the rest of the world as it is"), func() {
		i.commit()
		i.editNode(afreshTitle, func(node *spec.Node) { node.Reroll++ })
	})
	variationTitle := i18n.Text("Variation")
	i.rerollReset = newInspectorResetButton(variationTitle, func() {
		i.commit()
		i.editNode(variationTitle, func(node *spec.Node) { node.Reroll = 0 })
	})
	variation := newInspectorRow(variationTitle, afresh, i.rerollReset)
	i.variation = variation.title

	add := unison.NewButton()
	addTitle := i18n.Text("Add Settlement")
	add.SetTitle(addTitle)
	setUpInspectorButton(add, addTitle,
		i18n.Text("Add a village at the middle of the region, which can then be moved and made a town or a city"),
		func() {
			if place, ok := i.world.place(i.path); ok {
				i.world.addSettlement(i.path, settlement.Village, place.center)
			}
		})

	removedTitle := i18n.Text("Removed")
	i.removed = unison.NewCheckBox()
	i.removed.Accessibility.Name = removedTitle
	i.removed.Tooltip = unison.NewTooltipWithText(i18n.Text("Whether the settlement is left out of the world"))
	i.removed.ClickCallback = func() {
		on := i.removed.State == check.On
		i.commit()
		i.editNode(removedTitle, func(node *spec.Node) { node.Removed = on })
	}

	kindTitle := i18n.Text("Type")
	i.kind = unison.NewPopupMenu[settlement.Kind]()
	i.kind.Accessibility.Name = kindTitle
	i.kind.Tooltip = unison.NewTooltipWithText(
		i18n.Text("How large a place it is. A city is on the map of its continent too."),
	)
	i.kind.AddItem(settlement.Kinds...)
	i.kind.ChoiceMadeCallback = func(_ *unison.PopupMenu[settlement.Kind], _ int, kind settlement.Kind) {
		i.commit()
		i.editPlaced(kindTitle, func(placed *spec.Placed) { placed.Kind = kind })
	}

	i.peopleField = i.newField(populationTitle,
		i18n.Text("How many people live there, which is a usual number for a place of its type unless given"),
		func(text string) string {
			if _, ok := parsePeople(text); !ok {
				return i18n.Text("Must be a whole number that is not negative")
			}
			return ""
		}, func(text string) {
			if people, ok := parsePeople(text); ok {
				i.editPlaced(populationTitle, func(placed *spec.Placed) { placed.Population = people })
			}
		})
	i.peopleReset = newInspectorResetButton(populationTitle, func() {
		i.commit()
		i.editPlaced(populationTitle, func(placed *spec.Placed) { placed.Population = 0 })
	})

	degrees := func(title, tip string, limit float64, field func(placed *spec.Placed) *float64) *inspectorField {
		return i.newField(title, tip, func(text string) string {
			switch value, ok := parseDegrees(text); {
			case !ok:
				return i18n.Text("Must be a number")
			case math.Abs(value) > limit:
				return i18n.Text("Must be from %s to %s", formatDegrees(-limit), formatDegrees(limit))
			default:
				return ""
			}
		}, func(text string) {
			if value, ok := parseDegrees(text); ok {
				value = min(max(value, -limit), limit)
				i.editPlaced(title, func(placed *spec.Placed) { *field(placed) = value })
			}
		})
	}
	latTitle := i18n.Text("Latitude (°)")
	i.latField = degrees(latTitle,
		i18n.Text("How far north it is, or south when negative. It stands on the land of its region nearest to there."),
		maxLatitude, func(placed *spec.Placed) *float64 { return &placed.Lat })
	lonTitle := i18n.Text("Longitude (°)")
	i.lonField = degrees(lonTitle, i18n.Text("How far east it is, or west when negative"), maxLongitude,
		func(placed *spec.Placed) *float64 { return &placed.Lon })

	remove := unison.NewButton()
	removeTitle := i18n.Text("Remove Settlement")
	remove.SetTitle(i18n.Text("Remove"))
	setUpInspectorButton(remove, removeTitle, i18n.Text("Take the settlement out of the world"),
		func() { i.world.removeSettlement(i.path) })

	i.nodeRows = map[nodeKind][]inspectorRow{
		continentNode: {name, population, variation},
		regionNode:    {name, population, variation, newInspectorRow("", add, unison.NewPanel())},
		generatedNode: {name, population, newInspectorRow(removedTitle, i.removed, unison.NewPanel())},
		placedNode: {
			name,
			newInspectorRow(kindTitle, i.kind, unison.NewPanel()),
			newInspectorRow(populationTitle, i.peopleField.Field, i.peopleReset),
			newInspectorRow(latTitle, i.latField.Field, unison.NewPanel()),
			newInspectorRow(lonTitle, i.lonField.Field, unison.NewPanel()),
			newInspectorRow("", remove, unison.NewPanel()),
		},
	}
}

func (i *Inspector) newField(title, tip string, problem func(text string) string, apply func(text string)) *inspectorField {
	f := newInspectorField(title, tip, problem, apply)
	i.fields = append(i.fields, f)
	return f
}

// addParam adds a row for a world parameter, with a button that removes its override.
func (i *Inspector) addParam(title string, control unison.Paneler, isSet func(w *spec.World) bool, clearParam func(w *spec.World)) {
	reset := newInspectorResetButton(title, func() {
		i.commit()
		i.edit(title, func(s *spec.Spec) { clearParam(&s.World) })
	})
	addInspectorRow(i.content, title, control, reset)
	i.syncers = append(i.syncers, func(s *spec.Spec, _ *spec.Params, _ bool) { reset.SetEnabled(isSet(&s.World)) })
}

func addInspectorHeading(parent *unison.Panel) *unison.Label {
	label := newInspectorHeading()
	parent.AddChild(label)
	return label
}

func newInspectorHeading() *unison.Label {
	label := unison.NewLabel()
	label.Font = unison.EmphasizedSystemFont
	label.SetLayoutData(&unison.FlexLayoutData{HSpan: inspectorColumns})
	return label
}

func addInspectorRow(parent *unison.Panel, title string, control, extra unison.Paneler) {
	row := newInspectorRow(title, control, extra)
	for _, one := range row.panels() {
		parent.AddChild(one)
	}
}

func newInspectorRow(title string, control, extra unison.Paneler) inspectorRow {
	label := unison.NewLabel()
	label.SetTitle(title)
	label.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.End,
		VAlign: align.Middle,
	})
	return inspectorRow{title: label, control: control, extra: extra}
}

func (r *inspectorRow) panels() []unison.Paneler {
	return []unison.Paneler{r.title, r.control, r.extra}
}

func newInspectorResetButton(title string, click func()) *unison.Button {
	button := unison.NewSVGButton(unison.CircledXSVG)
	setUpInspectorButton(button, i18n.Text("Reset %s", title), i18n.Text("Go back to the default"), click)
	return button
}

func setUpInspectorButton(button *unison.Button, name, tip string, click func()) {
	button.Accessibility.Name = name
	button.Tooltip = unison.NewTooltipWithText(tip)
	button.ClickCallback = click
	button.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
}

// edit makes an undoable change to the active world's spec.
func (i *Inspector) edit(title string, change func(s *spec.Spec)) {
	if i.world == nil {
		return
	}
	if err := i.world.editor.edit(title, change); err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to change\n%s", title), err)
		i.sync()
	}
}

// editNode makes an undoable change to the overrides of the node being edited.
func (i *Inspector) editNode(title string, change func(node *spec.Node)) {
	path := i.path
	if path == spec.WorldPath || path.Placed() {
		return
	}
	i.edit(title, func(s *spec.Spec) {
		node := s.Nodes[path]
		change(&node)
		s.SetNode(path, node)
	})
}

// editPlaced makes an undoable change to the settlement being edited, which is one that the spec adds.
func (i *Inspector) editPlaced(title string, change func(placed *spec.Placed)) {
	path := i.path
	i.edit(title, func(s *spec.Spec) {
		if placed := s.PlacedAt(path); placed != nil {
			change(placed)
		}
	})
}

// remake has the inspector make its controls again, which is how they come to go by the units that the settings now
// have. What has been typed and has yet to become an edit is made one first.
func (i *Inspector) remake() {
	i.commit()
	if holdsFocus(i.AsPanel()) {
		i.Window().SetFocus(nil)
	}
	i.content.RemoveAllChildren()
	i.fields = nil
	i.syncers = nil
	i.nodeShown = nil
	i.nodeKind = noNode
	i.addWorldControls()
	i.addNodeControls()
	i.world = nil // So that sync takes every control to be out of date
	i.sync()
}

// pending returns true if something has been typed that has yet to become an edit.
func (i *Inspector) pending() bool {
	return slices.ContainsFunc(i.fields, (*inspectorField).pending)
}

// commit makes an edit of what has been typed, if it has yet to become one.
func (i *Inspector) commit() {
	for _, field := range i.fields {
		field.commit()
	}
}

// revert discards what has been typed and has yet to become an edit. Returns false if there was nothing to discard.
func (i *Inspector) revert() bool {
	if !i.pending() {
		return false
	}
	for _, field := range i.fields {
		field.revert()
	}
	return true
}

// sync brings the controls up to date with the active world and the node of it that is selected in the navigator.
func (i *Inspector) sync() {
	world := activeWorld()
	path := spec.WorldPath
	if world != nil {
		path = Workspace.Navigator.selectedNode(world)
	}
	worldChanged := world != i.world
	nodeChanged := worldChanged || path != i.path
	i.world = world
	i.path = path
	if world == nil {
		if len(i.Children()) != 0 {
			i.revert()
			if holdsFocus(i.AsPanel()) {
				i.Window().SetFocus(nil)
			}
			i.RemoveAllChildren()
			i.MarkForRedraw()
		}
		return
	}
	params := world.spec.Params()
	for _, one := range i.syncers {
		one(world.spec, &params, worldChanged)
	}
	i.syncNode(nodeChanged)
	if len(i.Children()) == 0 {
		i.AddChild(i.scroll)
	}
	i.content.MarkForLayoutRecursivelyUpward()
	i.MarkForRedraw()
}

func (i *Inspector) syncNode(force bool) {
	placed := i.world.spec.PlacedAt(i.path)
	kind := noNode
	switch {
	case i.path.Level() == level.Continent:
		kind = continentNode
	case i.path.Level() == level.Region:
		kind = regionNode
	case placed != nil:
		kind = placedNode
	case i.path.Level() == level.Settlement && !i.path.Placed():
		kind = generatedNode
	}
	i.showNodeRows(kind)
	if kind == noNode {
		return
	}
	place, known := i.world.place(i.path)
	one, _ := i.world.settlement(i.path)
	what := i.path.Level().String()
	if kind == placedNode || kind == generatedNode && known {
		what = one.kind.String()
	}
	i.nodeTitle.SetTitle(i18n.Text("%s %s", what, i.path.ID()))
	given := i.world.spec.Name(i.path)
	i.nameField.Watermark = ""
	if known && given == "" {
		i.nameField.Watermark = place.name
	}
	i.nameField.show(given, force)
	i.nameReset.SetEnabled(given != "")
	switch kind {
	case placedNode:
		i.kind.Select(placed.Kind)
		i.peopleField.Watermark = ""
		if one.people != 0 {
			i.peopleField.Watermark = xstrings.CommaInt(one.people)
		}
		var people string
		if placed.Population != 0 {
			people = strconv.Itoa(placed.Population)
		}
		i.peopleField.show(people, force)
		i.peopleReset.SetEnabled(placed.Population != 0)
		i.latField.show(formatDegrees(placed.Lat), force)
		i.lonField.show(formatDegrees(placed.Lon), force)
	case generatedNode:
		i.population.SetTitle(i.world.populationText(i.path))
		i.removed.State = check.FromBool(i.world.spec.Nodes[i.path].Removed)
		i.removed.MarkForRedraw()
	default:
		node := i.world.spec.Nodes[i.path]
		i.population.SetTitle(i.world.populationText(i.path))
		i.variation.SetTitle(i18n.Text("Variation %d", node.Reroll+1))
		i.rerollReset.SetEnabled(node.Reroll != 0)
	}
}

// showNodeRows has the content hold the rows for a kind of node, in place of those for another.
func (i *Inspector) showNodeRows(kind nodeKind) {
	if kind == i.nodeKind {
		return
	}
	i.nodeKind = kind
	focused := func() bool {
		return slices.ContainsFunc(i.nodeShown, func(one unison.Paneler) bool { return holdsFocus(one.AsPanel()) })
	}
	hadFocus := focused()
	// What was typed into a field that goes away is dropped.
	for _, field := range []*inspectorField{i.nameField, i.peopleField, i.latField, i.lonField} {
		field.revert()
	}
	for _, one := range i.nodeShown {
		one.AsPanel().RemoveFromParent()
	}
	i.nodeShown = nil
	if kind != noNode {
		i.nodeShown = append(i.nodeShown, i.nodeTitle)
		for _, row := range i.nodeRows[kind] {
			i.nodeShown = append(i.nodeShown, row.panels()...)
		}
		for _, one := range i.nodeShown {
			i.content.AddChild(one)
		}
	}
	switch {
	case !hadFocus || focused():
	case kind == noNode:
		i.seedField.RequestFocus()
	default:
		i.nameField.RequestFocus()
	}
}

// maxLatitude and maxLongitude are how far from the equator and from longitude 0 a place can be, in degrees.
const (
	maxLatitude  = 90
	maxLongitude = 180
)

// parsePeople returns the number of people that a text stands for, which is none if it is empty. ok is false if it
// stands for no such number.
func parsePeople(text string) (people int, ok bool) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", "")
	if text == "" {
		return 0, true
	}
	people, err := strconv.Atoi(text)
	return people, err == nil && people >= 0
}

func parseDegrees(text string) (value float64, ok bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return value, err == nil && !math.IsNaN(value)
}

func formatDegrees(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// holdsFocus returns true if the panel or something within it has the keyboard focus of its window.
func holdsFocus(p *unison.Panel) bool {
	if wnd := p.Window(); wnd != nil {
		for focus := wnd.CurrentFocus(); focus != nil; focus = focus.Parent() {
			if focus.Is(p) {
				return true
			}
		}
	}
	return false
}

// DockKey implements KeyedDockable.
func (i *Inspector) DockKey() string {
	return InspectorDockKey
}

// TitleIcon implements unison.Dockable.
func (i *Inspector) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.MarkdownNoteSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable.
func (i *Inspector) Title() string {
	return i18n.Text("Inspector")
}

// Tooltip implements unison.Dockable.
func (i *Inspector) Tooltip() string {
	return ""
}

// Modified implements unison.Dockable.
func (i *Inspector) Modified() bool {
	return false
}
