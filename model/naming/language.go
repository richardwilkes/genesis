// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package naming

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/richardwilkes/genesis/model/seed"
)

const (
	minLetters = 4
	maxLetters = 11
	sonorants  = "lmnr"
)

// Language is a generated phonology: an inventory of sounds, the syllable shapes they may form and the spelling rules
// that turn them into Latin-alphabet names. It is safe for concurrent use.
type Language struct {
	spelling      *strings.Replacer
	onsets        []sound
	onsetClusters []sound
	vowels        []sound
	diphthongs    []sound
	codas         []sound
	finalClusters []sound
	endings       []syllable
	// lengths holds the relative odds of a name having one, two, three or four syllables.
	lengths [4]int
	// The odds of each optional feature, in percent.
	vowelStart   int
	onsetCluster int
	diphthong    int
	medialCoda   int
	finalCoda    int
	finalCluster int
	ending       int
	// doubles is whether a consonant may be doubled where two syllables meet.
	doubles bool
	seed    seed.Seed
}

type syllable struct {
	onset   string
	nucleus string
	coda    string
}

// New returns the language for the seed. The same seed always gives the same language.
func New(s seed.Seed) *Language {
	r := s.Rand()
	l := &Language{
		seed:       s,
		lengths:    [4]int{between(&r, 0, 8), between(&r, 30, 60), between(&r, 20, 60), between(&r, 0, 15)},
		vowelStart: between(&r, 5, 35),
		diphthong:  between(&r, 0, 20),
		ending:     between(&r, 30, 55),
		doubles:    chance(&r, 50),
	}
	inventory := make([]sound, 0, 16)
	for _, class := range consonants {
		inventory = append(inventory, choose(&r, class.sounds, between(&r, class.low, class.high))...)
	}
	l.onsets = skew(&r, inventory)
	l.vowels = choose(&r, vowels, between(&r, 3, 5))
	if chance(&r, 25) {
		l.vowels = append(l.vowels, choose(&r, rareVowels, 1)...)
	}
	l.vowels = skew(&r, l.vowels)
	l.diphthongs = pairs(&r, diphthongs, l.vowels, between(&r, 1, 4))
	if chance(&r, 60) {
		l.onsetCluster = between(&r, 5, 20)
		l.onsetClusters = pairs(&r, onsetClusters, inventory, between(&r, 2, 6))
	}
	l.chooseCodas(&r, inventory)
	l.spelling = chooseSpelling(&r, inventory)
	for range between(&r, 4, 6) {
		// Half of the endings share only a rhyme, such as -or, and the rest a whole syllable, such as -dor.
		end := l.syllable(&r, false, true)
		if chance(&r, 50) {
			end.onset = ""
		}
		l.endings = append(l.endings, end)
	}
	return l
}

// Seed returns the seed that the language is for, which New returns the same language for.
func (l *Language) Seed() seed.Seed {
	return l.seed
}

// chooseCodas decides how syllables may close: never, only with a sonorant, or with any suitable consonant.
func (l *Language) chooseCodas(r *seed.Rand, inventory []sound) {
	kind := r.Intn(6)
	if kind == 0 {
		// There are few open syllables to choose from, so use more of them to keep the names varied.
		l.lengths[2] += 40
		l.lengths[3] += 15
		return
	}
	sonorantOnly := kind <= 2
	for _, one := range inventory {
		if one.coda > 0 && (!sonorantOnly || strings.Contains(sonorants, one.text)) {
			l.codas = append(l.codas, sound{text: one.text, weight: one.coda})
		}
	}
	l.codas = skew(r, l.codas)
	l.medialCoda = between(r, 10, 45)
	l.finalCoda = between(r, 30, 85)
	if !sonorantOnly {
		l.finalCluster = between(r, 0, 35)
		l.finalClusters = pairs(r, finalClusters, inventory, between(r, 2, 5))
	}
}

