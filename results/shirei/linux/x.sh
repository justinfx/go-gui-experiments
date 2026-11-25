# helper: run a command inside the x11 session of the shirei container
. /repo/results/shirei/linux/x11/env.sh
. /repo/linux/lib.sh
cd /work/apps/shirei
export GGUIX_PREFS_DIR=/tmp/prefs-sh GGUIX_ROWS=20000 GGUIX_SHOT_IDENTITY=user@host
O=/repo/results/shirei/linux
