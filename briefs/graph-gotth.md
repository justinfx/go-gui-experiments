# GGUIX node graph brief: GoTTH (Go, templ, Tailwind, htmx) with LiteGraph

Date: 2026-11-22

You are building a node graph editor app (GGUIX Graph) with **GoTTH (Go, templ, Tailwind, htmx) with LiteGraph**, as one of four apps built in parallel from this same spec with different stacks. Each must give the same user experience, so follow section 4 exactly. Where it says MUST, there is no discretion.

## 1. Stack

| Item | Version |
|---|---|
| Go | `go1.27.3 darwin/arm64` (installed) |
| Host | macOS 26.6, Apple Silicon. Xcode Command Line Tools, Node 26 / npm 11, Google Chrome, Docker Desktop installed. |
| GoTTH | the versions the reference app uses (templ, Tailwind, htmx, shadcn-templ, `webview_go` desktop window); see `ref/gotth/` |
| Graph library | **LiteGraph** (canvas-based node graph): use a maintained distribution and vendor its built JS and CSS file into the app (the reference app uses no npm build; keep it that way). Record which distribution and version, and why. The graph is a JavaScript island in the server-rendered page: Go serves the topology as JSON, htmx and templ drive the properties panel where that fits. Style LiteGraph's nodes and links with the section 3 colors. |

## 2. Rules

- **Workspace**: work only inside this workspace root. Do not read or search outside it, except your Go module cache, `node_modules`, the npm cache, Homebrew prefixes and the docs of the tools listed here.
- **Reference app**: `ref/gotth/` is a finished app (an item table) built on the same stack for an earlier test. It is read-only. Use it to see how this stack is set up here: project layout, build and packaging, how the desktop and web targets are produced, bindings, theming. Build your app in `apps/graph-gotth/` (module `gguix/apps/graph-gotth`, with `replace gguix/core => ../../core`). Copy setup from the reference where it fits; the graph UI itself is new.
- **`core/` is read-only.** Problems go in `friction.md` under `core-issue`.
- Verify every API against the pinned or installed version's source or docs; do not code from memory.
- **Timebox**: a blocked requirement gets 3 genuinely different attempts or 45 minutes, then record it as a `gap` in `capabilities.md` with what you tried and move on.
- **Parallel work**: three other agents are building on this machine at the same time. Use port **8092** for your web server and any dev server while working (make the port a variable defaulting to 8090 for the final targets), and kill every process you start when you are done with it. Never kill processes you did not start. Bench numbers you take are provisional; the coordinator reruns them alone afterward.
- Do not add dependencies beyond those named in section 1 and what the stack's template needs, unless a requirement is impossible without one; record any addition in `friction.md`.
- Plain English in all results; no em dashes.

## 3. The graph backend (`gguix/core/graph`, read-only)

Read `go doc -all gguix/core/graph` before starting. Summary:

- `graph.Service` with `Graph(ctx, size)`, `Detail(ctx, id)` and `Update(ctx, edit)`. Each call adds the simulated latency (50 ms by default, `GGUIX_LATENCY_MS` overrides).
- Sizes: `small` (40 nodes, 48 links) and `large` (5,000 nodes, about 7,500 links, about 14,000 x 15,000 graph units).
- `backend.OpenGraph()` returns the in-process service, or with build tag `remote` an HTTP client for the page origin or `$GGUIX_REMOTE_URL`. The server in `core/cmd/server` serves the graph API at `/api/graph...` (see `graph.Handler`) next to the item API.
- Layout comes from the data: `Node.X`, `Node.Y`, `Node.Width()`, `Node.Height()`, `Node.InputPos(i)`, `Node.OutputPos(i)`, `graph.PortRadius`, and links are cubic beziers whose control points are offset horizontally by `graph.CurveOffset(x1, x2)` (out of the output port to the right, into the input port from the left).
- Colors: `graph.Colors(dark)`. The graph canvas, nodes, ports and links use exactly these; everything else uses the framework's or library's default look.
- `graph.Validate` / `graph.ValidateParam` give the field errors (`*core.ValidationError`, field names `title`, `status`, `notes`, `param:<name>`). `graph.FormatFloat` and `graph.FormatCookMs` format values.

