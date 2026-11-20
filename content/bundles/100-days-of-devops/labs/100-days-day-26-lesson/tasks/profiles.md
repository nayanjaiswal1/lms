`/home/labuser/work/day-26/profiles/compose.yaml` defines `web` and `worker`. Add a third service `debug`: image `busybox:1.36`, command `sleep 3600`, that exists **only** when you pass `--profile debug`.

`docker compose up -d` must start just `web` and `worker`, while `docker compose --profile debug up -d` also starts `debug`. Stop everything with `docker compose --profile debug down`.
