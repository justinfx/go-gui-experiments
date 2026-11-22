# Capabilities: graph-mygoui

Verification: unit tests (viewport math, culling, hit test, bezier, find, form dirty/edit, late reply), bench mode on both targets, screenshots. No UI driving with clicks/keys (coordinator rule: user is at the machine); items marked "not driven" need a hands-on check.

## 4.1 Window and layout
- done: title `GGUIX Graph - MyGo`, 1280 x 800 default, minimum 1024 x 640 (WindowOptions).
- done: toolbar Small|Large (Select, default Large), Fit, zoom label, Find node field (Enter = Submitted), spacer, theme System/Light/Dark.
- done: canvas and panel in `ui.SplitPercent` (70/30, draggable divider).
- done: status bar text per spec.

## 4.2 Canvas
- done: background `Canvas`, dot grid in `Grid`, hidden below 30% zoom.
- done: node drawing per spec (rounded box radius 6 at 100%, title bar Kind color, KindText title, 8 px status dot, ports with names). Title clipped to the bar.
- done: links as 2 px cubic beziers, flattened to polylines (see friction), `Link[type]`.
- done: selection outline 2 px `Selected`; selected node's links drawn in `Selected` after the other nodes, and the selected node on top.
- done (not driven): click select, click empty clears, Esc clears (window shortcut when no text field has focus), drag node (local), drag empty pans, scroll pans, Cmd/Ctrl+wheel and pinch (`InputZoom`) zoom about the pointer, 2% to 400%, Fit and F key (40 px margin).
- done: culling of nodes and links (link culled by control-polygon box); LOD: below 40% no port names, below 20% title bar and body only (no text, ports, border).
- done: zoom range 2% to 400% (spec fix), so Fit and launch show the whole large graph.
- done: fit on launch; size switch reloads, clears selection, fits.

## 4.3 Properties panel
- done: `Select a node.`; header kind and ID plus `Loading…` at once; late Detail replies dropped by a generation check (unit tested).
- done: Title, Status dropdown, params (float slider + text field kept in sync, rounded to 2 decimals; int and string text fields; bool checkbox; enum dropdown), Upstream/Downstream, Cook time, Updated `YYYY-MM-DD HH:MM` (local time), Notes text area 3 lines.
- done (not driven): Save/Revert enabled when dirty with `Unsaved changes`; validation errors shown under fields via `Field.Error` (theme error color), stays dirty; on success panel reloads and canvas title/status update (bench save step checks the canvas title).
- done (not driven): Revert, selecting another node, Find, size switch while dirty ask `Discard unsaved changes?` (Cancel / Discard). Clearing by empty click or Esc also asks.

## 4.4 Preferences
- done: size, theme, window size saved via `prefs.Default("graph-mygoui")` (core.PrefsStore); size in `Prefs.Search` (see friction). Bench mode does not save. Browser uses localStorage via the same store.

## 4.5 Targets
- done: desktop (`make run`), web (`make web`, port 8090, `PORT` variable).

## 5 Bench
- done on both targets; no modal can appear in bench (selection goes straight to selectNode, the form is never dirty when a new node is selected).
