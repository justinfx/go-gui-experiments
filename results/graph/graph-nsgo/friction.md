# Friction: graph-nsgo

### 1 core.Prefs has no graph size field
core-issue. `core.Prefs` has theme and window size but nothing for the graph size, and `Sanitize` resets unknown `View` values. Stored the size in `Prefs.Search` as `size=small|large`. 5 min.

### 2 Canvas has only OnPress
framework. `core.Canvas` takes presses only; drag, wheel and pinch had to go on a wrapping `core.View` (OnPressDown, OnMouseMove with PressedButton, OnPressUp, OnWheel, OnPinch). Found by reading `core/element.go`; no example combines these. 10 min.

### 3 Bare binary not drivable by UI automation
tooling. The computer-use tool only targets bundled apps, so `make package` was needed to drive the window. GUI driving was then stopped (interrupted), so interaction checks are not done. 10 min.

### 4 Headless Chrome timing
tooling. The web bench under `--virtual-time-budget` gives distorted numbers (0 ms probe gaps, one 52 s save). Web numbers are not trustworthy; coordinator rerun needed. 5 min.

### 5 performance pass
framework. The main-thread probe showed about 0.6 s per frame at 5% zoom with 4,900 nodes visible. A macOS `sample` of the process during zoom_out put nearly all main-thread time in CoreGraphics path building, called from NSGo's drawing replay. First `CG::Path::append` (1,083 of ~1,565 samples), which comes from `CGContextAddPath` once per `RoundRect`. After that fix, `CG::Path::move_to_point` (950 samples). Building the Drawing on the engine side was negligible. Building one context path out of thousands of subpaths gets slower the bigger the path, so the "one big path per color" batching was the problem. Fixes, all with the plain Drawing API:
1. Batches flush every 200 shapes (Fill/Stroke then BeginPath), for the grid, links, bodies, title bars, status dots and ports.
2. Below 20% zoom, node bodies and title bars are plain `Rect`s with no border stroke. The corner radius is about 1 px and the border about 0.1 px there, so nothing visible changes. The look at 20% and above is unchanged.
I did not use a cached image or retained drawing: I found no NSGo API to render a Drawing to an image, or to change only the transform of a recorded drawing, and the two fixes were enough. 35 min.
