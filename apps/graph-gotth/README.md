# GGUIX Graph - GoTTH

Node graph editor on GoTTH (Go, templ, Tailwind, htmx, shadcn-templ) with LiteGraph
(`@comfyorg/litegraph` 0.17.2, UMD build vendored under `static/vendor/litegraph/`).
One Go server renders the page and the properties panel (templ fragments swapped by htmx)
and serves the topology as JSON (`/graph.json`) to the canvas island (`static/graph.js`).
Desktop: the same server inside a `webview_go` window. Web: the server on port 8090.

## Bootstrap

```sh
cd apps/graph-gotth
make deps     # templ v0.3.1100, shadcn-templ v2.0.0, Tailwind v4.3.5, htmx 2.0.11, LiteGraph 0.17.2 (only if missing)
make run      # desktop app
make web      # web target on http://localhost:8090 (PORT=8092 make web for another port)
```

## Commands

| Command | What it does |
|---|---|
| `make deps` | Installs tools and vendored JS. Safe to rerun. |
| `make gen` | `templ generate` and the Tailwind build. |
| `make build` / `make run` | Desktop binary `bin/gguix-graph-gotth` / run it. |
| `make package` | `bin/GGUIX-graph-gotth.app` (binary plus Info.plist). |
| `make build-web` / `make web` | Web server binary / serve on `$(PORT)` (default 8090). |
| `make bench` | Desktop bench (`GGUIX_BENCH=1`), prints `GGUIX_METRIC` lines and quits. |
| `make bench-web` | Serves the web target; open `/?bench=1`, metrics in the console. Or headless: `node tests/browser/bench-web.mjs http://localhost:8090`. |
| `make test` | Go tests and the Node geometry tests. |
| `node tests/browser/ui.mjs http://localhost:8090` | Drives the web target in headless Chrome and checks section 4. |
| `make clean` | Removes build output and generated files. |

Env: `GGUIX_LATENCY_MS`, `GGUIX_PREFS_DIR`, `GGUIX_BENCH`, `GOTTH_PORT`, `GOTTH_DEV=1` (static files from disk),
`GGUIX_SELECT=<id>` (desktop, selects a node after launch) and `GGUIX_SHOT_VIEW=center:<id>:<zoom>` (desktop, selects a node and centers it at the zoom, e.g. `center:102500:1`); both are screenshot hooks.
