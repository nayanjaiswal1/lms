# Code similarity (anti-cheat)

Flags accepted coding answers that closely match another learner's accepted answer to the same question (issue #311). A flag is advice for a reviewer. It never fails a submission or changes a score, and learners never see it.

## When it runs

Only when an answer passes every test:

- practice submit with verdict `accepted` (`coding_problem_submissions`);
- contest submit with verdict `accepted` (`contest_submissions`); practice and contest answers to the same problem are compared with each other;
- assessment coding answer graded all-pass at attempt submit (`coding_submissions`).

The fingerprint and any flag are written in the same transaction as the submission row.

## Algorithm (`internal/codesim`)

1. Tokenise: identifiers, numbers, whole string literals and single punctuation characters. Comments are dropped by language: `#` comments for Python, Ruby, shell, Perl and R; `//` and `/* */` for everything else. So C `#include` and `#define` stay, and a `#` or `//` inside a string (such as a URL) is kept. Case and identifiers are kept as written.
2. Hash every run of 5 tokens (FNV-1a, 64-bit) and keep the sorted unique set as `code_fingerprints.shingles`.
3. Compare against the latest 500 fingerprints for the same org and question from other users (own attempts excluded; other orgs never compared). The score is the Jaccard similarity of the two shingle sets.
4. If the best score is at least `ANTICHEAT_SIMILARITY_THRESHOLD` (default 0.9), insert a `similarity_flags` row with up to 10 matched fingerprints, best first.

Answers under 25 tokens are not fingerprinted: trivial solutions look alike for honest reasons.

## Review

Permission `integrity.review` (tenant_admin, instructor; migration 101). UI at `/teach/code-similarity` (Open, Confirmed and Dismissed tabs) shows each flag with the flagged answer side by side with every match. A reviewer can confirm it as copied, dismiss it, or reopen it. Each change writes an `audit_logs` row (`similarity_flag.review`).

API: `GET /api/similarity-flags?status=open|confirmed|dismissed` (keyset-paginated), `GET /api/similarity-flags/{id}`, `PUT /api/similarity-flags/{id}` `{status}`.

## Data lifecycle

Fingerprints reference their submission row with `ON DELETE CASCADE`, so deleting a submission, user, course or organisation removes the fingerprints and their flags. Matched ids that no longer exist are skipped in the detail view.

## Limits

- Renaming variables lowers the score; there is no identifier normalisation, because normalising would flag honest standard solutions to small problems.
- Only the latest 500 candidates per question are compared.
- The suspicious-pattern warnings from the old platform (eval/exec, long names, compact code) were not carried over: they flagged style, not copying.
