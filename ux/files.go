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
	"path/filepath"

	"github.com/richardwilkes/genesis/model/settings"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/unison"
)

// FileBackedDockable is a unison.Dockable whose content is saved in a file.
type FileBackedDockable interface {
	unison.Dockable
	unison.TabCloser
	// Name returns what the content is called, which the dockable's title may add to.
	Name() string
	// BackingFilePath returns the path of the file, or an empty string if the content has never been saved.
	BackingFilePath() string
	// Save writes the content to its file, first asking where that should be if saveAs is true or the content has never
	// been saved. Returns false if it was not saved, whether through a failure or because the user canceled.
	Save(saveAs bool) bool
}

// OpenFiles opens each of the files. Those that arrive before the workspace is ready are opened once it is.
func OpenFiles(filePaths []string) {
	if !Workspace.ready {
		Workspace.pendingFiles = append(Workspace.pendingFiles, filePaths...)
		return
	}
	for _, one := range filePaths {
		OpenFile(one)
	}
}

// OpenFile opens the file, or activates it if it is already open.
func OpenFile(filePath string) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to open\n%s", filePath), err)
		return
	}
	if d := LocateFileBackedDockable(absPath); d != nil {
		ActivateDockable(d)
		return
	}
	d, err := loadDockable(absPath)
	if err != nil {
		unison.ErrorDialogWithError(i18n.Text("Unable to open\n%s", absPath), err)
		return
	}
	settings.Global().AddRecentFile(absPath)
	saveSettings()
	DisplayNewDockable(d)
}

// LocateFileBackedDockable returns the open dockable for the file, or nil if there is none.
func LocateFileBackedDockable(filePath string) FileBackedDockable {
	for _, d := range AllDockables() {
		if fbd, ok := d.(FileBackedDockable); ok && fbd.BackingFilePath() == filePath {
			return fbd
		}
	}
	return nil
}

// attemptSaveIfModified asks whether to save the dockable if it has unsaved changes. Returns false if the user canceled
// or the save failed.
func attemptSaveIfModified(d FileBackedDockable) bool {
	if !d.Modified() {
		return true
	}
	question := i18n.Text("Save changes made to\n%s?", d.Name())
	if d.BackingFilePath() == "" {
		question = i18n.Text("Save\n%s?", d.Name())
	}
	switch unison.YesNoCancelDialog(question, "") {
	case unison.ModalResponseDiscard:
		return true
	case unison.ModalResponseOK:
		return d.Save(false)
	default:
		return false
	}
}

// chooseFilesToOpen asks the user for files to open, remembering the directory they are in under lastDirKey. Returns
// nil if the user canceled.
func chooseFilesToOpen(lastDirKey string) []string {
	dialog := unison.NewOpenDialog()
	dialog.SetAllowsMultipleSelection(true)
	dialog.SetResolvesAliases(true)
	dialog.SetAllowedExtensions(openableExtensions()...)
	dialog.SetCanChooseDirectories(false)
	dialog.SetCanChooseFiles(true)
	dialog.SetInitialDirectory(settings.Global().LastDir(lastDirKey))
	if !dialog.RunModal() {
		return nil
	}
	paths := dialog.Paths()
	if len(paths) != 0 {
		settings.Global().SetLastDir(lastDirKey, filepath.Dir(paths[0]))
		saveSettings()
	}
	return paths
}

// chooseFileToSave asks the user for the file to save to, which will have the given extension, remembering the
// directory it is in under lastDirKey. An empty initialDir means the one remembered. Returns false if the user
// canceled.
func chooseFileToSave(initialDir, initialName, extension, lastDirKey string) (string, bool) {
	if initialDir == "" {
		initialDir = settings.Global().LastDir(lastDirKey)
	}
	dialog := unison.NewSaveDialog()
	dialog.SetInitialDirectory(initialDir)
	dialog.SetAllowedExtensions(extension)
	dialog.SetInitialFileName(initialName)
	if !dialog.RunModal() {
		return "", false
	}
	filePath, ok := unison.ValidateSaveFilePath(dialog.Path(), extension, false)
	if !ok {
		return "", false
	}
	settings.Global().SetLastDir(lastDirKey, filepath.Dir(filePath))
	saveSettings()
	return filePath, true
}
