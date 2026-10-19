# Model routing

Use lowest tier that works (`/model <alias>`). Guidance only, not enforced.
- `haiku`: read/grep, env vars, Compose edits, additive migration, route handler cloning existing shape, sqlc for existing patterns, typo/constant/config fixes
- `sonnet`: new endpoint (1–3 files), frontend page/component, bug fix with logic, integration tests, single-package refactor, LLM provider/prompt work
- `opus`: new-domain schema, auth/JWT/session/RBAC, 5+ file cross-domain refactor, SM-2 design, payments/entitlements, security audit/threat model, architecture decisions
