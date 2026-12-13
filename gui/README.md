# GUI benchmark

The same image viewer benchmark app implemented with 6 GUI libraries, to pick one for an image viewer.
Each app displays the same synthetic 2048x2048 image and runs a 12s animation exercising rotation, zoom, and fit modes (contain, cover, fill, none), with a live overlay of FPS, CPU, and memory usage.

| Path | Library |
| --- | --- |
| [`fyne`](fyne) | [Fyne](https://fyne.io) |
| [`gio`](gio) | [Gio](https://gioui.org) |
| [`giu`](giu) | [giu](https://github.com/AllenDang/giu) |
| [`gotk3`](gotk3) | [gotk3](https://github.com/gotk3/gotk3) |
| [`webview`](webview) | [webview](https://github.com/webview/webview) |
| [`wails`](wails) | [Wails](https://wails.io) |

Run one app interactively:

    make gui-run-fyne

Run the benchmark, six sequential 12s runs, and print the result lines:

    make gui-bench

Each app prints `RESULT lib=<name> fps=<avg> cpu=<pct> rss_mb=<mb>`: average FPS, average CPU percent, and peak RSS measured over the whole process tree (WebKit renders in a separate process, so tree totals keep the comparison fair).

The raw commands are equivalent.
On Linux, the Wails app needs the Wails `production` tag, plus the `webkit2_41` tag when only `webkit2gtk-4.1` is available (recent Arch and Ubuntu):

    go run -tags production,webkit2_41 ./gui/wails

On Linux, the webview app needs the pkg-config alias in `gui/webview/pkgconfig`, because webview_go hardcodes `webkit2gtk-4.0` at build time while recent distributions only ship 4.1:

    PKG_CONFIG_PATH=$PWD/gui/webview/pkgconfig go run ./gui/webview

Linux builds also need the usual GUI development packages (C compiler, GTK, WebKitGTK, X11, and GL headers); see each library's documentation.

## Results

Measured on a 4K (3840x2160) GNOME Wayland desktop running 150% fractional scaling, single sequential 12s run per app on an idle machine.
Every app renders the same 1600x1200 pixels for the 800x600 logical window.
The Wayland-native stacks get integer scale 2 from the compositor at 150%, so the benchmark pins the two outliers to the same workload: Fyne gets `FYNE_SCALE=0.625` because its monitor-size heuristic detects 3.2 (which would render 2560x1920), and giu gets a 1067x800 window because GLFW applies the true fractional 1.5 framebuffer scale.

| Library | FPS | CPU | RSS |
| --- | --- | --- | --- |
| fyne | 58.6 | 54.5% | 249 MB |
| gio | 56.3 | 15.8% | 319 MB |
| giu | 58.6 | 14.4% | 507 MB |
| gotk3 | 58.6 | 64.3% | 123 MB |
| webview | 59.6 | 54.6% | 887 MB |
| wails | 45.0 | 121.0% | 687 MB |

FPS saturates near 60 everywhere except Wails, whose runtime costs about 15 fps and two-thirds more CPU than plain webview on the same WebKitGTK engine.
CPU splits into GPU quads (giu 14%, gio 16%), CPU rasterization (fyne 55%, which has no rotation for canvas images so the rig rasterizes each frame in Go; gotk3 64% through Cairo), and WebKit process trees (webview 55%, wails 121%).
Memory: gotk3 at 123 MB is the lightest, the WebKit trees are the heaviest at 687-887 MB, and giu pays about 500 MB for its imgui font atlas and GLFW.

### HiDPI behavior at 150% fractional scale

| Library | Display backend | Scale seen | Result |
| --- | --- | --- | --- |
| fyne | XWayland (X11 only) | 3.2 from monitor physical size | misdetects the scale and renders 2560x1920 for an 800x600 window unless pinned |
| gio | Wayland | 2 integer | renders 1600x1200, correct |
| giu | Wayland | 1.5 fractional | the only stack that renders the true fractional scale 1:1 |
| gotk3 | Wayland | 2 | renders 1600x1200, correct |
| webview | Wayland | dpr 2 | renders 1600x1200, correct |
| wails | Wayland | dpr 2 | renders 1600x1200, correct |

giu also needs its default frame rate raised: its GLFW backend throttles to 30 FPS by default, so the rig calls `SetTargetFPS(60)`, like giu's own examples do.

## Conclusion

Gio wins for an image viewer: the lowest CPU of the GPU group (15.8%), native `image.Image` through `paint.ImageOp`, affine zoom and rotation on the GPU, native Wayland, and no HTML.
giu matches its CPU with a textured quad and handles fractional scaling best, but it carries a 30 FPS default, 507 MB RSS, and immediate-mode quirks; the benchmark had to clip its canvas by hand to keep the image below the status line.
gotk3 is the lightest on memory but rasterizes every frame on the CPU through Cairo.
Fyne needs a manual scale override on this desktop and pays full software rasterization for a transformed image.
The web stacks are viable (webview reaches 59.6 FPS) but pay WebKit's memory, and Wails adds a runtime tax on top of its own engine.
