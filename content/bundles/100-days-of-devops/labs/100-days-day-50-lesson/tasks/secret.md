`call-api.sh` in the repository needs the environment variable `API_TOKEN` and only succeeds with the right token. The right value is in `/home/labuser/work/day-50/token.txt`.

1. Store the value as the repository **secret** `API_TOKEN` through the Gitea API (see `README.txt`).
2. Add `.gitea/workflows/use-secret.yml` (on every push) with one job `call` that checks out the code and runs `./call-api.sh` with `API_TOKEN` set from the secret **in the `env:` of that step**.

Push and wait for a green run. The token itself must never appear in a repository file or in a log.
