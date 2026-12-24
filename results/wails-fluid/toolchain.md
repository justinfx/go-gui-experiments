# Toolchain: Wails FluidUI

Machine: macOS 26.6.2, arm64, Go 1.27.3. Linux checks: Ubuntu 24.04 container, arm64.

| Tool | Version | Install | Size | Needed for | cgo related |
|---|---|---|---|---|---|
| wails3 | v3.2.0 | `GOBIN=<workspace>/.tools/bin go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` | 67 MB | dev, build, package, cross. Optional: a plain `go build -tags production` also works | no |
| Xcode Command Line Tools | 27.0 | `xcode-select --install` | several GB | default macOS build. Not needed with `CGO_ENABLED=0 -tags purego` | yes |
| GTK 4 dev, WebKitGTK 6.0 dev, pkg-config, C compiler | 4.14.5, 2.52.6 | distribution packages | distribution dependent | default Linux build | yes |
| GTK 4 runtime | 4.14.5 | distribution package | | Linux runtime, both builds | no |
| WebKitGTK 6.0 runtime | 2.52.6 | distribution package | | Linux runtime of the cgo build. The build without cgo starts without it | yes |
| Docker | 29.10.2 | present | | only the Linux runtime check. Wails' default Linux cross build with cgo would need it and an image called `wails-cross` | |

Node, npm and a browser engine toolchain are not used. Nothing was installed globally.

## Clean machine steps

1. `xcode-select --install`
2. Install Go 1.26 or later.
3. `cd apps/wails-fluid && make deps`
4. `make run`

Web app: not supported by the framework.
