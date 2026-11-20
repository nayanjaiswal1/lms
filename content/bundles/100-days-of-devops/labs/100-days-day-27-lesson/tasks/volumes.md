In `/home/labuser/work/day-27/volumes` there is a folder `site` with a web page. Write `compose.yaml` with two services:

- `db`: image `lab-db:1` (a stand-in database that counts how often it started in `/var/lib/lab-db/count`); its data directory `/var/lib/lab-db` lives on a **named volume** `dbdata` (declared at the top level)
- `web`: `nginx:1.27-alpine`; `./site` is **bind mounted read-only** at `/usr/share/nginx/html`, and a **tmpfs** is mounted at `/var/cache/nginx`

Try it: `docker compose up -d`, `docker compose exec db cat /var/lib/lab-db/count`, then `docker compose down` and `up -d` again. Run `docker compose down -v` when you are done.
