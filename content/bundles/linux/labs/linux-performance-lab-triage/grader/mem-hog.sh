want=$(pgrep -u labuser -f '^python3 /home/labuser/work/perf/bin/cache-warmer.py$' | head -1)
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/answers/mem-hog-pid.txt)" = "$want" ]
