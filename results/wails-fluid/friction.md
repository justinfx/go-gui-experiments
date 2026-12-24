# Friction log: Wails FluidUI

Date: 2026-12-24. Times are approximate to a few minutes; time lost is estimated.

### 16:28 Project init makes a Git repository
- Step: bootstrap
- Command/API: `wails3 init -n wails-fluid -t fluid-starter -d wails-fluid`
- Outcome: created `wails-fluid/wails-fluid` with its own Git repository
- Time lost: 2
- Category: api-confusion
- Resolution: removed it and ran again with `-d . -no-git`

### 16:29 Template copies the Git identity
- Step: bootstrap
- Command/API: `wails.yaml`
- Outcome: name and email from the Git configuration land in the company and package maintainer fields
- Time lost: 1
- Category: api-confusion
- Resolution: replaced with neutral values

### 16:30 No stock table pages an outside source
- Step: choosing the table
- Command/API: `NewTable`, `NewDataTable`, `NewDataGrid`, `TableOf`
- Outcome: all hold every row, or stop at 1,000
- Time lost: 5
- Category: framework-limitation
- Resolution: `NewVirtualList` with painted cells and a header of our own

### 16:33 VirtualList does not scroll sideways
- Step: eleven columns in a 830 px pane
- Command/API: `VirtualList.layout`
- Outcome: rows are laid out and clipped to the viewport width
- Time lost: 5
- Category: framework-limitation
- Resolution: `ContentWidth` and `PresentationBounds` on its public widgets. The scrollbar still covers part of the last row

### 16:38 Bench reported ready before the first paint
- Step: bench
- Command/API: `bench.Driver.VisibleLoaded`
- Outcome: ready 236 ms and jump 1443 ms; startup had leaked into the jump
- Time lost: 1
- Category: api-confusion
- Resolution: our mistake. Loaded now also requires that loaded rows were painted

### 16:40 No public headless renderer
- Step: tests
- Command/API: `(&fluidui.Renderer{}).MeasureWidget`
- Outcome: panics without fonts; the framework's own test helpers are internal
- Time lost: 2
- Category: docs-gap
- Resolution: a `UI.MeasureWidget` function with a fixed glyph width

### 16:42 Setting bound menu options closes the menu
- Step: category filter
- Command/API: `BindOptions`
- Outcome: the popup closed after each checkbox
- Time lost: 2
- Category: api-confusion
- Resolution: update the rows of the mounted menu in place

### 16:43 VirtualList loses the scroll position on focus and selection
- Step: reading the list's source, then a test
- Command/API: `VirtualList.reveal`
- Outcome: it always scrolls to x = 0, and gaining focus reveals the previously focused row
- Time lost: 4
- Category: runtime-bug
- Resolution: the app handles press and keys itself and restores the offset

### 16:43 NumberInput is silent while typing
- Step: dirty state
- Command/API: `NumberInputOptions.OnChange`
- Outcome: nothing is reported until Enter or blur
- Time lost: 1
- Category: api-confusion
- Resolution: listen to the inner field `quantity::input`

### 16:44 OnSystemPreferences is never called with window.Content
- Step: theme handling
- Command/API: `window.WithView`, `View.OnSystemPreferences`
- Outcome: a 30 line program hears it with `window.Retained` and not with `window.Content`. `newContentView` always sets its own preference binding, and `window_native.go` only connects the callback without one
- Time lost: 3
- Category: runtime-bug
- Resolution: the theme is reapplied in `View.Update`; unresolved in the framework

### 16:47 Build without cgo needs a second switch
- Step: `CGO_ENABLED=0`
- Command/API: `go build`
- Outcome: stops with an undefined name that says to add `purego`
- Time lost: 1
- Category: docs-gap
- Resolution: `-tags purego`. `install.md` only shows the `wails.yaml` form

### 16:47 Default Linux cross build fails
- Step: `cross-linux`
- Command/API: `wails3 build --targets linux/amd64`
- Outcome: `pull access denied for wails-cross`
- Time lost: 2
- Category: toolchain
- Resolution: `WAILS_PUREGO=1`, no container. The result overwrites the macOS program of the same name, so the Makefile moves it

### 16:55 Refuses to start without a GPU
- Step: Linux container
- Command/API: window creation
- Outcome: exits with status 1 and no window: `hardware GPU required`. One of the two messages names a flag, `--test-only-software`, that the program does not have
- Time lost: 5
- Category: framework-limitation
- Resolution: `WAILS_FLUIDUI_SOFTWARE=1`

### 16:59 Saved window height shrank on Linux
- Step: Linux check
- Command/API: `View.Layout`
- Outcome: reports the content without the menu bar, 773 of 800 px
- Time lost: 2
- Category: api-confusion
- Resolution: save `Window.Size()` outside macOS

### 17:00 Radio menu items lose their shortcut on Linux
- Step: `Ctrl+2`
- Command/API: `AddRadio(...).SetAccelerator(...)`
- Outcome: no shortcut shown, none works. `menuRadioItemNewWithGroup` does not record the action name that `setMenuItemAccelerator` looks up
- Time lost: 4
- Category: runtime-bug
- Resolution: window `KeyBindings` on Linux

### 17:04 Typing is lost after using the menu bar on Linux
- Step: `Ctrl+F`, type
- Command/API: GTK menu bar in a FluidUI window
- Outcome: after a menu closes, by Escape or by choosing an item, typed text goes nowhere until the content is clicked. Menu shortcuts still work. Log: `linux/menufocus.txt`
- Time lost: 5
- Category: runtime-bug
- Resolution: unresolved, recorded as gap. No public call found that gives the content GTK focus again

## Summary

- Wall time to first window: about 11 minutes.
- Wall time to feature complete on macOS: about 25 minutes; with the Linux work, about 50.
- Entries: api-confusion 6, runtime-bug 4, framework-limitation 3, docs-gap 2, toolchain 1, build-error 0, core-issue 0.
- Biggest pain points: no table for large outside data; keyboard focus after the Linux menu bar; the GPU requirement on Linux.
