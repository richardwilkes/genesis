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
	"github.com/richardwilkes/toolbox/v3/geom"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

var _ KeyedDockable = &Navigator{}

// NavigatorDockKey is the key the Navigator is recorded under in the workspace's layout.
const NavigatorDockKey = "navigator"

// Navigator is the part of the workspace for finding your way around the open worlds. It is empty for now.
type Navigator struct {
	unison.Panel
}

// NewNavigator creates a new Navigator.
func NewNavigator() *Navigator {
	n := &Navigator{}
	n.Self = n
	return n
}

// DockKey implements KeyedDockable.
func (n *Navigator) DockKey() string {
	return NavigatorDockKey
}

// TitleIcon implements unison.Dockable.
func (n *Navigator) TitleIcon(suggestedSize geom.Size) unison.Drawable {
	return &unison.DrawableSVG{
		SVG:  unison.CircledChevronRightSVG,
		Size: suggestedSize,
	}
}

// Title implements unison.Dockable.
func (n *Navigator) Title() string {
	return i18n.Text("Navigator")
}

// Tooltip implements unison.Dockable.
func (n *Navigator) Tooltip() string {
	return ""
}

// Modified implements unison.Dockable.
func (n *Navigator) Modified() bool {
	return false
}
