#!/bin/bash
f=/home/labuser/work/day-03/sudoers.d/90-deploy
[ -f "$f" ] || exit 1
visudo -cf "$f" >/dev/null 2>&1 || exit 1
[ "$(stat -c %a "$f")" = 440 ] || exit 1
rules=$(grep -vE '^[[:space:]]*(#|$)' "$f")
[ "$(grep -c . <<<"$rules")" -eq 1 ] || exit 1
grep -qE '^%deploy[[:space:]]+ALL[[:space:]]*=[[:space:]]*(\((root|ALL|ALL:ALL|root:root)\)[[:space:]]*)?NOPASSWD:[[:space:]]*/usr/bin/systemctl restart myapp[[:space:]]*$' <<<"$rules"
