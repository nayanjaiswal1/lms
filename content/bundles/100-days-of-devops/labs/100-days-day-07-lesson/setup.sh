#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-07
mkdir -p "$D/bin"
if [ ! -x "$D/bin/mytool" ]; then
  tok="tok$RANDOM$RANDOM"
  printf '#!/bin/sh\necho "report-%s"\n' "$tok" > "$D/bin/mytool"
  chmod +x "$D/bin/mytool"
fi
chmod +x "$D/backup.sh" "$D/report.sh" "$D/slow.sh"
