// Command wails is an image viewer benchmark app for the Wails GUI framework.
package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"sync/atomic"

	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var frontend embed.FS

// App is bound to the frontend through the Wails runtime.
type App struct {
	sampler  *bench.Sampler
	imageURL string
	bench    bool
	// Wails invokes bound methods concurrently, one goroutine per call, and OnStartup writes this field, so it is stored atomically.
	ctx atomic.Pointer[context.Context]
}

// NewApp creates the app, starts the resource sampler, and computes the test image data URL once.
func NewApp(benchMode bool) *App {
	var buf bytes.Buffer
	err := png.Encode(&buf, testimage.Image())
	if err != nil {
		log.Fatal(err)
	}
	return &App{
		sampler:  bench.New(),
		imageURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
		bench:    benchMode,
	}
}

// ImageURL returns the test image as a PNG data URL, computed once at startup.
func (a *App) ImageURL() string {
	return a.imageURL
}

// Resources returns the current CPU and memory usage of the process tree.
func (a *App) Resources() string {
	return a.sampler.Resources()
}

// Bench reports whether the app runs in benchmark mode.
func (a *App) Bench() bool {
	return a.bench
}

// ReportScale prints the page's device pixel ratio and CSS window size to stderr once, so the benchmark report can document Wails' HiDPI behavior.
func (a *App) ReportScale(dpr float64, w, h int) {
	fmt.Fprintf(os.Stderr, "IMAGEBENCH wails dpr=%v css=%dx%d physical=%dx%d\n", dpr, w, h, int(float64(w)*dpr+0.5), int(float64(h)*dpr+0.5))
}

// Finish prints the benchmark result line and quits the app.
func (a *App) Finish(avgFPS float64) {
	fmt.Println(a.sampler.Result("wails", avgFPS))
	ctx := a.ctx.Load()
	if ctx == nil {
		return
	}
	runtime.Quit(*ctx)
}

// onStartup captures the Wails context, which Quit needs to terminate the app.
func (a *App) onStartup(ctx context.Context) {
	a.ctx.Store(&ctx)
}

func main() {
	benchMode := flag.Bool("bench", false, "run a 12 second benchmark, print one result line, and quit")
	flag.Parse()
	app := NewApp(*benchMode)
	err := wails.Run(&options.App{
		Title:  "Image Benchmark - Wails",
		Width:  800,
		Height: 600,
		AssetServer: &assetserver.Options{
			Assets: frontend,
		},
		OnStartup: app.onStartup,
		Bind: []any{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
