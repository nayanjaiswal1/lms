`/home/labuser/work/day-27/networks/compose.yaml` has `web`, `api` and `db` on Compose's one default network, so the web server can talk to the database (try `docker compose up -d` and `docker compose exec web nc -w 2 db 5432`). Rework it:

- network `frontend` for `web` and `api`; network `backend` for `api` and `db`
- `backend` is `internal: true` (no route to the outside)
- `web` only on `frontend`, `db` only on `backend`, `api` on both
- `web` keeps publishing 8080 to 80; `db` publishes nothing

Afterwards `web` must not reach `db` at all, while `api` still does. Run `docker compose down` when you are done.
