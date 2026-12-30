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
	"maps"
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
		"f3dd2102b8cebcd0", // tectonics
		"f5c5c36d7e4beeee", // elevation
		"a0e39d9c72eba560", // temperature
		"09fff23aa88f8b04", // winds
		"e248a41d4526dba7", // precipitation
		"d83d912994a11b10", // hydrology
		"eda370d8238adf66", // biomes
		"15a9db16c70fe910", // partition
		"393f7b1c15ef9024", // names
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
		// An empty list adds nothing, so that giving the maps of one level a layer does not change the digests of the
		// maps of another.
		if v.Len() != 0 {
			write(uint64(v.Len()))
		}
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

// stageDigests generates a node of the spec's world and returns the digest of its map after each stage.
func stageDigests(t *testing.T, s *spec.Spec, path spec.Path) []string {
	t.Helper()
	var digests []string
	watched := maps.Clone(pipelines)
	stages := make([]Stage, len(pipelines[path.Level()]))
	for i, stage := range pipelines[path.Level()] {
		stages[i] = Stage{Name: stage.Name, Run: func(ctx *StageCtx) error {
			err := stage.Run(ctx)
			digests = append(digests, digest(ctx.Map))
			return err
		}}
	}
	watched[path.Level()] = stages
	if _, err := newAtlas(s, watched).Node(t.Context(), path, nil); err != nil {
		t.Fatal(err)
	}
	return digests
}

func TestGenerationRepeats(t *testing.T) {
	c := check.New(t)
	s := smallWorld("golden")
	for _, path := range []spec.Path{spec.WorldPath, "c1"} {
		first := stageDigests(t, s, path)
		c.Equal(first, stageDigests(t, s, path))

		// How the work is shared out between goroutines makes no difference.
		previous := runtime.GOMAXPROCS(1)
		alone := stageDigests(t, s, path)
		runtime.GOMAXPROCS(previous)
		c.Equal(first, alone)
	}
}

// TestGoldenWorld fails when a change to generation alters the world a spec gives. If the change is meant, record the
// new digests here, and raise Version if worlds made with the old one may be in use.
func TestGoldenWorld(t *testing.T) {
	want, ok := golden[runtime.GOARCH]
	if !ok {
		t.Skipf("no digests are recorded for %s", runtime.GOARCH)
	}
	got := stageDigests(t, smallWorld("golden"), spec.WorldPath)
	for i, stage := range pipelines[level.World] {
		if i >= len(want) || got[i] != want[i] {
			t.Errorf("after the %s stage the digest is %q", stage.Name, got[i])
		}
	}
}
