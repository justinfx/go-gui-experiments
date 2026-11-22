# Report: graph-mygoui (MyGo v0.9.0 native UI)

## Lines of code (Go, non-blank counted as wc -l)
| Part | Lines |
|---|---|
| Canvas widget (canvas.go) | 285 |
| Viewport math (viewport.go) | 151 |
| App state / logic (app.go) | 442 |
| UI layout and panel (view.go) | 166 |
| Bench (bench.go, probe_*.go) | 214 |
| Entry points (main_desktop.go, main_web.go) | 93 |
| Tests (app_test.go) | 160 |
| Makefile | 63 |

## Minutes per target
- Shared code, desktop and tests: about 50 minutes.
- Web: about 10 extra minutes (fit/label issue, JS tick probe, headless console capture). Same code otherwise; `mygo build -platform web` just worked.

## What fought back
- Little. The custom canvas widget was direct: `Box.Draw` for painting, `HandleInput` for pointer, scroll (with `Precise`) and pinch (`InputZoom`). `StrokePolyline` keeps 7,500 links cheap.
- Element size is only known in the paint callback, so fit-on-launch needed a paint -> rebuild handoff.
- No after-present hook for the bench "drawn" measure.
- `core.Prefs` has no graph size field.
- The brief's "no CubicTo" is inaccurate: `CubeTo` exists; it was not used for performance reasons.

## Bench (provisional, medians of 2 runs)
Desktop: ready about 305 ms, center 54 ms, pan max gap 2.6 ms, zoom_out max gap 4 to 6 ms, select median 52 ms, save 52 ms.
Web (headless Chrome): ready 580 to 990 ms, center 70 ms, pan max gap 1.7 to 3.4 ms, zoom_out max gap 2 to 6 ms, select median 67 ms, save 67 to 68 ms.

## Not verified
Mouse/trackpad interaction, keyboard shortcuts, divider drag, discard dialog and validation display were not driven (no screen control allowed); they need a hands-on check.
