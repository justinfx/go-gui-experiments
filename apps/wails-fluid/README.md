# GGUIX - Wails FluidUI

The GGUIX reference application with a native UI drawn by FluidUI, the experimental Go UI toolkit in Wails 3.2.0. No webview, HTML or JavaScript.

## Prerequisites

- macOS: Go 1.26 or later and the Xcode Command Line Tools (`xcode-select --install`). Nothing from Homebrew.
- Linux: Go, a C compiler, `pkg-config`, and the GTK 4 and WebKitGTK 6.0 development packages (`libgtk-4-dev libwebkitgtk-6.0-dev` on Ubuntu 24.04). The build without cgo needs none of these, only GTK 4 at run time.
- A GPU. On a Linux machine without one, start the program with `WAILS_FLUIDUI_SOFTWARE=1`, or it exits.

## From a clean machine

```sh
cd apps/wails-fluid
make deps     # installs wails3 v3.2.0 into <workspace>/.tools/bin, not on the PATH
make run
```

The project was created in `apps/` with:

```sh
../.tools/bin/wails3 init -n wails-fluid -t fluid-starter -d . -mod gguix/apps/wails-fluid -no-git \
  -productname "GGUIX-wails-fluid" -productidentifier com.gguix.wailsfluid -skipgomodtidy
```

## Targets

| Target | Does |
|---|---|
| `make dev` | `wails3 dev`: rebuilds and restarts on a Go change (about 5 s here) |
| `make build`, `make run` | `bin/gguix-wails-fluid`, also `bin/GGUIX-wails-fluid.app` on macOS |
| `make build-nocgo` | `CGO_ENABLED=0 -tags purego`, as `bin/gguix-wails-fluid-nocgo` |
| `make package` | the `.app` and a `.dmg` |
| `make test`, `make bench`, `make cgoprobe` | tests, bench mode, cgo probe |
| `make cross-windows`, `make cross-linux` | amd64 programs, both without a container |
| `make web`, `web-remote`, `bench-web` | print `UNSUPPORTED`; the recipe exits 3 and make itself then exits 2 |

## Source

- `main.go` window and theme, `desktop.go` everything asked of the operating system, `app.go` state, paging and selection.
- `view.go` the element tree, `form.go` the form, `table.go` and `cards.go` the two lists, `cells.go` custom cells.
- `driver_bench.go` bench driver, `app_test.go` tests.

To look at a running development build, start it with `WAILS_FLUIDUI_MCP=127.0.0.1:8765`: the framework serves inspection, input and screenshots there.
