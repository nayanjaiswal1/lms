# backend/internal/api

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## me.go

### `var meIncludes`

meIncludes maps each ?include= name on GET /api/me to the endpoint whose
"data" payload it embeds.

### `func meHandler`

meHandler serves GET /api/me[?include=permissions,features,active_lab_sessions,org]
— the caller (always, under "me") plus any related resources asked for, so
the frontend app shell reads everything it needs per render in one call.
It fans the existing endpoints out in parallel in-process through the
router instead of re-implementing them, so each part still runs its own
middleware (auth, org membership, feature gates) and handler.

Response: {"data": {"me": …, "<include>": …}} — each value is exactly that
endpoint's own "data" payload. "org" is the caller's active org (omitted
without one). A part whose endpoint didn't return 200 is omitted, and the
frontend falls back per part. An unknown include is a 422.

### `func dispatchGet`

dispatchGet runs a GET for path through mux with the caller's headers and
cookies, returning the response envelope's "data" on a 200.

Clear chi's route context — Mux.ServeHTTP reuses one found in ctx
instead of routing, which would dispatch to the bootstrap route itself.

## me_test.go

### `func TestMeIncludes`

TestMeIncludes: GET /api/me always embeds the caller, adds only the parts
asked for, and rejects an unknown include.

## platform_guards_db_test.go

### `func TestPlatformTierGuards`

TestPlatformTierGuards pins who may reach platform routes: staff routes
admit platform_admin and the platform owner, owner-only routes admit just the
owner, and a platform_admin who belongs to no org is denied every org-scoped
route (platform staff get no tenant content access). A guard denial is any
403; anything else means the guard let the request through.

Org-scoped routes behind a membership or permission check: no tier opens them.

Approving invites into the default org: owner only, unlike the staff-readable list.

## rbac_routes_db_test.go

### `func TestRouteGuards_MatchLegacyOrgRoles`

TestRouteGuards_MatchLegacyOrgRoles runs one representative endpoint per
former RequireOrgRole / CallerRole mapping for every system role and checks
that the permission-code guard admits exactly the org_members.role labels
the legacy check admitted. A guard denial is any 403; anything else (the
handler ran: 2xx, 400, 404, 422, or a 500 from nil test dependencies) means
the guard let the request through.

Each persona is an org_members label plus the system roles it holds.
viewer and support_agent are learners whose member role an admin
replaced through the RBAC admin.

Unreachable Redis: the permission cache misses and every check reads
the database.

org_members labels the legacy role check admitted

Legacy: owner, admin, instructor, mentor at the route.

Legacy route gate admitted owner and admin; the service then
refused owner (it compared against "admin" only), which content.moderate fixes.

Dashboard helpers — no legacy check; expected labels follow the
system role matrix for the route's code.

## ready.go

### `func readyHandler`

readyHandler answers 503 while ping (the database) fails.

## router.go

### `func NewRouter`

NewRouter builds and returns the chi Router with all middleware and routes wired.

─── Global middleware ────────────────────────────────────────────────────
First, so the Recoverer and access log lines carry the request id too.

