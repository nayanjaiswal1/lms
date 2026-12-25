# MindForge

> **Proprietary and confidential. All rights reserved.** No use, copying or redistribution of any part is permitted without written permission. See [LICENSE](LICENSE).

Multi-tenant learning platform. LeetCode + KodeKloud + Udemy + Notion, self-hosted.

**Stack:** Go 1.26 + Chi v5 + pgx/v5 · Next.js 16 + React 19 + Tailwind v4 · PostgreSQL 16 · Redis 7 · MinIO · Docker Compose / Kubernetes (Helm)

**Docs:** [docs/README.md](docs/README.md) is the index. Rules for contributors and AI agents: [CLAUDE.md](CLAUDE.md), [AGENTS.md](AGENTS.md). Release flow: [docs/release.md](docs/release.md).

## Prerequisites

Docker + Compose, Go 1.26+, Node.js 22+, Bun 1.3+.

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

## Layout

```
backend/       Go API: cmd/{server,coursegen,mf,...}, internal/<domain>, db/migrations, db/fixtures
frontend/      Next.js App Router app (app/, components/, lib/, hooks/)
content/       Course content: bundles/<slug>/ (built and published with `mf`), lab-blocks, interview-prep
lab-images/    Lab sandbox container images (lab-linux, lab-k8s, lab-docker, ...)
k8s/           Helm chart (chart/mindforge, values-dev|stage|prod.yaml), local-cluster-setup, images
deploy/        Host-level deploy files (deploy/host)
grafana/       Dashboards and provisioning (prometheus.yml at root)
scripts/       dev-setup, deploy-prod, deploy-k8s, build-push-k8s-images, backups, CI helpers
docs/          Per-domain design docs (index: docs/README.md)
.github/       CI workflows (ci, nightly, release, mutation, ...); deploys are by hand, docs/release.md
docker-compose.{dev,prod,ideapad,labhost}.yml, Caddyfile, Dockerfile.caddy, Makefile, ENV_VARS.md, .env.example, .env.prod.example
```

## Environment Variables

All variables documented in [`.env.example`](.env.example), [`backend/.env.example`](backend/.env.example), [`frontend/.env.example`](frontend/.env.example), and [`ENV_VARS.md`](ENV_VARS.md).

## Where to look

| Need | Go to |
|---|---|
| Doc index (all domains) | [docs/README.md](docs/README.md) |
| Make targets | [docs/make-targets.md](docs/make-targets.md) |
| DB migrations | [docs/migrations.md](docs/migrations.md) |
| Environment variables | [ENV_VARS.md](ENV_VARS.md), `.env.example`, `backend/.env.example`, `frontend/.env.example` |
| Deploy: single server | [docs/deploy-single-server.md](docs/deploy-single-server.md) |
| Deploy: Kubernetes | [docs/deploy-kubernetes.md](docs/deploy-kubernetes.md), local: [docs/local-k3s-dev.md](docs/local-k3s-dev.md) |
| Releases, rollback | [docs/release.md](docs/release.md) |
| Backups, DR | [docs/backup-dr.md](docs/backup-dr.md) |
| Course content pipeline | [docs/content-pipeline.md](docs/content-pipeline.md) |
| Coding rules (humans + AI) | [CLAUDE.md](CLAUDE.md), [AGENTS.md](AGENTS.md) |
