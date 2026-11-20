cat > /home/labuser/work/day-73/emit.sh <<'SH'
#!/bin/bash
# usage: emit.sh LEVEL MSG [key=value ...]  -> one JSON log line on stdout
lvl=$(printf '%s' "${1:-}" | tr a-z A-Z)
case "$lvl" in DEBUG|INFO|WARN|ERROR) ;; *) echo "emit.sh: bad level '${1:-}'" >&2; exit 2 ;; esac
msg=${2:-}
shift 2 || shift $#
jq -nc --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg level "$lvl" --arg msg "$msg" \
  '{ts: $ts, level: $level, msg: $msg} + ($ARGS.positional | map(index("=") as $i | {key: .[:$i], value: .[$i+1:]}) | from_entries)' --args "$@"
SH
chmod +x /home/labuser/work/day-73/emit.sh
