#!/bin/bash
set -euo pipefail
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
D=/home/labuser/work/day-35
mkdir -p "$D/.orig"
# Nine pods with mixed labels, created once so a re-run keeps the student's relabelling.
if [ ! -e "$D/.seeded" ]; then
  mk() { kubectl run "$1" --image=nginx:1.27 --labels="$2" >/dev/null; }
  mk p1 env=prod,tier=frontend
  mk p2 env=prod,tier=frontend,debug=true
  mk p3 env=prod,tier=db
  mk p4 env=staging,tier=frontend
  mk p5 env=staging,tier=frontend,debug=true
  mk p6 env=staging,tier=backend
  mk p7 env=dev,tier=frontend
  mk p8 env=dev,tier=backend,debug=true
  mk p9 env=prod,tier=backend
  printf 'p1\np2\np4\np5\np6\np9\n' > "$D/.orig/expected-selected.txt"
  touch "$D/.seeded"
fi
