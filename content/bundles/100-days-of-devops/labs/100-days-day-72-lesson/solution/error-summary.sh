cat > /home/labuser/work/day-72/error-summary.sh <<'SH'
#!/bin/bash
# usage: error-summary.sh app.jsonl -> "COUNT MSG" for ERROR events, most frequent first
jq -r 'select(.level == "ERROR") | .msg' "$1" | sort | uniq -c | sort -k1,1nr -k2 | sed -E 's/^ *([0-9]+) /\1 /'
SH
chmod +x /home/labuser/work/day-72/error-summary.sh
