# Friction log: graph-gotth

### 10:50 LiteGraph distribution choice
library. Two candidates: `litegraph.js` 0.7.18 (unmaintained since 2024) and `@comfyorg/litegraph` 0.17.2 (maintained). Picked the Comfy fork; its UMD global is `window.litegraph.js`, not `LiteGraph`. 5 min.

### 10:55 LiteGraph drawing does not match the spec
library. LiteGraph draws its own node chrome, slots and link styles; matching the section 4.2 look needed replacing `LGraphCanvas.drawNode` and `drawConnections` on the instance. Links are kept outside LiteGraph (no slots) so the library cannot start link drags. LiteGraph keeps the use: view transform, pointer handling, hit test, select, node drag, bring to front. 15 min.

### 11:00 LiteGraph culling uses device pixels
library. `DragAndScale.computeVisibleArea` reads `element.width` (device pixels), so on Retina the visible area is twice too big. Fixed by giving `ds.element` an object reporting CSS pixels. Links only redraw on the background canvas when it is dirty, so every front redraw also marks it dirty (links follow drags). 10 min.

### 11:00 Wheel and pinch
library. Legacy navigation zooms on every wheel; "standard" mode turns drag-empty into rectangle select. Used legacy (drag pans) and a capturing wheel handler of our own (pan; Ctrl/Cmd zoom about pointer), plus Safari `gesturechange` for pinch in WKWebView. 5 min.

### 11:02 LGraphNode is an ES class
library. `LGraphNode.call(this)` throws; needs `class extends`. 2 min.

### 11:03 templ escapes JSON inside script
framework. `{ value }` inside `<script type=application/json>` is HTML-escaped; used `templ.Raw` for the whole tag. 3 min.

### 11:05 htmx form not bound in time
framework. An `hx-post` form swapped in by `htmx.ajax` is processed after the settle delay; a Save right after the swap did a native GET submit and reloaded the page. Replaced `hx-post` with a submit listener calling `htmx.ajax("POST", ..., {source: form})`. 10 min.

### 11:05 shadcn slider has no setter
framework. The shadcn-templ Slider cannot be set from JS (to follow the number field), so float params use a native range input styled with `accent-primary`. 3 min.

### 11:06 core.Prefs has no graph size field
core-issue. The size is stored in `Prefs.Search` (a free string Sanitize keeps). 3 min.
