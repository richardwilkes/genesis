// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package naming

// sound is a unit of speech and how often it is used relative to the others in its list. For a consonant, coda is its
// weight at the end of a syllable, with 0 for those that never go there.
type sound struct {
	text   string
	weight int
	coda   int
}

// consonants is the master inventory by class. A language takes from low to high sounds of each class, so that every
// language has some of the sounds that syllables are easily built from.
var consonants = []struct {
	sounds    []sound
	low, high int
}{
	{low: 1, high: 2, sounds: []sound{{"n", 9, 10}, {"m", 8, 5}}},
	{low: 1, high: 2, sounds: []sound{{"r", 9, 9}, {"l", 9, 8}}},
	{low: 3, high: 5, sounds: []sound{{"t", 9, 4}, {"k", 9, 4}, {"d", 7, 3}, {"b", 6, 1}, {"p", 5, 1}, {"g", 5, 1}}},
	{low: 2, high: 4, sounds: []sound{
		{"s", 9, 6},
		{"h", 5, 0},
		{"v", 5, 1},
		{"th", 4, 3},
		{"f", 4, 1},
		{"sh", 4, 3},
		{"z", 3, 2},
		{"kh", 2, 2},
	}},
	{low: 0, high: 2, sounds: []sound{{"y", 4, 0}, {"w", 4, 0}, {"j", 3, 0}, {"ch", 3, 1}}},
}

var vowels = []sound{{"a", 10, 0}, {"e", 8, 0}, {"i", 8, 0}, {"o", 7, 0}, {"u", 5, 0}}

// rareVowels are the letters of which some languages use one. All of them are in Latin-1.
var rareVowels = []sound{
	{"y", 8, 0},
	{"á", 2, 0},
	{"é", 2, 0},
	{"í", 2, 0},
	{"ó", 2, 0},
	{"ú", 2, 0},
	{"ä", 2, 0},
	{"ö", 3, 0},
	{"ü", 3, 0},
	{"å", 2, 0},
	{"â", 2, 0},
	{"ô", 2, 0},
	{"û", 2, 0},
}

// liquids are the sounds that most often follow another consonant at the start of a syllable.
const liquids = "l r"

// pairing lists the sounds, separated by spaces, that may follow the first one.
type pairing struct {
	first   string
	seconds string
}

var (
	diphthongs = []pairing{
		{"a", "a e i o u"},
		{"e", "a e i o"},
		{"i", "a e o"},
		{"o", "a i o u"},
		{"u", "a i"},
	}
	onsetClusters = []pairing{
		{"p", liquids},
		{"b", liquids},
		{"t", "r w"},
		{"d", "r w"},
		{"k", "l r w"},
		{"g", liquids},
		{"f", liquids},
		{"v", liquids},
		{"th", "r"},
		{"sh", "r"},
		{"s", "l m n p t k w"},
	}
	finalClusters = []pairing{
		{"n", "d t k g s th"},
		{"m", "p"},
		{"r", "n m k d t g s th"},
		{"l", "m d t k th"},
		{"s", "t k"},
		{"sh", "t"},
		{"f", "t"},
		{"k", "s"},
	}
)

// awkward lists the letter sequences no name may hold, because they are hard to say.
var awkward = []string{"yi", "iy", "yy", "ji", "wu", "uw", "ww", "jj", "hh"}

// crude lists the letter sequences no name may hold, because they would make it read as an insult or a joke in English.
var crude = []string{
	"anus", "boob", "butt", "cock", "crap", "cunt", "dick", "fag", "fuck", "fuk", "kunt", "nazi", "nigg", "piss", "poo",
	"puss", "rape", "shit", "slut", "turd", "whor",
}
