#!/bin/bash
S=/home/labuser/work/day-10/count-lines.sh
[ -x "$S" ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
n=$((RANDOM % 7 + 2))
seq 1 3 > "$T/a.log"
seq 1 "$n" > "$T/b.log"
printf 'x\ny\n' > "$T/c d.log"
echo ignored > "$T/e.txt"
want=$(printf 'a.log: 3\nb.log: %s\nc d.log: 2\n' "$n")
[ "$("$S" "$T" 2>/dev/null)" = "$want" ]
