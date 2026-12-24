# Wails FluidUI: prediction before building (2026-12-24)

Written before any code, from the v3.2.0 release post, the FluidUI docs, a
skim of the source at v3.2.0 (released 2026-12-23) and the earlier results.
To be compared with the measured results afterwards.

**The question.** FluidUI gives up the browser target. If an app only needs
the desktop, is it as good a choice as Fyne or Cogent, so that Wails alone
could cover both cases: a shared web frontend for desktop plus web, FluidUI
for desktop only?

Preflight facts used:

- Experimental and opt-in; the docs say APIs may change between releases.
- Retained tree built once in Go, properties bound to widgets, drawn on the
  GPU. No HTML, JavaScript or webview for the UI.
- Windows are Wails windows, so menus, dialogs, tray, notifications and
  clipboard come from Wails.
- The stock `DataGrid` and `DataTable` take all rows as a slice and page them.
  `VirtualList` takes a row count and a paint callback, which fits the core.
- No browser target for apps: the public window package reports unsupported
  there. The repo has an internal WASM demo host.
- macOS and Linux build with cgo by default; the docs describe a build
  without it. Linux needs GTK 4, and the install page also asks for the
  WebKitGTK 6.0 development package.

| Metric (desktop, macOS) | Prediction | Basis |
|---|---|---|
| Ready (ms) | 300 to 500 | self-drawn GPU apps 236 to 399, plus Wails startup (Wails 623 with a webview) |
| Jump to row 500k (ms) | 70 to 110 | every virtualized table landed at 69 to 146 |
| Table scroll, max frame gap (ms) | 12 to 25 | retained and GPU drawn; similar apps 11 to 19 |
| Switch to cards (ms) | 50 to 100 | same painted list with another row |
| Sort (ms) | 245 to 290 | core-bound |
| Peak memory (MB) | 250 to 400 | glyph and GPU caches, large toolkit |
| Cold build (s) | 25 to 45 | about 128,000 lines in the public package alone, plus cgo; Wails 39.2 |
| Shared lines | 1,800 to 2,400 | rich form widgets, hand-built table header and cells |
| Custom cells (lines) | 110 to 180 | painted cells |
| Blind style (1 to 5) | 4.5 | polished default look, close to modern web component kits |

Other calls:

- **The table:** the stock grid will not fit 1M paged rows. The agent builds
  the header, sort and columns on `VirtualList`.
- **cgo:** `CGO_ENABLED=0` builds and runs on macOS, and on Linux it builds.
- **Native features:** the best coverage of the self-drawn entries, because
  it inherits Wails' menu bar, dialogs and notifications.
- **Linux:** runs on X11 and Wayland in the container, but needs the software
  rendering switch there.
- **Likely bugs:** a one-day-old experimental release, so at least one real
  framework bug that needs a workaround.
- **Idle CPU:** under 0.5% of a core.
- **Author's hands-on style:** 4.

**Predicted answer:** faster and better looking than Fyne and Cogent, with
stronger native features. Not yet as safe a choice as either, because it is
experimental. Viable as the desktop-only half of a Wails-only strategy, with
maturity as the main reservation. The two halves share Go services, not UI.

## Scorecard (measured 2026-12-24, with the startup patch)

| Call | Predicted | Measured | Result |
|---|---|---|---|
| Ready (ms) | 300 to 500 | 394; 949 without the patch, from a shell | hit with the patch, miss without |
| Jump (ms) | 70 to 110 | 71 | hit |
| Table scroll max gap (ms) | 12 to 25 | 12.2 | hit |
| Switch to cards (ms) | 50 to 100 | 126 | miss |
| Sort (ms) | 245 to 290 | 263 | hit |
| Peak memory (MB) | 250 to 400 | 282 | hit |
| Cold build (s) | 25 to 45 | 21.7 | miss (faster) |
| Shared lines | 1,800 to 2,400 | 2,294 | hit |
| Custom cells (lines) | 110 to 180 | 202 | miss |
| Blind style | 4.5 | 4 | near miss |
| Table built on `VirtualList` | yes | yes | hit |
| No cgo: runs on macOS, builds on Linux | yes | runs on both | hit |
| Native features: best of the self-drawn entries | yes | better than Fyne and Cogent; not compared one by one with the rest | not scored |
| Linux: X11 and Wayland, needs the software switch | yes | yes | hit |
| At least one real framework bug | yes | four | hit |
| Idle CPU | under 0.5% | 0.4% median of 3, one run at 0.9% | hit |
| Author's hands-on style | 4 | 5 | miss (better) |

11 hits, 1 near miss and 4 misses of 16 scored calls (ready counted with the
patch). The misses go both ways: slower card switching and more cell code than
expected, a faster build and a higher score from the author.
