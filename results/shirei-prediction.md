# Shirei: prediction before building (2026-11-25)

Written before any code, from the repo README, its docs (tutorial, virtual
list), a skim of the source tree at v0.10.0 (commit `1a03e95`, 2026-11-24)
and the earlier addenda results. To be compared with the measured results
afterwards.

Preflight facts used:

- Immediate mode: the UI is a function re-run per requested frame; widget
  state lives in identity-keyed hooks.
- Desktop backends: Cocoa (macOS), Wayland first and X11 second (Linux),
  Win32; also iOS and Android. A WASM/WebGL2 browser backend with a software
  fallback. README: desktop cross compilation works without cgo, macOS
  included.
- Has a `Table` widget and a `VirtualList`. The stock `Table` takes the whole
  row slice, which does not fit a paged 1M-row core directly.
- Has an open file dialog, `OpenURL` and `RevealInFileManager`, and X11
  clipboard code. No sign of a save dialog or desktop notifications; a menu
  bar is unclear.
- Young: first commit 2025-09, versions up to v0.10.0, one author.

| Metric (desktop, macOS) | Prediction | Basis |
|---|---|---|
| Ready (ms) | 250 to 450 | self-drawn GPU starts: MyGo native UI 236, go-gui 277, Gophics 399 |
| Jump to row 500k (ms) | 75 to 110 | every virtualized table landed at 69 to 146 |
| Table scroll, max frame gap (ms) | 12 to 30 | GPU self-drawn apps 11 to 40; a whole-frame rebuild adds some cost |
| Switch to cards (ms) | 60 to 120 | VirtualList exists, so less hand-building than go-gui (117) |
| Sort (ms) | 250 to 290 | core-bound; most apps 241 to 284 |
| Peak memory (MB) | 200 to 350 | glyph caches and GPU buffers, like MyGo native UI (219) to Gophics (332) |
| Cold build (s) | 8 to 15 | pure Go, purego for system libraries; Gophics 8.8, MyGo native UI 13.7 |
| Blind style (1 to 5) | 3 | default flat theme, agent-built cells |

| Metric (browser, Chrome) | Prediction | Basis |
|---|---|---|
| Download, gzip (MB) | 3.5 to 5.0 | Go WASM plus a text stack and embedded font; Gophics 4.5, MyGo native UI 4.0 |
| Ready (ms) | 700 to 1,100 | WASM builds ranged 681 to 1,453 |
| Table scroll, max frame gap (ms) | 50 to 120 | WebGL2 like the other self-drawn WASM builds (51 to 151) |

Other calls:

- **cgo:** `CGO_ENABLED=0` builds on macOS, Linux and Windows.
- **The table:** the agent has to page the core into the widget itself, or
  build the table on `VirtualList`. More custom code than NSGo or Gophics for
  the same table, and the largest "custom cells" figure of the self-drawn
  apps after Fyne and Cogent.
- **Code size:** the fewest shared lines of the self-drawn apps for the form
  and layout (immediate mode is compact), but more for the table plumbing.
  Net about 1,600 to 2,200 shared lines.
- **Idle CPU:** near zero when idle, as the docs claim (frames only on input
  or request).
- **Native features:** gaps for notifications and the save dialog; the menu
  bar partial or missing; clipboard works.
- **Linux container (X11 and Wayland):** starts on both; about 8 of 12 checks
  pass. Likely failures: notifications, native menus, dark mode follow.
- **Hands-on:** identity bugs in the table (selection or focus landing on the
  wrong row after scrolling or sorting) are the most likely bug class.
- **Overall:** speed close to Gophics and go-gui, behind MyGo native UI; the
  weakest native-feature coverage after Gophics.

## Style ranking (still before any code)

| App | Measured blind | Predicted place for Shirei |
|---|---|---|
| MyGo native UI | 5 | above Shirei |
| NSGo | 4 | above Shirei |
| Gophics | 3 | tie with Shirei |
| Shirei | (predicted 3) | |
| go-gui | 1 to 2 | below Shirei |
| Fyne | 2 | below Shirei |
| Cogent | 1 to 2 | below Shirei |

- **Author's hands-on score:** 3 out of 5. The model is the one the author
  finds less natural, which may color the code-reading verdict but should not
  move the measured rows.
- **Code reading (author):** likely to read as compact for the form and
  toolbar, and harder to follow for the table (keys, hooks, paging).

## Scorecard (measured 2026-11-25, after fix pass 2)

| Call | Predicted | Measured | Result |
|---|---|---|---|
| Ready (ms) | 250 to 450 | 269 | hit |
| Jump (ms) | 75 to 110 | 91 | hit |
| Table scroll max gap (ms) | 12 to 30 | 16.7 | hit |
| Switch to cards (ms) | 60 to 120 | 133 | near miss |
| Sort (ms) | 250 to 290 | 267 | hit |
| Peak memory (MB) | 200 to 350 | 362 | near miss |
| Cold build (s) | 8 to 15 | 5.5 | miss (faster) |
| Blind style | 3 | 3.5 | near miss |
| Browser download (MB) | 3.5 to 5.0 | 4.0 | hit |
| Browser ready (ms) | 700 to 1,100 | 933 | hit |
| Browser scroll max gap (ms) | 50 to 120 | 50 | hit |
| No cgo, any desktop | yes | yes | hit |
| Shared lines | 1,600 to 2,200 | 1,688 | hit |
| Custom cells among the largest | yes | 118, the smallest | miss |
| Native gaps: notifications, save dialog, menu bar | yes | yes, all in-window | hit |
| Linux checks | about 8 of 12 | everything passed or fell back in-window; no WM_CLASS on X11, no desktop notification | miss (better) |
| Identity bugs in the table | likely | none found | miss |
| Author's hands-on style | 3 | 3.5 to 4 | near miss |
| Idle CPU near zero | yes | 1.6% of one core (0.48 s CPU in 30 s idle; MyGo native UI 0.1%, Gophics 0.1%; Shirei's own demos 1.6 to 2.1%) | miss |

10 hits, 4 near misses and 5 misses of 19 scored calls. The misses mostly
underestimated Shirei: faster to build, less cell code, better on Linux, and
no identity bugs.
