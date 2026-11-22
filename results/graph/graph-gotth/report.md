# Report: graph-gotth

## Lines of code (hand-written, excluding shadcn-templ components and vendored JS)

| Part | Lines |
|---|---|
| Go server, cmd/web, cmd/desktop (app.go, main files, gzip copy) | about 600 |
| Go tests | about 100 |
| templ views (page, panel) | 278 |
| Canvas island (graph.js) + geometry (geom.js) | 518 |
| Page glue (app.js) | 212 |
| Bench (bench.js) | 112 |
| Browser tests and CDP driver | 276 |
| Makefile | 80 |

## Minutes

About 75 minutes total: 15 setup (copying the reference layout), 35 canvas and panel, 15 testing and bench, 10 results. Both targets come from the same server code, so neither target cost extra beyond the desktop main.

## What fought

- LiteGraph's own drawing and link model do not match the spec, so drawing was replaced and LiteGraph used for interaction only.
- LiteGraph culling in device pixels, wheel modes, ES class constructor.
- htmx binding timing on a freshly swapped form (native submit reload).
- templ escaping JSON in a script tag; shadcn Slider without a JS setter; core Prefs without a size field.
