Scanners also read configuration. `trivy config app` reports problems in `app/Dockerfile`. Fix the file so that:

- the base image has a specific version tag (keep a `python:3...` image), not `latest`
- `COPY` is used instead of `ADD`
- the container does not run as root: create a user and switch to it with `USER`
- a `HEALTHCHECK` instruction exists

The image must still copy the app, install the requirements and start `main.py` with `CMD`. Inline ignore comments do not count. (The check here uses a small policy that encodes these four rules, because a full `trivy config` run is too slow for the check.)
