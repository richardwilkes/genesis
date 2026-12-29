// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"slices"
	"strings"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/behavior"
	"github.com/richardwilkes/unison/enums/check"
)

var _ KeyedDockable = &Inspector{}

// InspectorDockKey is the key the Inspector is recorded under in the workspace's layout.
const InspectorDockKey = "inspector"

const inspectorColumns = 3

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
	syncers     []func(s *spec.Spec, params *spec.Params, force bool)
	nodePanel   *unison.Panel // Only part of the content while a node is being edited
	nodeTitle   *unison.Label
	nameField   *inspectorField
	nameReset   *unison.Button
	population  *unison.Label
	variation   *unison.Label
	afresh      *unison.Button
	rerollReset *unison.Button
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

	for _, p := range numberParams() {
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
	i.nodePanel = newInspectorPanel()
	i.nodePanel.SetLayoutData(&unison.FlexLayoutData{
		HSpan:  inspectorColumns,
		HAlign: align.Fill,
		HGrab:  true,
	})
	i.nodeTitle = addInspectorHeading(i.nodePanel)

	nameTitle := i18n.Text("Name")
	i.nameField = i.newField(nameTitle, i18n.Text("Replaces the generated name"), nil, func(text string) {
		i.editNode(nameTitle, func(node *spec.Node) { node.Name = strings.TrimSpace(text) })
	})
	i.nameReset = newInspectorResetButton(nameTitle, func() {
		i.commit()
		i.editNode(nameTitle, func(node *spec.Node) { node.Name = "" })
	})
	addInspectorRow(i.nodePanel, nameTitle, i.nameField.Field, i.nameReset)

	i.population = unison.NewLabel()
	i.population.SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
	addInspectorRow(i.nodePanel, i18n.Text("Population"), i.population, unison.NewPanel())

	afreshTitle := i18n.Text("Generate Afresh")
	i.afresh = unison.NewButton()
	afresh := i.afresh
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
	i.variation = addInspectorRow(i.nodePanel, variationTitle, afresh, i.rerollReset)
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
	label := unison.NewLabel()
	label.Font = unison.EmphasizedSystemFont
	label.SetLayoutData(&unison.FlexLayoutData{HSpan: inspectorColumns})
	parent.AddChild(label)
	return label
}

func addInspectorRow(parent *unison.Panel, title string, control, extra unison.Paneler) *unison.Label {
	label := unison.NewLabel()
	label.SetTitle(title)
	label.SetLayoutData(&unison.FlexLayoutData{
		HAlign: align.End,
		VAlign: align.Middle,
	})
	parent.AddChild(label)
	parent.AddChild(control)
	parent.AddChild(extra)
	return label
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
	if path == spec.WorldPath {
		return
	}
	i.edit(title, func(s *spec.Spec) {
		node := s.Nodes[path]
		change(&node)
		s.SetNode(path, node)
	})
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
	if i.path == spec.WorldPath {
		if i.nodePanel.Parent() != nil {
			i.nameField.revert()
			if holdsFocus(i.nodePanel) {
				i.seedField.RequestFocus()
			}
			i.nodePanel.RemoveFromParent()
		}
		return
	}
	node := i.world.spec.Nodes[i.path]
	i.nodeTitle.SetTitle(i18n.Text("%s %s", i.path.Level().String(), i.path.ID()))
	i.nameField.Watermark = ""
	if place, ok := i.world.place(i.path); ok && node.Name == "" {
		i.nameField.Watermark = place.name
	}
	i.nameField.show(node.Name, force)
	i.nameReset.SetEnabled(node.Name != "")
	i.population.SetTitle(i.world.populationText(i.path))
	i.variation.SetTitle(i18n.Text("Variation %d", node.Reroll+1))
	// Until a region has a map of its own, only a continent has anything that another variation would change.
	i.afresh.SetEnabled(i.path.Level() == level.Continent)
	i.rerollReset.SetEnabled(node.Reroll != 0)
	if i.nodePanel.Parent() == nil {
		i.content.AddChild(i.nodePanel)
	}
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
