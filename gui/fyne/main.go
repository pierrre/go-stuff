// Command fyne is an image viewer benchmark app for the Fyne GUI library.

package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/pierrre/go-stuff/gui/internal/anim"
	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
)

// benchDuration is how long a benchmark run lasts before the result line is printed.
const benchDuration = 12 * time.Second

// app holds the state shared by the animation frames.
type app struct {
	start      time.Time
	benchMode  bool
	sampler    *bench.Sampler
	src        *image.NRGBA
	img        *canvas.Image
	label      *widget.Label
	cnv        fyne.Canvas
	buf        *image.RGBA
	lastStatus time.Time
	reported   bool
}

func main() {
	benchMode := flag.Bool("bench", false, "run for 12 seconds, print the result line, then exit")
	flag.Parse()
	a := &app{
		start:     time.Now(),
		benchMode: *benchMode,
		sampler:   bench.New(),
		src:       testimage.Image(),
	}
	a.label = widget.NewLabel("")
	a.img = canvas.NewImageFromImage(a.src)
	// The frame buffer already carries the fitted pixels, so Stretch blits it 1:1 and Fastest skips Fyne's software scaling.
	a.img.FillMode = canvas.ImageFillStretch
	a.img.ScaleMode = canvas.ImageScaleFastest
	// Fyne derives its scale from the monitor's reported physical size, which this 4K panel reports as ~384dpi, so the auto-detected scale is 3.2 and a 800x600 logical window becomes a 2560x1920 render.
	// The desktop's actual scale is 2 (GNOME 150% fractional scaling presents 2 to non-fractional clients), and the user scale multiplies the detected one, so 0.625 lands exactly on 2.
	err := os.Setenv("FYNE_SCALE", "0.625")
	if err != nil {
		log.Fatal(err)
	}
	application := fyneapp.New()
	win := application.NewWindow("Image Benchmark - Fyne")
	win.Resize(fyne.NewSize(800, 600))
	a.cnv = win.Canvas()
	win.SetContent(container.NewBorder(a.label, nil, nil, nil, a.img))
	// Animation ticks run on the render thread right before each repaint, so the canvas objects are only ever touched from one goroutine.
	animation := fyne.NewAnimation(time.Second, func(float32) { a.frame() })
	animation.RepeatCount = fyne.AnimationRepeatForever
	animation.Start()
	win.ShowAndRun()
}

// frame renders one animation frame.
func (a *app) frame() {
	if !a.reported {
		a.reported = true
		a.reportScale()
	}
	if a.benchMode && time.Since(a.start) >= benchDuration {
		fmt.Println(a.sampler.Result("fyne", a.sampler.AvgFPS()))
		os.Exit(0)
	}
	a.sampler.Frame()
	state := anim.StateAt(time.Since(a.start))
	a.updateStatus(state)
	a.drawImage(state)
}

// reportScale prints the canvas scale and logical window size to stderr once, so the benchmark report can document Fyne's HiDPI behavior.
func (a *app) reportScale() {
	size := a.cnv.Size()
	scale := a.cnv.Scale()
	fmt.Fprintf(os.Stderr, "IMAGEBENCH fyne scale=%v logical=%vx%v physical=%vx%v\n", scale, size.Width, size.Height, size.Width*scale, size.Height*scale)
}

// updateStatus refreshes the overlay line at most once per second.
func (a *app) updateStatus(state anim.State) {
	now := time.Now()
	if !a.lastStatus.IsZero() && now.Sub(a.lastStatus) < time.Second {
		return
	}
	a.lastStatus = now
	a.label.SetText(fmt.Sprintf("FPS %d | %s | %s", a.sampler.FPS(), a.sampler.Resources(), state.Fit))
}

// drawImage renders the transformed image into the frame buffer and refreshes the canvas image.
func (a *app) drawImage(state anim.State) {
	// The border layout sizes the canvas image to the whole area below the status line.
	size := a.img.Size()
	w, h := a.cnv.PixelCoordinateForPosition(fyne.NewPos(size.Width, size.Height))
	if w <= 0 || h <= 0 {
		return
	}
	a.ensureBuffer(w, h)
	a.render(state, w, h)
	a.img.Refresh()
}

// ensureBuffer (re)allocates the destination buffer when the image area size changes.
func (a *app) ensureBuffer(w, h int) {
	if a.buf != nil && a.buf.Rect.Dx() == w && a.buf.Rect.Dy() == h {
		return
	}
	a.buf = image.NewRGBA(image.Rect(0, 0, w, h))
	a.img.Image = a.buf
}

// render samples the source image into the buffer, applying fit, zoom, and rotation in one inverse mapping.
// Fyne has no rotation for canvas objects, so rotation forces a full CPU rasterization every frame; that cost is one of the benchmark findings.
func (a *app) render(state anim.State, w, h int) {
	sx, sy := fitScale(state.Fit, w, h)
	sx *= state.Zoom
	sy *= state.Zoom
	sin, cos := math.Sincos(state.Angle * math.Pi / 180)
	sc := float64(testimage.Size) / 2
	u0 := 0.5 - float64(w)/2
	v0 := 0.5 - float64(h)/2
	// Per-pixel deltas of the source coordinates along a destination row: unrotate around the center, then unscale per axis.
	dfx := cos / sx
	dfy := -sin / sy
	dst := a.buf.Pix
	dstride := a.buf.Stride
	src := a.src.Pix
	sstride := a.src.Stride
	for y := range h {
		v := float64(y) + v0
		fx := (u0*cos+v*sin)/sx + sc
		fy := (-u0*sin+v*cos)/sy + sc
		drow := dst[y*dstride : y*dstride+w*4]
		for x := range w {
			// The source coordinate maps destination pixel centers, so floor picks the source pixel whose center is nearest.
			ix := int(fx)
			iy := int(fy)
			o := x * 4
			if uint(ix) < testimage.Size && uint(iy) < testimage.Size {
				si := iy*sstride + ix*4
				copy(drow[o:o+4], src[si:si+4])
			} else {
				drow[o] = 0
				drow[o+1] = 0
				drow[o+2] = 0
				drow[o+3] = 0
			}
			fx += dfx
			fy += dfy
		}
	}
}

// fitScale returns the source-to-destination scale factors of a fit mode, before zoom.
func fitScale(fit string, w, h int) (sx, sy float64) {
	imgSize := float64(testimage.Size)
	areaW := float64(w)
	areaH := float64(h)
	switch fit {
	case anim.Contain:
		s := min(areaW/imgSize, areaH/imgSize)
		return s, s
	case anim.Cover:
		s := max(areaW/imgSize, areaH/imgSize)
		return s, s
	case anim.Fill:
		return areaW / imgSize, areaH / imgSize
	default:
		// anim.None keeps the natural image size, and the destination clips what overflows.
		return 1, 1
	}
}
