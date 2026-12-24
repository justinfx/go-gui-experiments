#!/bin/bash
# Drives the program with real X input inside the container. Usage: inter-x11.sh <binary>
. /repo/linux/lib.sh
export GGUIX_SHOT_IDENTITY=user@host GGUIX_PREFS_DIR=$(mktemp -d) WAILS_FLUIDUI_SOFTWARE=1 GGUIX_EXPORT_RPS=20000
O=$GGUIX_LOG/shots; mkdir -p "$O"; rm -f "$O"/*; rm -f /tmp/out.csv
gsettings set org.gnome.desktop.interface color-scheme prefer-light 2>/dev/null
"$1" > "$GGUIX_LOG/inter.log" 2>&1 & pid=$!
w=$(waitwin GGUIX 40); sleep 3; xdotool windowactivate --sync $w
click(){ xdotool mousemove --window $w $1 $2; sleep .15; xdotool click 1; sleep ${3:-.5}; }
key(){ xdotool key --clearmodifiers "$@"; sleep .6; }
wins(){ xdotool search --onlyvisible --name '.*' 2>/dev/null | while read i; do n=$(xdotool getwindowname $i); [ -n "$n" ] && echo "   [$i] $n"; done; }
other(){ wins | grep -v GGUIX\ - | grep -vi "openbox\|dunst" | tail -1 | sed 's/.*\[\([0-9]*\)\].*/\1/'; }
prefs(){ sleep .8; cat $(find $GGUIX_PREFS_DIR -name prefs.json); echo; }
echo "== row click"; click 300 170; prefs
echo "== ctrl+2 cards"; key ctrl+2; prefs; shotwin $w $O/01-cards.png; key ctrl+1
key ctrl+shift+c; echo "== Cards button"; click 860 48; prefs; click 805 48
echo "== View menu"; click 105 13 .8; shotwin $w $O/02-menu.png; m=$(xdotool search --onlyvisible --name '^gguix-wails-fluid$' | tail -1); shotwin $m $O/02-popup.png; key Escape; sleep .5
echo "== type after closing the menu with Escape"; key ctrl+f; xdotool type abc; sleep 1; prefs
echo "== click in the search field, type"; click 150 48; xdotool type abc; sleep 1; prefs; key ctrl+a; key BackSpace
echo "== View > Focus Search by mouse, type"; click 105 13 .8; click 170 218 .8; shotwin $w $O/02-focus.png; xdotool type def; sleep 1; prefs; click 150 48; key ctrl+a; key BackSpace
echo "== ctrl+f, type, paste"; key ctrl+f; xdotool type steel; sleep 1; prefs; printf 'bamboo' | xclip -selection clipboard -i; key ctrl+a; key ctrl+v; sleep 1; prefs; key ctrl+a; key BackSpace; sleep .6
echo "== copy row"; click 300 170; click 1056 720; echo "clip: $(xclip -selection clipboard -o)"; shotwin $w $O/03-copied.png
echo "== ctrl+shift+c"; printf x | xclip -selection clipboard -i; key ctrl+shift+c; echo "clip: $(xclip -selection clipboard -o)"
echo "== dirty guard"; click 1100 159; key End; xdotool type " Z"; sleep .4; click 300 300 1.2; shotwin $w $O/04-dirty.png; wins; d=$(other); [ -n "$d" ] && shotwin $d $O/05-confirm.png; key Escape; prefs
click 1100 159; key ctrl+a; xdotool type "Renamed Item"; sleep .3; click 885 720 1; shotwin $w $O/06-saved.png
echo "== export"; key ctrl+e; sleep 2; wins; d=$(other); [ -n "$d" ] && shotwin $d $O/07-save.png; key ctrl+a; xdotool type /tmp/out.csv; key Return; sleep 3; shotwin $w $O/08-exporting.png; ls -l /tmp/out.csv; key ctrl+f; xdotool type "steel lamp"; sleep 1
for i in $(seq 70); do tail -1 /tmp/out.csv 2>/dev/null | grep -q checksum && break; sleep 1; done; sleep 1; ls -l /tmp/out.csv; tail -1 /tmp/out.csv; cat $GGUIX_LOG/dunst.log
echo "== host"; key ctrl+i; shotwin $w $O/09-host.png; key Escape
echo "== reveal"; key ctrl+i; click 720 588; click 540 588; key Escape; cat $GGUIX_LOG/xdg-open.log; grep -A4 -m2 "FileManager1\|OpenURI" $GGUIX_LOG/dbus.log | head -8
echo "== import dialog"; key ctrl+a; key BackSpace; click 300 170 1; key ctrl+o; sleep 2; wins; d=$(other); [ -n "$d" ] && shotwin $d $O/10-open.png; key Escape
echo "== system dark"; gsettings set org.gnome.desktop.interface color-scheme prefer-dark; sleep 2; shotwin $w $O/11-dark.png; gsettings set org.gnome.desktop.interface color-scheme prefer-light; sleep 2; shotwin $w $O/12-light.png
echo "== wheel"; xdotool mousemove --window $w 300 400; for i in 1 2 3 4 5; do xdotool click 5; done; sleep 1; shotwin $w $O/13-wheel.png
echo "== ctrl+q"; key ctrl+q; sleep 2; kill -0 $pid 2>/dev/null && { echo "STILL RUNNING"; kill $pid; } || { wait $pid; echo "quit, exit $?"; }
cat "$GGUIX_LOG/inter.log" | cut -c1-300