Do not reimplement any of this in the UI. A web UI that runs JavaScript gets the data as JSON from its Go side (bindings, an endpoint, or the page origin's `/api/graph`).

## 4. Application behavior (identical in every app)

### 4.1 Window and layout

- Title `GGUIX Graph - <App>`, default 1280 x 800, minimum 1024 x 640.
- **Toolbar** (left to right): graph size selector `Small` | `Large` (default Large); `Fit` button; zoom label `NN%`; find field, placeholder `Find node`, Enter selects the first node whose title contains the text (case-insensitive) and centers it; spacer; theme dropdown `System`, `Light`, `Dark`.
- **Main area**: the graph canvas (about 70% width) and the properties panel (about 30%), side by side. A draggable divider if the stack offers one.
- **Status bar**: `<n> nodes · <m> links · zoom NN% · <selected title or "nothing selected"> · last fetch <ms> ms` (the duration of the last Detail or Update call).

### 4.2 Canvas

- Background `Canvas` with a dot or line grid in `Grid` that pans and zooms with the graph (the grid may be hidden below 30% zoom).
- **Node**: rounded box (radius about 6 px at 100%), `NodeBody` fill, 1 px `NodeBorder`. Title bar of height `graph.NodeHeaderH` filled with `Kind[kind]`, the title in `KindText`, and a status dot (8 px) in `Status[status]` at its right end. Below it one row per port: input ports as `PortRadius` circles on the left edge with their names to the right, outputs on the right edge with their names to the left, circles in `Port[type]`, names in `NodeText`.
- **Link**: a 2 px cubic bezier in `Link[type]` from output port to input port, per section 3.
- **Selection**: one node at a time. The selected node gets a 2 px `Selected` outline, and its links are drawn in `Selected` and on top.
- **Interaction**:
  - Click a node to select it; click empty canvas to clear the selection; `Esc` also clears it.
  - Drag a node to move it (local only, not saved); its links follow live.
  - Drag empty canvas to pan. Two-finger trackpad scroll (and the mouse wheel) pans too.
  - Zoom with pinch, or Cmd/Ctrl plus wheel, about the pointer, from 2% to 400%. `Fit` (and the `F` key) fits the whole graph with a 40 px margin.
  - The large graph MUST stay interactive: draw only what is visible (cull nodes and links outside the viewport), and you MAY simplify drawing when zoomed out (for example below 40%: no port names; below 20%: title bars only, no text). Record what you did.
- On launch the graph is fitted to the view. Switching size reloads the graph (with the latency), clears the selection and fits.

### 4.3 Properties panel

- Nothing selected: `Select a node.` and no controls.
- On selection, immediately show the node's kind and ID as a header and `Loading…` below it, then call `Detail` and show the result. If another node is selected before a reply arrives, the late reply MUST be ignored (never show node A's details while B is selected).
- Fields, top to bottom:

| Label | Control |
|---|---|
| Title | text field |
| Status | dropdown of `graph.AllStatuses` |
| one row per `Param`, labeled with its name | `float`: slider from Min to Max plus a numeric text field showing the same value; `int`: integer field; `bool`: checkbox; `enum`: dropdown; `string`: text field |
| Upstream, Downstream | read-only counts |
| Cook time | read-only, `FormatCookMs` |
| Updated | read-only, `YYYY-MM-DD HH:MM` |
| Notes | multi-line text, 3 visible lines |

- Buttons `Save` and `Revert`. Any change makes the panel dirty: show `Unsaved changes`, enable both buttons. Save calls `Update` with the title, status, notes and every param value; on a `*core.ValidationError` show each message under its field in the theme's error color and stay dirty; on success reload the panel from the reply and update that node's title and status dot on the canvas.
- Revert, or selecting another node (on the canvas or with Find) while dirty, asks `Discard unsaved changes?` with `Discard` and `Cancel`; Cancel keeps the selection and the edits.

### 4.4 Preferences

