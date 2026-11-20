cd /home/labuser/work/day-94
cat > supervisor.sh <<'EOF2'
#!/bin/bash
delay=${RESTART_DELAY:-1}; max=${MAX_RESTARTS:-5}; restarts=0; child=
stop() { [ -n "$child" ] && kill -TERM "$child" 2>/dev/null; wait "$child" 2>/dev/null; exit 0; }
trap stop TERM INT
while true; do
  "$@" & child=$!
  wait "$child"
  if [ "$restarts" -ge "$max" ]; then echo "supervisor: giving up after $restarts restarts" >&2; exit 1; fi
  restarts=$((restarts + 1))
  sleep "$delay" & wait $!
done
EOF2
chmod +x supervisor.sh
