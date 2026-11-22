# GGUIX Graph, NSGo. See README.md.
SHELL := /bin/bash
APP := gguix-graph-nsgo
NSGO := go tool nsgo
CORE := github.com/nsgo-dev/nsgo/core
IDENT := -X '$(CORE).appName=GGUIX-graph-nsgo' -X '$(CORE).appID=dev.gguix.graphnsgo' -X '$(CORE).appVersion=0.1.0' -X '$(CORE).appBuild=0.1.0'
SERVE_PORT ?= 8090
SERVER := cd ../../core && go run ./cmd/server -static ../apps/graph-nsgo/bin/web -addr :$(SERVE_PORT)

.PHONY: deps dev build package run web web-build web-remote test bench bench-web clean

deps:
	go mod download

# gguix:target desktop
# nsgo dev rebuilds and restarts on every saved Go file.
dev:
	$(NSGO) dev

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags "$(IDENT)" -o bin/$(APP) .

package:
	rm -rf bin/dist bin/GGUIX-graph-nsgo.app
	$(NSGO) build -target macos_arm64 -output bin/dist
	cp -R bin/dist/*-macos_arm64/GGUIX-graph-nsgo.app bin/

run: build
	./bin/$(APP)

bench: build
	@d=$$(mktemp -d); GGUIX_BENCH=1 GGUIX_PREFS_DIR=$$d ./bin/$(APP) 2>&1 | grep -E 'GGUIX_METRIC|rror'; true
# gguix:end

# gguix:target web
# nsgo build -target web writes the page, loader, wasm_exec.js and the wasm;
# GOFLAGS carries a build tag, because the tool has no tags flag.
define webbuild
	rm -rf bin/web bin/webdist
	GOFLAGS="$(1)" $(NSGO) build -target web -output bin/webdist
	mkdir -p bin/web
	cp -R bin/webdist/*-web/. bin/web/
endef

web-build:
	$(call webbuild,)

web: web-build
	$(SERVER)

web-remote:
	$(call webbuild,-tags=remote)
	$(SERVER)

bench-web: web-build
	@echo "open http://localhost:$(SERVE_PORT)/?bench=1"
	$(SERVER)
# gguix:end

test:
	@./run_tests.sh

clean:
	rm -rf bin
