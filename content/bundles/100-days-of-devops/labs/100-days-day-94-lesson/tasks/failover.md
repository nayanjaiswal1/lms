`server.py` is a tiny web service that listens on `$PORT` and answers `ok <pid>`. Build a two replica setup in `/home/labuser/work/day-94/`:

- `ha.sh start` starts two replicas, each **under your supervisor**, on `$PORT_A` (default 18941) and `$PORT_B` (default 18942) and returns immediately. `ha.sh stop` stops everything it started.
- `probe.sh` is a client: it asks replica A, falls back to replica B if A does not answer within 0.5 s, prints the answer and exits 0, or exits 1 if neither answers.

The check kills replica A with SIGKILL and then probes 20 times. No probe may fail, and replica A must come back by itself.