Persist the size, theme and window size between runs (desktop), using the stack's normal mechanism or `core.PrefsStore` (`backend.Open("graph-<app>")`). Not required in the browser.

### 4.5 Targets

Both targets, from one UI codebase, the same way your reference app reaches them (section 2):

- **desktop**: the macOS app.
- **web**: the same UI in Chrome, served on port 8090.

Make targets: `run` (desktop), `web` (serve the web target on 8090), `bench`, `bench-web`, `clean`, plus whatever the reference app's tooling needs. `README.md` gives the bootstrap and every command.

## 5. Bench mode

Desktop: env `GGUIX_BENCH=1`. Web: URL `?bench=1`. Always the large graph, 50 ms latency, prefs in `GGUIX_PREFS_DIR` if set. Emit one line per step with `core.EmitMetric` (desktop stdout; web: `console.log` of the same `GGUIX_METRIC {json}` text).

A **UI tick probe** runs during steps 3 and 4: every 16 ms schedule a no-op on the UI thread and record the delay until it runs (browser: `setInterval` drift). `max_gap_ms` and `p95_gap_ms` are taken over the step. "Drawn" means the frame showing the new view has been rendered (after the stack's draw or paint call for it returns, or the next `requestAnimationFrame` in a browser).

1. `ready`: process start (web: `performance.timeOrigin`) until the large graph is loaded, fitted and drawn. Fields `ms`.
2. `center`: select node `102500` and center it at 100% zoom, until drawn and its details are shown. Fields `ms`.
3. `pan`: at 100% zoom, 200 steps, every 16 ms move the view by (+40, +15) graph units, then wait until drawn. Fields `total_ms`, `max_gap_ms`, `p95_gap_ms`.
4. `zoom_out`: first center the view on the graph's center (the middle of its bounds) at 100% and wait until drawn (not timed), then 60 steps, every 16 ms, zoom about the view center from 100% down to 5% (geometric steps), then wait until drawn. At 5% nearly the whole graph is visible. Fields `total_ms`, `max_gap_ms`, `p95_gap_ms`, `visible_nodes` (nodes drawn in the last frame).
5. `select`: select nodes `100100`, `100200`, ... `102000` (20 nodes) one after another, each time waiting until its details are shown. Fields `median_ms`, `max_ms`.
6. `save`: set the selected node's title to `Bench edit`, Save, until the reply is applied and the canvas shows the new title. Fields `ms`.
7. `done`, then the desktop app quits (web: stays open).

## 6. Testing

Automated tests for whatever is testable without a display (data mapping, viewport math: screen to graph coordinates, culling, hit testing, bezier control points). Then run both targets yourself and check every behavior in section 4 by driving the UI where the stack allows; record what you could not verify.

## 7. Results files (`results/graph-gotth/`)

- `toolchain.md`: tools, versions, every command, and the cold build time of each target.
- `friction.md`: a running log, written as you go: `### HH:MM title`, category (`framework`, `library`, `core-issue`, `tooling`, `docs`), what happened, minutes lost.
- `capabilities.md`: each requirement in section 4 as done, partial or gap, with how.
- `timings.md`: bench output from two desktop runs and two web runs.
- Screenshots (section 8): `graph-small-light.png`, `graph-large-dark.png` (fitted), `graph-selected-dark.png` (small graph, a node selected with details shown), `web-graph.png`.
- `report.md`: lines of code per part, minutes per target, and what fought you.

## 8. Screenshots (mandatory)

Capture only the app's own window: `bench/shot.sh <process-name> <out.png>` with `GGUIX_SHOT_IDENTITY=user@host`. Plain `screencapture` without `-l` is forbidden. For the browser, do NOT capture a Chrome window (the user's own Chrome windows may be open): use headless Chrome, `--headless=new --screenshot=<out.png> --window-size=1280,800 <url>`, against your own server.

## 9. Done

Both targets build from `make` and run; section 4 works on both; bench lines produced on both; results written. Finish with a short report (what works, gaps, bench numbers, lines of code, where the stack fought you). Do not commit anything.
