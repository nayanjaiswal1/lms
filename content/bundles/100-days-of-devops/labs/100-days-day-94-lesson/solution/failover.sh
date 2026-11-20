cd /home/labuser/work/day-94
cat > ha.sh <<'EOF2'
#!/bin/bash
cd "$(dirname "$0")"; mkdir -p run
case "${1:-}" in
  start)
    : > run/ha.pids
    for port in "${PORT_A:-18941}" "${PORT_B:-18942}"; do
      PORT=$port ./supervisor.sh python3 server.py >/dev/null 2>&1 </dev/null &
      echo $! >> run/ha.pids
    done ;;
  stop)
    [ -f run/ha.pids ] && while read -r p; do kill -TERM "$p" 2>/dev/null; done < run/ha.pids
    rm -f run/ha.pids ;;
  *) echo "usage: $0 start|stop" >&2; exit 2 ;;
esac
EOF2
cat > probe.sh <<'EOF2'
#!/bin/bash
for port in "${PORT_A:-18941}" "${PORT_B:-18942}"; do
  curl -sf --max-time 0.5 "http://127.0.0.1:$port/" && exit 0
done
exit 1
EOF2
chmod +x ha.sh probe.sh