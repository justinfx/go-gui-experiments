# Toolchain: graph-mygoui

- Go go1.27.3 darwin/arm64, macOS 26.6, Apple Silicon
- MyGo v0.9.0 (`github.com/egoist/mygo`), CLI pinned via `tool` in go.mod (`go tool mygo`)
- No other dependencies; no cgo
- Google Chrome (headless) for web screenshots and web bench

## Commands

- `make deps`; `make build` (desktop); `make web-build` / `make web` (web, served by `core/cmd/server`, `PORT` default 8090); `make bench`; `make bench-web`; `make test`; `make clean`
- Web bench was run as: headless Chrome `--headless=new --enable-logging=stderr --window-size=1280,800 http://localhost:8093/?bench=1`, metrics grepped from the console log.

## Cold build times (module cache warm, first build of this app)

- desktop (`make build`): 8 s
- web (`make web-build`): 6 s
