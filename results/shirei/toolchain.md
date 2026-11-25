# Toolchain: Shirei

| Name | Version | Install command | Approx size | Needed for | cgo-related |
|---|---|---|---|---|---|
| go.hasen.dev/shirei (module) | v0.10.0 | `go get` (via `go mod download`) | ~60 MB module cache incl. deps | build | no (purego for Cocoa/Metal) |
| go.hasen.dev/shirei/ext/window, ext/darkmode | v0.10.0 | `go get` | <1 MB | build | no (purego) |
| shirei_web | v0.10.0 | `go install go.hasen.dev/shirei/cmd/shirei_web@v0.10.0` | 13 MB | web | no |
| shirei_bundle | v0.10.0 | `go install go.hasen.dev/shirei/cmd/shirei_bundle@v0.10.0` | 11 MB | package (failed: needs Developer ID) | no |
| Xcode CLT `cc` | system | preinstalled | n/a | only `make cgoprobe` desktop/server | yes |
| Google Chrome | system | preinstalled | n/a | used headless to run bench-web / web-remote checks | no |

No Homebrew packages, no npm, no TinyGo (shirei_web `-webcompiler=go` is used; TinyGo would shrink the wasm but was not installed).

## Clean machine steps

Desktop:
```
cd apps/shirei
make deps
make run
```

Web:
```
cd apps/shirei
make deps
make web          # then open http://localhost:8090
make web-remote   # remote core through core/cmd/server
```
