`/home/labuser/work/day-30/stack/compose.yaml` fails `docker compose config`. Fix it, one error at a time, keeping the three services and their images:

- the file must load with the variable `DB_PASS` unset (give the database password a sensible local default)
- every `depends_on` must name a real service, and a dependency with `service_healthy` needs a healthcheck
- no two services may publish the same host port (`web` stays on 8080)
- every volume and network that is used must be declared
- restart policies must be valid

When `docker compose config` is clean, `docker compose up -d` must start all three services (check with `docker compose ps`) and `curl localhost:8080` must answer.
