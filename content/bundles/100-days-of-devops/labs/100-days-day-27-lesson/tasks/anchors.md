`/home/labuser/work/day-27/anchors/compose.yaml` repeats the same `restart` and `logging` block in three services. Refactor it so the shared block is written **once**, in a top-level `x-` extension key with a YAML anchor, and merged into every service with `<<: *name`.

The rendered services (`docker compose config`) must come out exactly as before, and the containers the daemon starts must really have that restart policy and log rotation (`docker inspect`).
