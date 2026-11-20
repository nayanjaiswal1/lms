p=$(pgrep -u labuser -f '^bash /home/labuser/work/perf/bin/report-builder$' | head -1)
[ -n "$p" ] && [ "$(ps -o ni= -p $p | tr -d ' ')" = 19 ]
