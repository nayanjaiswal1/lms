D=/home/labuser/work/day-73
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
S=$D/emit.sh
[ -s "$S" ] || exit 1
run() { timeout 10 bash "$S" "$@" 2>/dev/null </dev/null; }
out=$(run info 'plain message') || exit 1
[ "$(wc -l <<<"$out")" = 1 ] || exit 1
jq -e '(keys|sort)==["level","msg","ts"] and .level=="INFO" and .msg=="plain message"' <<<"$out" >/dev/null || exit 1
ts=$(jq -r .ts <<<"$out")
grep -qE '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$' <<<"$ts" || exit 1
now=$(date -u +%s); then=$(date -u -d "$ts" +%s) || exit 1
[ $((now - then)) -ge -5 ] && [ $((now - then)) -le 120 ] || exit 1
# characters that break hand-built JSON
msg=$'say "hi" \\ back\ttab caf\xc3\xa9 {braces} %s \\n'
out=$(run ERROR "$msg" user=bob attempts=3 'url=http://x/?a=b&c=d') || exit 1
[ "$(wc -l <<<"$out")" = 1 ] || exit 1
jq -e --arg m "$msg" '.level=="ERROR" and .msg==$m and .user=="bob" and .attempts=="3" and .url=="http://x/?a=b&c=d"' <<<"$out" >/dev/null || exit 1
# a message with a real newline still gives one line of output
out=$(run Warn $'line one\nline two') || exit 1
[ "$(wc -l <<<"$out")" = 1 ] || exit 1
jq -e '.level=="WARN" and .msg=="line one\nline two"' <<<"$out" >/dev/null || exit 1
# unknown level: non-zero and nothing on stdout
out=$(run LOUD 'x'); rc=$?
[ "$rc" -ne 0 ] && [ -z "$out" ]
