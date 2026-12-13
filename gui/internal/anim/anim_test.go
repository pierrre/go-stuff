package anim

import (
	"math"
	"testing"
	"time"
)

func TestStateAt(t *testing.T) {
	tests := []struct {
		name  string
		t     time.Duration
		angle float64
		zoom  float64
		fit   string
	}{
		{name: "start", t: 0, angle: 0, zoom: 1.75, fit: Contain},
		{name: "first second", t: 1 * time.Second, angle: 30, zoom: 3, fit: Contain},
		{name: "first fit change", t: 3 * time.Second, angle: 90, zoom: 0.5, fit: Cover},
		{name: "fill mode", t: 6 * time.Second, angle: 180, zoom: 1.75, fit: Fill},
		{name: "none mode", t: 9 * time.Second, angle: 270, zoom: 3, fit: None},
		{name: "full cycle", t: 12 * time.Second, angle: 0, zoom: 1.75, fit: Contain},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := StateAt(test.t)
			if math.Abs(got.Angle-test.angle) > 1e-9 {
				t.Errorf("Angle = %v, want %v", got.Angle, test.angle)
			}
			if math.Abs(got.Zoom-test.zoom) > 1e-9 {
				t.Errorf("Zoom = %v, want %v", got.Zoom, test.zoom)
			}
			if got.Fit != test.fit {
				t.Errorf("Fit = %q, want %q", got.Fit, test.fit)
			}
		})
	}
}
