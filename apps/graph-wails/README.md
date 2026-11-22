# GGUIX Graph - Wails

Node graph editor on Wails v3, Svelte 5 and Svelte Flow (@xyflow/svelte 2.0.2).

Bootstrap: `make deps`

- `make run`: build and run the desktop app
- `make web` (`PORT=8091 make web` to override): serve the web target, default port 8090
- `make bench`: desktop bench (GGUIX_BENCH=1), metrics on stdout
- `make bench-web`: server for http://localhost:8090/?bench=1, metrics in the browser console
- `make test`: Go tests and vitest
- `make clean`

Env: `GGUIX_LATENCY_MS`, `GGUIX_PREFS_DIR`, `GGUIX_SELECT=<id>` (select a node after launch, for screenshots).
