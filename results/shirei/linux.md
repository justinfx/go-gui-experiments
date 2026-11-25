# Shirei v0.10.0 (apps/shirei) on Linux (container run, linux/arm64, Ubuntu 24.04)

Harness: `linux/` (unchanged). Logs and screenshots: `results/shirei/linux/` (`x11/` Xvfb+openbox, `sway/` sway headless Wayland). Helper snippets used for the runs: `results/shirei/linux/x.sh`, `s.sh`.
Timings and visual sharpness not measured. Screenshots are of the app window only (`import -window` on X11, `grim` on the window rectangle on sway). Dataset `GGUIX_ROWS=20000` so exports finish quickly; identity shown as `user@host` (`GGUIX_SHOT_IDENTITY`).

## How it runs on Linux (read this first)

Shirei draws everything itself; no GTK, no webview. It picks the backend once at start (`app/app_linux.go:18`): **Wayland when `WAYLAND_DISPLAY` is set, otherwise X11**. Both backends speak their protocol in pure Go (X11 via `github.com/jezek/xgb`, Wayland via Shirei's own client). Native libraries are opened at run time through purego, not linked:

- Both backends: `libxkbcommon.so.0` (keymaps). That is the only non-libc library seen in `/proc/<pid>/maps` (`x11-maps.log`, `sway-maps.log`).
- Wayland GPU path: GLES/EGL is attempted only when the compositor offers `zwp_linux_dmabuf_v1` (`waylandbackend/waylandgpu_linux.go:44-50`); otherwise `wl_shm` + Shirei's software renderer. X11 always uses the software renderer (Shirei README).
- D-Bus (pure Go, `godbus`): `org.freedesktop.portal.Settings` for light/dark (`ext/darkmode/darkmode_linux.go:19-45`).
- Subprocess, not library: `xdg-open` (core `host.RevealInFileManager`, used because Shirei has no reveal API).

`make build` uses `CGO_ENABLED=0`; the binary is still dynamically linked: `ldd` lists `libdl.so.2`, `libpthread.so.0`, `libc.so.6` (purego's runtime loader), nothing else (`make-build.log`). The target needs only libc and libxkbcommon at run time; Mesa/EGL only matters for the optional Wayland GPU path.

**Renderer used in these runs: Shirei's software renderer on both.** X11: by design. Sway (pixman, no dmabuf): `SHIREI_PERF=1` logs `[wl] GPU skipped: no zwp_linux_dmabuf_v1` (`sway/app-perf.log`); no libEGL was loaded.

## Build and tests

| Step | Result |
|---|---|
| `make build` | PASS (`make-build.log`), ELF aarch64, `bin/gguix-shirei` |
| `make test` (headless `RunFrameFn`, no display needed) | PASS, `GGUIX_TESTS passed=13 failed=0 not_feasible=0` (`make-test.log`) |

## Runtime matrix

| Check | X11 (Xvfb + openbox) | Wayland (sway headless) |
|---|---|---|
| Backend used | X11 (`x11backend`, no `WAYLAND_DISPLAY`) | native Wayland (`waylandbackend`), `xdg_shell` |
| Starts, shows a window | yes, 1280x800, title `GGUIX - Shirei` (`x11-start.png`). **No `WM_CLASS`** (see finding 2) | yes, 1280x800, **`app_id` `gguix-shirei`** (the executable name) (`wayland-start.png`) |
| Menu bar | in-window menu row drawn by the app (Shirei has no native menus on any OS); File menu opens (`x11-menu-file.png`) | same (`wayland-menu-file.png`) |
| Keyboard shortcuts | Ctrl+2 (cards, `x11-ctrl2-cards.png`), Ctrl+1, Ctrl+E, Ctrl+O, Ctrl+I, Ctrl+Shift+C fire. **Ctrl+Q quits**: window gone, process exited (`x11/quit.log`), prefs saved | same set through `wlinput.py`; **Ctrl+Q quits** (`sway/checks.log`) |
| Open/save dialog | in-window Shirei modals (no native or portal dialog exists in Shirei): export modal with folder field + Browse and file name (`x11-export-dialog.png`), export wrote 2,341,616 bytes ending `# checksum ...`; import uses Shirei's `FileBrowserModal` (`x11-import-dialog.png`); typing `/tmp/notes.txt` + Enter loaded it into Notes (`x11-after-import.png`) | same, both worked (`wayland-export-dialog.png`, `wayland-after-import.png`) |
| Notification | **no OS notification**: zero `member=Notify` in `x11/dbus.log`; the in-window Shirei `Toast` "Export complete / 20,000 rows written" shows (`x11-export-done.png`) | same (`sway/dbus.log`, `wayland-export-done.png`) |
| Clipboard copy | Ctrl+Shift+C: `xclip -o -selection clipboard` returns `5,SKU-0000005,Essential Bamboo Lamp,Office,466.18,94,Active,3.5,false,,2025-10-03T05:27:00Z,Water resistant. Hand-checked before shipping.` (`x11/clipboard.log`, `x11-copy-row.png`) | `wl-paste` returns the selected row (`sway/clipboard.log`) |
| Reveal | core helper runs `xdg-open <dir>`: `xdg-open /tmp/prefs-sh` (Reveal Config Folder) and `xdg-open /root` (Reveal Last Export, parent folder, file not selected) (`x11/xdg-open.log`, `x11-host-dialog.png`) | same (`sway/xdg-open.log`, `wayland-host-dialog.png`) |
| System light/dark | **follows live**: with System selected, `gsettings set org.gnome.desktop.interface color-scheme prefer-dark` switched the running app to dark (`x11-system-dark-live.png`); the change arrives as `org.freedesktop.portal.Settings.SettingChanged` (`x11/dbus.log`) | same, live switch (`wayland-system-dark-live.png`) |
| Host panel | Source `native`, linux / arm64, config dir, locale; full name unavailable without cgo (`x11-host-dialog.png`) | same |
| Window class / app_id | none set | `gguix-shirei` |
| GL/GPU path | software renderer (X11 always) | software renderer (no dmabuf in pixman sway) |
| Native libraries loaded | libc, libdl, libpthread, libxkbcommon | same |

## Findings (framework gap vs app bug vs container limit)

1. **Everything worked on both backends.** Same code path as macOS: in-window menus, dialogs and toast, so behavior is identical across OSes. That is also the limitation: no native menus, file dialogs, portal or notifications on Linux (framework gaps, same as on macOS).
2. **No `WM_CLASS` on X11. Classification: framework gap.** `x11backend` never sets `WM_CLASS` (no occurrence in the package), and Shirei offers no API for it. On a real X11 desktop the window will not match a `.desktop` file. Wayland sets `app_id` to the executable name automatically, and the backend can seed a matching `.desktop` entry for the icon (`waylandbackend/waylanddesktop_linux.go`).
3. **Notification is in-window only. Classification: framework gap, app fallback works.** No D-Bus `Notify` is sent; the app's `Toast` covers the status-bar Host button for its 5 s lifetime (seen on X11 while scripting).
4. **Reveal opens the parent folder, file not selected. Classification: framework gap (no API), app uses the core helper.**
5. **Light/dark follows the system through the XDG Settings portal.** It worked here because the image runs `xdg-desktop-portal` with a GNOME-style backend. On desktops without a portal Settings backend the app stays light in System mode (not tested).
6. Container limits: no GPU and no dmabuf, so the Wayland GLES path was not exercised; weston headless was not run (no seat, and both other sessions already cover the backends).

## Not verified / needs real hardware

Wayland GPU (GLES via dmabuf) on a real driver, HiDPI and fractional scaling, server-side vs client-side decorations on GNOME Wayland, a real GNOME/KDE session (portal behavior on KDE), IME, drag and drop, window size restore across launches on Linux.
