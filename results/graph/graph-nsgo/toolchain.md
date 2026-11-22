# Toolchain: graph-nsgo

- Go 1.27.3 darwin/arm64; NSGo v0.0.0-20261114190341-2345b2fa5aba (same as ref), CLI as a go.mod `tool`.
- Google Chrome (headless) for the web checks.

Commands: `make deps`, `make build`, `make run`, `make package`, `make web` (SERVE_PORT=8090), `make bench`, `make bench-web`, `make test`, `make clean`.

Cold-ish build times (module cache warm, first build of this app):
- desktop `make build`: 1.5 s
- `make package` (.app): 9.0 s
- web `make web-build` (wasm): 10.5 s
