# Report: graph-wails-lg (Wails v3 + Svelte + GoTTH LiteGraph canvas)

Controlled experiment: graph-wails with only the Svelte Flow canvas replaced by GoTTH's LiteGraph canvas code.

## Lines of code
- Go: 470 (graph-wails 459 plus the Curve binding)
- Svelte/TS: 882 including tests and the unchanged panel/toolbar/bench; the new glue is state.svelte.ts (269, replaces the Svelte Flow state) and Canvas.svelte (48)
- Shared canvas JS, reused: graph.js 411 (3 lines changed), geom.js 113 (unchanged)

## Changes to the shared JS
- graph.js: `G.load` calls a `G.fetchGraph(size)` hook if set, instead of fetch('/graph.json'). Nothing else.
- geom.js: none.

## Minutes
About 45: copy and rename 5, glue and state 20, checks and bench 15, results 5.

## Result
With the same Wails shell, Svelte panel and bench, the LiteGraph canvas removes the zoom-out stall (desktop max gap 9 ms vs about 8 s) and cuts ready (about 650 ms vs 2 s) and select (about 70 ms vs 250 to 340 ms). The large costs in graph-wails came from Svelte Flow's one-component-per-node DOM model, not from Wails.
