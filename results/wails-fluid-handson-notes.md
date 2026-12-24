# Wails FluidUI: review and hands-on notes

## Review before the hands-on (2026-12-24)

- Tests re-run: 12 of 12. Bench re-run 3 times: jump 75 to 88 ms, table scroll
  max gap 14 to 19 ms, sort 255 to 257 ms, ready 910 to 965 ms.
- **Ready of about 0.9 s is a deliberate FluidUI wait, triggered by launching
  from a shell.** The first frame is drawn at about 300 ms. FluidUI then holds the
  window back until macOS reports the app as active, for up to 500 ms
  (`activationWait` and `showWhenActive` in Wails v3.2.0,
  `v3/pkg/application/native_content_darwin.go`). An app started from a shell
  did not become active until its window was shown, so it waited out the full
  500 ms. Started with `open` on a bundle, it did not wait.
  - Our app, ready (ms), 4 runs each after a cold first round: shell 875 to 884;
    shell with the wait set to 0 in a local clone 373 to 386; `open` with the
    stock wait 362 to 393.
  - A bare FluidUI window shows the same pattern. A plain AppKit window started from
    a shell becomes active about 30 ms after it is shown.
  - An earlier note here blamed AppKit's startup. That was wrong: its launch step
    takes about 20 ms, and the main thread is idle during the wait.
  - `bench/measure.py` starts the binary directly, so a stock build always hits
    the wait.
  - The wait code is unchanged upstream as of 2026-12-24, and a search
    found no issue for it.
  - **Fix confirmed in a local clone** (`wails-fluid-startup.patch`, issue text in
    `wails-fluid-startup-issue.md`): order the window in transparent, reveal it once
    the app is active. Our app from a shell, median of 5: 921 to 409 ms with cgo,
    938 to 409 ms without. `open` launches unchanged on a bare window. Wails' own
    tests for the two packages pass, with and without cgo. Hiding or closing the
    window during the wait works.
  - Rejected: a 100 ms limit, or showing once launch has finished. Both are fast,
    but the window still appeared inactive in 2 of 4 shell launches.
  - Not tested: other macOS versions, several windows opened at launch, panels.
  - **Decision (author, 2026-12-24): the addendum's numbers use the patched build**,
    because the wait has a narrow impact. The addendum must say so, give the stock
    shell time (median 949 ms, against 403 ms patched, 5 runs each) and link the patch.
  - The app's `make` targets apply `startup.patch` on macOS to a copy of the module
    in `.patched/`; `go.mod` stays on stock v3.2.0 and `STOCK=1` skips the patch.
    Tests 12 of 12 on the patched build. The patch step is not part of the
    cold build time: run it once before timing, and exclude the patch from line counts.
- To check at measurement time: the other apps' ready checks do not all wait
  for a paint, so time "window on screen" from outside for the apps compared.
- Builder: general-purpose agent on the session's model (Opus 5.6), effort not
  set. One pass, about 51 minutes.

## Hands-on

Author's report, 2026-12-24, patched build opened from the bundle. No fixes needed.

1. Table scrolling: "smooth"
2. Table controls: "all working"
3. Cards: "Smooth scroll and instant switch. selection preserved"
4. Form: "working"
5. Unsaved changes: "asks to discard changes on edited row"
6. Search and filters: "Very fast search and filters"
7. Export and import: "All working"
8. Native features: "all working"
9. Theme: "working"
10. Relaunch: "Window size remembered" (theme and other settings not mentioned)
11. Style: "5 - beautiful pallete. purple accents are nice. good spacing and margins.
    all painted elements look clean. flawless scrolling and switching."
12. Overall: "Very snappy - better default look out of the box than fyne. Everything
    is responsive and pleasing." (He did not say whether he would pick it over Fyne
    or Cogent, and did not mention Cogent.)

## Blind style, first attempt void (2026-12-24)

The judge was shown the author's review and rotated four labels, including
FluidUI's. See `judge-addenda7/void/`. The rerun uses fresh labels printed on each
image.
