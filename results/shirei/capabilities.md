# Capabilities: Shirei v0.10.0

Evidence paths are under `$GOMODCACHE/go.hasen.dev/shirei@v0.10.0/` unless noted. App code is under `apps/shirei/`.

| Requirement | Status | How it was done | Notes |
|---|---|---|---|
| Window title, 1280x800 default, restore size | native | `app.SetupWindow` (app/app_darwin.go), size from prefs, `GetHost().WindowSize` recorded each frame | platform_desktop.go |
| Minimum size 1024x640 | native | `ext/window.SetMinSize` | separate module `go.hasen.dev/shirei/ext/window` |
| Menu bar | fallback | in-app row of `CtrlMenuButton`/`MenuItem` (view.go `menuBar`) | cocoa backend builds no NSMenu. Gap for native menus |
| Shortcuts Cmd+Q/E/O/Shift+C/1/2/R/F/I | framework-drawn | `ActiveCombo()` vs `Combo(key, PrimaryMod())` in `shortcuts()` | Cmd on macOS, Ctrl elsewhere (`PrimaryMod`) |
| Edit menu Cut/Copy/Paste/Select All | gap | text fields handle these keys themselves (widgets/textinput.go); no menu items, since menu clicks cannot target the focused field | Copy Row present |
| Radio menu items (View/Theme) | fallback | "●/○" prefixes on MenuItem labels | no checked menu item type |
| Search field, 250 ms debounce | framework-drawn | `TextInputExt` with Placeholder; debounce in `tick()` with a timer `Post` | |
| Categories popup with 8 checkboxes + Clear | framework-drawn | `Button` + `PopupPanel` + `CheckBox` | |
| Status filter dropdown | fallback | `MenuButton` + `MenuItem` | no select/combo widget |
| Go-to-row (Enter or Go) | framework-drawn | `TextInputExt` + `Button`, scroll via `VirtualListView_ScrollTo` | |
| View switcher | framework-drawn | `SegmentedControl`/`SegmentedCell` | |
| Theme dropdown | fallback | `MenuButton` | synced with View menu (same state) |
| Split view, draggable divider | fallback | hand-built 6 px divider using `PressAction`/`IsActive`/`FrameInput.Motion` (view.go `mainArea`) | no split container widget; tutorial shows this pattern |
| Status bar text, progress, Cancel, identity, Host | framework-drawn | `Label`, `ProgressBarExt` (200 px), `Button` | |
| Table | framework-drawn | `widgets.TableExt[int]`: rows are result indexes `0..Total-1`, `OrderRows` returns them as-is (server sort), `SortState` pointer detects header clicks, cells read `core.Pager.Row` | lists.go |
| Table virtualization over 1,000,000 rows | native | Table uses `VirtualListView` internally; fixed row height 28 | row height is app-chosen (Table has no default) |
| Header sort arrows | framework-drawn | " ▲"/" ▼" appended to the column label | Table also draws its own ↑/↓ chip |
| Column resize | gap | Table has fixed widths, no resize | |
| All 11 columns reachable | fallback | pane-wide Table plus a horizontal `ScrollBarExt` strip; scroll offset picks the first column (column-granular). See fixpass.md | Table itself has no horizontal scroll |
| Selection highlight, click, Up/Down | framework-drawn | `OnRow` hook: `IsClicked`, `ModAttrs(BackgroundVec(List.Selected))`; focusable wrapper with `FocusOnClick` + `KeyUp/KeyDown` | scheme's list selection color |
| Placeholder rows `…` | framework-drawn | cell builder | |
| Zero results text | framework-drawn | centered `Label` | |
| Stock bar cell | framework-drawn | nested containers: track `FixSize(80,8)` with fill element, `Corners(4)`, core palette colors (cells.go `stockBar`) | colors from `core.Colors(dark)`, converted hex to HSLA (colors.go) |
| Status badge cell | framework-drawn | container `Corners(999)`, `Pad2(1,8)`, colored `Label` | |
| Stars cell | framework-drawn | five "★" glyph labels at 12 px; half star = empty glyph with a clipped `Float` overlay of the filled glyph | glyph star, not a drawn polygon |
| Cards view | framework-drawn | `VirtualListViewExt` with fixed `ItemHeight` 104 (96 + 8 gap), card is a container tree (lists.go `card`) | notes line clipped with `Clip`, no ellipsis support beyond NotesPreview's own "…" |
| Selected card 2 px accent border | framework-drawn | `BorderWidth(2)`, scheme `FocusRing` color | |
| Detail form: read-only ID/SKU/Updated | framework-drawn | `Label` | |
| Name, Price | framework-drawn | `TextInputExt` | |
| Category dropdown | fallback | `MenuButton` | |
| Quantity spin box | gap | text field, integer parsed on Save | no spin box widget |
| Status radio group horizontal | framework-drawn | `OptionButtonExt` in a Row | `OptionGroup` forces a column, so Ext with explicit target was used |
| Rating slider + label | framework-drawn | `Slider` Min 0 Max 5 Step 0.1 | |
| Featured | framework-drawn | `CheckBox` | |
| Restock date picker | gap | text field `YYYY-MM-DD` validated with `ParseDate`, plus Clear | no date picker |
| Notes, 4 lines, wraps | framework-drawn | `TextInputExt` multiline, `Rows: 4`, `Wrap: true` | |
| Disabled form with no selection | fallback | dimmed (`Trans(0.45)`) and `ClickThrough` container; buttons use `NextButtonDisabled` | TextInput/CheckBox/Option/Slider have no disabled state; keyboard Tab can still reach fields (edits go to a throwaway copy) |
| Dirty state, Save, Revert, errors under fields | framework-drawn | plain form struct compared to loaded item; errors in `List.Error` color | |
| Confirm dialog | framework-drawn | `Modal` with Discard/Cancel | in-app, not native |
| Copy Row / clipboard | native | `RequestTextCopy`; "Row copied" in status bar 2 s | |
| Import Notes file dialog | fallback | `widgets.FileBrowserModal` filtered to `.txt` | in-app browser, not native panel. Web: disabled (gap) |
| Export save dialog | fallback | in-app `Modal` with `DirectoryBrowse` folder field + file name (default gguix-export.csv) | Shirei has no save dialog |
| Export in background, progress, cancel, delete partial | native | goroutine + `Post` for progress | |
| Notification on completion | fallback | in-app `Toast` titled "Export complete" | no OS notifications |
| Error dialog | framework-drawn | `Modal` | |
| Reveal in file manager | fallback | core `host.RevealInFileManager` (`open -R`) | Shirei has only `OpenURL` (widgets/openurl.go) |
| About dialog | framework-drawn | `Modal` with title, Shirei version, Go version, BuildMarker | |
| Theme System/Light/Dark, live system switch | native | `SetDarkMode` with `ext/darkmode.OSDarkMode()` evaluated every frame (observer requests frames on change) | live switch not manually verified |
| UI-thread mechanism | native | `shirei.Post(fn)` from goroutines (pager onChange, async Update, export progress, bench `RunOnUI`) | shirei.go / CHANGELOG v0.10.0 |
| Prefs | native (core) | core `PrefsStore`, 500 ms debounce, save on quit (`generic.AddExitCleanup`, Cmd+Q) | Shirei's native facility: none (no prefs API); apps write their own files |
| Restore selection via FindRow | framework-drawn | goroutine `core.FindRow` then scroll + select | |
| Host panel desktop | native | `host.Current` in a `Modal`; Source native, all fields; reveal actions enabled | test T12 |
| Host panel web | fallback | Source unavailable; actions disabled with "Not available in the browser" | wasm verified to boot; panel not visually checked |
| Host panel web-remote | fallback | `host.Current` (GET /api/host) from a goroutine; Source server-process; actions disabled | /api/host fetch not visually checked |
| web target | native | `shirei_web -webcompiler=go` into bin/web, served by core server; bench ran in headless Chrome | 15.8 MB wasm (Go compiler) |
| web-remote target | native | same with `GOFLAGS=-tags=remote`; bench ran in headless Chrome against cgoprobe server | |
| Web export download | native (syscall/js) | CSV built in memory, Blob + `<a download>` (platform_web.go) | remote: streamed through remote client, then Blob |
| CGO_ENABLED=0 | native | all desktop builds use it | |
| cgoprobe desktop | PASS | built with cgo, headless frame rendered | |
| cgoprobe web | FAIL | `os/user: undefined: current` (cgo cannot target wasm) | |
| cgoprobe web-remote client | PASS | built without cgoprobe | |
| cgoprobe web-remote server | PASS | built with cgoprobe; web-remote bench ran against it | |
| cross-windows | PASS | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build`, no extra tools, 14.4 MB | |
| cross-linux | PASS | same for linux/amd64, 18.4 MB | |
| package (.app) | gap | `shirei_bundle -platform macos` needs Developer ID identity | UNSUPPORTED exit 3 |
| dev / hot reload | fallback | `go run .` | no hot reload |
| T1 start and load | pass | headless `RunFrameFn` + access tree (`QueryContainer`) | app_test.go |
| T2 sort | pass | click `hdr-Name` header via synthetic mouse input | |
| T3 search | pass | set search, wait debounce, read status bar node | |
| T4 selection | pass | click row, compare form | |
| T5 validation | pass | click Save, check error, Update not called | |
| T6 save | pass | | |
| T7 theme and prefs | pass | theme menu, check dark scheme and prefs.json | |
| T8 export cancel | pass | click status bar Cancel | |
| T9 dirty guard | pass | | |
| T10 custom cells | pass | access values on stock/status/stars nodes | |
| T11 cards | pass | | view switch set through app state after clicking the control |
| T12 host info | pass | | desktop target only |

## Target notes

Desktop and web share almost everything: state (app.go), views (view.go, lists.go, form.go, cells.go), the bench driver (driver_bench.go). Differences live in `platform_desktop.go` (`!js`: file-based export with the in-app save modal, `FileBrowserModal` import, reveal through core, window size prefs, quit and exit cleanup) and `platform_web.go` (`js`: async host info, Blob download export, no import, no reveal, no quit). One inline `gguix:target desktop` block in view.go hides Quit on web. The Makefile marks desktop and web target blocks. The web build is the same Go program compiled by `shirei_web`; Shirei draws into a WebGL2 canvas, so no HTML UI was written.
