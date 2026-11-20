#!/bin/bash
S=/home/labuser/work/day-06/supervise.sh
[ -x "$S" ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cat > "$T/flaky.sh" <<'F'
#!/bin/bash
n=$(cat "$1" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$1"
[ "$n" -ge 3 ]
F
cat > "$T/ok.sh" <<'F'
#!/bin/bash
echo run >> "$1"
F
chmod +x "$T/flaky.sh" "$T/ok.sh"
timeout 30 "$S" "$T/flaky.sh" "$T/count" >/dev/null 2>&1 || exit 1
[ "$(cat "$T/count")" = 3 ] || exit 1
timeout 10 "$S" "$T/ok.sh" "$T/okcount" >/dev/null 2>&1 || exit 1
[ "$(wc -l < "$T/okcount")" = 1 ]
