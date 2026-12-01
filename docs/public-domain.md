# Public domain on the ideapad cluster

How a real domain (today `sadhaklab.in`) reaches the single-node k3s cluster on the ideapad, and how to add the next one. Written 2026-10-27.

```
browser ──► Cloudflare edge (TLS, DNS, www→apex 301)
              │  tunnel `sadhaklab` (outbound only, no open ports on the box)
              ▼
   cloudflared ×2 (ns cloudflared) ──► http://traefik.kube-system:80
              ▼
   Gateway `mindforge` listener `public` (host = public.host, plain HTTP)
              ▼
   HTTPRoute `mindforge`:  /api /oauth /.well-known /mcp → backend
                           /lab-ws → labproxy · /mindforge → minio · / → frontend
```

The cluster also keeps the LAN name `mindforge.ideapad.local` (self-signed TLS) for direct access.

## Where truth lives

| What | Where |
|---|---|
| Cluster config | Helm chart `k8s/chart/mindforge` + `values-ideapad.yaml`. **Never `kubectl patch` or `kubectl edit`** a chart-managed object: the next `helm upgrade` reverts it. |
| Tunnel route, DNS, redirect, Turnstile host | Cloudflare (created by `scripts/add-domain.py`) |
| Secrets | `mindforge-secrets` in the cluster (from `k8s/secrets.dev.env` on the box); never in git |
| Frontend image | built by the Jenkins job `mindforge` with the domain baked in (`PUBLIC_HOST`) |

## Add a new domain (automated)

One-time: create a Cloudflare API token with Account Settings:Read, Cloudflare Tunnel:Edit, Turnstile:Edit, Zone:Edit, DNS:Edit, Single Redirect:Edit, and save it as `<secrets dir>/CLOUDFLARE_API_TOKEN`.

```bash
export CLOUDFLARE_API_TOKEN=$(cat "$SECRETS_DIR/CLOUDFLARE_API_TOKEN")
export TURNSTILE_SITE_KEY=<public key of the "mindforge" Turnstile widget>
scripts/add-domain.py example.com
```

It creates the zone, tunnel route (apex + `www`), proxied DNS, the `www` → apex redirect and the Turnstile hostname, then queues the Jenkins job (`DEPLOY_ENV=ideapad`, `PUBLIC_HOST=example.com`, needs `JENKINS_URL`, `JENKINS_USER`, `JENKINS_TOKEN`). Jenkins builds the images with the domain baked in and runs `scripts/deploy-k8s.sh ideapad` (`helm upgrade --install`). Re-running is safe. `--skip-deploy` does only the Cloudflare side.

It then prints the steps no API covers:

1. Set the printed Cloudflare nameservers at the registrar (GoDaddy). The zone turns active by itself, usually within 1-2 hours.
2. Google Cloud console → Auth Platform → Clients → MindForge: add the origin `https://<domain>` and the redirect URI `https://<domain>/api/auth/google/callback`.
3. GitHub OAuth app callback `https://<domain>/api/auth/github/callback`, only if GitHub sign-in is enabled (it is not today: no OAuth app exists).

Limitation: one `public.host` per release. A second simultaneous domain means making `public.host` a list in the chart.

## Why the frontend is rebuilt

`NEXT_PUBLIC_*` values (app URL, media URL, lab websocket URL, Turnstile site key) and the CSP derived from them are inlined at build time. An image built for another host sends the browser to the wrong websocket and blocks it by CSP. Jenkins builds backend and frontend from the same commit, so they never skew.

## Production mode

`config.ENV: production` (values-ideapad.yaml). That turns on secure cookies, real email (no dev allowlist), required Turnstile and SMTP, and stops dev fixtures from seeding. The backend's `BACKEND_URL` is set to the public URL for the backend container only, because OAuth redirect URIs and the MCP URL are built from it; the shared ConfigMap keeps the cluster-internal value for the frontend's server-side proxy.

## Sign-ups

Production starts with `SIGNUP_MODE: closed` (values-ideapad.yaml); that is only the initial value, and the switch at `/platform/access-requests` (stored in `platform_settings`) overrides it. Only `SIGNUP_ALLOWED_EMAILS` and people holding a live org or batch invite can create an account, by password or social login; existing accounts sign in as normal. Everyone else gets a request-access form on `/register`. A super admin reviews requests at `/platform/access-requests`: approving one emails a learner invite into the default org, and each super admin can turn the "new request" email on or off there. To reopen sign-ups, flip the switch to Open; no redeploy.

## Inbound mail

Cloudflare Email Routing on the zone has one catch-all rule: every `*@sadhaklab.in` address forwards to the owner's verified Gmail. Seeded accounts (`admin@`, `student@`, `platform-author@` …) and the public contact addresses in `values-ideapad.yaml` (`support@`, `security@`, `privacy@`, `grievance@`) all land there, so no per-address rule is needed. Outbound mail stays on Brevo (`EMAIL_FROM=noreply@sadhaklab.in`).

## Data services (all in the cluster, single node)

| Service | Image | Storage |
|---|---|---|
| Postgres | `postgres:16-alpine` | 10Gi `local-path` |
| Redis | `redis:7-alpine`, AOF every second | 1Gi `local-path` |
| MinIO | `minio/minio:RELEASE.2024-11-07T00-52-20Z` | 20Gi `local-path` |

**Open: there is no off-box backup.** One disk failure loses users, progress and uploads. Pick a destination (Cloudflare R2 needs billing enabled; Backblaze B2 or another machine over Tailscale do not) and add a nightly `pg_dump` + MinIO mirror CronJob.

## Rollback

Set the registrar nameservers back to the previous provider (Vercel's `ns1/ns2.vercel-dns.com`). Vercel keeps serving the old site; nothing in the cluster has to change.

## Deploying

Jenkins job `mindforge` (polls `master`) is the only deployer. Parameters for this box: `DEPLOY_ENV=ideapad`, `PUBLIC_HOST=sadhaklab.in`, `TURNSTILE_SITE_KEY` (blank uses the sadhaklab.in widget key), `GOOGLE_OAUTH_ENABLED=true`. Secrets come from the Jenkins credential `mindforge-secrets-env`. Do not hand-edit chart-managed objects; change `values-ideapad.yaml` or the chart.

## What went wrong getting here

- The tunnel route pointed at `https://traefik…:80`; Traefik's port 80 is plain HTTP. It must be `http://`.
- PR #78 (a courses commit) silently deleted the Helm chart that PR #77 added, while the cluster still ran release revision 3 of it. The live objects had also been patched by hand for `sadhaklab.in`, so a `helm upgrade` from the chart would have reverted the domain. The chart is restored and the public host is now a value.
- The frontend Dockerfile had no build arg for the Turnstile site key, so a production build could not render the widget even though the backend requires a token.
- The backend built OAuth redirect URIs from the internal `BACKEND_URL`.
- #78 also reverted the Helm-era `Jenkinsfile` and deploy scripts, so master's Jenkins job would have run `kubectl apply -k` over the Helm release. Restored.
- The cluster database sat at old migration names (`001`-`006`) while master folded its chain into a new `001_baseline` (#93); a deploy of master onto it would skip the folded changes. The in-cluster database was reset (it held only dev accounts) so the baseline creates a fresh schema.
- A frontend image built by hand on the box failed in `next/font/google` (Turbopack) both with and without host networking; Jenkins' `laptop` agent builds it fine, so Jenkins builds it.
