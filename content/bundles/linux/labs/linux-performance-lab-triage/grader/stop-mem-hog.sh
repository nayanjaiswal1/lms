[ -f /home/labuser/work/perf/.load-started ] &&
! pgrep -u labuser -f '^python3 /home/labuser/work/perf/bin/cache-warmer.py$' >/dev/null
