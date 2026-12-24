#!/bin/bash
# Ctrl+Q under sway: fresh, after a dirty dialog cancelled with Escape, after a menu closed with Escape.
. /repo/linux/lib.sh
export GGUIX_SHOT_IDENTITY=user@host WAILS_FLUIDUI_SOFTWARE=1 GGUIX_ROWS=5000
for c in fresh dialog menu; do
  export GGUIX_PREFS_DIR=$(mktemp -d); "$1" >/dev/null 2>&1 & pid=$!
  swwait GGUIX 40 >/dev/null; sleep 3; swclick GGUIX 300 170; sleep .5
  case $c in
  dialog) swclick GGUIX 1100 159; swtype zz; sleep .5; swclick GGUIX 300 300; sleep 1; swkey esc; sleep 1; swaymsg -t get_tree | jq -r '.. | select(.pid? and .name?) | "   open: " + .name';;
  menu) swclick GGUIX 105 13; sleep .8; swkey esc; sleep .8;;
  esac
  swkey ctrl+q; sleep 2
  if kill -0 $pid 2>/dev/null; then echo "$c: still running"; swkey ctrl+q; sleep 2; kill -0 $pid 2>/dev/null && { echo "   second ctrl+q: still running"; kill $pid; }; else echo "$c: quit"; fi
  wait $pid 2>/dev/null
done
