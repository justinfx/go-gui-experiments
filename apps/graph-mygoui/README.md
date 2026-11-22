# GGUIX Graph - MyGo (native UI)

Node graph editor on MyGo v0.9.0's native UI (package `ui`, self-drawn on the GPU, no webview). One codebase for the macOS desktop app and the browser (WASM).

## Bootstrap

Needs Go 1.27.3 and the Xcode Command Line Tools. The `mygo` CLI is pinned by the `tool` line in `go.mod`. Setup was copied from `ref/mygoui` (itself from `mygo init -template native`).

```sh
cd apps/graph-mygoui
make deps
make run
```

## Commands

| Command | What it does |
|---|---|
| `make deps` | Download modules, build the pinned `mygo` CLI. |
| `make build` | `go tool mygo build -skip-dmg`, executable copied to `bin/gguix-graph-mygoui`. |
| `make package` | `.app` bundle at `bin/GGUIX-graph-mygoui.app`. |
| `make run` | Build and run the desktop app. |
| `make web` | Build the WASM target to `bin/web` and serve it with `core/cmd/server` on `PORT` (default 8090). |
| `make web-remote` | Same, built with `-tags remote` (graph API from the server). |
| `make bench` | Desktop bench (`GGUIX_BENCH=1`), prints `GGUIX_METRIC` lines. |
| `make bench-web` | Serve the web build; open `http://localhost:8090/?bench=1`, metrics in the console. |
| `make test` | Unit tests, prints `GGUIX_TESTS ...`. |
| `make clean` | Remove `bin/`, `build/`, `.mygo/`. |

`PORT=8093 make web` serves on another port. `GGUIX_DEMO_SELECT=<title text>` selects the first matching node at load (used for screenshots).

## Layout

`viewport.go` (pure math: transform, fit, zoom about a point, culling, hit testing, bezier flattening), `canvas.go` (custom canvas widget: paint and input), `view.go` (toolbar, panel, status bar, dialog), `app.go` (state, loading, selection, save, prefs), `bench.go` + `probe_*.go` (bench mode), `main_desktop.go` / `main_web.go`.
