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

	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
)

// generationPanel shows how a generation is going, with a button to cancel it, that there is no up-to-date map, with a
// button to generate one, or that the maps to be shown along with the map are on their way. It is empty when there is
// nothing to say.
type generationPanel struct {
	unison.Panel
	label    *unison.Label
	bar      *unison.ProgressBar
	cancel   *unison.Button
	generate *unison.Button
	focus    unison.Paneler
}

// newGenerationPanel creates an empty generationPanel. When the button that has the keyboard focus goes away, the focus
// goes to the given panel.
func newGenerationPanel(cancel, generate func(), focus unison.Paneler) *generationPanel {
	p := &generationPanel{
		label:    unison.NewLabel(),
		bar:      unison.NewProgressBar(1),
		cancel:   unison.NewButton(),
		generate: unison.NewButton(),
		focus:    focus,
	}
	p.Self = p
	p.bar.Accessibility.Name = i18n.Text("Generation progress")
	p.cancel.SetTitle(i18n.Text("Cancel"))
	p.cancel.ClickCallback = cancel
	p.generate.SetTitle(i18n.Text("Generate"))
	p.generate.ClickCallback = generate
	for _, child := range []unison.Paneler{p.label, p.bar, p.cancel, p.generate} {
		child.AsPanel().SetLayoutData(&unison.FlexLayoutData{VAlign: align.Middle})
	}
	return p
}

// height returns how tall the panel is when it is not empty.
func (p *generationPanel) height() float32 {
	_, size, _ := p.cancel.Sizes(geom.Size{})
	return size.Height
}

// showProgress shows the stage that is running and how much of the generation is done, from 0 to 1.
func (p *generationPanel) showProgress(stage string, fraction float64) {
	p.bar.SetCurrent(float32(fraction))
	p.show(stageText(stage), p.label, p.bar, p.cancel)
}

// showStopped shows why there is no up-to-date map.
func (p *generationPanel) showStopped(reason string) {
	p.show(reason, p.label, p.generate)
}

// showNeighbors shows that the maps to be shown beside the map are on their way, and how much of them there is, from 0
// to 1. There is no button to cancel them, since the Neighbors box of the toolbar does that.
func (p *generationPanel) showNeighbors(fraction float64) {
	p.bar.SetCurrent(float32(fraction))
	p.show(i18n.Text("Generating the neighbors…"), p.label, p.bar)
}

// showFiner shows that the maps that a view of a world calls for are on their way, and how much of them there is,
// from 0 to 1. There is no button to cancel them, since moving the view away does that.
func (p *generationPanel) showFiner(fraction float64) {
	p.bar.SetCurrent(float32(fraction))
	p.show(i18n.Text("Generating more detail…"), p.label, p.bar)
}

// showOverviews shows that the overviews that a view of a world calls for are being cut, and how many of all of them
// are left to cut. There is no button to cancel them.
func (p *generationPanel) showOverviews(left, all int) {
	p.bar.SetCurrent(float32(all-left) / float32(all))
	p.show(i18n.Text("Refining the far view: %d regions to go…", left), p.label, p.bar)
}

// clear empties the panel.
func (p *generationPanel) clear() {
	p.show("")
}

func (p *generationPanel) show(text string, children ...unison.Paneler) {
	same := slices.EqualFunc(p.Children(), children, func(has *unison.Panel, wanted unison.Paneler) bool {
		return has == wanted.AsPanel()
	})
	if same && p.label.String() == text {
		return
	}
	p.label.SetTitle(text)
	if !same {
		if wnd := p.Window(); wnd != nil && unison.AncestorOrSelf[*generationPanel](wnd.CurrentFocus()) == p {
			p.focus.AsPanel().RequestFocus()
		}
		p.RemoveAllChildren()
		for _, child := range children {
			p.AddChild(child)
		}
		p.SetLayout(&unison.FlexLayout{
			Columns:  max(len(children), 1),
			HSpacing: unison.StdHSpacing,
		})
	}
	p.MarkForLayoutRecursivelyUpward()
	p.MarkForRedraw()
}

// stageText returns what to call a stage of the generation, given its name.
func stageText(stage string) string {
	switch stage {
	case "":
		return i18n.Text("Generating…")
	case "tectonics":
		return i18n.Text("Generating the tectonic plates…")
	case "elevation":
		return i18n.Text("Generating the elevation…")
	case "temperature":
		return i18n.Text("Generating the temperature…")
	case "winds":
		return i18n.Text("Generating the winds…")
	case "precipitation":
		return i18n.Text("Generating the rainfall…")
	case "hydrology":
		return i18n.Text("Generating the rivers and lakes…")
	case "biomes":
		return i18n.Text("Generating the biomes…")
	case "partition":
		return i18n.Text("Generating the continents…")
	case "refine":
		return i18n.Text("Generating the terrain…")
	case "climate":
		return i18n.Text("Generating the climate…")
	case "regions":
		return i18n.Text("Generating the regions…")
	case "cities":
		return i18n.Text("Generating the cities…")
	case "highways":
		return i18n.Text("Generating the highways…")
	case "settlements":
		return i18n.Text("Generating the towns and villages…")
	case "roads":
		return i18n.Text("Generating the roads…")
	case "names":
		return i18n.Text("Generating the names…")
	default:
		return stage
	}
}
