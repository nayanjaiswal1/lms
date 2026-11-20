`/home/labuser/work/day-28/health/compose.yaml` starts `app` as soon as `db` has started. The stand-in database needs about 7 seconds and then creates `/shared/ready`; `app` writes into `/shared/app-saw` whether it found that file when it started. Add a real healthcheck to `db` and make `app` wait for it:

- `db` health test: `CMD-SHELL` that succeeds only when `/shared/ready` exists
- `interval` between 1s and 10s, `timeout` shorter than the interval, at least 3 `retries`, and a `start_period`
- `app` depends on `db` with `condition: service_healthy`

Run `docker compose up -d`, then `docker compose ps` and `docker compose exec app cat /shared/app-saw`; it must say `db-was-ready` (a stale `ready` file from an earlier run is removed whenever db starts).
