# Ponytail debt ledger

Harvested 2026-10-25 from every `ponytail:` comment (`grep -rnE '(#|//|--) ?ponytail:'`): 61 markers.
Worked 2026-10-25/26. Each row: what it was, then what was done.

- **done**: the upgrade is built, the marker is gone, a test covers it where the logic can break.
- **intent**: not a shortcut but a permanent design choice; `ponytail:` prefix dropped, comment kept.
- **open**: still a marker, waiting on the decision named.

**Result: 60 done or intent, 1 open.**

## backend
- [x] `calendar/invite.go:127` cross-org invitee couldn't open the event. **done**: an attendee outside the event's org sees it in `GetEvent`/`ListRange` (`externalAttendeeSQL`). Also fixed a live bug: pending-invite listing scanned member attendee rows (`email` NULL) and broke `GetEvent`.
- [x] `courses/repo.go:958` extra `SELECT org_id`. **done**: folded into the INSERT.
- [x] `courses/repo.go:1259` fake zero-UUID check attempt. **done**: this was hiding a real bug (every knowledge-check attempt was dropped). The module's `knowledge_check` assessment and questions are now created on first use, each submit is its own evaluated attempt (append-only history), and specs are re-versioned when they change.
- [x] `courses/repo_analytics.go:178` unpaginated `LessonStats`. **done**: `lessons_limit`/`lessons_offset`, drop-off computed before paging; the frontend shows "load more".
- [x] `courses/repo_analytics.go:333` UTC days. **done**: days are cut in the viewer's saved timezone (`internal/usertz`).
- [x] `courses/service_test.go:8` **intent**.
- [x] `diary/service.go:203` exact-text dedup. **done**: pg_trgm-equivalent similarity of at least 0.6 (`internal/textsim`).
- [x] `diary/service.go:328` substring habit match. **done**: substring, else similarity of at least 0.6.
- [x] `features/middleware.go:31` resolved on every request. **done**: Redis cache keyed by `feature_config_versions`, which DB triggers on every input table bump (migration 003), so the cache can't go stale.
- [x] `gitlab/service_ai_review.go:22` character cap. **done**: token budget counted by the provider (`LLMProvider.CountTokens`: Anthropic `count_tokens`, Gemini `countTokens`), shrunk to fit.
- [x] `interviewprep/models.go:80`, `repo.go:68` "rename". **done**: the practice domain defines the attempt as the session, so the name is correct. The real gap was a missing FK, now added (migration 004), and the misleading comments are fixed.
- [x] `jobs/registry.go:46` cap could overshoot. **done**: exact, enforced under a per-handler advisory lock at claim time.
- [ ] `journal/repo.go:144` title-only trigram. **open**: embeddings need a provider. There's no embedding infrastructure; Gemini `text-embedding` works only when `LLM_PROVIDER=gemini`, and Anthropic has no embeddings endpoint (Voyage would be a new key). Decide the provider and this gets built: pgvector column, embed job on write, backfill.
- [x] `labs/models.go:87` one CPU threshold. **done**: 90% of the image profile's own cores (`ImageProfile.AbuseCPUPercent`).
- [x] `leetcode/service.go:24` 300-account sequential batch. **done**: fans out one `leetcode.sync_user` job per stale account, capped at one running and paced.
- [x] `library/service.go:218` allowlist not checked at placement. **done**: `labs.Service.CheckImageAllowed`, shared with `StartSession`.
- [x] `mcpconnect/tools.go` 796, 850, 894, 955, 1072, 1120: **intent** (the AI or the code already ran).
- [x] `mcpconnect/tools.go` 1238, 1264, 1440, 1472, 1594, 1633, 1669, 1697, 1736, 2114, 2145: **done**: every one is revertible now (path snapshot/restore with ids, re-add under the original `topic_tag`, subscribe-if-new, progress/notes/star restore, habit completion restore).
- [x] `mcpconnect/tools.go:2308` O(n³) scan. **done**: index lookup. Also fixed a real bug: links are slug paths, so the old id-substring match never resolved any.
- [x] `mcpconnect/action_log_test.go:8` **intent**.
- [x] `presence/rollup.go:173` ±12-point median. **done**: guests send an exact `percent` (migration 005); older rows fall back to their bucket midpoint.
- [x] `srs/service_test.go:5` stale comment. **fixed**.
- [x] `whatnow/service_test.go:5` **intent**.
- [x] `wiki/okf.go:270` tables/images/checklists lost. **done**: GFM tables, task lists, block images and strike, both directions.
- [x] `wiki/service.go:672` substring link match. **done**: shared slug-path resolver (`wiki.LinkedPageID`).
- [x] `workspace/github.go:57` 60 req/hr. **done**: Basic auth with the platform GitHub OAuth app (5,000/hr), no new secret.
- [x] `workspace/service_dashboard.go:211` heuristic over-target %. **done**: schedule variance against the release's planned duration.
- [x] `workspace/service_dashboard.go:293` zeroed metrics. **done**: cycle time, stage time, requirement clarity, doc turnaround and review rounds, bug density, MR review rounds (`repo_metrics.go`); doc events now record `to_value` (migration 006 backfills).

