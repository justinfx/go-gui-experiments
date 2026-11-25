# GGUIX - Shirei

Shirei v0.10.0 (immediate-mode Go GUI, Cocoa/Metal on macOS, WebGL2 in the browser). Pure Go, builds with `CGO_ENABLED=0`.

## Prerequisites

- Go 1.27.3 (macOS arm64). Nothing else for the desktop app.
- Web targets: a browser with WebGL2 (falls back to a software canvas).

## Bootstrap from a clean machine

Shirei has no project template. The setup that was run (already done in this repo):

```
go mod init gguix/apps/shirei
go mod edit -require gguix/core@v0.0.0 -replace gguix/core=../../core
go get go.hasen.dev/shirei@v0.10.0 go.hasen.dev/shirei/ext/window@v0.10.0 go.hasen.dev/shirei/ext/darkmode@v0.10.0
go mod tidy
```

Then:

```
make deps      # go mod download + go install shirei_web and shirei_bundle @v0.10.0
make run
```

## Targets

| Target | What it does |
|---|---|
| `make dev` | `go run .` (no hot reload in Shirei) |
| `make build` | `bin/gguix-shirei` |
| `make run` | build and launch |
| `make test` | headless tests T1 to T12; ends with `GGUIX_TESTS ...` |
| `make bench` | desktop bench (`GGUIX_BENCH=1`) |
| `make web` | `shirei_web` build into `bin/web`, served by core server on :8090 |
| `make web-remote` | same with `-tags remote` (via `GOFLAGS`) |
| `make bench-web` | serve web build; open `http://localhost:8090/?bench=1` |
| `make package` | `shirei_bundle -platform macos`; needs a Developer ID identity, else prints UNSUPPORTED, exit 3 |
| `make cgoprobe` | `-tags cgoprobe` builds of each target |
| `make cross-windows` / `make cross-linux` | `CGO_ENABLED=0` cross builds |
| `make clean` | remove `bin/` |

`go run . -png out.png` renders one settled frame headlessly (no window).

Note: run `go doc` on Shirei with `GOWORK=off` from this module; the published module ships a `go.work` that breaks tooling inside the module cache.
