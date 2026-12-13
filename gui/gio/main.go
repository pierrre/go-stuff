// Command gio is an image viewer benchmark app for the Gio GUI library.
package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/pierrre/go-stuff/gui/internal/anim"
	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
)

func main() {
	benchFlag := flag.Bool("bench", false, "run the benchmark for 12 seconds, print one result line, and exit")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Size(unit.Dp(800), unit.Dp(600)), app.Title("Image Benchmark - Gio"))
		err := run(w, *benchFlag)
		if err != nil {
			log.Fatal(err)
		}
		// app.Main blocks forever on some platforms, so exiting requires os.Exit.
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, benchMode bool) error {
	sampler := bench.New()
	start := time.Now()
	src := paint.NewImageOp(testimage.Image())
	theme := material.NewTheme()
	var status string
	var statusTime time.Time
	var ops op.Ops
	var reported bool
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if !reported {
				reported = true
				fmt.Fprintf(os.Stderr, "IMAGEBENCH gio pxPerDp=%v window=%dx%d\n", gtx.Metric.PxPerDp, gtx.Constraints.Max.X, gtx.Constraints.Max.Y)
			}
			state := anim.StateAt(e.Now.Sub(start))
			// The status line is rebuilt at most once per second, so text shaping does not pollute the benchmark.
			if statusTime.IsZero() || e.Now.Sub(statusTime) >= time.Second {
				statusTime = e.Now
				status = fmt.Sprintf("FPS %d | %s | %s", sampler.FPS(), sampler.Resources(), state.Fit)
			}
			// The frame's minimum constraints are the whole window, which would make the label expand to it; zero them so the label sizes itself to its text.
			gtx.Constraints.Min = image.Point{}
			// The status line sits at the top of the window and the image area fills the rest.
			dims := material.Label(theme, unit.Sp(14), status).Layout(gtx)
			area := image.Rect(0, dims.Size.Y, gtx.Constraints.Max.X, gtx.Constraints.Max.Y)
			drawImage(gtx, src, area, state)
			e.Frame(gtx.Ops)
			sampler.Frame()
			w.Invalidate()
			if benchMode && time.Since(start) >= 12*time.Second {
				fmt.Println(sampler.Result("gio", sampler.AvgFPS()))
				return nil
			}
		}
	}
}

// drawImage draws src in area with the fit, zoom, and rotation of state.
// It mirrors image-viewer's ImageWidget: op.Offset places the area like a layout container, the crop clip has its origin at the top-left corner in area-local coordinates, and a single affine transform maps the image pixels to the fitted, zoomed, and rotated quad, so the GPU does all the per-frame work.
func drawImage(gtx layout.Context, src paint.ImageOp, area image.Rectangle, state anim.State) { //nolint:gocritic // layout.Context is passed by value throughout Gio.
	defer op.Offset(area.Min).Push(gtx.Ops).Pop()
	defer clip.Rect{Max: area.Size()}.Push(gtx.Ops).Pop()
	srcSize := src.Size()
	dst := fitRect(area.Size(), srcSize, state.Fit)
	center := f32.Pt(float32(area.Dx())/2, float32(area.Dy())/2)
	// The written order is the application order: fit the image, place it, then zoom and rotate around the area center.
	aff := f32.AffineId().
		Scale(f32.Point{}, f32.Pt(float32(dst.Dx())/float32(srcSize.X), float32(dst.Dy())/float32(srcSize.Y))).
		Offset(f32.Pt(float32(dst.Min.X), float32(dst.Min.Y))).
		Offset(center.Mul(-1)).
		Scale(f32.Point{}, f32.Pt(float32(state.Zoom), float32(state.Zoom))).
		Rotate(f32.Point{}, float32(state.Angle*math.Pi/180)).
		Offset(center)
	defer op.Affine(aff).Push(gtx.Ops).Pop()
	src.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// fitRect returns the destination rectangle of a src-sized image in an area-sized rectangle, following CSS object-fit semantics.
func fitRect(area image.Point, src image.Point, fit string) image.Rectangle {
	switch fit {
	case anim.Contain, anim.Cover:
		sx := float64(area.X) / float64(src.X)
		sy := float64(area.Y) / float64(src.Y)
		scale := min(sx, sy)
		if fit == anim.Cover {
			scale = max(sx, sy)
		}
		return centeredRect(area, image.Pt(int(float64(src.X)*scale), int(float64(src.Y)*scale)))
	case anim.Fill:
		return image.Rectangle{Max: area}
	default: // anim.None keeps the natural image size.
		return centeredRect(area, src)
	}
}

// centeredRect returns the size-sized rectangle centered in area.
func centeredRect(area image.Point, size image.Point) image.Rectangle {
	return image.Rect(
		(area.X-size.X)/2,
		(area.Y-size.Y)/2,
		(area.X+size.X)/2,
		(area.Y+size.Y)/2,
	)
}
