# GGUIX Shirei app. Run `make deps` once.
SERVE_PORT := 8090
export GOWORK := off
GOBIN_DIR := $(shell go env GOPATH)/bin
SHIREI_WEB := $(GOBIN_DIR)/shirei_web
SHIREI_BUNDLE := $(GOBIN_DIR)/shirei_bundle
SHIREI_VERSION := v0.10.0
BIN := bin/gguix-shirei
CORE := ../../core
SERVE := cd $(CORE) && go run ./cmd/server -static ../apps/shirei/bin/web -addr :$(SERVE_PORT)

.PHONY: deps dev build package run web web-remote test bench bench-web cgoprobe cross-windows cross-linux clean

deps:
	go mod download
	go install go.hasen.dev/shirei/cmd/shirei_web@$(SHIREI_VERSION)
	go install go.hasen.dev/shirei/cmd/shirei_bundle@$(SHIREI_VERSION)

# gguix:target desktop
dev:
	CGO_ENABLED=0 go run .

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -o $(BIN) .

package: build
	@$(SHIREI_BUNDLE) -platform macos -id dev.gguix.shirei -name GGUIX-shirei -version 0.1.0 -build 1 -arch arm64 . || \
	  { echo "UNSUPPORTED: shirei_bundle macOS self-dist requires a Developer ID Application signing identity"; exit 3; }

run: build
	./$(BIN)

bench: build
	GGUIX_BENCH=1 ./$(BIN)

cross-windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gguix-shirei.exe . && ls -l bin/gguix-shirei.exe

cross-linux:
	mkdir -p bin
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gguix-shirei-linux-amd64 . && ls -l bin/gguix-shirei-linux-amd64
# gguix:end

# gguix:target web
web-build:
	mkdir -p bin/web
	$(SHIREI_WEB) -webcompiler=go -o bin/web .

web: web-build
	$(SERVE)

web-remote:
	mkdir -p bin/web
	GOFLAGS=-tags=remote $(SHIREI_WEB) -webcompiler=go -o bin/web .
	$(SERVE)

bench-web: web-build
	@echo "open http://localhost:$(SERVE_PORT)/?bench=1"
	$(SERVE)
# gguix:end

test:
	@mkdir -p bin
	@CGO_ENABLED=0 go test -count=1 -v . > bin/test.log 2>&1; \
	grep -E '^(--- |ok|FAIL|panic)' bin/test.log; \
	p=$$(grep -c '^--- PASS' bin/test.log); f=$$(grep -c '^--- FAIL' bin/test.log); s=$$(grep -c '^--- SKIP' bin/test.log); \
	echo "GGUIX_TESTS passed=$$p failed=$$f not_feasible=$$s"; [ $$f -eq 0 ] && ! grep -q '^FAIL' bin/test.log

cgoprobe:
	@mkdir -p bin/cgoprobe
	@if CGO_ENABLED=1 go build -tags cgoprobe -o bin/cgoprobe/gguix-shirei . 2>bin/cgoprobe/desktop.log && \
	   GGUIX_ROWS=1000 GGUIX_LATENCY_MS=0 GGUIX_PREFS_DIR=$$(mktemp -d) ./bin/cgoprobe/gguix-shirei -png bin/cgoprobe/desktop.png >>bin/cgoprobe/desktop.log 2>&1; \
	 then echo "CGOPROBE desktop PASS built with cgo checksum, headless frame rendered"; \
	 else echo "CGOPROBE desktop FAIL $$(tail -1 bin/cgoprobe/desktop.log)"; fi
	@if GOOS=js GOARCH=wasm CGO_ENABLED=1 go build -tags cgoprobe -o bin/cgoprobe/web.wasm . 2>bin/cgoprobe/web.log; \
	 then echo "CGOPROBE web PASS"; else echo "CGOPROBE web FAIL $$(grep -v '^#' bin/cgoprobe/web.log | head -1)"; fi
	@if GOOS=js GOARCH=wasm go build -tags remote -o bin/cgoprobe/remote.wasm . 2>bin/cgoprobe/remote.log; \
	 then echo "CGOPROBE web-remote-client PASS (built without cgoprobe)"; else echo "CGOPROBE web-remote-client FAIL $$(head -1 bin/cgoprobe/remote.log)"; fi
	@if (cd $(CORE) && CGO_ENABLED=1 go build -tags cgoprobe -o ../apps/shirei/bin/cgoprobe/server ./cmd/server) 2>bin/cgoprobe/server.log; \
	 then echo "CGOPROBE web-remote-server PASS"; else echo "CGOPROBE web-remote-server FAIL $$(head -1 bin/cgoprobe/server.log)"; fi

clean:
	find bin -mindepth 0 -delete 2>/dev/null || true
