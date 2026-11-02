# Auth hardening: status (2026-11-02)

Branch `fix/auth-hardening-batch`. See [auth.md](auth.md) for the design.

## Done

| Item | Change |
|---|---|
| Recovery-code hashing | Codes are `HMAC-SHA256(COOKIE_SECRET, userID\|code)` instead of bare SHA-256 over a 50-bit space (`auth/totp.go`, `auth/mfa.go`). Legacy hashes are still accepted until the user regenerates. Test: `TestRecoveryCodes` checks the hash depends on user and key. |
| Actions pinned by digest | All `uses:` in `.github/workflows` are pinned to commit SHAs with the tag in a comment. |
| Fork-PR runners | `ci.yml` and `pr-title.yml` jobs skip fork PRs, so untrusted code never reaches the self-hosted runners. |
| MCP destructive-tool confirmation | `delete_*` and `clear_*` MCP tools are marked `Destructive`: they refuse until called again with `confirm: true`, and the schema advertises the flag (`mcpconnect/tools.go`). Test: `TestDeletingToolsAreDestructive`. |
| Storage quotas | Capture uploads are capped per user (`CAPTURE_STORAGE_QUOTA_BYTES`, default 500 MiB, 413 when exceeded). New `captures.size_bytes` (migration 014); dismissing frees space. Covers captures only: course files, avatars and resumes are not yet counted. Test: `TestCaptures_StoredBytesCountsLiveBlobsPerUser` (needs Docker, not run here). |
| `err.Error()` cleanup | MCP tool calls, public tools, action-log revert and tools/list no longer echo DB, network or timeout errors to clients (`mcpconnect.clientErrorText`); they return "Internal error" and log server-side. Remaining `err.Error()` uses are deliberate user-facing validation messages. |
| AI consent enforcement | Already enforced for captures, diary and resume. Added to journal structuring, practice answer review and the revision digest (digest falls back to the non-AI body, status `skipped_unavailable`). |

## Still open

| Item | Notes |
|---|---|
| SSO and password-policy settings | No SSO login exists to enforce; needs the SSO flow built first. |
| Storage quotas for other uploads | Course files, avatars, resumes and group images are still uncapped per user/org. |
| Public bucket for course files, MinIO root credentials | Deployment change; needs a presigned-URL or proxy path for course files. |
| Postgres TLS and row-level security | Deployment plus migration; RLS needs a per-request tenant setting. |
| Per-service secrets in compose | Split the shared env into one secret per service. |
| Full NetworkPolicy default-deny | Needs a per-service allow list; verify on a cluster. |
| Privileged piston container | Replace with a rootless or gVisor runtime; verify labs still run. |
| Lab egress defaults | Default-deny egress for lab containers with an allow list. |
| Pinning images by digest | Dockerfile and compose base images (golang, alpine, node, postgres, redis, minio, caddy, prometheus, grafana, adminer, bun) still use tags. Needs registry access to resolve digests; no Docker daemon here. |

## Open question

Commit `5f3f354a` (back-navigation fix, belongs to PR #176) sits under `d7b04e38` on this branch. Options: rebase it out and push with lease, or push a revert commit (safer). Resolved: reverted by `567531b3` (pulled).
