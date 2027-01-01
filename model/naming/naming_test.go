// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package naming_test

import (
	"strings"
	"testing"

	"github.com/richardwilkes/genesis/model/naming"
	"github.com/richardwilkes/genesis/model/seed"
	"github.com/richardwilkes/toolbox/v3/check"
)

// firstNames returns the first n names of the language made from the seed.
func firstNames(s seed.Seed, n int) []string {
	l := naming.New(s)
	names := make([]string, n)
	for i := range names {
		names[i] = l.Name(s.DeriveN(uint64(i)))
	}
	return names
}

// TestNamesAreStable pins the names of fixed languages. A changed algorithm would silently rename places in every
// world.
func TestNamesAreStable(t *testing.T) {
	c := check.New(t)
	for _, tc := range []struct {
		seed string
		want string
	}{
		{seed: "demo", want: "Sike Tadal Tiral Sidresi Natal Itekirs Dredori Darak"},
		{seed: "delta", want: "Thospumachú Ulúlmos Kulup Vamlil Chosa Temoos Súbimump Thaketul"},
		{seed: "north", want: "Nitekrar Dunoadun Thal Orthoana Aroanekri Anoaloar Inqoatedin Thirnoaloar"},
	} {
		c.Equal(tc.want, strings.Join(firstNames(seed.New(tc.seed), 8), " "), tc.seed)
	}
}

// TestNamesAreWellFormed checks what Name documents, and that no letter comes three times in a row and no name reads as
// something crude.
func TestNamesAreWellFormed(t *testing.T) {
	c := check.New(t)
	const (
		accented = "áéíóúäöüåâôû"
		lower    = "abcdefghijklmnopqrstuvwxyz" + accented
	)
	upper := strings.ToUpper(lower)
	for i := range 1000 {
		var accent rune
		for _, name := range firstNames(seed.New("form").DeriveN(uint64(i)), 50) {
			for _, crude := range []string{"boob", "fuk", "poo", "shit"} {
				c.False(strings.Contains(strings.ToLower(name), crude), "%s", name)
			}
			letters := []rune(name)
			c.True(len(letters) >= 4 && len(letters) <= 11, "length of %s", name)
			c.True(strings.ContainsRune(upper, letters[0]), "capital of %s", name)
			for j, letter := range letters {
				c.True(j == 0 || strings.ContainsRune(lower, letter), "letters of %s", name)
			}
			letters = []rune(strings.ToLower(name))
			for j, letter := range letters {
				c.False(j > 1 && letter == letters[j-1] && letter == letters[j-2], "triple letter in %s", name)
				if strings.ContainsRune(accented, letter) {
					c.True(accent == 0 || accent == letter, "second accented vowel in %s", name)
					accent = letter
				}
			}
		}
	}
}

// TestLanguagesDiffer checks that languages share almost no names and that each has plenty of its own.
func TestLanguagesDiffer(t *testing.T) {
	c := check.New(t)
	const languages = 40
	owner := make(map[string]int)
	shared := 0
	for i := range languages {
		names := firstNames(seed.New("differ").DeriveN(uint64(i)), 300)
		for _, name := range names[:50] {
			if other, ok := owner[name]; ok && other != i {
				shared++
			}
			owner[name] = i
		}
		distinct := make(map[string]bool)
		for _, name := range names {
			distinct[name] = true
		}
		c.True(len(distinct) >= 250, "language %d has only %d names in 300, such as %s", i, len(distinct), names[0])
	}
	c.True(shared <= languages, "%d names are shared between languages", shared)
}
