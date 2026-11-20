cat > /home/labuser/work/day-72/errors-per-minute.sh <<'SH'
#!/bin/bash
# usage: errors-per-minute.sh access.log -> "HH:MM COUNT" for each minute with a 5xx
awk -F'"' '{ split($3, a, " "); if (a[1] ~ /^5/) { split($1, b, "[ []"); t = substr(b[5], 13, 5) ; c[t]++ } }
  END { for (t in c) print t, c[t] }' "$1" | sort
SH
chmod +x /home/labuser/work/day-72/errors-per-minute.sh
