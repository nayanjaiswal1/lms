# Subdomain + test tenant on the ideapad cluster: research

Written 2026-10-31. Request: add a subdomain on the prod ideapad machine, create a new tenant with a new test user on it, and disable Cloudflare for it. Nothing has been changed yet; this records what the code and docs say.

## Findings

### 1. A tenant cannot be tied to a hostname

- Orgs are not resolved from the request host. The only "domain" on an org is an **email domain** (`backend/internal/orgs/domain.go`), verified by a DNS TXT record at `_mindforge-verification.<domain>`.
- A new subdomain therefore serves the same app and the same orgs as `sadhaklab.in`. A tenant "on" it is just an org reachable at that name.

### 2. The chart supports one public host per release

- `docs/public-domain.md`: "one `public.host` per release. A second simultaneous domain means making `public.host` a list in the chart." (`k8s/chart/mindforge/values.yaml`: `public.host: ""`.)
- A subdomain needs: chart change (host list on the `public` Gateway listener and HTTPRoute), Jenkins deploy, and a frontend rebuild with the host baked in (`NEXT_PUBLIC_*` and CSP are inlined at build time).
- `scripts/add-domain.py` handles apex + `www` only (zone, tunnel route, proxied CNAME, redirect, Turnstile hostname, Jenkins queue). It would need a subdomain mode.
- Never `kubectl patch` chart objects; `helm upgrade` reverts them.

### 3. "Disable Cloudflare" is ambiguous

| Reading | Effect | Verdict |
|---|---|---|
| Turnstile (login captcha) | Required in production (`config.ENV: production`). Only switchable backend-wide, or by omitting the host from the widget's allowed hostnames. | Security tradeoff; would need a per-host skip in `backend/internal/middleware/captcha.go`, or a Turnstile test key for that host only. |
| Cloudflare proxy (orange cloud) | DNS-only would expose the ideapad IP. The box is tunnel-only with no open ports. | Does not work; the tunnel needs the proxied CNAME. |
| Something else | | Needs clarification. |

## Plan

1. Create the org and a test user directly in the cluster DB (membership + role), e.g. `tenant-test@sadhaklab.in`. The Cloudflare Email Routing catch-all forwards it to the owner's Gmail. No infra change.
2. Subdomain (e.g. `test.sadhaklab.in`): make `public.host` a list in the chart, add the tunnel route and CNAME, redeploy via Jenkins, rebuild the frontend.
3. Captcha: if Turnstile is what's meant, use a Turnstile test-mode key for the test host only. Needs explicit approval first.

## Open questions

- Subdomain name?
- Which "Cloudflare" to disable: Turnstile, the proxy, or something else?
- Do step 1 now without the subdomain?

## Also needed for any new host

- Google OAuth: add origin `https://<host>` and redirect `https://<host>/api/auth/google/callback`.
- Turnstile widget: add the host to allowed hostnames.

## Multi-tenancy review (2026-10-31)

Scope: how a request finds its org (`internal/middleware/org.go`, `internal/authz/middleware.go`). Not every handler or query was read.

### What is sound

- `RequireOrgMember` resolves the org from URL `{id}`, then `X-Org-Id`, then the JWT, and checks the caller is an active member. A forged header gets a 403.
- `authz.guard` checks the permission in the JWT org and in any different org resolved from the URL or header, so an admin of org A cannot act on org B where they hold less.
- Handlers check permission codes, not `org_members.role` strings (rule 9).

### Weak spots

1. **No Postgres row-level security.** No `ENABLE ROW LEVEL SECURITY` or `CREATE POLICY` in the migrations. Isolation depends on every query filtering by `org_id`; one query that loads a row by `id` alone leaks across tenants.
2. **Two sources of org identity.** `claims.OrgID` and `orgCtx.OrgID` can differ on one request. A handler that reads the JWT org while the middleware resolved another can act on the wrong org.

### Comparison with other products

| | MindForge | Slack | Microsoft 365 / Entra | Typical B2B SaaS |
|---|---|---|---|---|
| Tenant picked by | `X-Org-Id` header, URL `{id}`, or JWT | Workspace URL and per-workspace token | Tenant ID in the token, plus sign-in domain | Subdomain or path |
| One user, many tenants | Yes, via `org_members` | Yes, separate session per workspace | Yes, as a guest, separate token per tenant | Yes, with a switcher |
| Data isolation | Shared schema, `WHERE org_id` in app code | Sharded databases, workspace pinned to a shard | Separate directory per tenant | Mostly shared schema, some use RLS |
| Database-enforced | No | Shard routing | Platform-level | Often (RLS) |
| Custom domain per tenant | No | Enterprise Grid | Verified domains | Common on paid plans |
| Identity | One global account, email domain claimed per org | Per-workspace identity | Tenant-owned identities, SSO, SCIM | One global account, SSO on higher tiers |
| Big-customer isolation | None | Dedicated shards, data residency | Residency regions, customer lockbox | Dedicated instances |

Main differences:

1. The tenant comes from the caller (header), verified against the database, not from the hostname or token issuer. One layer, not two.
2. No database-level backstop: a forgotten `WHERE org_id` is a leak.
3. Single host: no per-tenant subdomain, custom domain, or SSO entry point.

### Verdict and upgrade path

Fine for a beta: a shared schema with an `org_id` column is where most SaaS products start. In order of value:

1. Postgres RLS keyed on `SET LOCAL app.org_id`, set per request (migration on every tenant table, plus a transaction per request).
2. Resolve the org from the subdomain and reject a conflicting `X-Org-Id`.
3. Custom domains or per-org SSO only when a customer asks.

Still to do: a proper audit for queries on tenant tables that filter only by `id`.
