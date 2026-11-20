Write `/home/labuser/work/day-25/compose.yaml` with one service `web` whose image is `localhost:5000/team/app` pinned to the **digest** of the `1.0` image in the registry (`...@sha256:...`), not to a tag.

`docker compose up -d` must start it, and `docker compose logs web` must print `app version 1.0`. Stop it again with `docker compose down`.
