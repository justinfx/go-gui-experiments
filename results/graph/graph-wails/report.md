# Report: graph-wails (Wails v3 + Svelte + Svelte Flow)

## Lines of code
- Go: 459 (service, prefs, desktop/web entry, gzip copied from reference)
- Svelte/TS UI: 528 (App 96, Canvas 57, GraphNode 97, GraphEdge 14, Panel 100, state 326... incl. bridge)
- Bench: 120; tests: 60 (vitest, 11 tests)
- Setup copied from the reference: build/, Taskfile, shadcn ui components

## Minutes
- Setup + Go side: ~20; UI: ~40; desktop target: ~10; web target: ~10; verification + results: ~30

## What fought me
- bits-ui Slider changed form values on mount, making panels dirty (and hanging one desktop bench run on the discard dialog).
- Go nil slices as null through bindings.
- Headless UI verification needed a hand-written CDP driver.
- Svelte Flow itself was smooth: custom nodes/edges, culling and viewport API covered everything; zooming via Ctrl+wheel uses its pinch handler, so one mouse wheel notch is a big zoom jump.
