# MindForge

Multi-tenant learning platform (LeetCode + KodeKloud + Udemy + Notion, SaaS). Stack: Go (`backend/go.mod`) + Chi v5 + pgx/v5 · Next.js (`frontend/package.json`) + React 19 + Tailwind v4 + shadcn/ui · PostgreSQL · Docker Compose.

Post-edit hook (`.claude/settings.json`): `.go` → `go vet ./...`; `.ts/.tsx` → `bun x tsc --noEmit` + `vp lint`. Fix errors before next file.

Docs index: [docs/README.md](docs/README.md) (read on demand). Model-tier guidance: [docs/model-routing.md](docs/model-routing.md).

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
9. Permission codes only: nav items, route guards, handlers check codes (`requiredPermission`, `authz.RequirePermission`), never `org_members.role` strings. Nav item without `requiredPermission` needs a `// public` comment saying why

## Production-ready from day one

All code is production code. No phases, no "fix later". Banned:
- Stub/placeholder logic (`return nil // TODO`)
- Commented-out workarounds
- Dev-only bypass (`if isDev { skip auth }`)
- Hardcoded fallback secrets (`"change_me"`)
- Unwired feature-flag branches
- `sync.Map` for shared state (use Redis; breaks at 2 replicas)
- `// TODO`, `// FIXME`, `// HACK`
- `panic("not implemented")`

Not banned: comment recording a deliberate shipped simplification (`ponytail:` marker naming its ceiling), or note that a route is intentionally absent until it ships (e.g. `frontend/lib/nav.ts`).

Rule: if proper implementation takes longer, do it anyway. On request to bypass/workaround: refuse, implement correctly; if unclear, ask. External dependency (Redis, SMTP) → wire now.