## docs
- [x] `activity.md:56` UTC days. **done**: saved timezone when `?tz=` is absent.

## frontend
- [x] `batches/[id]/batch-name-context.tsx`, `interview-exp/layout.tsx`, `paths/layout.tsx`, `batch-avatar.tsx`, `mermaid-diagram.tsx`, `sandbox-terminal-panel.tsx`, `slot-picker.tsx`, `lib/webauthn.ts` ×2: **intent**.
- [x] `workspaces/[id]/bugs/page.tsx` client-side filter. **done**: `?severity=none` on the items API.
- [x] `diary/diary-calendar.tsx` current month only. **done**: `?month=` prev/next navigation.
- [x] `habits/habit-print-export.tsx` `MAX_SCALE`. **done**: removed; vector content always fits the page.
- [x] `labs/lab-fixed-console.tsx` last panel on an edge wins. **done**: panels on one edge stack (`lib/labs/dock-stack`).
- [x] `paths/dismissible-notice.tsx` per-browser only. **done**: stored on the account (migration 007); localStorage for guests only.
- [x] `sessions/session-feedback-list.tsx` hardcoded labels. **done**: `resolveTerminology`.
- [x] `vendor/notion-table/notion-table.js:445` scroll only on pointer moves. **done** in the source repo (`Desktop/Project/table`) with a rAF loop, then copied in. The vendored copy had a checkbox-colour change that was missing from the source; it was ported back first.

## Not in the 61: markers the strict regex missed (mid-sentence `ponytail:`)
Done along the way:
- `workspace/repo_dashboard.go:553` per-track cycle time and cross-track blockers (**done**).
- `courses/[slug]/learn/[moduleId]/page.tsx:418` no second dock (**done** with dock stacking).
- Doc copies in `docs/diary.md` and `docs/debug-labs.md` (updated).

Still open:
- `backend/cmd/labproxy/preview_host.go:19` subdomain-per-port routing
- `backend/internal/workspace/repo_dashboard.go:199` Burndown open count; `:474` ReviewResponseHrs
- `backend/internal/wiki/okf.go:758` log.md one entry per page, not full history
- `backend/internal/gitlab/service_workspace_provision.go:37` no advisory lock
- `backend/internal/gitlab/service_webhook.go:212`, `:371`, `repo_activity.go:74` GitLab API limits
- `lab-images/lab-docker-static/Dockerfile:6`, `lab-images/lab-debug/grader/lib/probes/t_test.py:15`
- `scripts/backup-prod.sh:9` not WAL-incremental
- `docs/interview-experiences.md:86` query-time vote score; `docs/learning-journal.md:69` (journal, see above)
- `frontend/app/(app)/dashboard/_components/learner/learner-data.ts:32` (new, from the dashboard work)
- `frontend/components/paths/path-detail.tsx:105` meta-refresh poll; `frontend/components/courses/lesson-sql-check-question.tsx:25` no SQL executor

## Migration
One file, `002_leetcode_and_platform_upgrades.sql` (with its down): leetcode accounts, feature_config_versions + triggers, interview round FK, presence percent, doc event status backfill, path dismissed notices. It runs at server start, and dev shares the prod DB, so the first local `go run` applies it to prod.
