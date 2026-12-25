# Rebuild production from scratch

What it takes to stand the ideapad deployment up again (new box, wiped cluster or a new domain). Everything not listed under "You provide" is automatic.

## You provide (no API can do these)

| Input | Used for | How to get it |
|---|---|---|
| `secrets.env` | cluster Secret (`k8s/secrets.env.example` lists the keys) | copy the example, fill it from `<secrets dir>`; `PRESENCE_ID_SECRET` may stay out (generated) |
| Read access to `nayanjaiswal1/lms`, `lms-content` and `kit` | checkout, course content, image builds | your GitHub login on the box, or deploy keys ([content-repo.md](content-repo.md), [shared-kit.md](shared-kit.md)) |
| `CLOUDFLARE_API_TOKEN` | domain, tunnel, DNS, Turnstile | scopes listed in [public-domain.md](public-domain.md) |
| Registrar nameservers | zone activation | set the two printed Cloudflare nameservers (GoDaddy) |
| Google OAuth URIs | Google sign-in | Cloud console > Clients: origin `https://<domain>`, redirect `https://<domain>/api/auth/google/callback` |

## Order

1. **k3s + cluster add-ons**: `scripts/setup-k3s-local.sh` (Traefik Gateway API, cert-manager, sysbox, local registry).
2. **Checkout**: clone the repo on the box, put `secrets.env` at `k8s/secrets.ideapad.env`, run `bash scripts/content-sync.sh`, and `sudo bash deploy/host/install.sh` for the backup, restore-drill and prune timers.
3. **Domain**: `scripts/add-domain.py <domain>` (Cloudflare side), then the registrar and Google steps above.
4. **Deploy**: `bash scripts/deploy-by-hand.sh` ([release.md](release.md)). Its smoke test fails on a fresh database until step 5 is done.
5. **Content and labs**: run "Labs and course content" in [release.md](release.md). On a fresh registry run `bash scripts/push-lab-images.sh --bootstrap` first.

## What a deploy does

Back up the database, build images with the domain baked in, `helm upgrade --install` (idempotent, chart owns every object), then smoke-test the public site. Course content and labs are separate steps. Missing secrets: keys absent from `secrets.env` keep the value already in the cluster, and `PRESENCE_ID_SECRET` is generated on the first deploy.

## Guard rails (why this should not repeat)

| Failure we hit | Guard |
|---|---|
| Chart or deploy script deleted or reverted by an unrelated PR | CI job `deploy-config` (`scripts/check-deploy-config.sh`): required files exist, chart renders for dev/stage/prod/ideapad, no `kubectl apply -k` |
| Scripts pointing at deleted files (`k8s/base/...`) | same check: every repo path a script names must exist |
| Secrets committed | gitleaks CI job; `k8s/overlays/` and `k8s/secrets.*.env` git-ignored |
| New required secret blocks or breaks a deploy | `deploy-k8s.sh` reuses live values, generates `PRESENCE_ID_SECRET`, fails before helm if a key is missing everywhere |
| Fresh database has no content (courses, labs, author) | `scripts/db-seed-courses.sh` (`mf publish --all --bootstrap`), run by hand; `verify-public.sh` fails without content; Go test `TestPublishBootstrapEmptyDatabaseEqualsLegacyBaseline` bootstraps all 11 bundles on a blank database in CI |
| Database built from another migration chain | the backend refuses to start with a message naming the diverging migrations |
| Redirect built from `req.url` (`0.0.0.0:3000`) | `check-deploy-config.sh` greps for it |
| Site "up" but unusable (no content, labs 404, wrong Google redirect) | `scripts/verify-public.sh` fails the deploy script |
| Bad migration or reset loses data | `scripts/backup-db.sh` dumps the database before every deploy (kept: last 7, on the box) |

## Do not

- `kubectl patch/edit` chart objects (the next deploy reverts it).
- Reset the database to "start clean": it deletes users and progress, and the baseline only creates an empty schema. A reset is only safe together with a content publish.
- Commit anything under `k8s/overlays/` or `k8s/secrets.*.env` (git-ignored; gitleaks fails CI).

## Still open

Off-box backups of Postgres and MinIO (pick a destination, then a nightly `pg_dump` + MinIO mirror CronJob). Until then a disk failure loses user data.