// chooseSpelling returns the replacements that turn sounds into letters. Where several match, the first listed wins, so
// the exceptions to a replacement come before it.
func chooseSpelling(r *seed.Rand, inventory []sound) *strings.Replacer {
	rules := []string{"ks", "x"}
	switch r.Intn(5) {
	case 0:
		rules = append(rules, "kk", "cc", "kw", "qu", "ka", "ca", "ko", "co", "ku", "cu", "kl", "cl", "kr", "cr")
	case 1:
		rules = append(rules, "kh", "kh", "kw", "qu", "kl", "kl", "kr", "kr", "k", "q")
	}
	if chance(r, 20) {
		rules = append(rules, "sh", "x")
	}
	if chance(r, 20) {
		rules = append(rules, "ff", "ff", "ft", "ft", "f", "ph")
	}
	if chance(r, 25) && !has(inventory, "j") {
		// Only the glide y comes before a vowel, which tells it apart from the vowel y.
		for _, v := range []string{"a", "e", "o", "u"} {
			rules = append(rules, "y"+v, "j"+v)
		}
	}
	return strings.NewReplacer(rules...)
}

// Name returns the name the language gives the seed. The same language and seed always give the same name. Names have 4
// to 11 letters, of which only the first is a capital. The letters are those of ASCII, plus one accented vowel from
// Latin-1 in some languages.
func (l *Language) Name(s seed.Seed) string {
	r := s.Rand()
	for {
		if name := l.spelling.Replace(l.word(&r)); acceptable(name) {
			first, size := utf8.DecodeRuneInString(name)
			return string(unicode.ToUpper(first)) + name[size:]
		}
	}
}

// word returns a word made of sounds, before it is spelled.
func (l *Language) word(r *seed.Rand) string {
	count := l.syllableCount(r)
	var b strings.Builder
	var onset, coda string
	for i := range count {
		last := i == count-1
		next := l.syllable(r, i == 0, last)
		if last && i > 0 && chance(r, l.ending) {
			end := l.endings[r.Intn(len(l.endings))]
			if end.onset == "" {
				end.onset = next.onset
			}
			next = end
		}
		if i > 0 && next.onset == onset {
			// Consecutive syllables that start alike sound like stuttering.
			next.onset = l.otherOnset(r, onset)
		}
		b.WriteString(l.join(coda, next.onset))
		b.WriteString(next.onset)
		b.WriteString(next.nucleus)
		onset = next.onset
		coda = next.coda
	}
	b.WriteString(coda)
	return b.String()
}

// otherOnset returns a random single consonant that differs from the given onset.
func (l *Language) otherOnset(r *seed.Rand, onset string) string {
	for {
		if other := pick(r, l.onsets); other != onset {
			return other
		}
	}
}

func (l *Language) syllableCount(r *seed.Rand) int {
	total := 0
	for _, weight := range l.lengths {
		total += weight
	}
	n := r.Intn(total)
	for i, weight := range l.lengths {
		if n < weight {
			return i + 1
		}
		n -= weight
	}
	return len(l.lengths)
}

// syllable returns a random syllable. Only the first of a word may lack an onset, and only the last may end in a
// cluster.
func (l *Language) syllable(r *seed.Rand, first, last bool) syllable {
	var s syllable
	switch {
	case first && chance(r, l.vowelStart):
	case len(l.onsetClusters) > 0 && chance(r, l.onsetCluster):
		s.onset = pick(r, l.onsetClusters)
	default:
		s.onset = pick(r, l.onsets)
	}
	long := len(l.diphthongs) > 0 && chance(r, l.diphthong)
	if long {
		s.nucleus = pick(r, l.diphthongs)
	} else {
		s.nucleus = pick(r, l.vowels)
	}
	switch {
	case len(l.codas) == 0:
	case !last:
		if !long && chance(r, l.medialCoda) {
			s.coda = pick(r, l.codas)
		}
	case chance(r, l.finalCoda):
		if !long && len(l.finalClusters) > 0 && chance(r, l.finalCluster) {
			s.coda = pick(r, l.finalClusters)
		} else {
			s.coda = pick(r, l.codas)
		}
	}
	return s
}

