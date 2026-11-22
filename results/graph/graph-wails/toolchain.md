# Toolchain: graph-wails

- Go 1.27.3 darwin/arm64, Wails v3.1.0 (wails3 CLI v3.1.0), Node 26 / npm 11
- Svelte 5.57.3, Vite 8.3.6, Tailwind 4.3.5, shadcn-svelte components, bits-ui 2.20.6, paneforge, mode-watcher (all from the reference app)
- Graph library: @xyflow/svelte 2.0.2 (exact)

## Commands (apps/graph-wails)
- `make deps`: install wails3, `npm ci`, `go mod download`
- `make build` / `make run`: desktop binary bin/gguix-graph-wails
- `make web` (PORT=8090 default): Wails server mode on the port
- `make bench`, `make bench-web` (open http://localhost:8090/?bench=1)
- `make test`: go test + vitest; `make clean`

## Cold build times
- desktop (`make clean && make build`, includes bindings + vite): 29.2 s
- web (`make build-web` after clean frontend): 10.4 s
