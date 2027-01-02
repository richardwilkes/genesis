// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package timing

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/richardwilkes/toolbox/v3/errs"
	"github.com/richardwilkes/toolbox/v3/i18n"
	"github.com/richardwilkes/toolbox/v3/xos"
)

// The units that a row gives its figure in. A row of unitDigest has a digest in place of a number.
const (
	unitSeconds   = "s"
	unitBytes     = "bytes"
	unitCellBytes = "bytes a cell"
	unitCells     = "cells"
	unitCores     = "cores"
	unitCount     = "count"
	unitDigest    = "digest"
)

// The measures of the rows that have a digest: of a map, of a picture and of a picture of the land alone.
const (
	measureMap     = "map"
	measurePicture = "picture"
	measureLand    = "land picture"
)

// rowsHeader is the first line of a file of rows.
const rowsHeader = "part\tsubject\tmeasure\tvalue\tunit"

// row is one figure of a report, as a file of rows has it.
type row struct {
	part    string
	subject string
	measure string
	unit    string
	// text is the figure of a row of unitDigest, and value that of any other.
	text  string
	value float64
	// detail is true for a figure of one map among many, which a comparison lists only if it is a digest.
	detail bool
}

func (r *row) key() string {
	return r.part + "\t" + r.subject + "\t" + r.measure
}

// report is what a run writes: its tables, as it comes to them, and the rows that it gathers meanwhile.
type report struct {
	out  io.Writer
	rows []row
}

// line writes a line of text.
func (r *report) line(text string) {
	fmt.Fprintln(r.out, text)
}

// figure adds a row that a comparison lists.
func (r *report) figure(part, subject, measure string, value float64, unit string) {
	r.rows = append(r.rows, row{part: part, subject: subject, measure: measure, value: value, unit: unit})
}

// time adds a row of how long something took.
func (r *report) time(part, subject, measure string, took time.Duration) {
	r.figure(part, subject, measure, took.Seconds(), unitSeconds)
}

// detail adds a row of one map among many.
func (r *report) detail(part, subject, measure string, value float64, unit string) {
	r.rows = append(r.rows, row{part: part, subject: subject, measure: measure, value: value, unit: unit, detail: true})
}

// digest adds a row of a digest, if there is one.
func (r *report) digest(part, subject, measure, digest string) {
	if digest != "" {
		r.rows = append(r.rows, row{part: part, subject: subject, measure: measure, text: digest, unit: unitDigest, detail: true})
	}
}

// save writes the rows to a file, a row to a line, with tabs between its part, its subject, its measure, its value and
// its unit.
func (r *report) save(path string) error {
	return xos.WriteSafeFile(path, func(w io.Writer) error {
		buffered := bufio.NewWriter(w)
		fmt.Fprintln(buffered, rowsHeader)
		for i := range r.rows {
			one := &r.rows[i]
			value := one.text
			if one.unit != unitDigest {
				value = strconv.FormatFloat(one.value, 'g', -1, 64)
			}
			fmt.Fprintf(buffered, "%s\t%s\t%s\n", one.key(), value, one.unit)
		}
		return buffered.Flush()
	})
}

// loadRows reads the rows that save wrote to a file, by their keys.
func loadRows(path string) (map[string]row, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errs.NewWithCause(path, err)
	}
	rows := make(map[string]row)
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" || line == rowsHeader {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, errs.New(i18n.Text("%s is not a file of rows that -rows wrote", path))
		}
		one := row{part: fields[0], subject: fields[1], measure: fields[2], unit: fields[4]}
		if one.unit == unitDigest {
			one.text = fields[3]
		} else if one.value, err = strconv.ParseFloat(fields[3], 64); err != nil {
			return nil, errs.New(i18n.Text("%s is not a file of rows that -rows wrote", path))
		}
		rows[one.key()] = one
	}
	return rows, nil
}

