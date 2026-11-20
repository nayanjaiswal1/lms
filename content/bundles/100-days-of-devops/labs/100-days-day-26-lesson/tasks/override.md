`/home/labuser/work/day-26/layers/compose.yaml` is the development file. Do not edit it. The lab registry holds two versions of the app image: `localhost:5000/myapp:1.0` and `localhost:5000/myapp:1.1`. It serves one line, `version=... level=... feature=...`, from the environment it gets.

Write `layers/compose.prod.yaml` so that

`docker compose -f compose.yaml -f compose.prod.yaml up -d` runs service `web` with:

- image `localhost:5000/myapp:1.1`
- published ports **only** `80:80` (the development `8080:80` must be gone)
- `LOG_LEVEL=warn` while `FEATURE_X=on` from the base file is kept
- `restart: always` and a memory limit of 256m (`deploy.resources.limits.memory`)

Look at the result with `curl localhost:80` and `docker compose ... config`; stop it with `docker compose -f compose.yaml -f compose.prod.yaml down`.
