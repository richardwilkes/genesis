// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

// Command genpkg writes what the packaging of the application goes by: its icons, which show a world that the
// application generates, and packaging.yml.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/richardwilkes/genesis/early"
	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/genesis/model/sphere"
	"github.com/richardwilkes/genesis/ux"
	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/xos"
	"github.com/richardwilkes/toolbox/v3/xyaml"
	"github.com/richardwilkes/unison/cmd/upack/packager"
)

const (
	configPath    = "packaging.yml"
	iconsPath     = "pkgicons"
	appIconPath   = iconsPath + "/app.png"
	docIconSuffix = "_doc.png"
	// windowIconPath is where the icon that the application gives its windows is kept, fileIconPath the icon that it
	// gives the desktop for its files, and smallIconSize the size of both in pixels.
	windowIconPath = "ux/images/app-256.png"
	fileIconPath   = "ux/images/doc-256.png"
	smallIconSize  = 256
	// iconSize is the size of the app icon and of a document icon, in pixels.
	iconSize = 1024
	// iconSeed is the seed of the world that the icons show, and iconLatitude and iconLongitude are the point of it
	// that faces the viewer, in degrees.
	iconSeed      = "Genesis"
	iconLatitude  = 12
	iconLongitude = -62
)

// pageBytes holds the picture of a page that a document icon is drawn on.
//
//go:embed page.png
var pageBytes []byte

func main() {
	early.Configure()
	if fi, err := os.Stat(filepath.Dir(filepath.FromSlash(windowIconPath))); err != nil || !fi.IsDir() {
		xos.ExitWithMsg("must be run from the top-level directory of the repository")
	}
	cfg := buildConfig()
	world, err := gen.NewAtlas(spec.New(iconSeed, gen.Version)).Node(context.Background(), "", nil)
	xos.ExitIfErr(err)
	xos.ExitIfErr(writeIcons(".", cfg, world))
	xos.ExitIfErr(xyaml.Save(configPath, cfg))
}

// writeIcons writes, below a directory, the icons that a packaging configuration names and the smaller ones that the
// application gives its windows and gives the desktop for its files, each of them showing the given world.
func writeIcons(root string, cfg *packager.Config, world *gen.Map) error {
	facing := sphere.FromLatLon(iconLatitude, iconLongitude)
	app := appIcon(world, facing, iconSize)
	if err := writePNG(filepath.Join(root, filepath.FromSlash(cfg.AppIcon)), app); err != nil {
		return err
	}
	err := writePNG(filepath.Join(root, filepath.FromSlash(windowIconPath)), shrunk(app, iconSize/smallIconSize))
	if err != nil {
		return err
	}
	page, _, err := image.Decode(bytes.NewReader(pageBytes))
	if err != nil {
		return errs.Wrap(err)
	}
	doc := docIcon(page, world, facing)
	if err = writePNG(filepath.Join(root, filepath.FromSlash(fileIconPath)), shrunk(doc, iconSize/smallIconSize)); err != nil {
		return err
	}
	for _, one := range cfg.FileInfo {
		if one.Icon != "" {
			if err = writePNG(filepath.Join(root, filepath.FromSlash(one.Icon)), doc); err != nil {
				return err
			}
		}
	}
	return nil
}

func writePNG(dstPath string, img image.Image) (err error) {
	if err = os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return errs.Wrap(err)
	}
	var f *os.File
	if f, err = os.Create(dstPath); err != nil {
		return errs.Wrap(err)
	}
	defer func() {
		if closeErr := errs.Wrap(f.Close()); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	return errs.Wrap(png.Encode(f, img))
}

// buildConfig returns the packaging configuration of the application. early.Configure must have been called.
func buildConfig() *packager.Config {
	cfg := packager.Config{
		FullName:        xos.AppName,
		ExecutableName:  xos.AppCmdName,
		AppIcon:         appIconPath,
		Description:     ux.AppDescription(),
		CopyrightHolder: xos.CopyrightHolder,
		CopyrightYears:  xos.CopyrightYears(),
		Mac: packager.MacOnlyOpts{
			FinderAppName:             xos.AppName,
			AppID:                     xos.AppIdentifier,
			MinimumSystemVersionAMD64: "11.0",
			MinimumSystemVersionARM64: "11.0",
			CategoryUTI:               "public.app-category.role-playing-games",
			CodeSigning: packager.MacCodeSigning{
				Identity:    "Richard Wilkes",
				Credentials: "gcs-notary",
				Options:     []string{"runtime"},
			},
		},
	}
	for _, one := range ux.FileTypes() {
		extensions := make([]string, len(one.UTI.Extensions))
		for i, ext := range one.UTI.Extensions {
			extensions[i] = ext[1:]
		}
		conformsTo := make([]string, len(one.UTI.Parents))
		for i, parent := range one.UTI.Parents {
			conformsTo[i] = parent.UTI
		}
		cfg.FileInfo = append(cfg.FileInfo, &packager.FileData{
			Name:       one.Name,
			Icon:       iconsPath + "/" + extensions[0] + docIconSuffix,
			Role:       "Editor",
			Rank:       "Owner",
			UTI:        one.UTI.UTI,
			ConformsTo: conformsTo,
			Extensions: extensions,
			MimeTypes:  one.UTI.MimeTypes,
		})
	}
	return &cfg
}
