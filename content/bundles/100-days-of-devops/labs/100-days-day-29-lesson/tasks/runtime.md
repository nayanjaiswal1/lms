`/home/labuser/work/day-29/runtime/compose.yaml` runs a small status server (`server.py`, mounted read-only) as a privileged root container with the Docker socket mounted. Rewrite the `app` service (same image, still publishing 8080, still mounting `server.py` at `/srv/server.py`) so that:

- it is not `privileged`, has no `cap_add`, and drops all capabilities (`cap_drop: [ALL]`)
- the Docker socket is not mounted
- it runs as user `10001:10001`, with a `read_only` root filesystem and a `tmpfs` on `/tmp`
- `no-new-privileges:true` is set, `pids_limit` is at most 200 and a `mem_limit` is set

Start it with `docker compose up -d` and read what the server reports with `curl localhost:8080` (user, capabilities, writable paths).
