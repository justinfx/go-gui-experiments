# GGUIX Graph, MyGo native UI. Run `make deps` first. See README.md.
SHELL := /bin/bash
APP := gguix-graph-mygoui
MYGO := go tool mygo
OUT := build
BUNDLE := GGUIX-graph-mygoui.app
PORT ?= 8090
SERVER := cd ../../core && go run ./cmd/server -static ../apps/graph-mygoui/bin/web -addr :$(PORT)

.PHONY: deps build package run web web-build web-remote bench bench-web test clean

deps:
	go mod download
	go build -o /dev/null github.com/egoist/mygo/cmd/mygo

# mygo build writes build/darwin-<arch>/<BUNDLE>; the executable inside it
# is copied to bin/ (replaced, not overwritten in place, which macOS
# would kill for a changed signed binary).
build:
	@mkdir -p bin
	$(MYGO) build -skip-dmg
	@exe=$$(ls -d $(OUT)/darwin-*/$(BUNDLE)/Contents/MacOS/* $(OUT)/linux-*/$(APP) 2>/dev/null | head -1); \
	test -n "$$exe" || { echo "mygo build produced no executable"; exit 1; }; \
	rm -f bin/$(APP); cp "$$exe" bin/$(APP); echo "built bin/$(APP)"

package:
	@mkdir -p bin
	$(MYGO) build -skip-dmg
	rm -rf bin/$(BUNDLE)
	cp -R $(OUT)/darwin-*/$(BUNDLE) bin/$(BUNDLE)

run: build
	./bin/$(APP)

bench: build
	@d=$$(mktemp -d); GGUIX_BENCH=1 GGUIX_PREFS_DIR=$$d ./bin/$(APP) 2>&1 | grep -E 'GGUIX_METRIC|rror'; true

# mygo build -platform web writes <out>/web (index.html, wasm_exec.js, wasm).
define webbuild
	rm -rf bin/webout bin/web
	$(1) $(MYGO) build -platform web -o bin/webout
	mv bin/webout/web bin/web && rmdir bin/webout
endef

web-build:
	$(call webbuild,)

web: web-build
	$(SERVER)

web-remote:
	$(call webbuild,GOFLAGS=-tags=remote)
	$(SERVER)

bench-web: web-build
	@echo "open http://localhost:$(PORT)/?bench=1 and read the console"
	$(SERVER)

test:
	@./run_tests.sh

clean:
	rm -rf bin build .mygo
