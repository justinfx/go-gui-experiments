# Toolchain: graph-wails-lg

Same as graph-wails (Go 1.27.3, Wails v3.1.0, Svelte 5.57.3, Vite 8.3.6, Tailwind 4.3.5, shadcn-svelte, bits-ui) except the canvas:
- @comfyorg/litegraph 0.17.2 UMD build, plus graph.js and geom.js, copied from ref/gotth-graph-js into frontend/public/lg (loaded as classic scripts, not bundled). @xyflow/svelte removed.

Commands (apps/graph-wails-lg): `make deps`, `make run`, `make web` (PORT, default 8090), `make bench`, `make bench-web`, `make test`, `make clean`.

Build times after `make clean` (Go build cache warm from graph-wails, so not truly cold): desktop 6.4 s, web 3.9 s.
