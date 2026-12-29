// Copyright (c) 2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gen

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"math"
	"reflect"
	"runtime"
	"testing"

	"github.com/richardwilkes/genesis/model/enums/level"
	"github.com/richardwilkes/genesis/model/spec"
	"github.com/richardwilkes/toolbox/v3/check"
)

// golden holds, for each processor architecture, the digest of the world of the seed "golden" after each stage. The
// architectures differ in the last bit of some results, such as where one of them fuses a multiply into an add.
var golden = map[string][]string{
	"arm64": {
		"13d465e7ccc2921a", // tectonics
		"de9aaf410c62e01d", // elevation
		"b7cd51c66dcd948c", // temperature
		"0987396364051945", // winds
		"cb6d6e0ac568f580", // precipitation
		"aaace623f1ad9eb4", // hydrology
		"e2e81467b667a7b1", // biomes
		"e9dd71462a2be541", // partition
		"49ba40d1b5d3f171", // names
	},
}

// digest returns a hash of everything a map holds other than through a pointer. What it holds through one, its mesh
// and its languages, is made from values that are hashed.
func digest(m *Map) string {
	h := sha256.New()
	digestValue(h, reflect.ValueOf(m).Elem())
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func digestValue(h hash.Hash, v reflect.Value) {
	var number [8]byte
	write := func(bits uint64) {
		binary.LittleEndian.PutUint64(number[:], bits)
		h.Write(number[:])
	}
	switch v.Kind() {
	case reflect.Pointer:
	case reflect.Struct:
		for _, field := range v.Fields() {
			digestValue(h, field)
		}
	case reflect.Slice, reflect.Array:
		write(uint64(v.Len()))
		for i := range v.Len() {
			digestValue(h, v.Index(i))
		}
	case reflect.String:
		write(uint64(v.Len()))
		h.Write([]byte(v.String()))
	case reflect.Float64:
		write(math.Float64bits(v.Float()))
	case reflect.Int, reflect.Int8, reflect.Int32, reflect.Int64:
		write(uint64(v.Int()))
	case reflect.Uint8, reflect.Uint32, reflect.Uint64:
		write(v.Uint())
	case reflect.Bool:
		if v.Bool() {
			write(1)
		} else {
			write(0)
		}
	default:
		panic("digest cannot hash a " + v.Kind().String())
	}
}

// stageDigests generates the world of the spec and returns the digest of its map after each stage.
func stageDigests(t *testing.T, s *spec.Spec) []string {
	t.Helper()
	var digests []string
	stages := make([]Stage, len(pipelines[level.World]))
	for i, stage := range pipelines[level.World] {
		stages[i] = Stage{Name: stage.Name, Run: func(ctx *StageCtx) error {
			err := stage.Run(ctx)
			digests = append(digests, digest(ctx.Map))
			return err
		}}
	}
	if _, err := newAtlas(s, map[level.Level][]Stage{level.World: stages}).Node(t.Context(), spec.WorldPath, nil); err != nil {
		t.Fatal(err)
	}
	return digests
}

func TestGenerationRepeats(t *testing.T) {
	c := check.New(t)
	s := smallWorld("golden")
	first := stageDigests(t, s)
	c.Equal(first, stageDigests(t, s))

	// How the work is shared out between goroutines makes no difference.
	previous := runtime.GOMAXPROCS(1)
	alone := stageDigests(t, s)
	runtime.GOMAXPROCS(previous)
	c.Equal(first, alone)
}

// TestGoldenWorld fails when a change to generation alters the world a spec gives. If the change is meant, record the
// new digests here, and raise Version if worlds made with the old one may be in use.
func TestGoldenWorld(t *testing.T) {
	want, ok := golden[runtime.GOARCH]
	if !ok {
		t.Skipf("no digests are recorded for %s", runtime.GOARCH)
	}
	got := stageDigests(t, smallWorld("golden"))
	for i, stage := range pipelines[level.World] {
		if i >= len(want) || got[i] != want[i] {
			t.Errorf("after the %s stage the digest is %q", stage.Name, got[i])
		}
	}
}
