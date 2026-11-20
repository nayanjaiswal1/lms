[ -f /home/labuser/work/perf/.load-started ] &&
pgrep -u labuser -f '^bash /home/labuser/work/perf/bin/report-builder$' >/dev/null &&
pgrep -u labuser -f '^python3 /home/labuser/work/perf/bin/cache-warmer.py$' >/dev/null
