# Toolchain: graph-gotth

- Go go1.27.3 darwin/arm64, macOS 26.6, Xcode CLT (cgo for webview_go)
- templ v0.3.1100, shadcn-templ v2.0.0 (components copied from ref/gotth), Tailwind v4.3.5 standalone binary, htmx 2.0.11
- webview_go v0.0.0-20240831120633-6173450d4dd6 (WKWebView)
- LiteGraph: `@comfyorg/litegraph` 0.17.2 (npm, published 2026-11-01), `dist/litegraph.umd.js` and `dist/css/litegraph.css` vendored. Chosen because it is the maintained fork (ComfyUI); the original `litegraph.js` 0.7.18 has not been updated since 2024-01. No npm build: the UMD file loads with a script tag (global `litegraph.js`).
- Node 26.10 and Google Chrome (headless) for tests only.

## Commands

```
make deps; make gen; make build; make run; make package
make build-web; make web [PORT=8092]; make bench; make bench-web
make test; node tests/browser/ui.mjs <url>; node tests/browser/bench-web.mjs <url>
```

## Build times (after `make clean`)

- desktop `make build`: 0.7 s; web `make build-web`: 0.5 s. Go build cache and module cache were warm (webview_go C++ already compiled), so these are not truly cold; a first cgo compile of webview_go took roughly 20 to 30 s earlier in the session (not measured precisely).
