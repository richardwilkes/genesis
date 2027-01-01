// Copyright (c) 2026-2027 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package sphere

// encloseRounds is how many times Enclose moves the middle of its cap toward the point farthest from it.
const encloseRounds = 256

// Cap is the part of the unit sphere that lies within an angle of a point.
type Cap struct {
	// Center is the point at the middle of the cap, and Radius the angle from there to its edge, in radians.
	Center Vec3
	Radius float64
}

// Enclose returns a cap that holds the given points of the unit sphere and is near to the smallest that does. Its
// middle starts at around, and is moved a shorter way each time toward whichever point is then farthest from it.
func Enclose(points []Vec3, around Vec3) Cap {
	best := Cap{Center: around}
	if len(points) == 0 {
		return best
	}
	middle := around
	for round := 1; ; round++ {
		far := points[0]
		least := middle.Dot(far)
		for _, p := range points[1:] {
			if dot := middle.Dot(p); dot < least {
				far, least = p, dot
			}
		}
		if radius := middle.AngleTo(far); round == 1 || radius < best.Radius {
			best = Cap{Center: middle, Radius: radius}
		}
		if round > encloseRounds {
			return best
		}
		if moved := middle.Add(far.Sub(middle).Scale(1 / float64(round+1))); moved.Length() > 1e-9 {
			middle = moved.Normalize()
		}
	}
}
