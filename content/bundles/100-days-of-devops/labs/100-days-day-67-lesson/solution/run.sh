cd /home/labuser/work/day-67
setsid prometheus --config.file=prometheus.yml --storage.tsdb.path=data --web.listen-address=127.0.0.1:9090 >prometheus.log 2>&1 </dev/null &
sleep 1
