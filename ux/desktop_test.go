// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/richardwilkes/genesis/ux"
	"github.com/richardwilkes/genesis/ux/uxtest"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// identify gives the application the identity that it has when it is run, for the rest of a test.
func identify(t *testing.T) {
	t.Helper()
	uxtest.Swap(t, &xos.AppName, "Genesis")
	uxtest.Swap(t, &xos.AppCmdName, "genesis")
	uxtest.Swap(t, &xos.AppIdentifier, "com.trollworks.genesis")
}

// TestGoesByOwnName checks which executables may tell the desktop of themselves: the application's own, whatever the
// case of its name, and not one that a debugger or a test has built.
func TestGoesByOwnName(t *testing.T) {
	c := check.New(t)
	identify(t)
	for path, want := range map[string]bool{
		"/opt/genesis/genesis":      true,
		"/apps/Genesis.exe":         true,
		"/apps/genesis.EXE":         true,
		"/work/genesis/__debug_bin": false,
		"/tmp/go-build1/b001/exe/a": false,
		"/work/genesis/ux.test":     false,
		"/opt/genesis2":             false,
	} {
		c.Equal(want, ux.GoesByOwnName(path), path)
	}
}

// TestDesktopEntry checks what a Linux desktop needs of the entry: the class of the application's windows, without
// which a window manager does not know them as the entry's, the types of its files, and an Exec line that stays one
// argument whatever the path of the executable holds.
func TestDesktopEntry(t *testing.T) {
	c := check.New(t)
	identify(t)
	entry := ux.DesktopEntry("/opt/genesis/genesis")
	c.HasPrefix(entry, "[Desktop Entry]\n")
	c.Contains(entry, "\nStartupWMClass=com.trollworks.genesis\n")
	c.Contains(entry, "\nIcon=com.trollworks.genesis\n")
	c.Contains(entry, "\nName=Genesis\n")
	c.Contains(entry, "\nExec=\"/opt/genesis/genesis\" %F\n")
	var types strings.Builder
	for _, one := range ux.FileTypes() {
		types.WriteString(strings.Join(one.UTI.MimeTypes, ";") + ";")
	}
	c.NotEqual("", types.String())
	c.Contains(entry, "\nMimeType="+types.String()+"\n")
	c.Contains(ux.DesktopEntry("/a b/$HOME/100%/\"q\"/`x`/back\\slash"),
		"\nExec=\"/a b/\\\\$HOME/100%%/\\\\\"q\\\\\"/\\\\`x\\\\`/back\\\\\\\\slash\" %F\n")
}

// TestMimeInfo checks that each type of the application's files is told to a Linux desktop with the names that its
// files end in, without which no file would be taken for one, and with what it is a kind of.
func TestMimeInfo(t *testing.T) {
	c := check.New(t)
	var info struct {
		Types []struct {
			Type    string `xml:"type,attr"`
			Comment string `xml:"comment"`
			Parents []struct {
				Type string `xml:"type,attr"`
			} `xml:"sub-class-of"`
			Globs []struct {
				Pattern string `xml:"pattern,attr"`
			} `xml:"glob"`
		} `xml:"mime-type"`
	}
	c.NoError(xml.Unmarshal(ux.MimeInfo(), &info))
	types := ux.FileTypes()
	c.Equal(len(types), len(info.Types))
	for i, one := range types {
		c.Equal(one.UTI.MimeTypes[0], info.Types[i].Type)
		c.Equal(one.Name, info.Types[i].Comment)
		c.Equal(len(one.UTI.Extensions), len(info.Types[i].Globs))
		for k, ext := range one.UTI.Extensions {
			c.Equal("*"+ext, info.Types[i].Globs[k].Pattern)
		}
		c.Equal(1, len(info.Types[i].Parents))
		c.Equal("application/json", info.Types[i].Parents[0].Type)
	}
}

