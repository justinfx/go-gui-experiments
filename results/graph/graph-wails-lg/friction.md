# Friction log: graph-wails-lg

### 11:35 graph.js loads the topology with fetch
library. One change to graph.js: `G.load` uses a `G.fetchGraph(size)` hook when present (else the original fetch of /graph.json). The Svelte side builds the GoTTH GraphDTO shape from the Wails bindings. geom.js is unchanged. 5 min.

### 11:40 Classic scripts in a Vite app
tooling. graph.js and geom.js are IIFEs that expect `window.litegraph`, `#canvas-wrap`, `#graph` and a `#palettes` JSON script element. Loading them as ES modules breaks geom.js (`this` is undefined), so they live in public/lg and are injected as script tags in order from the Canvas component, which also creates the palettes element. 10 min.

### 11:45 Curve params
core-issue (same as GoTTH). graph.js takes CurveOffset as {min, k}; added a Go binding `Curve()` that measures graph.CurveOffset. 3 min.

### 11:50 Find searched stale titles
library. graph.js Find searches the DTO titles, which `updateNode` does not change; the glue updates the DTO title after a save. 5 min.

### 11:55 Unit test of the classic geom.js
tooling. vitest cannot require the IIFE directly; the test evaluates the file text with a fake `module`. 5 min.
