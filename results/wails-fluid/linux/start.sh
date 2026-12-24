#!/bin/bash
# In a gguix-session: start the program, wait for its window, show what it uses. Usage: start.sh <binary> <tag>
. /repo/linux/lib.sh
export GGUIX_SHOT_IDENTITY=user@host GGUIX_PREFS_DIR=$(mktemp -d)
env ${APP_ENV:-A=1} "$1" > "$GGUIX_LOG/app-$2.log" 2>&1 &
pid=$!
if [ "$GGUIX_MODE" = x11 ]; then wid=$(waitwin GGUIX 40); sleep 3; winfo "$wid"; shotwin "$wid" "$GGUIX_LOG/$2.png"
else echo "rect $(swwait GGUIX 40)"; sleep 3; swshot GGUIX "$GGUIX_LOG/$2.png"; swaymsg -t get_tree | jq -c '.. | select(.pid? and .name?) | {name,app_id,shell}'; fi
echo "== libraries"; awk '/\.so/{print $6}' /proc/$pid/maps | sort -u | xargs -n1 basename | grep -iE "webkit|gtk|javascriptcore|GL|vulkan|gallium|llvm|X11|wayland" | tr '\n' ' '; echo; awk '/\.so/{print $6}' /proc/$pid/maps | sort -u | wc -l
ps -o rss= -p $pid
grep -v "^$" "$GGUIX_LOG/app-$2.log" | cut -c1-220 | head -12
kill $pid; wait $pid 2>/dev/null; echo "exit $?"
