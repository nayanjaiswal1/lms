Write `/home/labuser/work/day-94/chaos.sh` (executable) that runs a controlled experiment against your supervisor. Usage: `./chaos.sh [N]` (default 3), run from its own directory.

1. Empty `worker.pids`, start `./supervisor.sh ./worker.sh` in the background (`worker.sh` appends its pid to `worker.pids`), and wait until the worker has started.
2. N times: take the worker's current pid, `kill -9` it, and measure how long until a **different** pid appears in `worker.pids`. Print one line each: `kill=I old=PID new=PID recovery_ms=MS`.
3. Stop the supervisor, and print `summary kills=N max_recovery_ms=MS` (the largest recovery).

If the worker does not come back within `$RECOVERY_TIMEOUT_MS` (default 3000), print the line with `new=none recovery_ms=-1`, stop the experiment, and exit 1. Otherwise exit 0.
