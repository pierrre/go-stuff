// Command giu is an image viewer benchmark app for the giu GUI library.

package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"time"

	imgui "github.com/AllenDang/cimgui-go/imgui"
	"github.com/AllenDang/giu"
	"github.com/pierrre/go-stuff/gui/internal/anim"
	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
)

// benchDuration is how long a benchmark run lasts before the result line is printed.
const benchDuration = 12 * time.Second

// white is the identity tint for the texture quad.
var white = color.RGBA{R: 255, G: 255, B: 255, A: 255}

type app struct {
	start      time.Time
	benchMode  bool
	sampler    *bench.Sampler
	texture    *giu.Texture
	status     string
	lastStatus time.Time
	wnd        *giu.MasterWindow
	reported   bool
}

func main() {
	benchMode := flag.Bool("bench", false, "run for 12 seconds, print the result line, then exit")
	flag.Parse()
	a := &app{
		start:     time.Now(),
		benchMode: *benchMode,
		sampler:   bench.New(),
	}
	// The desktop runs GNOME 150% fractional scaling, which GLFW applies as a 1.5x framebuffer scale, so a 1067x800 logical window gives a 1600x1200 render, the same pixel workload as the other benchmark apps.
	wnd := giu.NewMasterWindow("Image Benchmark - giu", 1067, 800, 0)
	a.wnd = wnd
	// The GLFW backend of giu throttles its render loop to 30 FPS by default, which would cap the benchmark at half the pace of the vsync-driven libraries.
	wnd.SetTargetFPS(60)
	// Creating a texture needs the OpenGL context of the master window, so giu queues the request and loads it on the first frame.
	giu.EnqueueNewTextureFromRgba(testimage.Image(), func(tex *giu.Texture) {
		a.texture = tex
	})
	wnd.Run(a.frame)
}

// frame is the render loop callback, called once per rendered frame.
func (a *app) frame() {
	if !a.reported {
		a.reported = true
		a.reportScale()
	}
	if a.benchMode && time.Since(a.start) >= benchDuration {
		fmt.Println(a.sampler.Result("giu", a.sampler.AvgFPS()))
		os.Exit(0)
	}
	a.sampler.Frame()
	state := anim.StateAt(time.Since(a.start))
	a.updateStatus(state)
	giu.SingleWindow().Layout(
		giu.Label(a.status),
		giu.Custom(func() {
			a.drawImage(state)
		}),
	)
}

// reportScale prints the window size and backend scale to stderr once, so the benchmark report can document giu's HiDPI behavior.
func (a *app) reportScale() {
	imguiIO := giu.Context.IO()
	w, h := a.wnd.GetSize()
	fmt.Fprintf(os.Stderr, "IMAGEBENCH giu window=%dx%d display=%v fbScale=%v\n", w, h, imguiIO.DisplaySize(), imguiIO.DisplayFramebufferScale())
}

// updateStatus refreshes the overlay line at most once per second.
func (a *app) updateStatus(state anim.State) {
	now := time.Now()
	if !a.lastStatus.IsZero() && now.Sub(a.lastStatus) < time.Second {
		return
	}
	a.lastStatus = now
	a.status = fmt.Sprintf("FPS %d | %s | %s", a.sampler.FPS(), a.sampler.Resources(), state.Fit)
}

// drawImage draws the fitted, zoomed, and rotated image as a textured quad through the window draw list.
func (a *app) drawImage(state anim.State) {
	if a.texture == nil {
		return
	}
	pos := giu.GetCursorScreenPos()
	availW, availH := giu.GetAvailableRegion()
	areaW := float64(availW)
	areaH := float64(availH)
	fitW, fitH := fittedSize(state.Fit, testimage.Size, testimage.Size, areaW, areaH)
	hw := fitW * state.Zoom / 2
	hh := fitH * state.Zoom / 2
	cx := float64(pos.X) + areaW/2
	cy := float64(pos.Y) + areaH/2
	sin, cos := math.Sincos(state.Angle * math.Pi / 180)
	// Half-extent deltas of the four destination corners before rotation, from the top-left clockwise.
	deltas := [4][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
	// Each rotated corner keeps the UV of its unrotated position, so the image content rotates with the quad.
	uvs := [4]image.Point{image.Pt(0, 0), image.Pt(1, 0), image.Pt(1, 1), image.Pt(0, 1)}
	corners := [4]image.Point{}
	for i, d := range deltas {
		x := cx + d[0]*cos - d[1]*sin
		y := cy + d[0]*sin + d[1]*cos
		corners[i] = image.Pt(int(x), int(y))
	}
	canvas := giu.GetCanvas()
	// The canvas is the window's draw list, where the quad is submitted after the status label, so at zoom above 1 it would draw over the text; a clip rect confines the image to the area below the label.
	canvas.DrawList.PushClipRect(
		imgui.Vec2{X: float32(pos.X), Y: float32(pos.Y)},
		imgui.Vec2{X: float32(pos.X) + availW, Y: float32(pos.Y) + availH},
	)
	canvas.AddImageQuad(a.texture, corners[0], corners[1], corners[2], corners[3], uvs[0], uvs[1], uvs[2], uvs[3], white)
	canvas.DrawList.PopClipRect()
}

// fittedSize returns the destination size of the image for a fit mode, before zoom.
func fittedSize(fit string, imgW, imgH, areaW, areaH float64) (w, h float64) {
	switch fit {
	case anim.Contain:
		s := min(areaW/imgW, areaH/imgH)
		return imgW * s, imgH * s
	case anim.Cover:
		s := max(areaW/imgW, areaH/imgH)
		return imgW * s, imgH * s
	case anim.Fill:
		return areaW, areaH
	default:
		// anim.None keeps the natural image size, and the area clips what overflows.
		return imgW, imgH
	}
}