No global chimiddleware.Timeout: it force-writes a 504 the instant its
deadline passes (see its own doc comment), which cut off
labs.Service.WaitForReadiness's SSE stream every 30s even while the lab
was still legitimately provisioning (nested-Docker labs need up to
ProvisionTimeoutSeconds=90s). Slow operations already bound themselves
with their own context timeout (LLMTimeout, EvalJobTimeout, this
package's per-request deadlines) — a blanket HTTP-layer timeout is
redundant for those and actively wrong for the one long-lived endpoint.

Read-only maintenance mode: refuses writes from non-staff while the switch is on.

Unauthenticated surface outside /api/auth: per-IP budgets, shared across
each bucket so varying a path token or short code cannot dodge the limit.
Most specific prefix first. Webhooks are excluded (the gateway is the
caller and authenticates by signature).

Shared by everyone behind one AI vendor's addresses; the tight limit is per connection (mcpconnect).

─── Health check ─────────────────────────────────────────────────────────

Bare path for k8s probes (backend.yaml), which hit the pod directly, bypassing the gateway.

Readiness also needs the database. Redis is left out on purpose: with one
replica, failing here on a Redis blip would take the whole site down.

Same handler under /api so it's reachable from outside the cluster too: the gateway only
forwards /api, /oauth, /.well-known and /mcp to the backend (httproute.yaml) — a bare /health
request falls through to the frontend's catch-all "/" route and never reaches this handler.

Which build is live. Under /api because the gateway only forwards /api, /oauth, /.well-known and /mcp to the
backend; public like /health and carries no secrets.

Public: the auth pages read it at request time (the site key is visible to browsers anyway).

─── Metrics ──────────────────────────────────────────────────────────────
Self-hosted, Caddy only proxies /api/*, so this is reachable only inside
the docker network. On hosts that serve the container directly (Render)
it is public, so it needs a bearer token (METRICS_TOKEN) and stays
closed in production without one.

─── Handlers ─────────────────────────────────────────────────────────────
Secrets vault — created once and shared by auth (MFA secrets), gitlab
(credentials) and orgs (OIDC client secrets). cmd/server/main.go builds its
own instance for background jobs the same way.

Built early (before certificatesRouter below) purely so the public
profile can list a learner's certificates — same *pool-backed Repo
shape certificatesRouter constructs internally for its own routes.

Courses service is built explicitly (rather than via courses.New) so its
*courses.Service can be shared with the assessment and labs handlers below —
they call it to complete a course module when a lab/assessment finishes,
which is the only path allowed to mark those module types "completed".

authz is built before mentoring so its *authz.Service can back the
mentoring.assign_tickets / mentoring.manage_reports permission guards.

coupons is a leaf package (no dependency on courses or mentoring) —
built before both so its *coupons.Service can be handed to each
directly, no interface indirection needed on this edge.

paymentProviders registers whichever gateways have credentials
configured (Stripe/Razorpay), falling back to the local stub outside
production — see payments.FromConfig.

calendar is built before sessions (below) because a booked mentor
session is projected onto the org calendar through this exact
*calendar.Service instance — same sharing rule its own Router doc
comment describes for mcpconnect.

sessions is built before mentoring so sessionsRouter.Service (satisfying
mentoring.PackConfirmer) can be injected into it: mentoring owns the one
payment-webhook endpoint and fans a delivery out to whichever product it
belongs to. The dependency is one-way — sessions imports calendar,
payments, and authz, never mentoring.

tickets owns the shared conversations/messages CRUD backing both
general support tickets (kind=support) and mentor-assignment tickets
(kind=mentorship) — built before mentoring so mentoringRouter can be
handed its repo and build mentorship-ticket creation on top of it
instead of duplicating the CRUD.

mentoring is built before the courses handler so mentoringRouter.Service
(satisfying courses.CoursePurchaser) can be injected into it. mentoring
only needs *courses.Repo (for CreateEnrollmentTx), not the courses
handler, so there is no import cycle: mentoring -> courses, courses ->
(local interface only, no mentoring import).

A second *srs.Repo wrapping the same pool (NewRepo holds no state of its
own beyond the pool reference) so mistakes.Service and mcpconnect can
reach GetDueCardsBySource/ReviewCard without srsRouter needing to expose
its unexported repo field.

Anonymous community stats and the sign-in-free MCP for public paths (internal/presence).

Wiki — shares coursesRepo (read-only) with systemDesignRouter/wiki.New's
other callers, to validate course_id on space create and check
enrollment on course-linked spaces without a second query path.

mentoringRouter.Service backs both the mentor-manual-issue authorization
check (MentorAuthChecker) and the paid-course threshold-auto-issue check
(PurchaseChecker) — it already sits above coursesRepo, so no new import
cycle is introduced.

Legal — Terms/Privacy consent tracking, no permission gating (every
authenticated user manages only their own acceptance record).

Moderation — content-report queue, gated on content.moderate for the
staff side (authzHandler already built above).

Privacy — self-service data export/account deletion. Constructs its own
authz.AdminRepo (stateless over pool) rather than threading authzHandler's
private one through, since account deletion calls AdminRepo.SetUserStatus
directly (bypassing AdminService's self-action guard — see
internal/privacy/service.go).

AI Connector (MCP) — lets a student connect their own Claude/ChatGPT to
their account via OAuth 2.1+PKCE. Built with coursesRepo/coursesSvc (not
a fresh *courses.Repo) and interviewPrepRouter.Service/
systemDesignRouter.Service so its tools share the exact same
enrollment/authorization rules and daily plan rate limit as the
student-facing API.

Notifications — generic, dependency-free in-app notification domain
(Batch 5). Built before gitlabRouter below so its *notifications.Service
can be passed into gitlab.New's peer-review/CI-alert notification calls
(service_checkpoint.go, service_webhook.go).

GitLab integration — org-level installation (PAT or OAuth service
account) plus per-user OAuth+PKCE connections (Batch 1). Uses the same
secrets vault created above for orgs.

Project Workspaces (docs/project-workspace.md) — vague requirement →
share link → interests → team → work items. Its own orgs.InviteService
instance (stateless over pool+cfg) backs accept → project invite; the
authz.Service is the projects.oversee checker behind RequireProjectRole.

Gitlab (Phase 4) — GitLab provisioning (POST .../gitlab/provision)
and MR-reviewer sync call back into gitlabRouter.Service() directly.

Certificates (Phase 5) — project-completion certificate issuance
(POST .../certificates) reuses certificates.Service's additive
project-completion path rather than duplicating cert issuance here.

contract-phase3.md "Change request": a feature spec page edited after
its doc was approved reopens the doc gate. wiki can't import workspace
(workspace already imports wiki for CreatePageTx/CreateProjectSpaceTx),
so this late-bound hook is wired here, the one place that imports both.

Phase 4 (contract-phase4.md 4a) — the reverse direction: gitlab calling
into workspace to link a ticket key found in a commit/branch/MR. Wired
here (not only in cmd/server/main.go's job-only gitlabSvcForJobs) so a
request-path call that itself dispatches a webhook synchronously (there
isn't one today, but SetWorkItemLinker costs nothing to keep consistent
between both gitlab.Service instances) never sees a nil linker either.
The one that matters in production is main.go's — see that wiring's own
doc comment for why webhook ingest always runs as a background job.

Browser crash reports from the error boundaries: public (errors happen
signed out too), no CSRF, body capped, per-IP limited above.

Public auth routes — no auth, no CSRF. Rate-limited per client IP to blunt
credential stuffing, token brute force, and email-trigger abuse.

/refresh and /logout act on an existing session identified purely by
cookie, so they are exactly the shape a cross-site request forgery
targets — one to force a token rotation, the other to sign the user
out. SameSite=Lax already blocks the cross-site POST, but that leaves
the whole defence resting on a single cookie attribute; the CSRF token
makes it explicit. They stay outside the RequireAuth group because
both must work with an access token that has already expired.

CSRF token endpoint — issues a token for unauthenticated page loads

Social / OAuth — browser-redirect flow, no JSON body, no CSRF needed

Passkey (WebAuthn) login — unauthenticated ceremony, identity is
established by the authenticator response itself.

Public invitation preview — no auth required

Public profile routes — no auth required (public profile pages).

Public calendar routes — invite-accept link and personal ICS feed are
both authorized by their own token, not a session cookie.

SCIM 2.0 — the org's IdP provisions members and groups; authorised by the
org's bearer token, not a session cookie.

Public course catalog — anonymous marketplace listing for the landing page.

Public pricing — the / and /org landing pages' pricing sections, editable
by a platform admin at /platform/pricing without a redeploy.

AI Connector (MCP) — discovery, dynamic client registration, the
authorize/token endpoints, and /mcp itself. None of these are
cookie-authenticated (see RegisterPublicRoutes' own comment).

Read-only MCP over public subjects: no OAuth, no identity.

GitLab OAuth callback — the gitlab_oauth_states row (matched by the
state param) must belong to the signed-in session user; the Lax session
cookie is sent on the top-level redirect back from the GitLab instance.

Public certificate verification — no auth, proof of access is the
cert_uuid itself.

Payment gateway webhooks — the gateway itself is the caller,
authenticated by its own signature scheme (see mentoring/handler_webhook.go),
never a session cookie.

Email provider delivery webhooks (Brevo) — authenticated by the shared
secret header, never a session; moves email_log forward and suppresses bounces.

One-click digest unsubscribe — the signed token in the link is the
credential (mail clients POST it with no session).

Payments config — the currency every *_cents amount is denominated in.
Public: the anonymous catalog renders prices before any session exists.

Project Workspace share page + anonymous interest form — no auth, no
CSRF; rate-limited per IP/email/project inside the handler.

Request-access form and the sign-up mode read shown on /register.

Public roadmap Discover gallery — anonymous browse of roadmaps (paths of kind
'roadmap') their owners marked is_public, same pattern as the public course catalog.

GET /api/paths/:slug/items works both signed in and anonymous — a tracked path or
an owner's roadmap, or anyone's is_public roadmap read-only, from the same URL (no
separate "public" path). See RegisterOptionalAuthRoutes.

Protected routes — RequireAuth + RequireCSRF on all mutations

GET /api/me: the caller plus ?include= parts in one call (see me.go). Dispatches
through the top-level router r, so it's registered on r, not a group.

Passkey (WebAuthn) enrollment/management — the account must already
exist (created via password or OAuth) before a passkey can be added.

Groups — the org's group tree, members and mentors. Core structure,
so deliberately outside the Assessments and GitLab feature flags;
modules mount their own /api/groups/{groupID}/… routes.

Assessment & Evaluation Management System — question bank, assessments,
batches, assignment, attempts, anti-cheat, and analytics. Role guards are
applied per sub-group inside RegisterRoutes.

Profile — authenticated routes (me, skills, avatar, admin user lookup).

Courses — course CRUD, sections, modules, enrollment, progress, AI outline.

Messaging — batch messages, reactions, FAQ management.

Feedback — post-completion ratings/comments for courses, assessments, labs, mentors,
plus experience reports (post-activity "did anything go wrong" capture).

Tickets — shared support/mentorship ticket CRUD and messaging
(/api/tickets*); mount before mentoring's own routes since both
build on the same conversations/messages tables.

Mentoring — mentor-ticket lifecycle (request/claim/assign/close/
change-request), mentor directory, mentor reports.

Coupons — admin CRUD, gated by payments.manage_coupons.

Practice — AI interview prep sessions and answer review.

Interview Prep — paste a job title/JD, get a scored multi-round mock
test (conceptual round via practice, coding round self-contained).

Orgs — multi-tenant org management, members, invites, domains, onboarding.

Org data export (owner-only zip built by a job, expiring download) and history retention.

SCIM token management (owner-only).

Org learner reports — progress table, CSV export, course funnel.

Course/path assignments with due dates, their report and the learner's own list.

SRS — spaced-repetition cards, daily review queue, SM-2 scheduling.

Mistakes — the Mistake & Progress Ledger: timestamped mistake events,
per-category trend summary, resolve. Spaced revision for these rides
the SRS engine above (source_type="mistake"), not a separate queue.

Paths — curated problem-list tracker: create/start a path, track
per-problem progress (todo/done/revisit).

LeetCode sync — link a LeetCode account and mark its solved problems as solved elsewhere on every sheet.

Coding practice — LeetCode-style problems inside a course lesson.

Entries — learning journal (titled, categorised) and the one-page-a-day
diary with AI-detected habit/task mentions and Fix English.

Knowledge Captures — screenshot/PDF/link inbox: extract, AI-classify
as a note or drillable question, dedup against the journal/SRS
cards, promote on review. See docs/captures.md.

Interview Experiences — crowd-sourced company/position-tagged Q&A
board: multi-user continuation, nested discussion, voting. Unlike
every other domain, reads are platform-wide, not org-scoped.

Wiki — spaces, pages, TipTap-editor content, versioning, comments,
templates, search. Gated on content.wiki; space delete additionally
requires the org admin role. Off by default per org (the "wiki" feature flag).

Knowledge memory page — clusters, points, batch edits. Off by default
per org (the knowledge_memory feature flag).

What Now? — deterministic task-triage: capture, pick-now scoring,
plan-today, breakdown, stuck resolution, weekly recap. Also backs
the Linked Task Board (board/links/templates routes).

Project — lightweight personal project list, used as a task_links
target on the Linked Task Board.

Activity — read-only cross-domain timeline (module/course
completions, quiz attempts, MCP reflections, path problems solved,
lab completions, SM-2 card reviews) for the dashboard widget and
the /activity page.

Weekly recap - the full week behind the Sunday email (content.srs).

Learn hub — one cheap count per hub card (enrollments, roadmap
progress, prep plans, pending assessments, saved highlights, due
SRS cards, path progress, wiki spaces, interview-exp posts),
replacing 9 separate full-list fetches the /learn page used to make.

Feature flags — resolves org-enabled features + per-user entitlements
for the current session (frontend's <AccessGate>/<FeatureFlagProvider>).

Org admin (owner/admin org role) grants/revokes a feature for one
member; platform admin (super_admin) turns a feature on/off for a
whole org.

Entitlements — current account's quota usage (My Plan page), plus
the platform admin's plan-limits editor and tier-assignment
endpoints. The gate half of plan_limits is consumed inside
featuresRouter's Resolve, not exposed as its own read endpoint.

Pricing — platform admin (super_admin) edits the marketing pricing
tiers shown on the / and /org landing pages.

What's new — sidebar changelog feed (any authenticated user) plus the
platform admin's (super_admin) entry editor at /platform/whats-new.

Access requests — platform admin (super_admin) approves (queues an
org invite) or declines requests made while sign-ups are closed.

Platform staff — the platform owner (super_admin) appoints and
removes platform admins.

Platform user support — the owner's cross-org account page: global
suspend, MFA reset, force sign-out, resend verification, erased accounts.

Platform org management — list, detail, suspend/restore, transfer
ownership, soft-delete with a grace period.

Platform payments — purchase search, failed/duplicate webhook events with a
safe replay, refunds through the org refund services, revenue by day/week.

Platform email — delivery log (resend failed), suppression list.

Platform AI usage — spend by day, model, feature and org, quota/budget hits,
and the owner's per-org monthly budgets.

Platform audit log — the owner's read-only view of every staff mutation.

Platform overview — the /platform home rollup (queues, growth, owner-only ops health).

RBAC — permission catalogue, role CRUD, user-role assignment, audit log.

User overview — cross-domain progress data (courses/activity/paths/
mistakes/habits/journal) for the admin user detail page. Reuses the
coursesRepo/mistakesRepo already built above and authzHandler's
*authz.Service for its permission gate; see internal/useroverview's
package doc for why this couldn't live inside internal/authz itself
(courses and journal both import authz, so authz importing them back
would be a cycle).

Job Management System — org job list/cancel/retry, admin stats, worker view.

Rewards — XP, badges, leaderboard.

Highlights — in-content text selection, AI explain, revision saves, analytics.

Focus Wall — personal sticky-note corkboard.

Page visits — the top-bar finder's personal Recent / Most visited lists.

Habit Tracker — personal daily/weekly/monthly habits and check-offs.

System Design — per-question Excalidraw whiteboard attempts, AI
clarifying-question chat, and AI feedback on course modules of
type='system_design'.

Certificates — course final test (MCQ + coding), grading, and
certificate issuance/verification.

Labs — interactive sandboxed lab environments (terminal, code, guided, playground).
gitlabRouter.Service() is labs.New's Batch 3 RepoPreparer slot — built
above (before this call, same reasoning as the router.go's own
pre-existing gitlabRouter-before-labsHandler ordering) so a fresh
terminal auto-clones its team's repo when GitLab is configured; it's
never nil here since gitlab.Service always exists once an org has an
installation; it's still a nil-safe optional dependency to labs
itself (empty script -> skip) when no installation/connection exists.

Lab authoring — block library, recipe CRUD, composition validator and
AI ticket drafts (kind-agnostic engine; docs/debug-labs.md Part 2).

Library — "Add from library" course-builder search + one shared
insert path over labs/quizzes/notes (docs/debug-labs.md Part 3).
Reuses coursesRepo/labsHandler.Repo()/labsHandler.Service() rather
than standing up second copies; assessmentRepo is a fresh stateless
wrapper over the same pool (assessment.Repo carries no state of its
own beyond the pool, same as coursesRepo/labsRepo).

Build/verify/preview/publish endpoints of the same API; the render and
verify jobs themselves run in the worker (cmd/server/main.go).

Tenant content bundles — import, verify, pin, yank releases. The verifier
(built and run by cmd/server) uses the sandbox runtime of the labs; without
an isolated, disk-capped one verification 503s.

Calendar — events, RSVPs, recurring series, external invites, personal ICS feed.

Mentor session booking — mentor availability, the bookable slot
grid, booking/cancel/reschedule with credit accounting, post-session
feedback and mentor notes, and the org's booking policy. Only the
admin surface is permission-gated; booking your own session is
authorized per-row inside the service.

Revision plan — AI-ranked weak topics built from a learner's actual
knowledge-check accuracy and lesson reflections in a completed course.

AI Connector (MCP) — consent screen (details/approve/deny) and the
settings-page connection list/revoke, all called by our own frontend.

GitLab integration — installation management (admin-only) and
per-user connect/status/disconnect (any org member).

Project Workspaces — every route resolves the caller's project role
live (workspace.RequireProjectRole); creation needs projects.create.

Notifications — generic in-app notifications: list, unread count,
mark read/read-all. Any authenticated member, row-scoped to their
own notifications.

Legal — check/record Terms/Privacy consent.

Privacy — export/delete-account.

Moderation — file/list/resolve content reports.

### `func corsMiddleware`

corsMiddleware sets CORS headers allowing the configured FRONTEND_URL origin
(plus any CORS_EXTRA_ORIGINS) with credentials.  X-CSRF-Token is explicitly
listed so browser JS can send it.

## router.go (not found)

### `r.NotFound(httputil.NotFound)`

Unknown `/api` routes answer JSON 404 like every other error, so clients parse one shape (QA #816).

### `r.With(apimiddleware.OptionalAuth(cfg, cache)).Get("/accounts/device", ...)`

The device list works signed out, but when a session exists it marks that account `current` (QA #816).
