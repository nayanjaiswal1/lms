# MindForge

Multi-tenant learning platform. LeetCode + KodeKloud + Udemy + Notion, self-hosted.

**Stack:** Go 1.26.4 + Chi v5 + pgx/v5 · Next.js 16.2.9 + React 19 + Tailwind v4 · PostgreSQL 16 · Redis 7 · Docker Compose

## Prerequisites

Docker + Compose, Go 1.26.4+, Node.js 22+, Bun 1.3+.

## Quick Start

```bash
git clone <repo-url> mindforge && cd mindforge
cp .env.example .env      # fill in secrets
make dev-reset            # start containers, migrate, seed
```

| Service | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080 |
| labproxy (lab WebSocket relay) | :8081 |
| Adminer | http://localhost:8082 |
| PostgreSQL / Redis | :5432 / :6379 |
| MinIO S3 / Console | :9000 / :9001 |
| Piston | :2000 |

Dev login (password `Admin123!`): `admin@`, `orgadmin@`, `instructor@`, `mentor@`, `student@` + `mindforge.dev`.

## Make Targets

Full list in `Makefile`. Main ones:

| Target | Does |
|---|---|
| `dev` / `dev-up` / `dev-down` | Start (fg / bg) / stop dev containers |
| `dev-reset` | Wipe volumes, start, migrate, seed |
| `migrate` / `migrate-create name=x` / `seed` | DB migrations and fixtures |
| `backend` / `frontend` | Run Go server / Next.js dev server |
| `test-backend` / `lint-frontend` | `go test ./...` / `bun run lint:strict` |
| `build-backend` / `build-frontend` / `docker-build` | Builds |
| `logs` / `psql` / `redis-cli` | Dev helpers |
| `prod-deploy` / `prod-update` / `prod-down` / `prod-logs` | Single-server prod |
| `prod-backup` / `prod-restore` / `prod-migrate` | Prod data ops |

## Layout

```
backend/    Go API. cmd/server entry, internal/<domain> packages, db/migrations, db/fixtures
frontend/   Next.js App Router app (app/, components/, lib/)
k8s/        Helm chart (chart/mindforge, values-dev|stage|prod.yaml)
scripts/    dev-setup, deploy-prod, deploy-k8s, build-push-k8s-images, db-*
docs/       Per-domain design docs (index in CLAUDE.md)
docker-compose.{dev,prod}.yml, Caddyfile, Makefile, .env.example, .env.prod.example
```

## Migrations

Plain SQL in `backend/db/migrations/`, numbered. `make migrate-create name=add_x` creates `NNN_add_x.sql` + `.down.sql`.

- Never edit an applied migration.
- Every up has a down.
- `schema_migrations` tracks applied files.

## Environment Variables

All variables documented in [`.env.example`](.env.example), [`backend/.env.example`](backend/.env.example), [`frontend/.env.example`](frontend/.env.example), and [`ENV_VARS.md`](ENV_VARS.md).

## Production (single server)

Caddy handles HTTPS; only 80/443 are public. Needs Docker + Compose v2 and a domain pointing at the server.

```bash
cp .env.prod.example .env.prod   # fill every value
make prod-deploy                 # build, create mindforge-labs network, start, wait for health
```

- `scripts/deploy-prod.sh` refuses placeholder values.
- `NEXT_PUBLIC_*` vars are baked at build time: rebuild after changing.
- Piston runs `privileged: true`. Use only on infrastructure you control.
- Back up the named volumes before any `docker compose down -v`.

## Kubernetes

`k8s/` deploys the same stack to a cluster. Lab sandboxes run as Pods (`LABS_RUNTIME=kubernetes`, default `docker`). Local test: [docs/local-k3s-dev.md](docs/local-k3s-dev.md).

Needs: Gateway API + implementation (e.g. Traefik), cert-manager with Gateway API and a `letsencrypt-prod` ClusterIssuer, a registry, a domain, `kubectl`, `helm`.

```bash
cp k8s/secrets.env.example k8s/secrets.prod.env   # fill in
# set domain in k8s/chart/mindforge/values-prod.yaml (or pass DOMAIN=...)
REGISTRY=ghcr.io/youruser bash scripts/build-push-k8s-images.sh
IMAGE_REGISTRY=ghcr.io/youruser IMAGE_TAG=<tag printed above> bash scripts/deploy-k8s.sh prod
```

Limitations:
- Under k8s, lab `setup_script` runs as the image's default user, not root.
- Piston needs a privileged Pod. If forbidden (GKE Autopilot etc.), set `piston.enabled: false` in the values file and set `config.PISTON_URL` to an external instance.
- Postgres/Redis/MinIO run in-cluster as StatefulSets. Swap for managed services via `DATABASE_URL` / `REDIS_URL` / `MINIO_*`.
- Lab pod egress is not restricted beyond `k8s/base/networkpolicy-labs.yaml`.
