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
	"context"
	"testing"

	"github.com/richardwilkes/genesis/model/gen"
	"github.com/richardwilkes/toolbox/v3/check"
)

// TestGeneratorDropsWhatIsNoLongerWanted verifies that only the generation that is current when its result arrives gets
// to deliver it, and that the others have their contexts canceled.
func TestGeneratorDropsWhatIsNoLongerWanted(t *testing.T) {
	for _, tc := range []struct {
		name string
		// next is what happens after the result of the first generation is ready and before it arrives.
		next func(g *generator[*gen.Map], second func(context.Context, gen.Progress) (*gen.Map, error))
		// posts is how many tasks that posts, and canceled whether it cancels the first generation.
		posts    int
		canceled bool
		want     []string
	}{
		{
			name: "current",
			next: func(*generator[*gen.Map], func(context.Context, gen.Progress) (*gen.Map, error)) {},
			want: []string{"progress first", "done first"},
		},
		{
			name:     "canceled",
			next:     func(g *generator[*gen.Map], _ func(context.Context, gen.Progress) (*gen.Map, error)) { g.cancel() },
			canceled: true,
		},
		{
			name: "superseded",
			next: func(g *generator[*gen.Map], second func(context.Context, gen.Progress) (*gen.Map, error)) {
				g.start(second)
			},
			posts:    2,
			canceled: true,
			want:     []string{"progress second", "done second"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := check.New(t)
			posted := make(chan func(), 4)
			var got []string
			g := &generator[*gen.Map]{
				post:     func(f func()) { posted <- f },
				progress: func(stage string, _ float64) { got = append(got, "progress "+stage) },
				done:     func(m *gen.Map, _ error) { got = append(got, "done "+m.Name) },
			}
			var firstCtx context.Context
			work := func(name string) func(context.Context, gen.Progress) (*gen.Map, error) {
				return func(ctx context.Context, progress gen.Progress) (*gen.Map, error) {
					if name == "first" {
						firstCtx = ctx
					}
					progress("", name, 0.5)
					return &gen.Map{Name: name}, nil
				}
			}
			g.start(work("first"))
			tasks := make([]func(), 0, 4)
			tasks = append(tasks, <-posted, <-posted)
			tc.next(g, work("second"))
			c.Equal(tc.canceled, firstCtx.Err() != nil)
			for range tc.posts {
				tasks = append(tasks, <-posted)
			}
			for _, task := range tasks {
				task()
			}
			c.Equal(tc.want, got)
		})
	}
}

// TestGeneratorProgressKeepsOnlyTheLatest verifies that a generation reporting faster than the UI thread runs does not
// fill its queue.
func TestGeneratorProgressKeepsOnlyTheLatest(t *testing.T) {
	c := check.New(t)
	posted := make(chan func(), 200)
	var got []float64
	g := &generator[*gen.Map]{
		post:     func(f func()) { posted <- f },
		progress: func(_ string, fraction float64) { got = append(got, fraction) },
		done:     func(*gen.Map, error) {},
	}
	finished := make(chan struct{})
	g.start(func(_ context.Context, progress gen.Progress) (*gen.Map, error) {
		for i := range 100 {
			progress("", "stage", float64(i)/100)
		}
		close(finished)
		return nil, nil
	})
	<-finished
	(<-posted)()
	c.Equal([]float64{0.99}, got)
}
