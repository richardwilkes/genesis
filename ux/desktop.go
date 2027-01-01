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
	"bytes"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"image/png"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/ximage/ico"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// softwareClasses is where the registry of Windows keeps what a user's types of file are opened with.
const softwareClasses = `Software\Classes\`

// docIconBytes holds the icon of one of the application's files, which cmd/genpkg writes.
//
//go:embed images/doc-256.png
var docIconBytes []byte

// UpdateDesktop tells the desktop of a Linux or of a Windows machine of the application: that the files of its types
// are opened with it, and which icons it and they have. On macOS the application's bundle says as much. Only what has
// changed since the last time is written. An executable that goes by another name than the application's, such as
// one built for a debugger, tells the desktop nothing. What goes wrong is logged.
func UpdateDesktop() {
	if runtime.GOOS != xos.LinuxOS && runtime.GOOS != xos.WindowsOS {
		return
	}
	exePath, err := os.Executable()
	if err == nil {
		exePath, err = filepath.Abs(exePath)
	}
	if err != nil {
		errs.Log(errs.Wrap(err))
		return
	}
	if !goesByOwnName(exePath) {
		slog.Warn("the desktop is not told of an executable by another name", "path", exePath, "expected", xos.AppCmdName)
		return
	}
	if runtime.GOOS == xos.LinuxOS {
		err = updateLinuxDesktop(exePath, xos.AppDataDir(false), runDesktopTool)
	} else {
		var changed bool
		if changed, err = updateWindowsDesktop(exePath, xos.AppDataDir(true), setRegistryValue); changed {
			fileTypesChanged()
		}
	}
	if err != nil {
		errs.Log(err)
	}
}

// goesByOwnName reports whether an executable has the name of the application's command, in letters of either case
// and with or without the ending that Windows gives an executable.
func goesByOwnName(exePath string) bool {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(exePath)), ".exe") == strings.ToLower(xos.AppCmdName)
}

// updateLinuxDesktop writes what a Linux desktop goes by below the directory that holds a user's data: the icons of
// the application and of its files, the entry that starts it and the types of its files. See
// https://developer.gnome.org/documentation/guidelines/maintainer/integrating.html. A program that keeps a cache of
// one of those is run, through run, when what the cache is of has changed or the cache is not there. A step that
// fails does not keep the others from being taken.
func updateLinuxDesktop(exePath, dataDir string, run func(name string, args ...string) error) error {
	var failed []error
	hicolor := filepath.Join(dataDir, "icons", "hicolor")
	sized := filepath.Join(hicolor, "256x256")
	appIconPath := filepath.Join(sized, "apps", xos.AppIdentifier+".png")
	changed, err := writeChanged(appIconPath, appIconBytes)
	failed = append(failed, err)
	for _, info := range knownFileTypes() {
		var one bool
		name := strings.ReplaceAll(info.uti.MimeTypes[0], "/", "-") + ".png"
		one, err = writeChanged(filepath.Join(sized, "mimetypes", name), docIconBytes)
		failed = append(failed, err)
		changed = changed || one
	}
	if changed || !xos.FileExists(filepath.Join(hicolor, "icon-theme.cache")) {
		failed = append(failed, run("gtk-update-icon-cache", "--force", "--ignore-theme-index", hicolor))
	}

	entryPath := filepath.Join(dataDir, "applications", xos.AppIdentifier+".desktop")
	_, err = writeChanged(entryPath, []byte(desktopEntry(exePath)))
	failed = append(failed, err)

	mimeDir := filepath.Join(dataDir, "mime")
	changed, err = writeChanged(filepath.Join(mimeDir, "packages", xos.AppIdentifier+".xml"), mimeInfo())
	failed = append(failed, err)
	if changed || !xos.FileExists(filepath.Join(mimeDir, "mime.cache")) {
		failed = append(failed, run("update-mime-database", mimeDir))
	}

	// A Linux executable cannot hold an icon of its own. The file managers of GNOME show the one that this names for
	// it, wherever the executable has been moved to. KDE's has nothing of the kind.
	iconURI := (&url.URL{Scheme: "file", Path: appIconPath}).String()
	failed = append(failed, run("gio", "set", exePath, "metadata::custom-icon", iconURI))
	return errors.Join(failed...)
}

// desktopEntry returns the entry that starts the application from the menus of a Linux desktop and opens its files
// with it. StartupWMClass must be the class that unison gives the application's windows, which is its identifier, for
// a window manager to know them as the entry's.
func desktopEntry(exePath string) string {
	var mimeTypes strings.Builder
	for _, info := range knownFileTypes() {
		for _, one := range info.uti.MimeTypes {
			mimeTypes.WriteString(one)
			mimeTypes.WriteByte(';')
		}
	}
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Comment=%s
Exec=%s %%F
Icon=%s
MimeType=%s
Categories=Game;RolePlaying;
Keywords=world;planet;map;generator;rpg;roleplaying;
StartupWMClass=%s
Terminal=false
`, xos.AppName, AppDescription(), quotedForExec(exePath), xos.AppIdentifier, mimeTypes.String(), xos.AppIdentifier)
}

