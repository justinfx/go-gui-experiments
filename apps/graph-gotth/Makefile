# GGUIX Graph on GoTTH. Run `make deps` once, then any other target.
SHELL := /bin/bash
GOBIN := $(shell go env GOPATH)/bin
export PATH := $(GOBIN):$(CURDIR)/bin/tools:$(PATH)

TEMPL_VERSION     := v0.3.1100
SHADCN_VERSION    := v2.0.0
TAILWIND_VERSION  := v4.3.5
HTMX_VERSION      := 2.0.11
LITEGRAPH_VERSION := 0.17.2

PORT ?= 8090
TAILWIND_ASSET := $(shell if [ "$$(uname -m)" = arm64 ]; then echo macos-arm64; else echo macos-x64; fi)
BIN := bin
APP := $(BIN)/GGUIX-graph-gotth.app
CSS_IN  := assets/css/globals.css
CSS_OUT := assets/css/output.css
LG_DIR  := static/vendor/litegraph
LG_URL  := https://cdn.jsdelivr.net/npm/@comfyorg/litegraph@$(LITEGRAPH_VERSION)

.PHONY: deps gen build build-web package run web bench bench-web test clean

deps:
	@mkdir -p $(BIN)/tools static/htmx $(LG_DIR)
	@command -v templ >/dev/null && templ version | grep -q $(TEMPL_VERSION) || go install github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)
	@command -v shadcn-templ >/dev/null || go install github.com/axadrn/shadcn-templ/v2/cmd/shadcn-templ@$(SHADCN_VERSION)
	@if ! $(BIN)/tools/tailwindcss --help 2>/dev/null | grep -q $(TAILWIND_VERSION); then \
	  curl -sSfL -o $(BIN)/tools/tailwindcss https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/tailwindcss-$(TAILWIND_ASSET) && chmod +x $(BIN)/tools/tailwindcss; fi
	@test -s static/htmx/htmx.min.js || curl -sSfL -o static/htmx/htmx.min.js https://cdn.jsdelivr.net/npm/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js
	@test -s $(LG_DIR)/litegraph.umd.js || curl -sSfL -o $(LG_DIR)/litegraph.umd.js $(LG_URL)/dist/litegraph.umd.js
	@test -s $(LG_DIR)/litegraph.css || curl -sSfL -o $(LG_DIR)/litegraph.css $(LG_URL)/dist/css/litegraph.css
	@go mod download
	@echo "deps ok"

# Generated files: templ components and the Tailwind stylesheet.
gen:
	@templ generate 2>&1 | grep -v '^(✓)' || true
	@$(BIN)/tools/tailwindcss -i $(CSS_IN) -o $(CSS_OUT) --minify 2>&1 | tail -1

# gguix:target desktop
build: gen
	@mkdir -p $(BIN)
	go build -trimpath -ldflags "-s -w" -o $(BIN)/gguix-graph-gotth ./cmd/desktop

package: build
	@mkdir -p $(APP)/Contents/MacOS
	@cp $(BIN)/gguix-graph-gotth $(APP)/Contents/MacOS/GGUIX-graph-gotth
	@cp desktop/Info.plist $(APP)/Contents/Info.plist
	@echo "packaged $(APP)"

run: build
	$(BIN)/gguix-graph-gotth

bench: build
	@d=$$(mktemp -d /tmp/graph-gotth-bench.XXXXXX); \
	GGUIX_BENCH=1 GGUIX_LATENCY_MS=50 GGUIX_PREFS_DIR=$${GGUIX_PREFS_DIR:-$$d} $(BIN)/gguix-graph-gotth
# gguix:end

# gguix:target web
build-web: gen
	@mkdir -p $(BIN)
	go build -trimpath -ldflags "-s -w" -o $(BIN)/gguix-graph-gotth-web ./cmd/web

web: build-web
	GOTTH_PORT=$(PORT) $(BIN)/gguix-graph-gotth-web

bench-web: build-web
	@echo "Open http://localhost:$(PORT)/?bench=1 in a browser; the metrics print to the browser console."
	GGUIX_LATENCY_MS=50 GOTTH_PORT=$(PORT) $(BIN)/gguix-graph-gotth-web
# gguix:end

test: gen
	go test -count=1 ./...
	node --test tests/geom.test.mjs

clean:
	@find $(BIN) -mindepth 1 -not -path '$(BIN)/tools*' -delete 2>/dev/null || true
	@find . -name '*_templ.go' -not -path './components/*' -delete
	@find assets/css -name output.css -delete
	@echo clean
