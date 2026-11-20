In `/home/labuser/work/day-28/env` write two files:

`compose.yaml` with one service `web`: image `nginx:` followed by the variable `NGINX_TAG`, which is **required** (if it is missing, `docker compose config` must stop with an error that names `NGINX_TAG`), and an environment entry `DB_HOST` that defaults to `db` but can be overridden from the shell.

`.env` that sets `NGINX_TAG=1.27-alpine`.

Then start it (`docker compose up -d`) and look at what the container really received: `DB_HOST=cache docker compose up -d` followed by `docker compose exec web printenv DB_HOST`.
