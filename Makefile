include Makefile-common.mk

# Run all the GUI hello world apps in gui/ at the same time.
.PHONY: gui-run
gui-run:
	$(MAKE) gui-run-fyne & \
	$(MAKE) gui-run-gio & \
	$(MAKE) gui-run-giu & \
	$(MAKE) gui-run-gotk3 & \
	$(MAKE) gui-run-webview & \
	$(MAKE) gui-run-wails & \
	wait

# Run one GUI hello world app, e.g. make gui-run-fyne.
.PHONY: gui-run-fyne gui-run-gio gui-run-giu gui-run-gotk3 gui-run-webview gui-run-wails
gui-run-fyne:
	$(GO_RUN) ./gui/fyne
gui-run-gio:
	$(GO_RUN) ./gui/gio
gui-run-giu:
	$(GO_RUN) ./gui/giu
gui-run-gotk3:
	$(GO_RUN) ./gui/gotk3
# webview_go builds against webkit2gtk-4.0, which only exists here as an alias to 4.1.
gui-run-webview:
	env PKG_CONFIG_PATH=$(CURDIR)/gui/webview/pkgconfig $(GO_RUN) ./gui/webview
# Wails requires its own production tag, plus webkit2_41 when only webkit2gtk-4.1 is available.
gui-run-wails:
	$(GO_RUN) -tags production,webkit2_41 ./gui/wails

# Run all the GUI benchmark apps sequentially, 12s each, and print their result lines.
.PHONY: gui-bench
gui-bench:
	@for lib in fyne gio giu gotk3 webview wails; do \
	case $$lib in \
	webview) env PKG_CONFIG_PATH=$(CURDIR)/gui/webview/pkgconfig $(GO_RUN) ./gui/webview -bench ;; \
	wails) $(GO_RUN) -tags production,webkit2_41 ./gui/wails -bench ;; \
	*) $(GO_RUN) ./gui/$$lib -bench ;; \
	esac \
	done
