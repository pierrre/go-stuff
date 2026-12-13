// Command gotk3 is an image viewer benchmark app for the gotk3 GUI library.
package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"time"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"

	"github.com/pierrre/go-stuff/gui/internal/anim"
	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
)

// benchDuration is how long a benchmark run lasts before the result line is printed.
const benchDuration = 12 * time.Second

// tickMillis is the timeout period driving the animation, about 60 ticks per second.
const tickMillis = 16

// app holds the state shared by the animation frames.
type app struct {
	start      time.Time
	benchMode  bool
	sampler    *bench.Sampler
	src        *image.NRGBA
	img        *gtk.Image
	label      *gtk.Label
	buf        *image.NRGBA
	lastStatus time.Time
	win        *gtk.Window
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
	// gtk.Init terminates the process if GTK cannot be initialized.
	gtk.Init(nil)

	win, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	if err != nil {
		log.Fatal(err)
	}
	a.win = win
	win.SetTitle("Image Benchmark - gotk3")
	win.SetDefaultSize(800, 600)
	win.Connect("destroy", func() {
		gtk.MainQuit()
	})

	box, err := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 0)
	if err != nil {
		log.Fatal(err)
	}
	a.label, err = gtk.LabelNew("")
	if err != nil {
		log.Fatal(err)
	}
	a.img, err = gtk.ImageNew()
	if err != nil {
		log.Fatal(err)
	}
	// The label takes its natural height at the top and the image widget expands to fill the rest of the window.
	box.PackStart(a.label, false, false, 0)
	box.PackStart(a.img, true, true, 0)
	win.Add(box)
	win.ShowAll()

	glib.TimeoutAdd(tickMillis, func() bool {
		return a.frame()
	})
	gtk.Main()
}

// frame renders one animation frame and reports whether to keep animating.
func (a *app) frame() bool {
	if !a.reported {
		a.reported = true
		a.reportScale()
	}
	if a.benchMode && time.Since(a.start) >= benchDuration {
		fmt.Println(a.sampler.Result("gotk3", a.sampler.AvgFPS()))
		gtk.MainQuit()
		return false
	}
	state := anim.StateAt(time.Since(a.start))
	a.updateStatus(state)
	a.drawImage(state)
	a.sampler.Frame()
	return true
}

// reportScale prints the GTK scale factor and window size to stderr once, so the benchmark report can document gotk3's HiDPI behavior.
func (a *app) reportScale() {
	w, h := a.win.GetSize()
	fmt.Fprintf(os.Stderr, "IMAGEBENCH gotk3 scale=%d window=%dx%d\n", a.win.GetScaleFactor(), w, h)
}

// updateStatus refreshes the overlay line at most once per second.
func (a *app) updateStatus(state anim.State) {
	now := time.Now()
	if !a.lastStatus.IsZero() && now.Sub(a.lastStatus) < time.Second {
		return
	}
	a.lastStatus = now
	a.label.SetLabel(fmt.Sprintf("FPS %d | %s | %s", a.sampler.FPS(), a.sampler.Resources(), state.Fit))
}

// drawImage renders the transformed image into the frame buffer and pushes it to the image widget.
func (a *app) drawImage(state anim.State) {
	// The image widget is allocated the whole area below the status label.
	alloc := a.img.GetAllocation()
	w := alloc.GetWidth()
	h := alloc.GetHeight()
	if w <= 0 || h <= 0 {
		return
	}
	a.ensureBuffer(w, h)
	a.render(state, w, h)
	// The pixbuf references the buffer without copying it, because GdkPixbuf stores non-premultiplied RGBA, which is exactly the NRGBA layout of the buffer.
	// The buffer must outlive every pixbuf, which holds since a size change is the only thing that replaces it, and the widget drops the old pixbuf at each update.
	pixbuf, err := gdk.PixbufNewFromData(a.buf.Pix, gdk.COLORSPACE_RGB, true, 8, w, h, a.buf.Stride)
	if err != nil {
		log.Fatal(err)
	}
	a.img.SetFromPixbuf(pixbuf)
}

// ensureBuffer (re)allocates the destination buffer when the image area size changes.
func (a *app) ensureBuffer(w, h int) {
	if a.buf != nil && a.buf.Rect.Dx() == w && a.buf.Rect.Dy() == h {
		return
	}
	a.buf = image.NewNRGBA(image.Rect(0, 0, w, h))
}

// render samples the source image into the buffer, applying fit, zoom, and rotation in one inverse mapping.
// GdkPixbuf only rotates in 90 degree steps, so arbitrary-angle rotation forces a full CPU rasterization every frame; that cost is one of the benchmark findings.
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
			ix := int(fx + 0.5)
			iy := int(fy + 0.5)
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