// join returns the form the coda takes before the onset, which is nothing if the two cannot be said together.
func (l *Language) join(coda, onset string) string {
	switch {
	case coda == "":
		return ""
	case coda == onset:
		if l.doubles && len(coda) == 1 {
			return coda
		}
		return ""
	case strings.Contains(sonorants, coda):
		switch {
		case onset[0] == 's' && len(onset) > 1 && onset != "sh":
			return ""
		case coda == "n" && strings.IndexByte("pb", onset[0]) >= 0:
			return "m"
		case coda == "m" && strings.IndexByte("tdkgszjc", onset[0]) >= 0:
			return "n"
		}
		return coda
	case strings.Contains(sonorants, onset),
		onset == "t" && slices.Contains([]string{"s", "f", "sh", "kh", "k", "p"}, coda),
		(onset == "k" || onset == "p") && (coda == "s" || coda == "sh"):
		return coda
	default:
		return ""
	}
}

// acceptable returns whether a spelled word has a good length, no awkward, crude or stuttering run of letters and no
// letter repeated so often as to make it a tongue twister.
func acceptable(word string) bool {
	letters := []rune(word)
	if len(letters) < minLetters || len(letters) > maxLetters {
		return false
	}
	for i, letter := range letters {
		if i > 2 && letter == letters[i-2] && letters[i-1] == letters[i-3] {
			return false
		}
		limit := 2
		if strings.ContainsRune("aeiou", letter) {
			limit = 3
		}
		if strings.Count(word, string(letter)) > limit {
			return false
		}
		if i > 1 && letter == letters[i-1] && letter == letters[i-2] {
			return false
		}
	}
	holds := func(run string) bool { return strings.Contains(word, run) }
	return !slices.ContainsFunc(awkward, holds) && !slices.ContainsFunc(crude, holds)
}

// between returns a random number in [low, high].
func between(r *seed.Rand, low, high int) int {
	return low + r.Intn(high-low+1)
}

func chance(r *seed.Rand, percent int) bool {
	return r.Intn(100) < percent
}

// pickIndex returns the index of a random sound, favoring those with more weight.
func pickIndex(r *seed.Rand, from []sound) int {
	total := 0
	for _, one := range from {
		total += one.weight
	}
	n := r.Intn(total)
	for i, one := range from {
		if n < one.weight {
			return i
		}
		n -= one.weight
	}
	return len(from) - 1
}

func pick(r *seed.Rand, from []sound) string {
	return from[pickIndex(r, from)].text
}

// choose returns n different sounds, favoring those with more weight.
func choose(r *seed.Rand, from []sound, n int) []sound {
	from = slices.Clone(from)
	chosen := make([]sound, 0, n)
	for range n {
		i := pickIndex(r, from)
		chosen = append(chosen, from[i])
		from = slices.Delete(from, i, i+1)
	}
	return chosen
}

// skew returns the sounds with their weights changed at random, which gives a language its favorites.
func skew(r *seed.Rand, from []sound) []sound {
	from = slices.Clone(from)
	for i := range from {
		from[i].weight *= between(r, 1, 6)
	}
	return from
}

// pairs returns up to n of the candidates whose sounds are both in the inventory, with random weights.
func pairs(r *seed.Rand, candidates []pairing, inventory []sound, n int) []sound {
	var usable []sound
	for _, one := range candidates {
		if !has(inventory, one.first) {
			continue
		}
		for second := range strings.FieldsSeq(one.seconds) {
			if has(inventory, second) {
				usable = append(usable, sound{text: one.first + second, weight: 1})
			}
		}
	}
	return skew(r, choose(r, usable, min(n, len(usable))))
}

func has(inventory []sound, text string) bool {
	return slices.ContainsFunc(inventory, func(one sound) bool { return one.text == text })
}
