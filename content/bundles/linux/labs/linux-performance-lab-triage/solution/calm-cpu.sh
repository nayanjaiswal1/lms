renice -n 19 -p $(pgrep -u labuser -f '^bash /home/labuser/work/perf/bin/report-builder$')
