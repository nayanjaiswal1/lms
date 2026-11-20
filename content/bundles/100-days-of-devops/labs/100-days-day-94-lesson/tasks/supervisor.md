Write `/home/labuser/work/day-94/supervisor.sh` (executable). Usage: `./supervisor.sh COMMAND [ARGS...]`.

- It runs the command. Whenever the command exits, for any reason, it waits `$RESTART_DELAY` seconds (default 1) and starts it again.
- It restarts at most `$MAX_RESTARTS` times (default 5). After that it prints a message to stderr and exits with status 1 (a crash loop must not run forever).
- When the supervisor itself receives SIGTERM or SIGINT it stops the command, waits for it, and exits 0, leaving nothing running.
