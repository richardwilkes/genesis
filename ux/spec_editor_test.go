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
	"testing"

	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/unison"
)

func TestSpecEditor(t *testing.T) {
	c := check.New(t)
	// The world has a file, since one that has never been saved always counts as modified.
	d := &WorldDockable{spec: spec.New("demo", 1), path: "demo.genesis"}
	changes := 0
	e := specEditor{
		spec:    d.spec,
		undo:    unison.NewUndoManager(maxUndoEdits, func(err error) { c.NoError(err) }),
		changed: func() { changes++ },
	}
	d.savedData = d.data()

	c.NoError(e.edit("Plates", func(s *spec.Spec) { s.World.Plates = new(12) }))
	c.NoError(e.edit("Name", func(s *spec.Spec) { s.SetNode("c1", spec.Node{Name: "Ard"}) }))
	c.Equal(12, *d.spec.World.Plates)
	c.Equal("Ard", d.spec.Nodes["c1"].Name)
	c.Equal(2, changes)
	c.True(d.Modified())

	// Neither an invalid edit nor one that changes nothing leaves a trace.
	c.HasError(e.edit("Plates", func(s *spec.Spec) { s.World.Plates = new(0) }))
	c.NoError(e.edit("Plates", func(s *spec.Spec) { s.World.Plates = new(12) }))
	c.Equal(2, changes)
	c.Equal("Undo Name", e.undo.UndoTitle())

	e.undo.Undo()
	c.Equal(0, len(d.spec.Nodes))
	e.undo.Undo()
	c.Nil(d.spec.World.Plates)
	c.False(d.Modified(), "undone back to what was saved")

	e.undo.Redo()
	c.Equal(12, *d.spec.World.Plates)
	c.Equal(5, changes)

	// Saving records the version of the generator, which undoing an edit made before then must not take back.
	d.spec.GenVersion = 2
	d.savedData = d.data()
	e.undo.Undo()
	e.undo.Redo()
	c.False(d.Modified(), "redone back to what was saved")
}
