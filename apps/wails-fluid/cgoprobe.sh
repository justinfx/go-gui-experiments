#!/bin/sh
# Builds each target with core's cgo checksum and runs a small export with it.
probe() { # label, cgo setting, tags
	out="bin/probe-$1"
	if ! CGO_ENABLED=$2 go build -tags "$3" -o "$out" . 2>bin/probe.log; then
		echo "CGOPROBE $1 FAIL build: $(grep -v 'ld: warning' bin/probe.log | tail -1)"; return
	fi
	dir=$(mktemp -d)
	if GGUIX_BENCH=1 GGUIX_ROWS=5000 GGUIX_PREFS_DIR=$dir GGUIX_BENCH_EXPORT=$dir/e.csv "$out" 2>/dev/null | grep -q '"event":"done"'; then
		echo "CGOPROBE $1 PASS builds and runs, export ends with: $(tail -1 "$dir/e.csv")"
	else
		echo "CGOPROBE $1 FAIL builds, does not run"
	fi
}
mkdir -p bin
probe desktop 1 production,cgoprobe
probe desktop-nocgo 0 production,purego,cgoprobe
echo "CGOPROBE web FAIL unsupported: FluidUI has no browser target"
echo "CGOPROBE web-remote FAIL unsupported: FluidUI has no browser target"
