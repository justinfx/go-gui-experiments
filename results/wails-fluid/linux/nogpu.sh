#!/bin/bash
# What the program does by default when there is no hardware GPU. Usage: nogpu.sh <binary>
export GGUIX_SHOT_IDENTITY=user@host GGUIX_PREFS_DIR=$(mktemp -d)
for e in LIBGL_ALWAYS_SOFTWARE=1 "-u LIBGL_ALWAYS_SOFTWARE -u GALLIUM_DRIVER"; do
  echo "== $e"; env $e "$1" & sleep 8
  if kill -0 $! 2>/dev/null; then echo "still running after 8 s, windows: $(xdotool search --onlyvisible --name GGUIX 2>/dev/null | wc -l)"; kill $!; wait $! 2>/dev/null; else wait $!; echo "exit $?"; fi
done
