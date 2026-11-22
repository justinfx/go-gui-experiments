# GGUIX Graph, Wails v3 + Svelte + Svelte Flow. Run `make deps` first. See README.md.
SHELL := /bin/bash
export PATH := $(shell go env GOPATH)/bin:$(PATH)
WAILS_VERSION := v3.1.0
APP := gguix-graph-wails-lg
PORT ?= 8090

.PHONY: deps dev build build-web run web bench bench-web test clean

deps:
	go install github.com/wailsapp/wails/v3/cmd/wails3@$(WAILS_VERSION)
	cd frontend && npm ci
	go mod download

dev:
	wails3 dev -config ./build/config.yml -port 9245

# desktop: the macOS app binary bin/$(APP)
build:
	wails3 task build

run: build
	./bin/$(APP)

bench: build
	@d=$$(mktemp -d); GGUIX_BENCH=1 GGUIX_PREFS_DIR=$$d ./bin/$(APP) 2>&1 | grep -E 'GGUIX_METRIC|rror'; true

# web: Wails server mode, the same UI and bindings over HTTP
build-web:
	wails3 task build:server

web: build-web
	WAILS_SERVER_PORT=$(PORT) ./bin/$(APP)-server

bench-web: build-web
	@echo "Open http://localhost:$(PORT)/?bench=1 in Chrome; metrics print to the browser console."
	WAILS_SERVER_PORT=$(PORT) GGUIX_PREFS_DIR=$$(mktemp -d) ./bin/$(APP)-server

test:
	go test -count=1 ./...
	cd frontend && npx vitest run

clean:
	rm -rf bin frontend/dist frontend/bindings .task
