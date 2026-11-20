#!/bin/bash
D=/home/labuser/work/day-61
INFO=$D/lockdemo/states/.lock.tfstate.lock.info
[ -f "$D/whoholds.sh" ] || exit 1
[ -e "$INFO" ] && { echo "a lock info file already exists: wait for hold.sh to finish and run the check again"; exit 1; }
# Write a lock record in the format the local backend uses, with a random id and operation, so the answer cannot be typed in advance.
ops=(OperationTypeApply OperationTypePlan OperationTypeRefresh OperationTypeDestroy)
ID=$(cat /proc/sys/kernel/random/uuid); OP=${ops[RANDOM % 4]}
mkdir -p "$D/lockdemo/states"
printf '{"ID":"%s","Operation":"%s","Info":"","Who":"check@lab","Version":"1.9.8","Created":"2026-01-01T00:00:00Z","Path":"states/lock.tfstate"}\n' "$ID" "$OP" > "$INFO"
out=$(bash "$D/whoholds.sh" 2>/dev/null)
rm -f "$INFO"
[ "$out" = "$ID $OP" ] || exit 1
idle=$(bash "$D/whoholds.sh" 2>/dev/null); rc=$?
[ -z "$idle" ] && [ "$rc" -ne 0 ]
