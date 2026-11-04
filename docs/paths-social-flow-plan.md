# Paths: social flow (plan, deferred)

Status: not started. Nothing here is built; only the authoring prerequisites are (day offsets, cues, per-item progress tags, start date, fork-list with `forked_from`). Companion: [paths-authoring-plan.md](paths-authoring-plan.md).

## Goal
Let people follow a path together and see each other's progress, with optional anonymity, without the social layer making low performers quit.

## Research basis
| Finding | Design consequence |
|---|---|
| If-then plans raise goal attainment (d ≈ 0.65, 94 tests; [Gollwitzer & Sheeran](https://kops.uni-konstanz.de/handle/123456789/69905)) | Shared items carry a when/cue (see authoring plan) |
| A missed day does not break a habit; frequent skipping does (median 66 days to automaticity, range 18-254; [Lally](https://bps.org.uk/research-digest/how-form-habit)) | No hard streaks; show "X of last 14 days" |
| Leaderboards help on average but add pressure for low-ranked learners ([HKU](https://hub.hku.hk/handle/10722/368255)); one study saw a 23% drop ([Bursztyn & Jensen](https://businessinnovation.berkeley.edu/wp-content/uploads/businessinnovation-archive/documents/Bursztyn-Jensen-Peer-Pressure-Education-Jan2015.pdf)) | No ordinal ranking; small groups; aggregates only |
| Dashboards without feedback show little benefit ([MOOC preprint](https://bohrium.dp.tech/paper/arxiv/621889a55aee126c0f03c2f1), low confidence) | Every view of others pairs with an actionable prompt |
| Self-Determination Theory (autonomy, competence, relatedness), goal-gradient effect (background knowledge, not re-verified) | User controls visibility and pace; visible progress bar; pods/buddies |
| Köhler effect (unverified) | Hypothesis to test, not a design basis |

## Join modes (per membership)
- **Solo**: private, default.
- **Buddy**: 2 people, invite only.
- **Pod**: 3-8 people, invite link, private.
- **Open cohort**: strangers join a public path with a shared start date (shared Day 1).

## Identity (per membership, not per account)
- **Private**: nobody sees you.
- **Anonymous**: generated alias + avatar, unique per path, not linkable to profile or other paths.
- **Named**: profile display name.
Changeable later. Leaving deletes presence in that path.

## What others see
- Pod: day-by-day done/not-done grid.
- Open cohort: aggregate bands ("63% finished Day 4"), shown only when n ≥ 5 (k-anonymity).
- No ordinal ranking. Opt-in "vs my last week" only.

## Interactions (closed vocabulary)
- Fixed reactions (cheer, "same here") and templated nudges ("Day 4 is waiting").
- No free-text messaging between anonymous users.
- Weekly check-in: one tap (on track / struggling / paused). "Struggling" triggers a private gentle prompt, not a group broadcast.
- Report, block, rate limits.

## Safety
Moderation on public path titles/descriptions, abuse report queue, alias-reset limit, no API exposes user ID for cohort data.

## Data model (additive)
- `path_cohorts`: `path_id`, `mode` (buddy|pod|open), `starts_on`, `max_size`, `invite_token`
- `cohort_members`: `cohort_id`, `user_id`, `visibility`, `alias`, `alias_avatar`, `joined_at`, `left_at`
- `cohort_events`: fixed-vocabulary reactions and nudges

## Constraints from the existing code
- Cohorts need a shared start date, which maps onto `user_paths.started_on`; fixed-date mode is deferred, so a cohort start date would be the first user of it.
- Moderation of public titles/descriptions does not exist yet and gates open cohorts.
- Groups are org-scoped; open cohorts cross orgs, so they need their own membership checks (not `claims.OrgID` alone; see `docs/audit-root-cause-analysis.md`).
- Reuse global leaderboard anonymisation pattern (`rewards/handler.go`).
- New permission codes under `content.paths` (e.g. `paths.share`, `paths.cohort.join`); never role strings (rule 9).
- Cohort writes (join/leave/react) in a transaction; user-driven toggles debounced/batched (rules 6, 11).
- Preferences (visibility default) stored on the account (rule 12).

## Delivery slices (each production-ready)
1. Buddy + pod with private identity and progress grid.
2. Open cohorts: aliases, k-anonymity, moderation.
3. Reminders and weekly check-in.
(Authoring is built; see companion plan. Reminders are in progress separately and slice 3 builds on them. Versions/adoption were dropped, so cohorts follow a list as it is, with no revision pinning.)

## Measurement
Pre-register: day-7/day-30 completion, return after ≥3-day lapse, drop-off by visibility mode. Hold a small control with no shared grid. Sample will be small: directional evidence only.

## Open decisions (defaults in brackets)
1. Pods max 8; open cohorts need shared start date. [yes]
2. No ranking anywhere. [yes]
3. No free-text messaging for anonymous users. [yes]
4. Open cohorts cross orgs with own membership rules. [yes]
5. Streaks never reset to zero. [yes]