// TestUpdateLinuxDesktop checks that the icons, the entry and the types are written where a Linux desktop looks for
// them, that the program that keeps a cache is run when what it is of has changed and not otherwise, and that one
// that fails does not keep the rest from being written.
func TestUpdateLinuxDesktop(t *testing.T) {
	c := check.New(t)
	identify(t)
	dir := t.TempDir()
	const exePath = "/opt/genesis/genesis"
	hicolor := filepath.Join(dir, "icons", "hicolor")
	mimeDir := filepath.Join(dir, "mime")
	var ran []string
	// run stands in for the programs, each of which leaves its cache where the real one does.
	run := func(name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		switch name {
		case "gtk-update-icon-cache":
			return os.WriteFile(filepath.Join(args[len(args)-1], "icon-theme.cache"), nil, 0o600)
		case "update-mime-database":
			return os.WriteFile(filepath.Join(args[0], "mime.cache"), nil, 0o600)
		default:
			return nil
		}
	}
	appIcon := filepath.Join(hicolor, "256x256", "apps", "com.trollworks.genesis.png")
	icons := "gtk-update-icon-cache --force --ignore-theme-index " + hicolor
	mimes := "update-mime-database " + mimeDir
	onExe := "gio set " + exePath + " metadata::custom-icon file://" + filepath.ToSlash(appIcon)

	c.NoError(ux.UpdateLinuxDesktop(exePath, dir, run))
	c.Equal([]string{icons, mimes, onExe}, ran)
	for _, icon := range []string{appIcon, filepath.Join(hicolor, "256x256", "mimetypes", "application-x-genesis.png")} {
		data, err := os.ReadFile(icon)
		c.NoError(err)
		pic, err := png.DecodeConfig(bytes.NewReader(data))
		c.NoError(err, icon)
		c.Equal(256, pic.Width, icon)
	}
	entryPath := filepath.Join(dir, "applications", "com.trollworks.genesis.desktop")
	entry, err := os.ReadFile(entryPath)
	c.NoError(err)
	c.Equal(ux.DesktopEntry(exePath), string(entry))
	typesPath := filepath.Join(mimeDir, "packages", "com.trollworks.genesis.xml")
	types, err := os.ReadFile(typesPath)
	c.NoError(err)
	c.Equal(string(ux.MimeInfo()), string(types))

	// Nothing has changed, so no cache is made again.
	ran = nil
	c.NoError(ux.UpdateLinuxDesktop(exePath, dir, run))
	c.Equal([]string{onExe}, ran)

	// The types are gone, and the program that keeps their cache fails. The icon that went too is still put back.
	c.NoError(os.Remove(typesPath))
	c.NoError(os.Remove(appIcon))
	ran = nil
	failing := errors.New("no such luck")
	c.HasError(ux.UpdateLinuxDesktop(exePath, dir, func(name string, args ...string) error {
		if name == "gtk-update-icon-cache" {
			ran = append(ran, name)
			return failing
		}
		return run(name, args...)
	}))
	c.Equal([]string{"gtk-update-icon-cache", mimes, onExe}, ran)
	c.True(xos.FileExists(appIcon))
	c.True(xos.FileExists(typesPath))
}

// TestUpdateWindowsDesktop checks that Windows is told that a file of each of the application's types is opened by
// the executable with the file as its one argument, and has the icon that is written for it, and that telling it
// again changes nothing.
func TestUpdateWindowsDesktop(t *testing.T) {
	c := check.New(t)
	identify(t)
	dir := t.TempDir()
	const exePath = `C:\Program Files\Genesis\genesis.exe`
	registry := make(map[string]string)
	set := func(key, value string) (bool, error) {
		held, ok := registry[key]
		registry[key] = value
		return !ok || held != value, nil
	}
	changed, err := ux.UpdateWindowsDesktop(exePath, dir, set)
	c.NoError(err)
	c.True(changed)
	types := ux.FileTypes()
	c.Equal(4*len(types), len(registry))
	for _, one := range types {
		ext := one.UTI.Extensions[0]
		class := `Software\Classes\com.trollworks.genesis` + ext
		c.Equal("com.trollworks.genesis"+ext, registry[`Software\Classes\`+ext])
		c.Equal(one.Name, registry[class])
		c.Equal(`"C:\Program Files\Genesis\genesis.exe" "%1"`, registry[class+`\Shell\Open\Command`])
		icon, readErr := os.ReadFile(registry[class+`\DefaultIcon`])
		c.NoError(readErr)
		c.Equal(dir, filepath.Dir(registry[class+`\DefaultIcon`]))
		// An icon file starts with two zero bytes and then its kind, which is 1.
		c.True(bytes.HasPrefix(icon, []byte{0, 0, 1, 0}), "the icon is not an icon file")
	}
	changed, err = ux.UpdateWindowsDesktop(exePath, dir, set)
	c.NoError(err)
	c.False(changed)
}
