# Capabilities: Wails FluidUI

Sources are paths in `github.com/wailsapp/wails/v3@v3.2.0`; docs are under `docs/mpress/content/experimental/fluidui`.

| Requirement | Status | How | Notes |
|---|---|---|---|
| Window, size, minimum | native | `app.Window.NewFluidUIWindow`, `window.Content` | Size is restored. On Linux the content size excludes the menu bar, so the app saves `Window.Size()` there |
| Toolbar inputs, dropdowns, toggle group | framework-drawn | `Input`, `NewSelect`, `NewToggleGroup` | |
| Category popup | framework-drawn | `NewDropdownMenu` with `MenuCheckbox` rows | Setting bound options closes the open menu, so rows are updated in place |
| Go to row | framework-drawn | `Input` with Enter and a button | Text field, parsed as a number |
| Split view | framework-drawn | `NewResizable` | Draggable |
| Table | framework-drawn | `NewVirtualList`, custom row painter, driven by `core.Pager` | See Table below |
| Table header, sort, column resize | self-built | `NewCustomElement` in `table.go` | No stock header goes with `VirtualList` |
| Horizontal scroll | workaround | `ContentWidth` and `PresentationBounds` set on the list's widgets | The horizontal scrollbar covers part of the last row |
| Stock bar, status badge, stars | framework-drawn | `Renderer.Fill`, `Text`, `Polygon` in `cells.go` | No visual compromise seen |
| Cards | framework-drawn | second `NewVirtualList`, `cards.go` | Row pitch 104 px: 96 plus 8 gap |
| Selection keys | workaround | `OnKey`, `OnPress` | The list's own handling resets horizontal scroll |
| Name, Price | framework-drawn | `Input` | |
| Category | framework-drawn | `NewSelect` | |
| Quantity | framework-drawn | `NewNumberInput` | Keyboard steps and drag, no visible spin buttons. Silent while typing, so the app listens to its inner field |
| Status | framework-drawn | `NewRadioGroup`, row direction | Wraps at the minimum window width |
| Rating | framework-drawn | `NewSlider`, step 0.1 | |
| Featured | framework-drawn | `Checkbox` | |
| Restock date | framework-drawn | `NewDatePicker` and a Clear button | |
| Notes | framework-drawn | `Textarea` | |
| Field errors | framework-drawn | `NewFieldError` | Theme destructive color |
| Unsaved changes text | framework-drawn | bound text | Under the buttons, not beside them: no room at 1280 px |
| Confirm, error, about dialogs | native | `app.Dialog.Question`, `Error`, `Info` | GTK dialog seen on Linux. Not clicked on macOS |
| Save and open dialogs | native | `app.Dialog.SaveFile`, `OpenFile` | Used end to end on Linux. Not opened on macOS |
| Clipboard | native | `app.Clipboard.SetText` | Verified on X11 and Wayland |
| Notifications | native | `pkg/services/notifications` | Verified on Linux. macOS needs the bundle: outside one the service stops the app at startup, so the app shows a toast instead. Delivery on macOS not verified |
| Menus | native | `app.Menu` | macOS menu bar, GTK menu bar |
| Shortcuts | native | menu accelerators | On Linux radio items lose theirs; `Ctrl+1` and `Ctrl+2` are window key bindings there |
| Theme light, dark, system | framework-drawn | `View.Theme`, stock Borealis palettes | Default look, unmodified |
| Live system theme | native | `window.Content` follows it | Verified on Linux with the portal. Not toggled on macOS |
| UI thread | | `UI.Post`; properties can be set from any goroutine | The UI thread is not the main thread on macOS, so native calls are made from goroutines |
| Preferences | core | `core.PrefsStore` | No FluidUI preference store was used |
| Export with progress and cancel | framework-drawn | goroutine, `NewProgress` | |
| Host panel, desktop | framework-drawn | `Dialog`; source `native` | Full name is unavailable on Linux in the container |
| Reveal | native | `app.Env.OpenFileManager` | On Linux it opens the folder through `xdg-open`, without selecting the file |
| `web`, `web-remote`, `bench-web` | not feasible | print `UNSUPPORTED` | `pkg/fluidui/window` has native hosts only; `GOOS=js GOARCH=wasm go build` fails in Wails' own packages |
| `cgoprobe` desktop | PASS | | |
| `cgoprobe` desktop without cgo | FAIL | | Expected: the probe needs cgo |
| `cross-windows` | PASS | `wails3 build --targets windows/amd64`, 10 s | 33.7 MiB, no extra tools, not run |
| `cross-linux` | PASS | `WAILS_PUREGO=1 wails3 build --targets linux/amd64`, 10 s | 32.5 MiB, no container, not run. The default route with cgo failed: it needs a `wails-cross` Docker image that is not published under that name |
| `CGO_ENABLED=0`, macOS | PASS | `-tags purego` | 32.0 MB against 31.5 MB with cgo. Bench results within run to run variation |
| `CGO_ENABLED=0`, Linux | PASS | `-tags purego` | Same interaction script passes. Still loads GTK 4, no longer requires WebKitGTK |
| T1 to T12 | PASS | `app_test.go` | Real element tree, no window: exported `fluidui.UI` with pointer, key and text input |

## Table

| Widget | Why not |
|---|---|
| `NewTable` | Up to 1,000 rows, all text in memory |
| `NewDataTable` | Holds every row, pages of up to 1,000 |
| `NewDataGrid` | `SetRows` holds every row, text cells only |
| `TableOf`, `List` | Bound to a slice of all items |
| `NewVirtualList` | Used: takes a count and a painter per visible row, so only the pager's window is in memory |

## Test limits

Tests check the values the painters take, not pixels: the headless renderer is internal to the framework. Pixels were checked with `wails3 shot`, `bench/shot.sh` and the development build's automation server.

## Target notes

There is one target, the desktop. No source is marked as web, and the only target block is the `web` rule in the Makefile. FluidUI draws through a native window host, so a web version needs a second frontend. `core` could be shared with it; the UI code could not.
