# Friction log: Shirei v0.10.0

Start: 19:35 (session start, empty `apps/shirei/`).

### 19:37 Bootstrap
- Step: project setup
- Command/API: `go mod init gguix/apps/shirei`, `go mod edit -require gguix/core@v0.0.0 -replace gguix/core=../../core`, `go get go.hasen.dev/shirei@v0.10.0`
- Outcome: works. Shirei has no project template or CLI scaffold; its README "Getting started" is literally `go mod init` + copy a `main.go` + `go mod tidy`. That is what was followed.
- Time lost: 0
- Category: docs-gap
- Resolution: followed README getting-started.

### 19:39 go doc inside the module cache fails
- Step: reading API docs
- Command/API: `go doc ./app` run from `$GOMODCACHE/go.hasen.dev/shirei@v0.10.0`
- Outcome: the published module ships its `go.work`, which lists ~25 nested modules that are not in the module zip, so every `go doc` run there prints dozens of "cannot load module ... listed in go.work" errors and fails.
- Time lost: 3
- Category: toolchain
- Resolution: run `GOWORK=off go doc go.hasen.dev/shirei/...` from the app module instead.

### 19:42 Extensions are separate modules
- Step: looking for window min size and OS dark mode
- Command/API: README mentions `ext/window` and `ext/darkmode`; they are not in the main module zip
- Outcome: they are separate modules `go.hasen.dev/shirei/ext/window` and `go.hasen.dev/shirei/ext/darkmode`, tagged v0.10.0. Found via CHANGELOG and `go list -m -versions`.
- Time lost: 3
- Category: docs-gap
- Resolution: `go get go.hasen.dev/shirei/ext/window@v0.10.0 go.hasen.dev/shirei/ext/darkmode@v0.10.0`. These are first-party Shirei modules, not third-party additions.

### 19:50 Surveying the widget set against the brief
- Step: mapping brief requirements to Shirei APIs (`go doc -short go.hasen.dev/shirei/widgets`, `cocoabackend/*.go`, `app/*.go`)
- Outcome: no native menu bar (cocoa backend never builds an NSMenu), no native open/save dialogs (only the in-app `FileBrowserModal`, which picks existing files or folders, no save mode), no OS notifications (in-app `Toast` only), no RevealInFileManager (only `OpenURL`), no spin box, no date picker, no dropdown/select widget (`MenuButton` + `MenuItem` used instead), no column resizing in `Table`, no disabled state for `TextInput`/`CheckBox`/`OptionButton`. `Table` takes a `[]T` slice and sorts in memory; it has `OrderRows` and `SortState` hooks that make server-side sort possible.
- Time lost: 0
- Category: framework-limitation
- Resolution: fallbacks per brief, recorded in capabilities.md.

### 19:47 ModAttrs after children panics
- Step: first headless render (`-png`)
- Command/API: `ModAttrs(ClickThrough)` after a `Label` in the same container
- Outcome: panic "ATTRS SHOULD BE CHANGED **BEFORE** ADD CHILD ELEMENTS!". Clear message, documented in the tutorial.
- Time lost: 1
- Category: api-confusion
- Resolution: moved the attribute to the child container's `Attrs`.

### 19:48 Table cannot show all eleven columns
- Step: table layout with the brief's column widths (sum about 1320 px) in a pane about 830 px wide
- Command/API: `widgets.TableExt`; tried wrapping it in a fixed-width box inside a `Viewport` with `ScrollOnInput`/`ScrollBars`
- Outcome: the Table is a fixed-width-plus-one-flex column layout with no horizontal scrolling and no column resizing. The wrapper did not produce visible horizontal scrolling; Stock is cut and Status, Rating, Updated, Featured are off the right edge at the default window size (they render, tests read them, but the user cannot see them without a very wide window).
- Time lost: 5
- Category: framework-limitation
- Resolution: unresolved, recorded as gap.

### 19:49 Table needs a slice and arrows its header itself
- Step: feeding 1,000,000 paged rows
- Command/API: `TableExt[int]` with `rows = []int{0..Total-1}`, `OrderRows` returning rows unchanged, `SortState` pointer to detect header clicks, cells reading `core.Pager.Row`
- Outcome: works (8 MB index slice). The Table also draws its own ↑/↓ chip next to the active header, so the header shows both the brief's " ▲" label and Shirei's arrow. Scrolling is driven by posting `VirtualListView_ScrollTo("body", y)`, relying on the Table's internal list key "body" (read from widgets/table.go), which is not public API.
- Time lost: 5
- Category: api-confusion
- Resolution: worked around.

### 19:50 cgoprobe on js/wasm
- Step: `make cgoprobe`
- Command/API: `GOOS=js GOARCH=wasm CGO_ENABLED=1 go build -tags cgoprobe`
- Outcome: fails in `os/user` (`undefined: current`); cgo cannot target wasm. Expected; reported, not fixed.
- Time lost: 0
- Category: build-error
- Resolution: recorded FAIL.

### 19:51 package needs a Developer ID
- Step: `make package`
- Command/API: `shirei_bundle -platform macos -id dev.gguix.shirei ... .`
- Outcome: assembles an .app in `~/Library/Caches/shirei/bundle-macos/...` then stops: "no Developer ID Application identity in keychain". No ad-hoc option on the CLI.
- Time lost: 2
- Category: toolchain
- Resolution: target prints UNSUPPORTED, exit 3.

### 19:52 Headless Chrome virtual time stalls the WASM frame loop
- Step: running bench-web headlessly (no screen control allowed)
- Command/API: Chrome `--headless=new --virtual-time-budget=80000`
- Outcome: no frames ran, bench emitted `ready: timeout`. Without virtual time (plain headless with a 75 s timeout) the bench ran fully.
- Time lost: 2
- Category: toolchain
- Resolution: drop `--virtual-time-budget`.

## Summary

- Wall time to first window: about 15 minutes (19:35 to 19:50; first headless frame at 19:47).
- Wall time to feature complete (all targets, tests green, both benches): about 18 minutes (19:53), docs after.
- Entries per category: docs-gap 2, toolchain 4, api-confusion 2, framework-limitation 2, build-error 1, runtime-bug 0, core-issue 0.
- Biggest pain points:
  1. Missing desktop integration: no native menu bar, open/save dialogs, notifications or reveal; all became in-app fallbacks.
  2. `Table` has no horizontal scroll or column resize, so a wide 11-column table does not fit its pane.
  3. No disabled state for text inputs, checkboxes, radios or sliders; no spin box, date picker or select widget.
