`/home/labuser/work/day-23/stages/Dockerfile` has three stages: `deps`, `test` and `runtime`. The runtime stage is built `FROM test`, so the test files (and the test layer) ship in production. Fix it:

- `runtime` must not depend on `test` (directly or through `COPY --from`) but on `deps`, and it must copy the application source (`app.py`) itself
- `test` stays and keeps running the unit tests (so `docker build --target test` still works and fails when a test fails)
- declare `ARG VERSION=dev` inside the `runtime` stage and record it with `LABEL version=$VERSION`

Try `docker build --target test stages` and `docker build --build-arg VERSION=2.0 -t day23-stages stages`, then `docker image inspect day23-stages --format '{{json .Config.Labels}}'`.
