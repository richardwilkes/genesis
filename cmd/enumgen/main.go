// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Command enumgen writes the *_gen.go enum sources from the allEnums table.
package main

//go:generate go run main.go

import (
	"bufio"
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/toolbox/v3/xstrings"
)

const (
	genSuffix  = "_gen.go"
	modulePath = "github.com/richardwilkes/genesis"
	// kindName is the name of an enum that its package's name already says the subject of.
	kindName = "kind"
)

//go:embed enum.go.tmpl
var enumTmplData string

// enumValue describes one value of an enum. Name is the constant's identifier and String its display name; each is
// derived from Key when empty.
type enumValue struct {
	Name   string
	Key    string
	String string
}

// enumInfo describes one enum to generate. The first value is the default and the zero value.
type enumInfo struct {
	Pkg    string
	Name   string
	Desc   string
	Values []*enumValue
}

var allEnums = []*enumInfo{
	{
		Pkg:  "model/enums/biome",
		Name: "biome",
		Desc: "identifies what covers a part of the world's surface",
		Values: []*enumValue{
			{Key: "ocean"},
			{Key: "sea_ice"},
			{Key: "lake"},
			{Key: "ice"},
			{Key: "tundra"},
			{Key: "alpine"},
			{Key: "taiga"},
			{Key: "temperate_forest"},
			{Key: "temperate_rainforest"},
			{Key: "grassland"},
			{Key: "shrubland"},
			{Key: "cold_desert"},
			{Key: "desert"},
			{Key: "savanna"},
			{Key: "tropical_seasonal_forest"},
			{Key: "tropical_rainforest"},
			{Key: "wetland"},
		},
	},
	{
		Pkg:  "model/enums/boundary",
		Name: kindName,
		Desc: "identifies how the plates on either side of a plate boundary move relative to each other",
		Values: []*enumValue{
			{Key: "none"},
			{Key: "convergent"},
			{Key: "divergent"},
			{Key: "transform"},
		},
	},
	{
		Pkg:  "model/enums/style",
		Name: "style",
		Desc: "identifies what a rendered map shows",
		Values: []*enumValue{
			{Key: "biome"},
			{Key: "elevation"},
			{Key: "temperature"},
			{Key: "precipitation"},
			{Key: "plates"},
		},
	},
	{
		Pkg:  "model/enums/overlay",
		Name: "overlay",
		Desc: "identifies something that can be drawn over a rendered map",
		Values: []*enumValue{
			{Key: "rivers"},
			{Key: "coastline"},
			{Key: "graticule"},
			{Key: "regions"},
			{Key: "cities"},
			{Key: "roads"},
		},
	},
	{
		Pkg:  "model/enums/level",
		Name: "level",
		Desc: "identifies a level of the world → continent → region → settlement hierarchy",
		Values: []*enumValue{
			{Key: "world"},
			{Key: "continent"},
			{Key: "region"},
			{Key: "settlement"},
		},
	},
	{
		Pkg:  "model/enums/settlement",
		Name: kindName,
		Desc: "identifies how large a place where people live is",
		Values: []*enumValue{
			{Key: "village"},
			{Key: "town"},
			{Key: "city"},
		},
	},
	{
		Pkg:  "model/enums/road",
		Name: kindName,
		Desc: "identifies how much of a road a way between two settlements is",
		Values: []*enumValue{
			{Key: "track"},
			{Key: "road"},
			{Key: "highway"},
		},
	},
	{
		Pkg:  "model/enums/units",
		Name: "system",
		Desc: "identifies the units that measures are shown in",
		Values: []*enumValue{
			{Key: "metric"},
			{Key: "us_customary", Name: "USCustomary", String: "US Customary"},
		},
	},
}

func main() {
	rootDir := flag.String("root", "", "The `dir`ectory at the root of the Genesis source tree. Defaults to the "+
		"nearest directory at or above the working directory that holds a go.mod")
	flag.Parse()
	root, err := findRepoRoot(*rootDir)
	xos.ExitIfErr(err)
	removeExistingGenFiles(root)
	for _, one := range allEnums {
		processEnumTemplate(root, one)
	}
}

// findRepoRoot returns the absolute path of the Genesis source tree root: dir if given, otherwise the nearest directory
// at or above the working directory holding a go.mod. Every generated file beneath the root is deleted before
// regenerating, so the root must hold the go.mod of the Genesis module itself.
func findRepoRoot(dir string) (string, error) {
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", errs.Wrap(err)
		}
		dir = wd
		for !xos.FileExists(filepath.Join(dir, "go.mod")) {
			parent := filepath.Dir(dir)
			if parent == dir {
				return "", errs.New("no go.mod found at or above " + wd)
			}
			dir = parent
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", errs.Wrap(err)
	}
	var module string
	if module, err = readModulePath(filepath.Join(dir, "go.mod")); err != nil {
		return "", err
	}
	if module != modulePath {
		return "", errs.New(dir + " holds module " + module + " rather than " + modulePath)
	}
	return dir, nil
}

