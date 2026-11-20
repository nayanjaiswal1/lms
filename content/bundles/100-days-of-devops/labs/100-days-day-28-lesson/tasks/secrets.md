`/home/labuser/work/day-28/secrets/compose.yaml` puts the database password straight into `POSTGRES_PASSWORD` (the service is a stand-in: an alpine container that reports whether it can read `$POSTGRES_PASSWORD_FILE`). Fix it:

- remove `POSTGRES_PASSWORD`; the container reads its password from the file named by `POSTGRES_PASSWORD_FILE=/run/secrets/db_password`
- declare a top-level secret `db_password` whose source is the existing file `./db_password.txt`
- give the secret to the `db` service

The password must not appear anywhere in the file, in the rendered `docker compose config` output or in `docker inspect` of the container, and `db_password.txt` must stay unchanged. Check it with `docker compose up -d`, `docker compose logs db` and `docker compose exec db cat /run/secrets/db_password`.
