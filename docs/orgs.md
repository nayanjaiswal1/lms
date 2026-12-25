# Organizations

Everything about organization management, membership, roles, and the org-invite flow.

---

## Overview

An org is a tenant — a college, bootcamp, or company. Each org has its own members, courses, wiki spaces, and auth configuration. A user can belong to multiple orgs with different roles in each.

Org roles: `admin` · `instructor` · `mentor` · `student`

---

## API Endpoints

```
POST   /api/orgs                    (super_admin) create org
GET    /api/orgs/:slug              org detail

PATCH  /api/orgs/:id                       (admin.manage_org) update org
POST   /api/orgs/:id/activate              (admin.manage_security, owner only) activate org
PATCH  /api/orgs/:id/onboarding            (admin.manage_org)
GET|PATCH /api/orgs/:id/auth-config        (admin.manage_security, owner only)
GET|PATCH /api/orgs/:id/ai-connector-config (admin.manage_security, owner only)
*      /api/orgs/:id/domains/...           (admin.manage_security, owner only)
*      /api/orgs/:id/invites/...           (admin.manage_members) → see auth.md for invite flow
GET    /api/orgs/:id/members               (admin.manage_members → full rows; admin.view_members alone → id, user_id, name, avatar_url, role only)
GET    /api/orgs/:id/change-requests       (admin.manage_security) ?status=&limit=&cursor= — this org's requests, newest first
DELETE /api/orgs/:id/change-requests/:rid  (admin.manage_security) cancel a pending request of this org
DELETE /api/orgs/:id/members/:memberID     (admin.manage_members) remove member
PATCH  /api/orgs/:id/members/:memberID     (admin.manage_members) body: {role?, status?, title?} — change role, status or display title
                                           → bumps session_version for the affected user on demotion/removal
GET    /api/org/reports/skills?months=&group_id=&user_id=&cursor=, /skills/export.csv  (admin.view_reports; share of correct answers per question tag and UTC month for active learners, 3-12 months, one learner or one group with sub-groups; CSV shares the 20/h/user export limit). GET /api/me/skill-progress (practice.use) = the caller's own, without assessments whose results are hidden.
GET    /api/org/reports/performance?days=  (admin.view_reports; top 10 courses by new learners, 10 questions with the lowest share of learners who got them right, from 5 learners)
GET    /api/me/earnings/courses?days=  (signed in; revenue by course for sales that credited the caller, with only the caller's share and payouts)
GET    /api/org/reports/engagement, /revenue/export.csv  (admin.view_reports; activity, retention, and revenue per course: gross, refunds including partial ones, net, and the instructor share split into paid out, in progress and not paid yet)
GET    /api/org/reports/{options,learners,learners/export.csv,courses/:courseID/funnel}  (admin.view_reports; learner progress table with keyset pagination, streamed CSV rate-limited 20/h/user, course funnel; active members with role learner only; date range = activity in range, assessment time is the only time measure)
GET/POST /api/org/assignments, GET/PUT/DELETE /api/org/assignments/:id, GET /api/org/assignments/{options,:id/recipients,:id/export.csv}  (admin.manage_assignments; assign a course or path to groups (whole subtree) or people with optional due date + reminder lead time, enrols/subscribes in the same tx; per-assignment completed/in-progress/overdue, streamed CSV 20/h/user). Group joiners inherit via groups.EnrollInGroupCourses. GET /api/me/assignments = the caller's open assignments. Hourly job `assignments.reminder` sends one due-soon and one overdue notification per learner (dedupe key; overdue only within 14 days of the deadline).
GET    /api/admin/rbac/audit               (admin.view_audit_log; org-scoped by the caller's token org — the former /api/orgs/:id/audit-logs was removed, see docs/rbac.md Audit Log)
```

Every permission above is checked in the `:id` org (`authz.RequireOrgCtxPermission`, after `RequireOrgMember`), not the org the caller's token is switched to. Invite/role-change/remove additionally apply the `OrgRoleRank` label ceiling (an actor cannot grant or manage a label at or above their own; owners are exempt).

Every membership insert or role change also assigns the RBAC system role mapped from the label (`owner`/`admin` → `tenant_admin`, `instructor`, `mentor`, `learner` → `member`) in the same transaction via `sysrole.Sync`; removal revokes all of the member's roles in the org. Permissions come only from `user_roles` — see `rbac.md` §`user_roles`.

Auth config endpoints are in `auth.md`.

---

## Member title