// readModulePath returns the module path declared by the go.mod file at path.
func readModulePath(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", errs.Wrap(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"`"), nil
		}
	}
	return "", errs.New("no module directive in " + path)
}

// walkGenFiles calls fn with the slash-separated path, relative to rootDir, of every generated file in the source tree
// at rootDir. Dot-prefixed directories and directories holding a go.mod of their own are skipped: neither is part of
// this module's source.
func walkGenFiles(rootDir string, fn func(relPath string) error) error {
	return fs.WalkDir(os.DirFS(rootDir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			if path != "." && (strings.HasPrefix(d.Name(), ".") ||
				xos.FileExists(filepath.Join(rootDir, path, "go.mod"))) {
				return filepath.SkipDir
			}
		case strings.HasSuffix(d.Name(), genSuffix):
			return fn(path)
		}
		return nil
	})
}

// removeExistingGenFiles removes every generated file that walkGenFiles finds in the source tree at rootDir.
func removeExistingGenFiles(rootDir string) {
	xos.ExitIfErr(walkGenFiles(rootDir, func(relPath string) error {
		return os.Remove(filepath.Join(rootDir, relPath))
	}))
}

func processEnumTemplate(rootDir string, info *enumInfo) {
	data, err := generateEnumSource(info)
	if err != nil {
		if data == nil {
			xos.ExitIfErr(err)
		}
		// Write the unformatted source anyway, since seeing the bad output is what makes such a failure diagnosable.
		fmt.Println("unable to format source file: " + filepath.Join(info.Pkg, info.Name+genSuffix))
	}
	dir := filepath.Join(rootDir, info.Pkg)
	xos.ExitIfErr(os.MkdirAll(dir, 0o750))
	xos.ExitIfErr(os.WriteFile(filepath.Join(dir, info.Name+genSuffix), data, 0o640))
}

// generateEnumSource returns the content of the generated file for the given enum. If the generated source can't be
// formatted, the unformatted source is returned along with the error.
func generateEnumSource(info *enumInfo) ([]byte, error) {
	if len(info.Values) == 0 {
		return nil, errs.Newf("%s: no values", info.Pkg)
	}
	tmpl, err := template.New("enum.go.tmpl").Funcs(template.FuncMap{
		"fileLeaf":     filepath.Base,
		"toIdentifier": toIdentifier,
		"wrapComment":  wrapComment,
	}).Parse(enumTmplData)
	if err != nil {
		return nil, errs.Wrap(err)
	}
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated from \"enum.go.tmpl\" - DO NOT EDIT.\n\n")
	if err = tmpl.Execute(&buffer, info); err != nil {
		return nil, errs.Wrap(err)
	}
	var data []byte
	if data, err = format.Source(buffer.Bytes()); err != nil {
		return buffer.Bytes(), errs.Wrap(err)
	}
	return data, nil
}

// IDFor returns the identifier of the constant for v.
func (e *enumInfo) IDFor(v *enumValue) string {
	if v.Name != "" {
		return v.Name
	}
	return toIdentifier(v.Key)
}

// Label returns the enum's name as it is written in messages.
func (e *enumInfo) Label() string {
	return strings.ReplaceAll(e.Name, "_", " ")
}

// First returns the first value, which is also the default.
func (e *enumInfo) First() *enumValue {
	return e.Values[0]
}

// Last returns the last value.
func (e *enumInfo) Last() *enumValue {
	return e.Values[len(e.Values)-1]
}

// StringValue returns the display name of the value: String if set, otherwise Key with each word capitalized.
func (e *enumValue) StringValue() string {
	if e.String != "" {
		return e.String
	}
	words := strings.Split(e.Key, "_")
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

func toIdentifier(in string) string {
	var buffer strings.Builder
	useUpper := true
	for i, ch := range in {
		isUpper := ch >= 'A' && ch <= 'Z'
		isLower := ch >= 'a' && ch <= 'z'
		isDigit := ch >= '0' && ch <= '9'
		isAlpha := isUpper || isLower
		if i == 0 && !isAlpha {
			if !isDigit {
				continue
			}
			buffer.WriteString("_")
		}
		if isAlpha {
			if useUpper {
				buffer.WriteRune(unicode.ToUpper(ch))
			} else {
				buffer.WriteRune(unicode.ToLower(ch))
			}
			useUpper = false
		} else {
			if isDigit {
				buffer.WriteRune(ch)
			}
			useUpper = true
		}
	}
	return buffer.String()
}

func wrapComment(in string, cols int) string {
	return xstrings.Wrap("// ", in, cols)
}
