# Friction log: graph-mygoui

### 10:52 Brief says no CubicTo; MyGo v0.9.0 has `Path.CubeTo`
docs. `ui/path.go` has `QuadTo` and `CubeTo` (named CubeTo, not CubicTo). Not used anyway: `StrokePath` rasterizes a CPU mask per path, so links are flattened to polylines (2 to 32 segments, about one per 10 screen px, from the control polygon length) and drawn with `Painter.StrokePolyline`, which on the GPU draws each segment as a rounded rect. Minutes lost: 5.

### 10:55 core.Prefs has no field for the graph size
core-issue. `core.Prefs` is the item app's prefs (sort, search, categories...). The graph size is stored in `Prefs.Search` as `size:small|large`. Works, but it is a hack. Minutes lost: 5.

### 10:57 Fitting needs the canvas size, which only the paint callback knows
framework. Element size is reported to `Draw(func(p, r))`. Fitting inside paint left the toolbar zoom label stale (on the web it stayed at 100% even after `AnimationFrame` and `Invalidate` from inside paint). Fix: paint records the size and posts a rebuild; the view does the fit. Minutes lost: 10.

### 10:58 Bench "drawn" has no framework hook
framework. No after-frame/present callback on `mygo.Window`. Used a generation counter stored at the end of the Draw callback. Minutes lost: 5.

### 11:00 Web tick probe via RunOnMain is meaningless in WASM
framework. In the browser `mygo.RunOnMain` runs almost immediately (same JS thread scheduling), giving 0.1 ms gaps. Replaced on web by a syscall/js `setInterval` drift probe. Minutes lost: 5.

### 11:00 Getting console output from headless Chrome
tooling. No puppeteer; used `--enable-logging=stderr` and grepped the log. A first attempt backgrounded two Chromes in parallel and hung the shell. Minutes lost: 5.
