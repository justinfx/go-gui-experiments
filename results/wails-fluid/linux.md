# Wails FluidUI on Linux (container run, linux/arm64, Ubuntu 24.04)

## How it runs on Linux (read this first)

- A GTK 4 window and menu bar hold a surface that FluidUI draws with OpenGL. It is not a webview.
- The program needs a hardware OpenGL driver of any capability (OpenGL 3): it checks the renderer name and refuses software ones such as llvmpipe, exiting with status 1. The docs describe a dialog that offers software rendering when started from a file manager; not tested, and it does not appear when stderr is a terminal, pipe or file. `WAILS_FLUIDUI_SOFTWARE=1` allows Mesa's software renderer, and everything below used it (`OpenGL; llvmpipe`).
- The default build links WebKitGTK 6.0 and cannot start without it, though this app shows no web content.
- The build without cgo (`CGO_ENABLED=0 -tags purego`) links only libc, loads GTK 4 at start and requires it. It loads WebKitGTK if present and ran the whole bench script with WebKitGTK removed (`linux/nowebkit.txt`).

## Build and tests

| | cgo | no cgo |
|---|---|---|
| Build | PASS, `make build` | PASS |
| Size | 31.6 MB | 31.5 MB |
| Direct libraries | libX11, WebKitGTK 6.0, JavaScriptCore, GTK 4, Pango, libsoup 3, GLib, GIO, GObject, libc | libc, libdl, libpthread |
| Files in `ldd` output | 130 | |
| Libraries mapped while running | 143 | 145 |

`make test`: 12 passed, 0 failed.

## Runtime matrix

| Check | x11 | sway | Notes |
|---|---|---|---|
| Starts, renders | PASS | PASS | With the software switch. Both builds |
| Renderer | OpenGL, llvmpipe | OpenGL, llvmpipe | Hardware GL not available here |
| Menu bar | PASS | PASS | Native GTK 4 |
| Shortcuts, `Ctrl+Q` | PASS | PASS | Radio items need a workaround |
| Typing after the menu bar was used | FAIL | not tested | Click the content first |
| Save dialog, export | PASS | PASS | |
| Open dialog | opens | not tested | Import itself is covered by a test |
| Confirm dialog | PASS | PASS | Native GTK dialog |
| Notification | PASS | PASS | Received by dunst |
| Clipboard | PASS | PASS | Copy and paste |
| Reveal | PASS | not tested | `xdg-open` on the folder |
| System dark, live | PASS | PASS | Through the settings portal. The menu bar follows too |
| WM_CLASS, app_id | `gguix-wails-fluid` | `org.wails.gguix` | They differ. A desktop file must match the right one |

The X11 column passed with both builds. The sway interactions were run with the cgo build; the other was only started there.

## Findings

- Framework: GPU refusal by default.
- Framework bug: shortcuts on radio menu items are dropped.
- Framework bug: keyboard focus stays in the menu bar after a menu closes.
- App bug, fixed: saved height left out the menu bar.

## Not verified / needs real hardware

- Hardware OpenGL or Vulkan, and all timings.
- A real desktop session (GNOME, KDE), fractional scaling, input methods, screen readers.
- The amd64 cross build, which was not run.
