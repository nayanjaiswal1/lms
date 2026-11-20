cat > /home/labuser/work/day-72/window.sh <<'SH'
#!/bin/bash
# usage: window.sh syslog.log START END [UNIT]   (times HH:MM:SS, inclusive)
awk -v a="$2" -v b="$3" -v u="${4:-}" '{
  tag = $5; sub(/:$/, "", tag); sub(/\[[0-9]+\]$/, "", tag)
  if ($3 >= a && $3 <= b && (u == "" || tag == u)) print
}' "$1"
SH
chmod +x /home/labuser/work/day-72/window.sh
