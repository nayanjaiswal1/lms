#!/bin/bash
D=/home/labuser/work/day-61
L=$D/lockdemo
[ -f "$D/peek.sh" ] || exit 1
rm -f "$L/peek.tfplan"
# Hold the state lock the way terraform does (an fcntl lock on the state file), without paying for a slow apply.
R=$(mktemp -u /tmp/d61.XXXXXX)
python3 -c '
import fcntl, sys, time
f = open(sys.argv[1], "r+"); fcntl.lockf(f, fcntl.LOCK_EX)
open(sys.argv[2], "w").close(); time.sleep(30)' "$L/states/lock.tfstate" "$R" &
H=$!
trap 'kill $H 2>/dev/null; rm -f "$R"' EXIT
for i in $(seq 1 30); do [ -e "$R" ] && break; sleep 0.1; done
[ -e "$R" ] || exit 1
(cd "$L" && terraform plan -input=false -no-color 2>&1) | grep -q 'Error acquiring the state lock' || exit 1
bash "$D/peek.sh" >/dev/null 2>&1; rc=$?
kill -0 $H 2>/dev/null || exit 1
[ "$rc" -eq 0 ] || exit 1
cd "$L" && terraform show -json peek.tfplan 2>/dev/null | jq -e '.format_version != null and (.configuration.root_module.resources|map(.address)|index("null_resource.slow")) != null' >/dev/null
