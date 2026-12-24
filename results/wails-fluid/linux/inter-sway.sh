#!/bin/bash
# Drives the program under sway with a virtual keyboard and pointer. Usage: inter-sway.sh <binary>
. /repo/linux/lib.sh
export GGUIX_SHOT_IDENTITY=user@host GGUIX_PREFS_DIR=$(mktemp -d) WAILS_FLUIDUI_SOFTWARE=1 GGUIX_ROWS=5000
O=$GGUIX_LOG/shots; mkdir -p "$O"; rm -f "$O"/* /tmp/out.csv
gsettings set org.gnome.desktop.interface color-scheme prefer-light 2>/dev/null
"$1" > "$GGUIX_LOG/inter.log" 2>&1 & pid=$!
swwait GGUIX 40; sleep 3
click(){ swclick GGUIX $1 $2; sleep .6; }; key(){ swkey $1; sleep .7; }
prefs(){ sleep .8; jq -c '{search,view,selectedId,windowWidth,windowHeight}' $(find $GGUIX_PREFS_DIR -name prefs.json); }
tops(){ swaymsg -t get_tree | jq -r '.. | select(.pid? and .name?) | "   " + .name'; }
echo "== row"; click 300 170; prefs
echo "== copy row"; key ctrl+shift+c; echo "clip: $(wl-paste -n)"
echo "== paste in search"; key ctrl+f; printf steel | wl-copy; key ctrl+v; prefs
echo "== cards"; key ctrl+2; prefs; swshot GGUIX $O/01-cards.png
echo "== export"; key ctrl+e; sleep 2; tops; key ctrl+a; swtype /tmp/out.csv; key Return; sleep 3; ls -l /tmp/out.csv; grep -A1 summary $GGUIX_LOG/dunst.log
echo "== dirty guard"; key ctrl+1; click 300 170; click 1100 159; swtype zz; sleep .5; click 300 300; sleep 1; tops; swshot "^(GGUIX|gguix-wails-fluid)$" $O/02-confirm.png; key esc; sleep .5; tops; prefs
echo "== menu"; click 105 13; swshot GGUIX $O/03-menu.png; key esc
echo "== system dark"; gsettings set org.gnome.desktop.interface color-scheme prefer-dark; sleep 2; swshot GGUIX $O/04-dark.png
echo "== ctrl+q"; key ctrl+q; sleep 2; kill -0 $pid 2>/dev/null && { echo "STILL RUNNING"; kill $pid; } || { wait $pid; echo "quit, exit $?"; }
