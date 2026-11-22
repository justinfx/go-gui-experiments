# GGUIX Graph: NSGo

Node graph editor on NSGo (pinned as in `ref/nsgo`). The canvas is a `core.Canvas` drawn with NSGo's `Drawing` API; toolbar and properties panel use NSGo `ui` widgets. One codebase builds the macOS app and the WebAssembly page.

Bootstrap: Go 1.27.3 only. `make deps`.

| Target | What it does |
|---|---|
| `make build` | `bin/gguix-graph-nsgo` (CGO_ENABLED=0) |
| `make run` | build and start the desktop app |
| `make package` | `bin/GGUIX-graph-nsgo.app` via `go tool nsgo build` |
| `make web` | build the site into `bin/web`, serve it on `SERVE_PORT` (default 8090) |
| `make web-build` | build the site only |
| `make bench` | desktop bench (`GGUIX_BENCH=1`) |
| `make bench-web` | build and serve; open `http://localhost:8090/?bench=1` |
| `make test` | unit tests (viewport math, culling, hit tests, bezier controls, form mapping) |
| `make clean` | remove `bin/` |

Files: `viewport.go` (pure math), `model.go` (state, selection, save, prefs), `canvas.go` (drawing, pointer/wheel/pinch), `view.go` (toolbar, panel, status bar, dialog), `bench.go`, `main_*.go`, `platform_*.go`.
