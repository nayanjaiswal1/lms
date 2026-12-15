# MindForge

Multi-tenant learning platform (LeetCode + KodeKloud + Udemy + Notion, SaaS). Stack: Go (`backend/go.mod`) + Chi v5 + pgx/v5 · Next.js (`frontend/package.json`) + React 19 + Tailwind v4 + shadcn/ui · PostgreSQL · Docker Compose.

Post-edit hook (`.claude/settings.json`): `.go` → `go vet ./...`; `.ts/.tsx` → `bun x tsc --noEmit` + `bun x eslint <file>`. Fix errors before next file.

Docs index: [docs/README.md](docs/README.md) (read on demand). Course content = bundle folders in `content/bundles/<slug>/`, built/verified/published with `mf` ([docs/content-pipeline.md](docs/content-pipeline.md)); skill `create-course`. Model-tier guidance: [docs/model-routing.md](docs/model-routing.md).

Frontend rules: [frontend/CLAUDE.md](frontend/CLAUDE.md) (tokens, `lib/server/api.ts` helpers).

## Coding rules (non-negotiable)

1. DRY: shared logic (responses, role checks, AI calls) in one place
2. Wrap errors: `fmt.Errorf("context: %w", err)`
3. Validate inputs at boundary, before DB/AI calls
4. AI called once: check DB first, return cached
5. Every protected route: `authz.RequirePermission(...)` / `RequireAnyPermission(...)`
6. Multi-table writes in a transaction
7. No streaming unless explicitly needed
8. Track phases with `TaskCreate/TaskUpdate`
9. Permission codes only: nav items, route guards, handlers check codes (`requiredPermission`, `authz.RequirePermission`), never `org_members.role` strings. Nav item without `requiredPermission` needs a `publicReason` saying why (`lib/nav.test.ts` enforces it)
10. Tests only for logic that can break (rules, date/schedule math, state machines, DB invariants, authz). Grep for existing coverage first; one test per behaviour; no trivial, duplicate or markup-snapshot tests
11. User-driven writes (toggles, checkboxes, settings) are debounced and batched into one request with optimistic UI, never one request per click; the batch is one transaction (rule 6)
12. A user's preferences (view, grouping, anything to remember) live on their account (backend), not only in `localStorage`; precedence URL → saved → default
13. Generic code (HTTP helpers, middleware, crypto, pagination, auth/session, UI primitives) lives in the shared kit, not here: fix or add it there, release, bump ([docs/shared-kit.md](docs/shared-kit.md))

## Production-ready from day one

All code is production code. No phases, no "fix later". Banned:
- Stub/placeholder logic (`return nil // TODO`)
- Commented-out workarounds
- Dev-only bypass (`if isDev { skip auth }`)
- Hardcoded fallback secrets (`"change_me"`)
- Unwired feature-flag branches
- `sync.Map` for shared state (use Redis; breaks at 2 replicas)
- Comments in Go or TypeScript (`// TODO`, `// FIXME`, `// HACK` included). The why behind code goes in `docs/` (feature doc, or `docs/code-notes/` keyed by file and line). Only tool directives stay: `//go:`, `//nolint`, `eslint-`/`oxlint-disable`, `@ts-`
- `panic("not implemented")`

A deliberate shipped simplification is recorded in `docs/code-notes/` with a `ponytail:` marker naming its ceiling; a route intentionally absent until it ships is noted in the feature doc. Change code, update its note in the same PR.

Rule: if proper implementation takes longer, do it anyway. On request to bypass/workaround: refuse, implement correctly; if unclear, ask. External dependency (Redis, SMTP) → wire now.

## Prompt checklist

Search for an existing helper first · delete what you replace · paginate lists · return `[]` not `null` · tenant-scope every query.

## Homelab context (SadhakLab)
- Check first: `git status`, `gh run list -L 3` (CI runs on the Oracle self-hosted runner via repo variable `CI_RUNS_ON`).
- Run/test: `make dev-k3s`; `make test-backend`; `cd frontend && bun x vitest run`. Deploy: Jenkins job (see `Jenkinsfile`) on the ideapad, never by hand.
- Gotchas: SadhakLab already has diary (FixEnglish), mistakes, SRS review cards, path `revision_intervals`; extend those before adding a new feature.
- Homelab apps: SadhakLab (learning), Vitta (finance), Smriti (notes/second brain, vault repo `ai-memory`), Setu (clipboard sync, repo `clipsync`), Karya (to-dos, a checklist in the Smriti vault). Each MCP connector holds only its own data; never mix them.
- Hosts: k3s on the ideapad (apps live here). Oracle free server `ssh oracle` (1 GB RAM): CI runner + scheduled jobs only, no apps. Scripts in `ideapad-config/oracle/`.
- Never delete data, rename domains/DNS, drop databases or change secrets without asking first.