// against writes how the rows of the report compare with those of an earlier run, which came from the named file:
// each figure that both have as it was, as it is and by how much it changed, and then whether the maps and the
// pictures that both have are the same.
func (r *report) against(was map[string]row, name string) {
	r.line("")
	r.line(i18n.Text("Against %s", name))
	r.line("")
	t := table{left: 3}
	t.add(i18n.Text("Part"), i18n.Text("Subject"), i18n.Text("Measure"), i18n.Text("Was"), i18n.Text("Is"), i18n.Text("Change"))
	same := make(map[string]int)
	differing := make(map[string][]string)
	lacking := 0
	for i := range r.rows {
		one := &r.rows[i]
		old, ok := was[one.key()]
		switch {
		case !ok || old.unit != one.unit:
			if !one.detail || one.unit == unitDigest {
				lacking++
			}
		case one.unit == unitDigest:
			if old.text == one.text {
				same[one.measure]++
			} else {
				differing[one.measure] = append(differing[one.measure], one.subject)
			}
		case !one.detail:
			change := ""
			if old.value != 0 {
				change = fmt.Sprintf("%+.1f%%", 100*(one.value-old.value)/old.value)
			}
			t.add(one.part, one.subject, one.measure, formatted(old.value, one.unit), formatted(one.value, one.unit), change)
		}
	}
	t.write(r.out)
	r.line("")
	for _, kind := range []struct {
		measure string
		all     string
		some    string
	}{
		{measure: measureMap, all: i18n.Text("Maps: all %d are the same to the last bit."), some: i18n.Text("Maps: %d of %d differ: %s")},
		{
			measure: measurePicture, all: i18n.Text("Pictures: all %d are the same to the last bit."),
			some: i18n.Text("Pictures: %d of %d differ: %s"),
		},
		{
			measure: measureLand, all: i18n.Text("Pictures of the land alone: all %d are the same to the last bit."),
			some: i18n.Text("Pictures of the land alone: %d of %d differ: %s"),
		},
	} {
		differ := differing[kind.measure]
		switch total := same[kind.measure] + len(differ); {
		case total == 0:
		case len(differ) == 0:
			r.line(fmt.Sprintf(kind.all, total))
		default:
			r.line(fmt.Sprintf(kind.some, len(differ), total, strings.Join(differ, ", ")))
		}
	}
	if lacking != 0 {
		r.line(i18n.Text("%d figures of this run are not in %s.", lacking, name))
	}
}

// table is lines of cells, which are written in columns as wide as their widest cells.
type table struct {
	lines [][]string
	// left is how many of the first columns have their cells at the left of the column. Those of the rest are at the
	// right, as numbers are read. None is taken to be one.
	left int
}

func (t *table) add(cells ...string) {
	t.lines = append(t.lines, cells)
}

func (t *table) write(w io.Writer) {
	var widths []int
	for _, line := range t.lines {
		for i, cell := range line {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	for _, line := range t.lines {
		var text strings.Builder
		for i, cell := range line {
			pad := strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
			if i != 0 {
				text.WriteString("  ")
			}
			if i < max(t.left, 1) {
				text.WriteString(cell)
				text.WriteString(pad)
			} else {
				text.WriteString(pad)
				text.WriteString(cell)
			}
		}
		fmt.Fprintln(w, strings.TrimRight(text.String(), " "))
	}
}

// formatted returns a figure as a table shows it, given its unit.
func formatted(value float64, unit string) string {
	switch unit {
	case unitSeconds:
		return seconds(time.Duration(value * float64(time.Second)))
	case unitBytes:
		return byteCount(int64(value))
	case unitCellBytes, unitCores:
		return strconv.FormatFloat(value, 'f', 1, 64)
	case unitCells:
		return cellCount(value)
	default:
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
}

// seconds returns a length of time to about three figures.
func seconds(d time.Duration) string {
	switch s := d.Seconds(); {
	case s >= 100:
		return i18n.Text("%.0f s", s)
	case s >= 10:
		return i18n.Text("%.1f s", s)
	case s >= 1:
		return i18n.Text("%.2f s", s)
	case s >= 0.01:
		return i18n.Text("%.0f ms", 1000*s)
	case s >= 0.001:
		return i18n.Text("%.1f ms", 1000*s)
	default:
		return i18n.Text("%.2f ms", 1000*s)
	}
}

// cellCount returns a number of cells, in millions once there are that many.
func cellCount(cells float64) string {
	if cells >= 1e6 {
		return i18n.Text("%.2f M", cells/1e6)
	}
	text := strconv.FormatFloat(cells, 'f', 0, 64)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

// byteCount returns a number of bytes in the largest unit that it fills one of.
func byteCount(size int64) string {
	switch {
	case size >= 1<<30:
		return i18n.Text("%.2f GB", float64(size)/(1<<30))
	case size >= 1<<20:
		return i18n.Text("%.1f MB", float64(size)/(1<<20))
	case size >= 1<<10:
		return i18n.Text("%.1f KB", float64(size)/(1<<10))
	default:
		return i18n.Text("%d bytes", size)
	}
}

// spread holds lengths of time, of which it gives the mean and the extremes.
type spread []time.Duration

func (s spread) sum() time.Duration {
	var all time.Duration
	for _, one := range s {
		all += one
	}
	return all
}

func (s spread) mean() time.Duration {
	if len(s) == 0 {
		return 0
	}
	return s.sum() / time.Duration(len(s))
}

func (s spread) least() time.Duration {
	if len(s) == 0 {
		return 0
	}
	return slices.Min(s)
}

func (s spread) most() time.Duration {
	if len(s) == 0 {
		return 0
	}
	return slices.Max(s)
}

// under returns the length of time that the given share of them are no longer than.
func (s spread) under(share float64) time.Duration {
	if len(s) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(s))
	return sorted[min(int(share*float64(len(sorted))), len(sorted)-1)]
}