// quotedForExec returns a path as one argument of the Exec line of a desktop entry. Within the quotes a backslash
// comes before each character that the line would otherwise take for its own, and is itself doubled, as a backslash
// is in any text of an entry. A percent sign is doubled, since the line takes one for the start of a field code.
func quotedForExec(path string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, ch := range path {
		switch ch {
		case '\\':
			quoted.WriteString(`\\\\`)
		case '"', '`', '$':
			quoted.WriteString(`\\`)
			quoted.WriteRune(ch)
		case '%':
			quoted.WriteString("%%")
		default:
			quoted.WriteRune(ch)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}

// mimeInfo returns the types of the application's files as a Linux desktop is told of them, each with the names that
// its files end in and the types that it is a kind of.
func mimeInfo() []byte {
	var buffer bytes.Buffer
	text := func(s string) string {
		var escaped strings.Builder
		xml.EscapeText(&escaped, []byte(s)) //nolint:errcheck // Writing to a strings.Builder does not fail
		return escaped.String()
	}
	buffer.WriteString("<?xml version='1.0' encoding='UTF-8'?>\n")
	buffer.WriteString("<mime-info xmlns='http://www.freedesktop.org/standards/shared-mime-info'>\n")
	for _, info := range knownFileTypes() {
		fmt.Fprintf(&buffer, "  <mime-type type=\"%s\">\n", text(info.uti.MimeTypes[0]))
		fmt.Fprintf(&buffer, "    <comment>%s</comment>\n", text(info.name))
		for _, alias := range info.uti.MimeTypes[1:] {
			fmt.Fprintf(&buffer, "    <alias type=\"%s\"/>\n", text(alias))
		}
		for _, parent := range info.uti.Parents {
			if len(parent.MimeTypes) != 0 {
				fmt.Fprintf(&buffer, "    <sub-class-of type=\"%s\"/>\n", text(parent.MimeTypes[0]))
			}
		}
		for _, ext := range info.uti.Extensions {
			fmt.Fprintf(&buffer, "    <glob pattern=\"*%s\"/>\n", text(ext))
		}
		buffer.WriteString("  </mime-type>\n")
	}
	buffer.WriteString("</mime-info>\n")
	return buffer.Bytes()
}

// runDesktopTool runs one of the programs that a Linux desktop keeps its caches with. A desktop that does not have
// the program does without it.
func runDesktopTool(name string, args ...string) error {
	toolPath, err := exec.LookPath(name)
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			slog.Warn("the desktop has no "+name, "skipped", args)
			return nil
		}
		return errs.Wrap(err)
	}
	if out, runErr := exec.Command(toolPath, args...).CombinedOutput(); runErr != nil {
		return errs.NewWithCause(name+": "+string(out), runErr)
	}
	return nil
}

// updateWindowsDesktop tells Windows that the files of each of the application's types are opened with the
// executable, and writes the icon that they have into a directory. set gives a key of the user's registry its value
// and reports whether that changed it. Returns whether anything was changed.
func updateWindowsDesktop(exePath, iconDir string, set func(key, value string) (bool, error)) (bool, error) {
	icon, err := png.Decode(bytes.NewReader(docIconBytes))
	if err != nil {
		return false, errs.Wrap(err)
	}
	var data bytes.Buffer
	if err = ico.Encode(&data, icon); err != nil {
		return false, errs.Wrap(err)
	}
	changed := false
	for _, info := range knownFileTypes() {
		ext := info.uti.Extensions[0]
		iconPath := filepath.Join(iconDir, ext[1:]+".ico")
		one, writeErr := writeChanged(iconPath, data.Bytes())
		if writeErr != nil {
			return changed, writeErr
		}
		changed = changed || one
		// A name that a file ends in is given a class, and the class says what its files are called, which icon they
		// have and what opens them.
		class := softwareClasses + xos.AppIdentifier + ext
		for _, entry := range [][2]string{
			{softwareClasses + ext, xos.AppIdentifier + ext},
			{class, info.name},
			{class + `\DefaultIcon`, iconPath},
			{class + `\Shell\Open\Command`, `"` + exePath + `" "%1"`},
		} {
			if one, err = set(entry[0], entry[1]); err != nil {
				return changed, err
			}
			changed = changed || one
		}
	}
	return changed, nil
}

// writeChanged writes a file, and the directories that it is in, unless the file already holds the data. Returns
// whether it was written.
func writeChanged(path string, data []byte) (bool, error) {
	if held, err := os.ReadFile(path); err == nil && bytes.Equal(held, data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return false, errs.Wrap(err)
	}
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return false, errs.Wrap(err)
	}
	return true, nil
}
