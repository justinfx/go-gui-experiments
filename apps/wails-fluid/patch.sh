#!/bin/sh
# Copies the stock Wails module into .patched, applies startup.patch, and writes a go.mod that uses the copy.
# The app's own go.mod and the module cache stay stock.
set -e
out=$(pwd)/.patched
if [ ! -f "$out/done" ] || [ startup.patch -nt "$out/done" ] || [ go.mod -nt "$out/done" ]; then
	src=$(go mod download -json github.com/wailsapp/wails/v3 | sed -n 's/.*"Dir": "\(.*\)".*/\1/p')
	if [ -d "$out" ]; then chmod -R u+w "$out"; rm -rf "$out"; fi
	mkdir -p "$out"
	cp -R "$src" "$out/wails"
	chmod -R u+w "$out/wails"
	patch -s -p2 -d "$out/wails" < startup.patch
	cp go.sum "$out/go.sum"
	cp go.mod "$out/go.mod"
	go mod edit -replace "github.com/wailsapp/wails/v3=$out/wails" "$out/go.mod"
	touch "$out/done"
fi
