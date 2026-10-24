---
kind: lesson
id_key: 100-days/day-94/lesson
course: 100-days-of-devops
section: day-94-chaos-recovery
section_title: "Day 94: Chaos and recovery"
section_position: 112
title: "Day 94: Kill things on purpose and prove they come back"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-94
    mkdir -p "$D"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/worker.sh" <<'EOF2'
    #!/bin/bash
    # A stand-in workload: records its pid in $PIDLOG, then "works" until it is told to stop.
    echo $$ >> "${PIDLOG:-$(dirname "$0")/worker.pids}"
    trap 'exit 0' TERM
    while true; do sleep 0.2; done
    EOF2
      cat > "$D/server.py" <<'EOF2'
    # A tiny web service: GET / answers "ok <pid>". The port comes from $PORT.
    import http.server, os
    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            b = ("ok %d\n" % os.getpid()).encode()
            self.send_response(200); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
        def log_message(self, *a): pass
    http.server.ThreadingHTTPServer(("127.0.0.1", int(os.environ["PORT"])), H).serve_forever()
    EOF2
      chmod +x "$D/worker.sh"
      cat > "$D/README.txt" <<'EOF2'
    Day 94: failure is normal, so test it on purpose.
      worker.sh   a workload that records its pid in worker.pids
      server.py   a tiny web service, port from $PORT
    You write supervisor.sh, chaos.sh, ha.sh and probe.sh in this directory.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: supervisor
    title: Write a restart supervisor
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-94/supervisor.sh` (executable). Usage: `./supervisor.sh COMMAND [ARGS...]`.

      - It runs the command. Whenever the command exits, for any reason, it waits `$RESTART_DELAY` seconds (default 1) and starts it again.
      - It restarts at most `$MAX_RESTARTS` times (default 5). After that it prints a message to stderr and exits with status 1 (a crash loop must not run forever).
      - When the supervisor itself receives SIGTERM or SIGINT it stops the command, waits for it, and exits 0, leaving nothing running.
    verification_script: |
      cd /home/labuser/work/day-94 || exit 1
      [ -x supervisor.sh ] || { echo "supervisor.sh is missing or not executable (chmod +x supervisor.sh)"; exit 1; }
      T=$(mktemp -d); trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
      printf '#!/bin/bash\necho $$ >> %s/crash.pids\nexit 1\n' "$T" > "$T/crash.sh"; chmod +x "$T/crash.sh"
      RESTART_DELAY=0.1 MAX_RESTARTS=2 timeout 4 ./supervisor.sh "$T/crash.sh" >/dev/null 2>&1; rc=$?
      [ "$rc" = 124 ] && { echo "the supervisor never gives up: MAX_RESTARTS is not honoured"; exit 1; }
      [ "$rc" = 1 ] || { echo "after MAX_RESTARTS restarts the supervisor must exit with status 1, got $rc"; exit 1; }
      n=$(wc -l < "$T/crash.pids"); [ "$n" = 3 ] || { echo "MAX_RESTARTS=2 means one start plus two restarts = 3 runs, saw $n"; exit 1; }
      printf '#!/bin/bash\necho $$ >> %s/w.pids\ntrap "exit 0" TERM\nwhile true; do sleep 0.2; done\n' "$T" > "$T/w.sh"; chmod +x "$T/w.sh"
      RESTART_DELAY=0.1 ./supervisor.sh "$T/w.sh" >/dev/null 2>&1 & sup=$!
      for i in $(seq 20); do [ -s "$T/w.pids" ] && break; sleep 0.05; done
      p1=$(tail -n1 "$T/w.pids"); [ -n "$p1" ] || { echo "the supervisor did not start the command"; exit 1; }
      kill -9 "$p1"
      for i in $(seq 30); do [ "$(tail -n1 "$T/w.pids")" != "$p1" ] && break; sleep 0.05; done
      p2=$(tail -n1 "$T/w.pids")
      [ "$p2" != "$p1" ] && kill -0 "$p2" 2>/dev/null || { echo "the killed command was not restarted"; exit 1; }
      kill -TERM "$sup"; wait "$sup"; rc=$?
      [ "$rc" = 0 ] || { echo "the supervisor must exit 0 when it is stopped with SIGTERM, got $rc"; exit 1; }
      sleep 0.3
      kill -0 "$p2" 2>/dev/null && { echo "the command is still running after the supervisor was stopped (forward SIGTERM to the child)"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: Start the command in the background (`"$@" &`), remember `$!`, and `wait` for it. A shell only runs a trap while it is waiting for a builtin like `wait`, not while a foreground command runs.
      Hint 2: `trap stop TERM INT` with a function that kills the child, waits for it, and exits 0. Count restarts in a variable and compare with `$MAX_RESTARTS` before sleeping.
      Hint 3: Sleep the delay as `sleep "$delay" & wait $!` so that a signal during the delay is handled immediately.
    explanation_context: |
      A supervisor turns a crash into a short blip. Real ones (systemd, Kubernetes kubelet, supervisord) all share these rules: restart after a delay so a failing process does not spin the CPU, give up after a limit so an unfixable crash is reported instead of hidden (systemd calls this `StartLimitBurst`, Kubernetes shows `CrashLoopBackOff`), and forward termination to the child so a stop really stops. The check kills the child with SIGKILL and expects a new process, runs a command that always fails and expects exactly the allowed number of runs, and finally stops the supervisor and expects the child to be gone.
    solution_script: |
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
  - id_key: chaos
    title: Run a chaos experiment and measure recovery
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-94/chaos.sh` (executable) that runs a controlled experiment against your supervisor. Usage: `./chaos.sh [N]` (default 3), run from its own directory.

      1. Empty `worker.pids`, start `./supervisor.sh ./worker.sh` in the background (`worker.sh` appends its pid to `worker.pids`), and wait until the worker has started.
      2. N times: take the worker's current pid, `kill -9` it, and measure how long until a **different** pid appears in `worker.pids`. Print one line each: `kill=I old=PID new=PID recovery_ms=MS`.
      3. Stop the supervisor, and print `summary kills=N max_recovery_ms=MS` (the largest recovery).

      If the worker does not come back within `$RECOVERY_TIMEOUT_MS` (default 3000), print the line with `new=none recovery_ms=-1`, stop the experiment, and exit 1. Otherwise exit 0.
    verification_script: |
      cd /home/labuser/work/day-94 || exit 1
      [ -x chaos.sh ] && [ -x supervisor.sh ] || { echo "chaos.sh and supervisor.sh must exist and be executable"; exit 1; }
      T=$(mktemp -d); trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
      cp chaos.sh supervisor.sh "$T/"
      printf '#!/bin/bash\necho $$ >> "${PIDLOG:-$(dirname "$0")/worker.pids}"\ntrap "exit 0" TERM\nwhile true; do sleep 0.2; done\n' > "$T/worker.sh"; chmod +x "$T/worker.sh"
      cd "$T"
      export RESTART_DELAY=0.1
      out=$(timeout 4 ./chaos.sh 3 2>/dev/null); rc=$?
      [ "$rc" = 0 ] || { echo "chaos.sh 3 must exit 0 when the worker recovers every time (exit $rc)"; exit 1; }
      CH_OUT="$out" python3 - "$T/worker.pids" <<'PY' || exit 1
      import os, re, sys
      def fail(m): print(m); sys.exit(1)
      if not os.path.exists(sys.argv[1]): fail("worker.pids does not exist: the experiment must really start ./worker.sh through your supervisor")
      pids = [l.strip() for l in open(sys.argv[1]) if l.strip()]
      rows = re.findall(r"^kill=(\d+) old=(\d+) new=(\d+) recovery_ms=(\d+)$", os.environ["CH_OUT"], re.M)
      if len(rows) != 3: fail("expected 3 lines like: kill=1 old=PID new=PID recovery_ms=N")
      if len(pids) != 4: fail("the worker was started %d times, expected 1 start and 3 restarts" % len(pids))
      for i, (k, old, new, ms) in enumerate(rows, 1):
          if int(k) != i or old != pids[i - 1] or new != pids[i]: fail("kill %d does not match the pids the worker really had (old=%s new=%s)" % (i, old, new))
          if int(ms) > 3000: fail("recovery took too long")
      m = re.search(r"^summary kills=3 max_recovery_ms=(\d+)$", os.environ["CH_OUT"], re.M)
      if not m or int(m.group(1)) != max(int(r[3]) for r in rows): fail("summary line must be: summary kills=3 max_recovery_ms=<largest recovery_ms>")
      PY
      sleep 0.3
      kill -0 "$(tail -n1 "$T/worker.pids")" 2>/dev/null && { echo "chaos.sh left the worker running: stop the supervisor when the experiment ends"; exit 1; }
      rm -f worker.pids
      MAX_RESTARTS=0 RECOVERY_TIMEOUT_MS=500 timeout 4 ./chaos.sh 1 >/dev/null 2>&1; rc=$?
      [ "$rc" = 124 ] && { echo "chaos.sh hangs when the worker does not come back: honour RECOVERY_TIMEOUT_MS"; exit 1; }
      [ "$rc" != 0 ] || { echo "chaos.sh must exit non-zero when the worker does not recover (try MAX_RESTARTS=0 RECOVERY_TIMEOUT_MS=500 ./chaos.sh 1)"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: `date +%s%3N` prints the time in milliseconds. The current worker is the last line of `worker.pids` (`tail -n1`). Poll for a change every 0.05 s until the deadline.
      Hint 2: Start the worker once and wait for the first pid to appear before the first kill, otherwise you kill nothing.
      Hint 3: Define a helper `wait_new OLD` that returns 0 when `tail -n1 worker.pids` is non-empty and differs from OLD, and 1 when the deadline passes. Remember to `kill -TERM` and `wait` the supervisor at the end.
    explanation_context: |
      Chaos engineering is an experiment, not vandalism: state what steady state looks like ("a worker is always running"), change one thing (kill it), measure the result (recovery time), and keep the blast radius small. The check compares your printed pids with the pids the worker really recorded, so numbers cannot be invented, and it also runs the experiment against a supervisor that does not restart anything to make sure your script reports a failure instead of claiming success. An experiment that cannot fail proves nothing.
    solution_script: |
      cd /home/labuser/work/day-94
      cat > chaos.sh <<'EOF2'
      #!/bin/bash
      cd "$(dirname "$0")"
      n=${1:-3}; tmo=${RECOVERY_TIMEOUT_MS:-3000}; export PIDLOG=${PIDLOG:-./worker.pids}
      : > "$PIDLOG"
      now_ms() { date +%s%3N; }
      last() { tail -n1 "$PIDLOG"; }
      wait_new() { local deadline=$(( $(now_ms) + tmo )); while [ "$(now_ms)" -lt "$deadline" ]; do [ -n "$(last)" ] && [ "$(last)" != "$1" ] && return 0; sleep 0.05; done; return 1; }
      ./supervisor.sh ./worker.sh >/dev/null 2>&1 & sup=$!
      rc=0; max=0
      if wait_new ""; then
        for i in $(seq 1 "$n"); do
          old=$(last); t0=$(now_ms); kill -9 "$old"
          if wait_new "$old"; then ms=$(( $(now_ms) - t0 )); echo "kill=$i old=$old new=$(last) recovery_ms=$ms"; [ "$ms" -gt "$max" ] && max=$ms
          else echo "kill=$i old=$old new=none recovery_ms=-1"; rc=1; break; fi
        done
      else echo "worker never started" >&2; rc=1; fi
      kill -TERM "$sup" 2>/dev/null; wait "$sup" 2>/dev/null
      echo "summary kills=$n max_recovery_ms=$max"
      exit $rc
      EOF2
      chmod +x chaos.sh
  - id_key: failover
    title: Keep serving while one replica is down
    points: 25
    is_stateful: true
    description: |
      `server.py` is a tiny web service that listens on `$PORT` and answers `ok <pid>`. Build a two replica setup in `/home/labuser/work/day-94/`:

      - `ha.sh start` starts two replicas, each **under your supervisor**, on `$PORT_A` (default 18941) and `$PORT_B` (default 18942) and returns immediately. `ha.sh stop` stops everything it started.
      - `probe.sh` is a client: it asks replica A, falls back to replica B if A does not answer within 0.5 s, prints the answer and exits 0, or exits 1 if neither answers.

      The check kills replica A with SIGKILL and then probes 20 times. No probe may fail, and replica A must come back by itself.
    verification_script: |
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
    hint_context: |
      Hint 1: Start each replica with `PORT=$port ./supervisor.sh python3 server.py &` and write `$!` to a file under `run/` so `stop` can send TERM to the supervisors.
      Hint 2: `curl -sf --max-time 0.5 URL` exits non-zero on an error or a timeout, so `curl A && exit 0; curl B && exit 0; exit 1` is the whole probe.
      Hint 3: Redirect the replicas' output (`>/dev/null 2>&1 </dev/null`) so `ha.sh start` returns and does not keep the terminal busy.
    explanation_context: |
      Redundancy only helps if the client knows about it and failed replicas come back. One replica behind a restarting supervisor still has a gap while it restarts; two replicas plus a client that fails over to the other remove the gap, and the supervisor restores the lost capacity in the background so the next failure is also survivable. A load balancer with health checks (day 80) does the same job for a real fleet. The check proves both halves: no failed probe while A is dead, and A answering again later.
    solution_script: |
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
---

Production breaks. Disks fill, processes get OOM-killed, nodes disappear. A system that has never been broken on purpose only has a theory about how it recovers. Today you build the smallest versions of the three things that make recovery real: something that restarts what died, an experiment that proves it, and redundancy so users do not notice. Work in `/home/labuser/work/day-94/`.

## Supervision: restart, back off, give up

A supervisor owns a child process. When the child exits it starts a new one. Three rules separate a good supervisor from a loop: **delay** between restarts so a failing process does not burn the CPU, a **limit** so an unfixable crash is reported (a crash loop that restarts forever hides the bug), and **signal forwarding** so that stopping the supervisor also stops the child.

```bash
"$@" & child=$!        # start in the background so the shell can react to signals
wait "$child"          # a trap runs while we wait here
trap 'kill -TERM "$child"; wait "$child"; exit 0' TERM INT
```

systemd (`Restart=on-failure`, `RestartSec=`, `StartLimitBurst=`), the Kubernetes kubelet (`restartPolicy`, `CrashLoopBackOff`) and supervisord implement exactly this. Which restart policy is right depends on the workload: a web server should always come back, a one-shot job should only restart on failure.

[[lab-task:1]]

## Chaos experiments

Chaos engineering is the habit of breaking things deliberately, in a controlled way, to learn how they fail. An experiment has four parts: a **steady state** (what "healthy" means in a number or a check), a **hypothesis** ("if I kill the worker, a new one is running within a second"), an **action** (kill it), and a **measurement** (how long did recovery really take). Keep the **blast radius** small: start with one process in a lab, then one instance in staging, and only then production, with a way to stop the experiment.

```bash
old=$(tail -n1 worker.pids); kill -9 "$old"
# measure how long until tail -n1 worker.pids differs from $old
```

An experiment must be able to fail. If your script prints success even when nothing restarts, it is a decoration. Record the numbers: recovery time is a reliability metric like any other and it should be compared run to run.

[[lab-task:2]]

## Redundancy and failover

A single instance, even supervised, has a gap while it restarts: requests in that window fail. With two replicas and a client (or a load balancer with health checks) that tries the other one when the first does not answer, one failure is invisible to users. The supervisor then restores the lost replica in the background so the system is back to full redundancy before the next failure.

```bash
curl -sf --max-time 0.5 http://127.0.0.1:18941/ || curl -sf --max-time 0.5 http://127.0.0.1:18942/
```

Redundancy has its own traps: two replicas in the same failure domain (same host, same zone) fail together, and a failover that was never exercised often does not work. That is why you test it by killing one.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d94-q1", "type": "mcq",
    "prompt": "A service crashes immediately at start because of a bad configuration value. Why should a supervisor stop restarting it after a limit?",
    "options": [
      {"id": "a", "text": "Restarting cannot fix a deterministic crash, so a limit turns an endless loop into a visible failure that someone must fix"},
      {"id": "b", "text": "Because processes can only be started five times"},
      {"id": "c", "text": "To save disk space used by pid files"},
      {"id": "d", "text": "Supervisors are not allowed to restart anything"}
    ],
    "correct": "a",
    "explanation": "A restart helps against transient failures. For a crash that happens every time, endless restarts only hide the problem and waste resources; reporting it (CrashLoopBackOff, a failed unit) is the useful behaviour." },
  { "id": "d94-q2", "type": "mcq",
    "prompt": "Which statement describes a good chaos experiment?",
    "options": [
      {"id": "a", "text": "It states a steady state and a hypothesis, changes one thing with a small blast radius, and measures the result"},
      {"id": "b", "text": "It kills random production servers at peak traffic to see what happens"},
      {"id": "c", "text": "It is run once and never repeated"},
      {"id": "d", "text": "It only succeeds, so that dashboards stay green"}
    ],
    "correct": "a",
    "explanation": "The value is in the controlled learning: a hypothesis you can falsify, a limited blast radius, and a measured outcome you can compare next time." }
] }
```
