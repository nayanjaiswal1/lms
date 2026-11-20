cd /home/labuser/work/day-94 || exit 1
for f in ha.sh probe.sh supervisor.sh; do [ -x "$f" ] || { echo "$f is missing or not executable"; exit 1; }; done
export PORT_A=19941 PORT_B=19942 RESTART_DELAY=0.1
./ha.sh stop >/dev/null 2>&1
trap './ha.sh stop >/dev/null 2>&1' EXIT
up() { curl -sf --max-time 0.5 "http://127.0.0.1:$1/" >/dev/null; }
./ha.sh start >/dev/null 2>&1
for i in $(seq 40); do up $PORT_A && up $PORT_B && break; sleep 0.1; done
up $PORT_A && up $PORT_B || { echo "after ./ha.sh start both replicas must answer on PORT_A and PORT_B"; exit 1; }
pid=$(ss -ltnp "sport = :$PORT_A" 2>/dev/null | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2)
[ -n "$pid" ] || { echo "cannot find the process behind replica A"; exit 1; }
kill -9 "$pid"
fails=0
for i in $(seq 20); do ./probe.sh >/dev/null 2>&1 || fails=$((fails + 1)); sleep 0.05; done
[ "$fails" = 0 ] || { echo "$fails probes failed while replica A was down: probe.sh must fall back to replica B"; exit 1; }
for i in $(seq 20); do up $PORT_A && break; sleep 0.1; done
up $PORT_A || { echo "replica A was not restarted after it was killed (run each replica under supervisor.sh)"; exit 1; }
./ha.sh stop >/dev/null 2>&1; sleep 0.5
up $PORT_A && { echo "./ha.sh stop left replica A running"; exit 1; }
up $PORT_B && { echo "./ha.sh stop left replica B running"; exit 1; }
exit 0
