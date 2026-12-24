#!/bin/bash
# Does typing reach the search field again after the menu bar was used? Usage: menufocus-x11.sh <binary>
. /repo/linux/lib.sh
export GGUIX_SHOT_IDENTITY=user@host GGUIX_PREFS_DIR=$(mktemp -d) WAILS_FLUIDUI_SOFTWARE=1
"$1" > "$GGUIX_LOG/menufocus.log" 2>&1 & pid=$!
w=$(waitwin GGUIX 40); sleep 3; xdotool windowactivate --sync $w
click(){ xdotool mousemove --window $w $1 $2; sleep .15; xdotool click 1; sleep .7; }
key(){ xdotool key --clearmodifiers "$@"; sleep .5; }
typed(){ xdotool type "$1"; sleep 1.2; echo "  X focus: $(xdotool getwindowname $(xdotool getwindowfocus))  search: $(jq -r .search $(find $GGUIX_PREFS_DIR -name prefs.json))"; }
echo "1 field focused, type a"; click 150 48; typed a
echo "2 open View, Escape, type b"; click 105 13; key Escape; typed b
echo "3 click field, type c"; click 150 48; typed c
echo "4 open View, choose Focus Search with the mouse, type d"; click 105 13
m=$(xdotool search --onlyvisible --name '^gguix-wails-fluid$' | tail -1); eval $(xdotool getwindowgeometry --shell $m); echo "  popup ${WIDTH}x$HEIGHT"
xdotool mousemove --window $m 60 $((HEIGHT*628/715)); sleep .3; xdotool click 1; sleep 1; echo "  popups left: $(xdotool search --onlyvisible --name '^gguix-wails-fluid$' | wc -l)"; typed d
echo "5 Ctrl+F, type e"; key ctrl+f; typed e
echo "6 click field, type f"; click 150 48; typed f
kill $pid
