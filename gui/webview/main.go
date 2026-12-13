// Command webview is an image viewer benchmark app for the webview GUI library.

package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"

	"github.com/pierrre/go-stuff/gui/internal/bench"
	"github.com/pierrre/go-stuff/gui/internal/testimage"
	webview "github.com/webview/webview_go"
)

//go:embed index.html
var indexHTML string

// api holds the methods exposed to the page as webview bindings.
// webview_go only binds plain functions, so each method is bound under its own global name instead of a namespace object.
type api struct {
	webview  webview.WebView
	sampler  *bench.Sampler
	bench    bool
	imageURL string
}

// ImageURL returns the test image as a PNG data URL.
func (a *api) ImageURL() string {
	return a.imageURL
}

// Resources returns the current resource usage of the process tree.
func (a *api) Resources() string {
	return a.sampler.Resources()
}

// Bench reports whether the page runs the benchmark and exits after 12 seconds.
func (a *api) Bench() bool {
	return a.bench
}

// ReportScale prints the page's device pixel ratio and CSS window size to stderr once, so the benchmark report can document the webview's HiDPI behavior.
func (a *api) ReportScale(dpr float64, w, h int) {
	fmt.Fprintf(os.Stderr, "IMAGEBENCH webview dpr=%v css=%dx%d physical=%dx%d\n", dpr, w, h, int(float64(w)*dpr+0.5), int(float64(h)*dpr+0.5))
}

// Finish prints the benchmark result line and terminates the webview.
func (a *api) Finish(avgFPS float64) {
	fmt.Println(a.sampler.Result("webview", avgFPS))
	a.webview.Terminate()
}

func main() {
	benchFlag := flag.Bool("bench", false, "run the benchmark for 12 seconds and exit")
	flag.Parse()
	s := bench.New()
	a := &api{
		sampler:  s,
		bench:    *benchFlag,
		imageURL: pngDataURL(),
	}
	w := webview.New(false)
	defer w.Destroy()
	a.webview = w
	mustBind(w, "imageURL", a.ImageURL)
	mustBind(w, "resources", a.Resources)
	mustBind(w, "bench", a.Bench)
	mustBind(w, "reportScale", a.ReportScale)
	mustBind(w, "finish", a.Finish)
	w.SetTitle("Image Benchmark - webview")
	w.SetSize(800, 600, webview.HintNone)
	w.SetHtml(indexHTML)
	w.Run()
}

// pngDataURL returns the test image encoded as a PNG data URL.
func pngDataURL() string {
	var buf bytes.Buffer
	err := png.Encode(&buf, testimage.Image())
	if err != nil {
		log.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// mustBind binds f as a global JavaScript function and exits on failure, keeping stdout clean for the benchmark result.
func mustBind(w webview.WebView, name string, f any) {
	err := w.Bind(name, f)
	if err != nil {
		log.Fatalf("bind %s: %v", name, err)
	}
}
