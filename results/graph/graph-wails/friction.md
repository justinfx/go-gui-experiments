# Friction log

### 10:40 Go nil slices arrive as null
library/framework. Nodes without inputs or outputs come over the Wails bindings as `null`, and the generated TS models type them as arrays, so `.map` crashed. Normalized on load. 5 min.

### 10:50 Svelte Flow EdgeTypes typing
library. A custom edge with a required `data` prop does not type-check against `EdgeTypes`; cast inside the component. 3 min.

### 10:55 bits-ui Slider edits the form on mount
library. The Slider reports a step-snapped value on mount, which marked the panel dirty and made the desktop bench stop at "Discard unsaved changes?" (the user had to close it). Fixed: only a move larger than half a step edits; bench mode also never asks. 15 min.

### 11:00 Port names hidden in small-graph screenshots
library/design. Fit puts the small graph at 37%, under the 40% level-of-detail threshold, so port names are hidden there. Expected per the chosen LOD. 0 min.

### 11:05 No core.Prefs field for graph size
core-issue. core.Prefs has no graph size field, so the app keeps graph-prefs.json in the core prefs dir (GGUIX_PREFS_DIR honoured). 5 min.

### 11:05 Headless verification needs a CDP driver
tooling. No Playwright allowed beyond the stack, so a small Node CDP script (outside the repo) drives headless Chrome for UI checks and the web bench. 15 min.

### 11:40 Spec fix: zoom 2% to 400%, new zoom_out step, wheel zoom step
framework. Svelte Flow's pinch handler made one Ctrl+wheel notch a huge jump; replaced with an own capture-phase wheel handler (about 10% per notch, about the pointer). 10 min.

### 12:00 Performance pass
library. (1) Selection now goes through the data of the affected node and edge objects only; every other object keeps its identity, which Svelte Flow's getLayoutedEdges reuses, and only the touched components re-render (before: the whole 7,485-edge array was reordered and every GraphEdge derived its color from the global selection). Selected links use zIndex 1 to draw on top. (2) A zoom-level state changes only when a LOD threshold is crossed; below 20% nodes render a cheap variant (box and title bar color, no text, port circles or names). Handles are kept so link anchors stay exact. (3) Measured onlyRenderVisibleElements off in Chrome: zoom_out max gap 346 ms instead of 2153 ms, but pan p95 went from 1 to 31 ms and ready from 1.2 to 1.75 s, and section 4.2 requires culling, so culling stays on. The remaining zoom_out stall is mounting ~5,000 node components in one frame when the view widens; desktop WebKit is about 4x slower at that than Chrome. 40 min.

### Coordinator fix after hands-on: false "Discard unsaved changes?"
Category: library. The author saw the discard prompt when clicking between nodes with nothing changed. bits-ui's Slider reports values on mount and when its value prop changes (a new node's details), and the half-step guard did not catch it when the panel's components were reused between nodes of the same kind. The bench never showed it because bench mode skips the discard prompt. Fix: the params block is keyed by node id (fresh controls per node), and a slider edits the form only while the user is touching it (pointer or keyboard). Minutes lost: about 10 (coordinator).
