# Coding contests

Timed, ranked coding contests built from an organisation's course coding problems (issue #345). The winner gets the Contest Winner badge (issue #344).

## Who does what

- `contests.manage` (tenant_admin, instructor; migration 100): create, edit, publish and delete contests. Organisers see a contest's problems at any time and the unfrozen board. The creator cannot take part in their own contest.
- `practice.use`: list published contests, register, solve and see the board.

## Lifecycle

| Phase | When | Allowed |
|---|---|---|
| draft | not published | organiser edits; invisible to learners |
| upcoming | published, before `starts_at` | register; organiser edits or deletes; problem titles hidden |
| running | `starts_at` to `ends_at` | registered learners run and submit; late registration only if `late_join` |
| ended | after `ends_at` | everyone can read the problems and the final board; submissions refused |

The submit time is captured before judging, so a slow judge can't push a submission past the end. Contest submissions live in `contest_submissions`. They never touch course progress, practice streaks or practice XP.

## Scoring

- **ICPC** (default): most problems solved wins. Ties go to the lowest penalty: for each solved problem, the minute of its first accepted submission plus 20 minutes for each wrong attempt before it. Compile errors and attempts after the solve add nothing.
- **Points**: the sum of the points of the solved problems. Ties go to whoever reached the score first, i.e. the earlier last accepted submission.

Rows that tie on both keys share a rank. The board shows the top 100 plus the viewer's own row. With `freeze_minutes > 0`, learners see the board only as of `ends_at - freeze` until the end; organisers always see it live.

## Finalisation

The `contests.finalize` job runs every minute. For each ended, unfinalised contest it:

1. grants the Contest Winner badge and 500 XP (deduped by `contest:<id>`) to every rank-1 user with at least one solve;
2. in one transaction, writes `contest_results` and sets `finalized_at`.

Rewards come first and are idempotent, so a crash between the two steps only repeats harmless work.

## API

`/api/contests` (list, keyset-paginated), `/api/contests/{id}`, `/board`, `/problems`, `/register`, `/problems/{problemID}/run|submit|submissions`. Organiser-only: `GET /api/contests/problem-options?q=`, `POST /api/contests`, `PUT /api/contests/{id}`, `POST /{id}/publish`, `DELETE /{id}`.

UI: `/contests`, `/contests/new`, `/contests/{id}`, `/contests/{id}/edit`, `/contests/{id}/solve` (the practice workspace in contest mode).

## Not built

Anti-cheat and plagiarism checks (#311) and live board updates; the board refreshes on page load.
