In `/home/labuser/work/day-26/stack` there is an `api/` directory with a small Python app and its Dockerfile. It answers `env=<APP_ENV> cache=<reply of the cache service>`. Write `stack/compose.yaml` with three services:

- `web`: `nginx:1.27-alpine`, host port 8080 to container port 80, depends on `api`
- `api`: built from `./api`, environment `APP_ENV=production`, depends on `cache`
- `cache`: image `busybox:1.36` running `sh -c 'while true; do echo PONG | nc -l -p 6379; done'` (a stand-in for Redis, which is not available offline)

Only `web` publishes a port. Every service has `restart: unless-stopped`.

Start it with `docker compose up -d --build`, ask the API through the web container (`docker compose exec web wget -qO- http://api:5000/`) and look at `docker compose ps`. Run `docker compose down` when you are done.
