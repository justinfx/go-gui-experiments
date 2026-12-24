ROOT    := $(abspath ../..)
WAILS   := $(ROOT)/.tools/bin/wails3
BIN     := bin/gguix-wails-fluid
WEBWHY  := FluidUI has no browser target for applications: pkg/fluidui/window builds only for native desktop and mobile hosts

# macOS only: startup.patch removes a 500 ms wait when the program is started from a shell. STOCK=1 leaves it out.
ifeq ($(shell uname),Darwin)
ifndef STOCK
$(if $(shell ./patch.sh >&2 && echo ok),,$(error startup.patch did not apply))
export GOFLAGS := $(GOFLAGS) -modfile=$(CURDIR)/.patched/go.mod
endif
endif

.PHONY: deps dev build build-nocgo package run web web-remote test bench bench-web cgoprobe cross-windows cross-linux clean

deps:
	mkdir -p $(ROOT)/.tools/bin
	GOBIN=$(ROOT)/.tools/bin go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
	go mod download

$(WAILS):
	$(MAKE) deps

dev: $(WAILS)
	$(WAILS) dev

# On macOS "wails3 build" leaves only the .app in bin/, so the program is copied out of it.
build: $(WAILS)
	$(WAILS) build
	@app=bin/GGUIX-wails-fluid.app/Contents/MacOS/gguix-wails-fluid; if [ -f $$app ]; then rm -f $(BIN); cp $$app $(BIN); fi

build-nocgo:
	CGO_ENABLED=0 go build -tags production,purego -trimpath -ldflags "-s -w" -o $(BIN)-nocgo .

package: $(WAILS)
	$(WAILS) package

run: build
	./$(BIN)

# gguix:target web
web web-remote bench-web:
	@echo "UNSUPPORTED: $(WEBWHY)"; exit 3
# gguix:end

test:
	@./test.sh

bench: build
	@dir=$$(mktemp -d); GGUIX_BENCH=1 GGUIX_PREFS_DIR=$$dir GGUIX_BENCH_EXPORT=$$dir/export.csv ./$(BIN)

cgoprobe:
	@./cgoprobe.sh

cross-windows: $(WAILS)
	$(WAILS) build --targets windows/amd64

# Without cgo, so no container is needed. The result has the name of the macOS program: move it aside.
cross-linux: $(WAILS)
	WAILS_PUREGO=1 $(WAILS) build --targets linux/amd64
	mv $(BIN) $(BIN)-linux-amd64
	@app=bin/GGUIX-wails-fluid.app/Contents/MacOS/gguix-wails-fluid; if [ -f $$app ]; then rm -f $(BIN); cp $$app $(BIN); fi

clean:
	rm -rf bin .wails
