# Shared kit

Generic code shared with the other products (shiplog, the next one) lives in the private repo
[`nayanjaiswal1/kit`](https://github.com/nayanjaiswal1/kit), not here. Fix it once there and every product gets it.

| Side | Import | Pinned in |
| --- | --- | --- |
| Go | `github.com/nayanjaiswal1/kit/{httputil,middleware,authtoken,totp,pwpolicy,captcha,ratelimit,netguard,mailer,textsim,redistest,secrets,pagination,db,db/dbtest,envconf,mcp,llm,metrics,storage}` | `backend/go.mod` |
| Web | `@nayanjaiswal1/kit/{ui/*,hooks/*,lib/*,api/*,auth/*,theme/*,styles/components.css}` | `frontend/package.json` (`git+ssh://...#vX.Y.Z`) |

The frontend compiles kit's TypeScript source: `transpilePackages` in `next.config.ts`, and an `@source` line in
`app/globals.css` so Tailwind sees kit's classes. `app/globals.css` also imports
`@nayanjaiswal1/kit/styles/components.css` (page header, cards, segmented switch, empty state, table cards, the
z-index scale). Don't redefine those classes here; change them in kit. The Monaco `vs` assets stay in
`public/monaco-vs`, which kit's `CodeEditor` loads.

What stays in MindForge: the prompts and course outline (`internal/ai`), product metrics (`internal/metrics`), the
lab bundle key scheme (`internal/labbundle`), the migrations, and the thin wrappers that attach MindForge's metrics
and migrations to kit (`internal/db.Connect`, `db.RunMigrations`, `testdb.New`).

## Changing shared code

1. PR in kit (Conventional Commit title, test with the fix). Merging releases a new tag through release-please.
2. Bump here in the same session:
   `cd backend && go get github.com/nayanjaiswal1/kit@vX.Y.Z && go mod tidy`, then `#vX.Y.Z` in
   `frontend/package.json` and `bun install`.

MindForge-only code (anything naming courses, orgs, permissions, MindForge tables or env vars) stays in this repo.
Config is passed in, never read by kit: for example `cfg.PasswordPolicy()` → `pwpolicy.Validate`,
`cfg.Captcha()` → `captcha.Require`, `cfg.TrustedProxyCIDRs` → `middleware.RealIP`.
MindForge still owns its rich session layer in `internal/auth` (claims, accounts, MFA, WebAuthn); it builds
on kit's `authtoken`, `totp` and `pwpolicy` primitives rather than on `kit/auth`.

Why each kit package works the way it does (and its security notes) is in kit's `docs/packages.md`.

## Access (kit is private)

One read-only deploy key reaches kit everywhere:

| Where | How |
| --- | --- |
| GitHub Actions | `KIT_DEPLOY_KEY` secret + `nayanjaiswal1/kit/.github/actions/access@<sha>` after checkout; image builds pass the action's `key-file` output as `secret-files: kit_deploy_key=...` (the inline `secrets:` input mangles a multi-line key) |
| Dependabot | `KIT_DEPLOY_KEY` Dependabot secret |
| Docker builds | BuildKit secret `kit_deploy_key` (`--secret id=kit_deploy_key,src=<key>`; `secrets:` in the compose files). Never baked into a layer |
| Jenkins (ideapad) | credential `kit-deploy-key` (SSH key) → `KIT_DEPLOY_KEY_FILE`; scripts source `scripts/kit-env.sh` |
| Dev box (`make dev-k3s`) | key at `~/.ssh/kit_deploy_key` (mode 600), picked up by `scripts/kit-env.sh` |
| Your laptop | your normal GitHub login: `git config --global url."https://github.com/".insteadOf "ssh://git@github.com/"` and `go env -w GOPRIVATE=github.com/nayanjaiswal1/*` |
