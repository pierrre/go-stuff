// Package anim defines the animation shared by all the GUI benchmark apps.
package anim

import (
	"math"
	"time"
)

// Fit modes exercised by the benchmark.
// They mirror the CSS object-fit values: contain fits the whole image inside the area, cover fills the area by cropping the image, fill stretches the image to the area, none keeps the image at its natural size.
const (
	Contain = "contain"
	Cover   = "cover"
	Fill    = "fill"
	None    = "none"
)

// Fits lists the fit modes in cycle order.
var Fits = []string{Contain, Cover, Fill, None}

// State is the image transform at a given time.
type State struct {
	// Angle is the rotation in degrees around the center of the image area.
	Angle float64
	// Zoom is the scale factor, applied around the center.
	Zoom float64
	// Fit is the current fit mode.
	Fit string
}

// StateAt returns the animation state at time t.
// The image rotates a full turn in 12s, the zoom oscillates between 0.5 and 3 with a 4s period, and the fit mode changes every 3s.
func StateAt(t time.Duration) State {
	seconds := t.Seconds()
	return State{
		Angle: math.Mod(30*seconds, 360),
		Zoom:  1.75 + 1.25*math.Sin(2*math.Pi*seconds/4),
		Fit:   Fits[int(seconds/3)%len(Fits)],
	}
}
