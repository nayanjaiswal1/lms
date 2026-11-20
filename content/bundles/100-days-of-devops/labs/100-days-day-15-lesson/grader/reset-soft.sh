#!/bin/bash
R=/home/labuser/work/day-15/vault
g() { git -C "$R" "$@"; }
c=$(g log refs/heads/main --first-parent --format=%H --grep='^Add retry logic$' -1)
[ -n "$c" ] || exit 1
[ "$(g rev-parse "$c^")" = 860d7ebff6233a056bcb24d2264f3f17e92b05ec ] || exit 1
[ "$(g rev-parse "$c^{tree}")" = 0039972b10bf723561ebbc4d15729adef9fe498e ]