A member can carry a free-text display title ("Head of Data", "Founder"), set from Users → row menu → Set title
or with `PATCH .../members/:memberID {title}`. It is a label only: it never feeds permission resolution, a title
change does not bump `session_version` or flush the permission cache, and the same rank rules as a role change
decide who may edit it (an admin cannot retitle an owner). An empty string clears it. The title shows under the
name on the Users list and the user detail page.

## Change requests (owner security changes need platform approval)

The six owner-only changes (`PATCH auth-config`, `PATCH ai-connector-config`, `POST domains`, `POST domains/:id/auto-join`, `DELETE domains/:id`, `POST activate`) go through one gate (`orgs/changerequest.go`):

- Caller is platform staff (`platform_admin` or `super_admin`): applied immediately, same status and body as always.
- Anyone else holding `admin.manage_security`: input is validated, a `pending` row is written to `org_change_requests`, and the response is `202 {"data":{"pending":true,"change_request":{...}}}`. An identical pending request (same org, kind, `payload.target`) is `409`. Domain verify stays immediate.

Both paths run the same `apply…` function. Staff are e-mailed on a new request (`email.send` jobs); the requester is e-mailed on the decision.

Request kinds: `auth_config`, `ai_connector_config`, `domain_add`, `domain_auto_join`, `domain_remove`, `org_activate`. `payload.target` is the domain id for auto-join/remove and the lower-cased domain for add.

```
GET  /api/admin/change-requests              (platform staff) ?status=pending|all|approved|rejected|cancelled &org_id= &limit= &cursor=
POST /api/admin/change-requests/:id/approve  (platform staff) body {note?} — one transaction: lock row, require pending, apply, mark approved, audit
POST /api/admin/change-requests/:id/reject   (platform staff) body {note} — required, trimmed, <= 500 chars
```

Approval returns 409 if the request is no longer pending, 403 if the approver created it, and the apply error (404, 422, 409) when a precondition no longer holds; the request then stays pending. Decisions and cancellations are written to `audit_logs`.

Platform admin management (owner only): `GET /api/admin/platform/staff`, `PUT /api/admin/platform/staff/:userID` body `{role: "platform_admin"|"user"}`. Cannot change yourself or the platform owner; the target must be active, and verified to be promoted. Every change bumps `session_version` and writes `platform_audit_logs`.

---

## Database Schema

```sql
organizations (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name       TEXT NOT NULL,
  slug       TEXT NOT NULL UNIQUE,
  logo_url   TEXT,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
)

org_members (
  id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id    UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  user_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role      TEXT NOT NULL DEFAULT 'student',  -- 'admin' | 'instructor' | 'mentor' | 'student'
  title     TEXT,                             -- display label, 1-100 chars, NULL = none (migration 096)
  joined_at TIMESTAMPTZ DEFAULT now(),
  UNIQUE (org_id, user_id)
)

org_settings (
  org_id    UUID PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
  auth      JSONB DEFAULT '{}',          -- AuthSettings namespace
  ai_connector JSONB DEFAULT '{}',       -- AIConnectorSettings namespace
  jobs      JSONB DEFAULT '{}',          -- JobsSettings namespace
  gitlab    JSONB DEFAULT '{}',          -- GitlabSettings namespace
  labs      JSONB DEFAULT '{}',          -- LabsSettings namespace
  session_booking JSONB DEFAULT '{}',    -- SessionBookingSettings namespace
  updated_at TIMESTAMPTZ DEFAULT now()
)
```

## Org Settings Namespaces

All org configuration is stored as JSONB in the `org_settings` table, organized by namespace. Each namespace has a Go struct with sensible zero-value defaults when the column is empty.

| Namespace | Fields | Purpose |
|---|---|---|
| `auth` | (unused) | Sign-in settings live in `org_auth_config`; see [sso.md](sso.md) |
| `ai_connector` | enabled | AI Connector feature toggle and settings |
| `jobs` | max_concurrent_jobs, queued_job_ttl_minutes, active_job_timeout_hrs | Lab and project job limits |
| `gitlab` | allow_project_override | GitLab integration settings |
| `labs` | max_concurrent_sessions, max_session_duration, allowed_images, egress_proxy_enabled, debug_ui (`old` default / `new`) | Lab sandboxing and execution limits; `debug_ui` picks the debug lab workspace (Org settings > Labs, `admin.manage_org`, `GET/PATCH /api/admin/labs/settings`; see `docs/debug-labs.md` "Mission UI") |
| `session_booking` | enabled, credits_per_session, cancellation_window, feedback_required, min/max_session_duration_mins | Mentor session booking configuration |

Accessor pattern: `orgs.Repo.GetSessionBookingSettings(ctx, orgID)`, etc. — never raw SQL. Zero-value structs are returned when the namespace column is empty, enabling front-end defaults to apply without special-casing.
