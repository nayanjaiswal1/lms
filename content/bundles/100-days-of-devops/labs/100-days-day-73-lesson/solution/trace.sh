cat > /home/labuser/work/day-73/trace-request.sh <<'SH'
#!/bin/bash
# usage: trace-request.sh REQUEST_ID  (logs in $LOGDIR, default: this directory)
dir=${LOGDIR:-/home/labuser/work/day-73}
jq -rs --arg id "$1" '[.[] | select(.request_id == $id)] | sort_by([.ts, .service, .msg])[] | [.ts, .service, .msg] | @tsv' "$dir"/*.jsonl
SH
chmod +x /home/labuser/work/day-73/trace-request.sh