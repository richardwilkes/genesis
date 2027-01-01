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
	"reflect"

	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/unison"
)

// maxUndoEdits is how many edits to a world can be undone.
const maxUndoEdits = 200

// specEditor makes undoable changes to a spec.
type specEditor struct {
	spec *spec.Spec
	undo *unison.UndoManager
	// changed is called after each change to the spec, including those made by undo and redo.
	changed func()
}

// edit has change alter the spec, as one edit with the given title. The spec is left as it was if that would make it
// invalid, in which case the reason is returned.
func (e *specEditor) edit(title string, change func(s *spec.Spec)) error {
	before := e.spec.Clone()
	after := e.spec.Clone()
	change(after)
	if err := after.Validate(); err != nil {
		return err
	}
	if reflect.DeepEqual(before, after) {
		return nil
	}
	e.undo.Add(&unison.UndoEdit[*spec.Spec]{
		EditName:   title,
		EditCost:   1,
		BeforeData: before,
		AfterData:  after,
		UndoFunc:   func(edit *unison.UndoEdit[*spec.Spec]) { e.apply(edit.BeforeData) },
		RedoFunc:   func(edit *unison.UndoEdit[*spec.Spec]) { e.apply(edit.AfterData) },
	})
	e.apply(after)
	return nil
}

// apply gives the spec the seed and overrides of another. The rest is about the file, which may have been saved since
// the other was recorded.
func (e *specEditor) apply(s *spec.Spec) {
	s = s.Clone()
	e.spec.Seed = s.Seed
	e.spec.World = s.World
	e.spec.Nodes = s.Nodes
	e.changed()
}
