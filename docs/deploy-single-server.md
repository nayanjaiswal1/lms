# Production: single server (Docker Compose)

Files: `docker-compose.prod.yml`, `Caddyfile`, `.env.prod.example`, `scripts/deploy-prod.sh`. Other flows: [release.md](release.md), [backup-dr.md](backup-dr.md), [rebuild-from-scratch.md](rebuild-from-scratch.md).

Caddy handles HTTPS; only 80/443 are public. Needs Docker + Compose v2 and a domain pointing at the server.

```bash
cp .env.prod.example .env.prod   # fill every value
make prod-deploy                 # build, create mindforge-labs network, start, wait for health
```

- `scripts/deploy-prod.sh` refuses placeholder values.
- `NEXT_PUBLIC_*` vars are baked at build time: rebuild after changing.
- Piston runs `privileged: true`. Use only on infrastructure you control.
- Back up the named volumes before any `docker compose down -v`.
