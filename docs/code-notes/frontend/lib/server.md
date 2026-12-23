# frontend/lib/server

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## activity.ts

### `title: string;`

YYYY-MM-DD

## api.ts

### `conflict?: T;`

Set on 409 when the backend returns the current row alongside the error
(optimistic-lock conflicts), so the UI can show "yours vs current".

### `status?: number;`

HTTP status of a failed backend response, so callers can branch on
429/503 without parsing the message (absent on success/network errors).

### `code?: string;`

Machine-readable error code from the backend envelope ({"error","code"}),
when the emitting handler set one.

### `retryAfter?: number;`

Seconds from a failed response's Retry-After header (429 windows), when
the backend sent one — lets callers show an exact countdown.

### `export async function clientIpHeaders(): Promise<Record<string, string>> {`

Forwards the browser's IP to the Go API.

Every call in this file is server-to-server, so without this the backend sees
the Next.js server's own address on every request and its per-IP auth rate
limiter buckets the entire user base together — ten bad passwords from one
person would lock everyone out of login, while a password list run against a
single account would never stand out. The backend only believes this header
from TRUSTED_PROXY_CIDRS, so it cannot be used to forge a bucket from
outside.

Returns an empty object when there is no request context (build-time
rendering) or no upstream address to report, so callers can always spread it.

### `const deviceId = store.get("device_id")?.value;`

device_id lets account switch/list/remove find this browser's linked accounts.

### `const viewAs = store.get("view_as")?.value;`

view_as is a platform owner's read-only view of another account; the backend ignores it unless it is theirs and live.

### `export const apiGet = cache(<T,>(path: string) => fetchData<T>("GET", path)) as <T>(pat...`

── Server component reads — throw on error, propagate to error.tsx ──────────
Deduped per request by path: generateMetadata + layout + page (and the
permission/org/auth helpers they share) routinely GET the same resource in
one render. cache() is request-scoped, so nothing leaks across users, and it
is a no-op inside server actions, so post-mutation reads stay fresh.

### `export function apiGetPage<T>(path: string, cursor?: string): Promise<Page<T>> {`

One cursor page of a list endpoint ({ items, next_cursor }).

### `export class BackendUnavailableError extends Error {`

The backend could not be reached or answered 502/503/504 (restart, rolling
deploy, dropped tunnel). Distinct from a 401: the session is fine, so callers
must show an error and let the user retry, never treat it as "logged out".

### `export function nullIfMissing(err: unknown): null {`

`.catch(nullIfMissing)` for a page's main record: null means "show 404".
Redirects, notFound() and an unreachable backend still propagate.

### `const headers = await authHeaders();`

authHeaders() reads cookies(), which marks the render dynamic. It must run before
baseURL(): that throws when BACKEND_URL is unset, and a throw ahead of the dynamic
signal fails `next build` prerendering instead of deferring to request time.

### `if (res.status === 403 && method === "GET") {`

A forbidden read means the caller may not see this page at all. It redirects to
`/unavailable?reason=permission` ("Not available for your account") instead of a
404, so a real route never looks missing (QA #562), and the raw backend message
never reaches error.tsx. The page names no resource, so nothing about the record
leaks; ids are UUIDs, so confirming one exists reveals nothing useful.

### `if (body.code === "org_mfa_required") redirect(ROUTES.SETTINGS_SECURITY);`

The org's security policy, not a permission, refused the request: say so
(and send the member to MFA setup) instead of pretending the page is missing.

### `async function assertOk(res: Response, method: string, path: string): Promise<void> {`

Throws the same message shape for every throw-on-error read (apiGet, apiPost,
apiGetPublic). 429 keeps the wait time so the user knows when to retry.

### `interface ErrorEnvelope<T> {`

Shape of a backend response body: {data} on success, {error, code?, fields?}
on failure. `code` is the machine-readable error code (snake_case, owned by
the emitting domain package) — branch on it, never on `error` text.

### `export function actionErrorMessage(json: { error?: string; fields?: Record<string, stri...`

The backend wraps every field-validation response in the same literal
"validation failed" placeholder (see httputil.WriteFieldErrors) — the real
reason lives in `fields`. Surfacing the placeholder verbatim as the action's
error message shows the user nothing actionable, so fall back to the first
field message whenever the top-level error is just that wrapper.

### `export async function apiGetPublic<T>(`

── Unauthenticated reads — no cookies forwarded ───────────────────────────
For anonymous surfaces (marketplace catalog, public certificates, pricing,
payments config, public profiles). Same throw-on-error contract as apiGet so
callers that must never crash can wrap in try/catch and fall back to []/null.
Responses ride the Data Cache via `next.revalidate` instead of no-store.

### `export async function apiUpload<T = undefined>(`

── Server actions — return ActionResult, never throw ────────────────────────
For multipart file uploads. Omits Content-Type so the browser sets the
correct multipart boundary automatically.

### `const { "Content-Type": _contentType, ...headers } = await authHeaders();`

Omit Content-Type from authHeaders() so the browser sets the correct
multipart boundary automatically.

### `export async function apiActionPublic<T = undefined>(`

For anonymous mutation surfaces (Project Workspace public interest form).
No cookies/CSRF — there is no session — but the browser's IP is still
forwarded so the backend's per-IP interest rate limit keys on the real
client, not this server's own egress address. Same ActionResult contract
and 429 handling as apiAction so callers don't need a second error shape.

### `export function idempotencyHeader(key: string): Record<string, string> {`

extraHeaders for a POST the backend runs at most once per key
 (middleware.Idempotency) — the key comes from hooks/use-idempotency-key.

### `const generic = !json.code || json.code === "rate_limited";`

A plain rate limit gets the generic wait message; a 429 with its own
code (max hints, review limit, ...) keeps the backend's explanation.

### `await forwardSetCookies(res.headers).catch(() => undefined);`

Actions that rotate the session (change password) answer with fresh
auth cookies; a no-op for every other response.

### `async function actionResponse<T>(res: Response, fallback: string): Promise<ActionResult...`

Shared response mapping for the non-throwing multipart/anonymous helpers
(apiUpload, apiActionPublic). apiAction keeps its own mapping because it also
surfaces status and retryAfter.

### `export function apiActionPage<T>(path: string, cursor: string): Promise<ActionResult<Pa...`

Server-action page fetch for infinite scroll (lib/use-infinite-page.ts): never throws.

### `export async function apiActionEntriesPage<T>(path: string, cursor: string): Promise<Ac...`

apiActionPage() for endpoints that answer { entries, next_cursor } (see entriesToPage).

## auth-fetch.ts

### `interface AuthFetchResult {`

Shared unauthenticated backend fetch for flows that mint or rotate session
cookies (login, passkey finish, register, verify-email, demo, org switch,
org create, calendar-invite accept, OAuth exchange). apiAction/apiGet can't
be reused here — they only read existing cookies and never capture
Set-Cookie from the response, so every one of these flows needs the raw
Response for forwardSetCookies() plus status-code branching the
ActionResult shape can't express.
Always POSTs JSON with the client-IP headers and forwards any Set-Cookie
the backend issued (no-op when there is none). Returns the raw Response
plus the parsed body so callers keep their own error mapping
(resolveError/getError/actionErrorMessage). Throws on missing config or
network failure — callers translate those into their own copy.

### `async function deviceCookieHeader(): Promise<Record<string, string>> {`

Sign-in flows need the browser's device_id (so the new session is linked to
this browser's account list) and any live refresh_token (so the session it
replaces joins that list too). Both are credentials-free for the backend:
device_id is only hashed, refresh_token is only looked up.

## auth.ts

### `view_as?: { reason: string; expires_at: string };`

Present while a platform owner is viewing this account read-only.

### `if (boot.unavailable) throw new BackendUnavailableError("GET /api/me");`

Rethrow so pages hit error.tsx; returning null here would send a logged-in
user to /login (callers treat null as logged out) whenever the backend restarts.

### `export async function requirePlatformStaff(): Promise<AuthUser> {`

Page guard for the platform console: staff (or owner) only; anyone else goes to the dashboard.

### `export async function requirePlatformOwner(): Promise<AuthUser> {`

Page guard for owner-only console pages: staff get a 404 so the page's existence stays unknown.

## bootstrap.ts

### `interface Bootstrap {`

GET /api/me?include=… returns the caller plus the app shell's other
per-render reads (permissions, features, active lab, current org) in one
backend call.
A part is absent when its underlying endpoint failed — each reader keeps its
own fallback, exactly as when these were separate calls.

### `org?: { name: string; logo_url: string | null; org_type: string | null };`

Only the fields the app shell reads (lib/orgs/server.ts) — a shared lib
can't import the orgs feature's Org type (boundaries/dependencies).

### `unavailable?: true;`

The backend could not be reached. Distinct from a missing `me` (logged out):
getAuthMe rethrows it so a restart is an error page, not a silent logout.

### `export async function getBootstrap(): Promise<Bootstrap> {`

apiGet is request-deduped, so every reader below shares one fetch per render.
Never throws: the root layout also renders for logged-out visitors.

### `if (!(await cookies()).get("access_token")?.value) return {};`

Logged-out visitor (landing, login, register): the call can only 401, so
skip the backend round trip that would otherwise hold the root layout —
and with it the first paint of every public page — hostage.

## bundles.ts

### `export interface Bundle {`

A bundle clubs several existing courses together in an order. Enrollment
and progress stay per course — see docs/courses.md "Bundles".

### `export async function getManagedBundles(): Promise<Bundle[]> {`

Every bundle in the org, drafts included — instructors+ only (403 otherwise).

### `export async function getManagedBundleBySlug(slug: string): Promise<BundleDetail | null> {`

Editor view: drafts and unpublished courses included; null when no bundle has the slug.

### `export async function getPickableCourses(): Promise<PickableCourse[]> {`

Courses an instructor can put in a bundle: the published catalog plus their
own drafts — the same merge the /courses page does.

## calendar.ts

### `type CalendarEventType = "mentor_session" | "live_class" | "deadline" | "custom" | "tas...`

─────────────────────────────────────────────
Calendar wire-contract types — mirrors the /api/calendar/* backend contract.
Declared here (not in lib/calendar/types.ts) because this is a shared-lib
module (lib/server/**) and the boundaries lint only allows shared-lib to
depend on shared-lib, never on a feature-lib — same reason Ticket is
declared directly in lib/server/tickets.ts rather than a feature file.
These are type-only exports (interfaces/unions), so they don't conflict
with Next's "use server" rule that every VALUE export must be an async
function — types are erased at compile time and never reach that check.
lib/calendar/types.ts re-exports them (type-only) for the calendar UI.
─────────────────────────────────────────────
event_type includes the real, creatable types plus "assessment" — a
read-only pseudo-type the backend stamps on virtual, non-persisted Event
values synthesized from assessment due-windows (see Event.IsVirtual in
backend/internal/calendar/models.go). Never send "assessment" when creating
or updating an event; check is_virtual to gate the UI instead.

### `export interface CalendarEvent {`

Matches backend/internal/calendar's Event struct exactly — GET /events
(list) returns this shape with no attendees. Fetch getEventAction(id) for
the attendee-enriched detail (CalendarEventDetail) instead of assuming the
list payload carries attendees.

### `ends_at: string | null; // UTC ISO 8601 — null for an open-ended/all-day event`

UTC ISO 8601

### `all_day: boolean;`

UTC ISO 8601 — null for an open-ended/all-day event

### `completed_at: string | null;`

Meaningful only when event_type === "task": non-null once checked off.

### `priority: CalendarEventPriority | null;`

Meaningful only when event_type === "task".

### `export interface CalendarEventDetail extends CalendarEvent {`

Matches the GET /events/{id} response: the base event flattened alongside
its attendee list and any not-yet-accepted external invites.

### `priority?: CalendarEventPriority;`

Only meaningful when event_type is "task".

### `attendee_user_ids?: string[];`

Existing org members only — the backend's create/update endpoints only
accept attendee_user_ids (default role 'viewer'); to add a non-member by
email, or to grant 'owner'/'editor', call inviteAction after creation.

### `export async function getEventAction(id: string): Promise<ActionResult<CalendarEventDet...`

GET /events (list) never includes attendees — fetch this on demand (e.g.
when the event side panel opens) for the attendee-enriched detail.

### `export async function getIcsFeedUrlAction(): Promise<ActionResult<string>> {`

The .ics feed requires a per-user token (?token=...) minted via this
endpoint — the bare /api/calendar/events.ics URL always 400s. Returns the
full, ready-to-use feed URL (backend embeds the token in it).

### `export async function rsvpAction(id: string, status: RsvpStatus): Promise<ActionResult<...`

The backend returns the updated attendee row, not the whole event — the
caller should splice it into its own attendee list rather than replace the
event object.

### `export async function inviteAction(`

Returns the created invite record, not the event itself. The one-time accept
token is emailed to the invitee by the backend and never returned here.

### `export async function acceptCalendarInviteAction(`

Accepting an external invite needs a signed-in session whose verified email
matches the invited address; the backend answers 401/403 otherwise.

## captcha.ts

### `export async function getCaptchaSiteKey(): Promise<string> {`

Turnstile site key the backend is enforcing; "" when the CAPTCHA is off.

### `const { site_key } = await apiGetPublic<{ site_key: string }>("/api/public/captcha", {`

The visitor's IP keeps the public rate limit per visitor, not one bucket for this whole server.

### `export function captchaHeaders(formData: FormData): Record<string, string> {`

Header carrying the browser's Turnstile token to the backend gate.

### `export function captchaBypassHeaders(): Record<string, string> {`

Header for this server's own calls (demo login, admin password reset) that
have no browser widget; empty when CAPTCHA_BYPASS_SECRET is unset.

## captures.ts

### `export function filterCaptures(captures: Capture[], q: string): Capture[] {`

Case-insensitive match of `q` against what a capture shows or stores as text.

## change-requests.ts

### `export async function getOrgChangeRequests(orgId: string, status?: ChangeRequestStatus)...`

An org's own requests, newest first.

### `export async function getAdminChangeRequests(status: "pending" | "all"): Promise<Change...`

The platform inbox: `pending` for the queue, `all` for history.

## claims.ts

### `interface UnverifiedAccessClaims {`

Reads the access token's payload **without verifying its signature**.

This is deliberate and safe only for the narrow use it exists for: telling
the UI which org the user is currently in, and which role to render controls
for. The Go API re-derives both on every request (RequireOrgMember resolves
the org from the database, RequireOrgRole the role) and rejects anything the
caller is not entitled to, so nothing here decides access — it only decides
what gets drawn.

The decode lives here so the caveat is stated once; `no-restricted-syntax`
in eslint.config.mjs blocks new hand-rolled copies.

Never branch on these values for authorization — in a server action or route
handler, ask the API instead.

### `export async function getCurrentOrgId(): Promise<string | null> {`

The org the user is currently acting in, for UI scoping only.

## coding-practice.ts

### `export async function getPracticeAccount() {`

The learner's saved practice settings and daily streak; the page still works when either fails to load.

## concepts.ts

### `export interface SubjectSummary {`

knowledge.SubjectSummary

### `export interface ConceptSummary {`

knowledge.ConceptSummary

### `export interface SectionView {`

knowledge.SectionView

### `interface ClientStats {`

knowledge.ClientStats

### `interface AttemptView {`

knowledge.AttemptView

### `interface MistakeGroup {`

knowledge.MistakeGroup

### `interface ConceptPoint {`

The slice of knowledge.PointState the page shows.

### `export interface ConceptDetail {`

knowledge.ConceptDetail

### `export const getSubjects = () => fetchAllPages((p) => apiGet<Page<SubjectSummary>>(p), ...`

The notebook is rendered whole in the sidebar, so it reads every page (the server caps one at 200).

### `export async function getConcept(concept: string): Promise<ConceptDetail> {`

One concept by its key (encoded once here; the router already decoded the URL). An unknown key is a 404 page.

### `export async function getNotebookPrefs(): Promise<NotebookPrefs> {`

The saved view and grouping from the account; a missing or unknown value falls back to the default.

## content-reports.ts

### `export function getContentReportCounts(): Promise<ContentReportCounts> {`

Requires content.moderate; callers gate before calling.

## coupons.ts

### `export interface Coupon {`

Coupon mirrors coupons.Coupon's JSON shape (backend/internal/coupons/handler.go
couponResponse) — course discount codes, admin-managed.

### `course_ids: string[];`

Empty array = valid for any paid course in the org; one or more =
restricted to exactly those courses.

## course-analytics.ts

### `export function getOrgCourseSummaries(limit: number, mine = false): Promise<OrgCourseSu...`

mine=true restricts to courses the caller owns/instructs; false is org-wide.

## courses.ts

### `duration_days: number | null;`

Days the course runs or takes; null = self-paced.

### `problems?: { id: string; title: string; difficulty: string }[];`

The practice problems of a type "coding" module.

### `lab_id?: string | null;`

Course library (migration 044) — see docs/courses.md "Course library".

### `knowledge_check?: unknown[];`

Embedded lesson questions; a module that has any completes only once they are answered.

### `locked?: boolean;`

Set by the API on enforce_sequential courses until earlier modules are complete.

### `export interface EnrollmentProgress {`

EnrollmentProgress is the enrolled course's completion snapshot, embedded
directly in each Enrollment by GET /api/enrollments/me — no per-course
getCourseProgress call needed to render enrolled-course cards.
last_activity_at is the most recent module touched, or null when the
student hasn't started any module yet (fall back to enrolled_at).

### `export async function getPublicCourses(`

Anonymous marketplace catalog for the public landing page. Never throws —
the landing page must still render when the backend is unreachable.

### `export async function getPublicCourseTree(slug: string): Promise<CourseTree | null> {`

Anonymous course-learning flow (docs/anonymous.md) — returns a tree only
for a published, is_public course; never throws, mirroring getPublicCourses,
since a missing backend and "not a public course" both just mean the page
below renders notFound().

### `export interface ModuleTranslation {`

Language versions of one lesson's body (module_translations, migration 049).
Both readers swallow errors: a lesson with no translations and a backend
hiccup look the same to the page — no language switcher, original body.

### `}`

published bundles this course is part of

### `export async function getCourseDetailBySlug(slug: string): Promise<CourseDetailForViewe...`

Resolves a course by its URL slug for the current viewer in a single call
— enrollment status, progress, and star rating are folded into the
response server-side, instead of fetching the whole catalog + full
enrollment list just to find one course by slug, plus separate per-course
round trips for viewer-specific data.

### `export function getEnrollments(options: { archived?: boolean } = {}): Promise<Enrollmen...`

Active enrollments by default; `archived: true` returns only the archived ones.

### `export async function getNextTopic(): Promise<NextTopic | null> {`

"What to learn next" card: the course picked by rule (unfinished course
first, else best fit for the student's interests and level). Returns null
(not thrown) when there is nothing to suggest, a normal empty state.

### `export function findCourseBySlug(courses: Course[], enrollments: Enrollment[], slug: st...`

`getCourses()` only returns the published catalog — an enrolled course
that's since been unpublished/archived won't appear there, only in
`getEnrollments()`. Callers resolving a course by slug must check both.

### `export async function getInstructorCourseBySlug(slug: string): Promise<Course | undefin...`

Resolves the /courses/{slug}/edit* routes' slug param to a course, scoped
to courses the caller instructs (role=instructor already covers drafts,
unlike the plain published-only getCourses() the public catalog uses).

### `interface MCQOption {`

─── Final test + certificates ───────────────────────────────────────────────

### `threshold_percent: number | null;`

null when the instructor has not configured a threshold yet.

### `export async function getFinalTest(courseID: string): Promise<StudentFinalTest | null> {`

Returns null when the course has no final test, or the learner hasn't
completed every module yet — both are expected states, not errors, so the
course page can decide what CTA (if any) to show.

### `export async function getFinalTestForEdit(courseID: string): Promise<FinalTestConfig | ...`

For instructors the final-test resource includes correct answers (the
authoring form). Null when the course has no final test yet.

### `export async function getMyCertificateForCourse(courseID: string): Promise<Certificate ...`

The caller's own certificate for one course, if any — scoped to (user,
course) rather than fetching every certificate the learner has ever earned
and filtering client-side. Never throws: no certificate yet is a normal
state, not an error the course page should crash on.

### `export async function getCertificateRule(courseID: string): Promise<CertificateRule | n...`

Instructor-only — threshold_percent is null when the course has no
threshold configured yet (a normal, not-yet-set-up state).

### `export async function checkThresholdCertificate(courseID: string): Promise<Certificate ...`

Evaluates and, if eligible, issues the caller's own threshold-based
certificate for this course. A no-op once a certificate already exists or no
rule is configured.
Never throws: an unreachable backend just means no certificate this load.

### `export async function getAttachableLabOptions(): Promise<{ label: string; value: string...`

Labs a course author may attach to a notes lesson (own org + platform library), first page only.

## csp-nonce.ts

### `export async function getCspNonce(): Promise<string | undefined> {`

This request's CSP nonce (set by proxy.ts), for the few inline scripts we render ourselves; undefined outside a request.

## design.ts

### `export async function getModuleDesign(`

The caller's attempts for a system_design module (may be empty — the
student hasn't started yet) plus the full scene for whichever attempt
should be shown first: the one named by `attemptId` if given and valid,
otherwise the most recently updated one.

## diary-calendar.ts

### `const MAX_DAYS_IN_MONTH = 31;`

Days a month can have — one page of history covers any calendar month.

### `type TodayHint = { today: string } | { newestEntry: string | undefined };`

Today as the calendar's upper bound: the user's own today when the page has it (today's entry), else the
newer of their newest entry and the server's date, which is at most a day off at a month boundary.

### `export async function loadDiaryCalendar(monthParam: string | string[] | undefined, show...`

The diary calendar's month (?month=, else the month of `shownDate`, never past today's month) and that
month's entries, ready for DiaryPageShell's `calendar` prop.

## entitlements.ts

### `export async function getMyUsage(): Promise<MyUsage> {`

The current account's plan + quota standing (My Plan page). Individual accounts only see usage rows for keys their tier has a numeric limit on — see backend/internal/entitlements.

### `export async function getAdminPlanLimits(tierId: string): Promise<PlanLimit[]> {`

Every editable plan_limits row for one tier, for the platform admin's limits editor.

## entries.ts

### `metadata?: Record<string, unknown>;`

Set only for kind "habit", when the habit has a structured entry form
(gym/sleep/reading/custom) and the AI extracted values for one or more
of its fields from this span — see docs/diary.md.

### `title?: string;`

Set only for kind "goal": the new habit's name, and one of
"daily"/"weekly"/"monthly" — the cadence of the habit ref_id resolves to
once applied. Kind "learned" also sets title: the journal entry's title.

### `category?: string;`

Set only for kind "learned": the journal path the entry is filed under.

### `export async function getSavedDiaryView(): Promise<DiaryView> {`

The view /diary opens on when the URL names none: saved on the account, else "diary".

### `period: string;`

Completion period this `done` reflects — pass straight through to
PUT/DELETE /api/habits/{id}/completions/{period} to toggle it.

### `source: "entry" | "task";`

"task" = a read-only projection of a completed What Now? task onto the
day it was finished, not a real journal row — no edit/delete/merge.

### `export interface MergeJournalEntriesResult {`

Result of merging two same-day entries — `removed`'s full pre-delete
fields are returned so the caller can hold them for a Ctrl+Z undo.

### `export interface JournalCategoryNode {`

One entry in the caller's category -> subcategories tree.

### `export interface StructureJournalEntryResult {`

AI's suggested category/subcategory/title, plus a cleaned-up rewrite of
the pasted text, for a block of pasted text — a suggestion only, reviewed
and editable before the caller actually creates the entry.

## features.ts

### `export interface FeatureConfig {`

─────────────────────────────────────────────
What the backend returns for /api/me/features
orgFeatures  — features the org admin has turned on
entitlements — features this specific user can actually use
(resolved from org plan + user add-ons + org grants)
lockedInfo   — for each org-enabled but non-entitled feature,
how to unlock it (plan / addon / plan_or_addon)
─────────────────────────────────────────────

### `export const getFeatureConfig = cache(async (): Promise<FeatureConfig> => {`

Fetch the full feature config for the current user + org.
Called once in root layout and reused by every server guard below.

Wrapped in React `cache()` so all calls within a single request render hit
the backend exactly once (layout + every requireAccess guard share one fetch).

`cache: "no-store"` is deliberate: this payload is per-user. Putting it in
Next's shared Data Cache (which keys on URL, not the Cookie header) would let
one user's entitlements be served to another within the cache window.
Per-request dedup via cache() gives the perf win without the cross-user leak.

The backend handles all resolution logic:
  entitlements = org_plan_features ∪ user_addons ∪ org_granted_features
The frontend never re-derives this — it trusts the entitlements list.

### `export async function requireOrgFeature(feature: Feature): Promise<void> {`

─────────────────────────────────────────────
Server-side guards — use at the top of page.tsx
These run before any rendering, so users get a
404 or redirect before the page shell loads.
─────────────────────────────────────────────
404 if the org has not enabled this feature.
Use when the feature simply does not exist for this org.

### `export async function requireAccess(feature: Feature): Promise<void> {`

Combines both checks: org must have the feature enabled
AND the user must have an entitlement.
This is the most common guard for feature pages. Billing only when a plan
unlocks it (lockedInfo); a member override that turned it off is a 404.
Every feature miss redirects to `/unavailable?reason=feature&feature=<key>` so
the page can name the feature (QA #794).

## unavailable.ts

### `export async function getUnavailableNotice(`

Gathers what `unavailableNotice` (lib/unavailable.ts) needs: org features,
permissions, platform role, current org. Used by /unavailable and the JD page.

## feedback.ts

### `export type FeedbackKind = "rating" | "experience";`

rating = 1-5 stars; experience = the "did anything go wrong?" report.

## gitlab-planning.ts

### `export type AeTone = "blue" | "emerald" | "purple" | "rose" | "amber" | "slate";`

GitLab planning & tasks (Auto Expand Board) — payload shapes served by
GET /api/gitlab/planning/{board,issues}.

### `export type AeMTone =`

── Issues (GitLab view) ────────────────────────────────────────────────────
Material-style tone keys used by the issues view (see auto-expand.css).

## groups.ts

### `name: string;`

omitted by the API when the group has no parent (Go `omitempty`)

### `export const getGroupRoster = cache(async (groupId: string): Promise<GroupRoster> => {`

One call returns the group with its students and mentors, so the detail
layout and members tab share a single (request-memoised) fetch.

### `export interface TestTemplate {`

A saved offline-test name + default max score, reusable across groups
instead of retyping the same pair every time (the "Enter Scores" form's
"use existing template" dropdown).

### `export function buildGroupTree(flat: Group[]): GroupNode[] {`

buildGroupTree assembles the flat list GET /api/groups returns into a tree
(a group whose parent is not in the list becomes a root), shared by the hub
and the leaderboard scope picker so both walk the same structure.

### `}`

breadcrumb, e.g. "Class 10 / Section A"

### `export function flattenGroupOptions(roots: GroupNode[], prefix = ""): GroupOption[] {`

flattenGroupOptions walks the tree depth-first and produces breadcrumb
labels, because a plain name list is ambiguous once two groups share a name
under different parents.

## habits.ts

### `target_count: number`

Weekly-only tracking mode, mutually exclusive: target_count > 1 means
"any N times a week" (weekdays empty); weekdays non-empty means
"specific weekdays" (target_count forced to 1). Daily/monthly habits
always carry target_count 1 and empty weekdays. Values in weekdays are
Sunday=0..Saturday=6, matching JS Date#getDay().

### `type: HabitType`

Selects the dynamic entry form (if any) shown below the grid when this
habit is clicked — see lib/habits/type-schemas.ts. "custom" fields are
user-defined per habit; every other type's fields are fixed.

### `icon: string`

icon overrides the type/cadence default icon when set (one of
HABIT_ICONS in lib/habits/icons.ts); "" means no override. tags are
free-form user categories, used to filter the tracker.

### `export async function getHabitMonth(month: string): Promise<HabitMonthView> {`

Habits plus the completions overlapping one month (YYYY-MM).

## highlights.ts

### `export async function getHighlightsForSource(`

Every highlight the caller made on one content resource (bounded per lesson/page).

### `export async function getSavedHighlights(cursor?: string): Promise<Page<Highlight>> {`

One page of the caller's revision-saved highlights, newest first.

## interview-exp.ts

### `export type FaqStatus = "todo" | "done" | "revisit";`

─── FAQ ──────────────────────────────────────────────────────────────────────

## knowledge.ts

### `export interface KnowledgeCluster {`

One topic's mastery (knowledge.Cluster).

### `export interface KnowledgePoint {`

One thing the learner is tracked on (knowledge.PointState).

### `export const POINTS_PAGE_SIZE = 50;`

The server caps a points page at 200 (knowledge.maxPageSize).

### `export async function getKnowledgePoints(f: { cluster: string; status: string; offset: ...`

One page of points plus whether another follows (asks for one extra row).

## lab-economics.ts

### `export interface LabEconomics {`

Mirrors labs.LabEconomics (backend/internal/labs/handler_platform_economics.go). Money in paise.

## lab-usage.ts

### `export function getLabUsage(days: number, studentLimit?: number): Promise<LabUsageRespo...`

getLabUsage requires admin.manage_org; callers gate before calling.
studentLimit omitted uses the backend default.

## labs.ts

### `export async function getActiveLabSession(): Promise<ActiveLabSession | null> {`

The user's single active lab session (provisioning/running/paused), if any.
Fetched once in the root layout so a lab survives a page refresh or a fresh
login instead of only living in client-side React state. Never throws —
root layout renders for logged-out routes too, so a missing token or a
backend hiccup here must not break the whole app shell.

### `export async function getModuleLab(`

The lab attached to a "notes" module, if any, plus the caller's in-progress
session for it. Returns null when the module has no attached lab.

## learn-hub.ts

### `export interface HubStats {`

Mirrors backend/internal/learnhub/models.go Stats — one cheap count per
Learn hub card, computed server-side with COUNT(*)/SUM() queries instead
of 9 separate full-list fetches.

## legal.ts

### `export async function resolveLegalGateRedirect(`

Terms/Privacy acceptance is a platform-level gate checked right after a
session is minted, before onboarding or org-select — this way a
policy-version bump catches every sign-in path (password, passkey, social)
in one place instead of each auth flow duplicating the check.

## login-destination.ts

### `export function getField(source: unknown, key: string): unknown {`

── Narrowing helpers for the untyped JSON body ──────────────────────────────

### `function orgCount(body: unknown): number {`

A user belonging to more than one org picks one before landing in the app.

### `export async function resolveLoginDestination(`

Shared cookie-mint + destination logic for every flow that ends in a fresh
session (password login, passkey login). Forwards the Set-Cookie headers
from the login response, auto-switches into a user's only org, and returns
where the caller should navigate next.

### `if (count === 1) {`

Single org: auto-switch so the access token carries an org_id and
permission queries work immediately without a manual org-select step.

### `const accessCookie = accessCookieOf(response);`

Forward the new access token the login response just set.
Can't use authHeaders()/apiAction here — the token being forwarded
isn't in the cookie store yet (this response set it, next/headers
cookies() hasn't seen it).

### `return next ?? (await landingPage(apiUrl, accessCookieOf(response))) ?? ROUTES.HOME;`

"/" only redirects signed-in users to their landing page (and /last-visited redirects again): each hop is a
blank page between two loading screens. Resolve it here so the browser lands on the final page directly.

### `function accessCookieOf(response: Response): string {`

The access token the response just set, as a Cookie header value (not in the cookie store yet).

### `async function landingPage(apiUrl: string, accessCookie: string): Promise<string | null> {`

The user's saved landing page (dashboard when none); null when it can't be read, so the caller falls back to "/".

## mcp-connector.ts

### `export function getConnectorUrl(): string {`

MCP_PUBLIC_URL overrides BACKEND_URL for the connector URL: useful when the
backend itself is on localhost but reachable externally (e.g. by Claude or
ChatGPT's cloud infra) only via a tunnel.

### `export function isLocalConnectorUrl(url: string): boolean {`

Only a loopback connector URL needs the "cloud clients can't reach this"
caveat; a real deploy's URL is already publicly reachable.

## mentoring.ts

### `export interface CheckoutSession {`

CheckoutSession mirrors courses.CheckoutSession (backend/internal/courses/handler.go)
— what POST /api/courses/{id}/checkout returns. Exactly one of
redirect_url (Stripe hosted Checkout) or client_params (Razorpay
Checkout.js) is set, unless status is already "completed" (a 100%-off
coupon), in which case neither is.

### `export interface PurchaseStatusResult {`

PurchaseStatusResult mirrors courses.PurchaseStatus — polled by the
checkout return page. The gateway redirect itself never grants access;
only enrolled: true (set once a webhook confirms the purchase) does.

### `export interface Receipt {`

Receipt mirrors courses.Receipt — GET /api/courses/{id}/purchases/{purchaseId}/receipt.
No tax breakdown/GSTIN fields: a plain payment receipt, not a GST invoice
(see docs/infrastructure.md Payments section — the platform isn't GST-registered).

### `export interface CouponPreview {`

CouponPreview mirrors coupons.Preview — advisory only, the backend always
recomputes the discount again server-side at checkout confirmation.

### `export interface MentorProfile {`

MentorProfile is the single-mentor superset of MentorDirectoryEntry shown
on the profile page — adds the verified badge and three live-computed
stats (see backend/internal/mentoring/models.go for exact definitions).
The three stat fields are null when there isn't enough data yet (a new
mentor with no tickets/sessions), never a fabricated placeholder.

### `export interface MentorConversation {`

MentorConversation is a ticket-independent DM thread between a student
and a mentor — separate from a mentorship Ticket (@/lib/server/tickets),
which is scoped to a course-enrollment mentorship assignment.

### `export function getConversationMessages(conversationId: string, cursor?: string): Promi...`

One page of a thread, newest first; the chat page reverses it for reading.

### `interface TicketLifecycle {`

A ticket's full staff-facing lifecycle, composed from three resources: the
ticket, its change requests, and (only when the caller holds
mentoring.manage_reports) reports. `reports` is undefined, not an empty
array, when the caller may not see them. The detail page derives its
"assigned" timeline event from ticket.assigned_to directly.

## mfa-challenge.ts

### `const COOKIE = "mfa_challenge";`

The backend's first-factor success can answer with an MFA challenge instead
of a session. The token rides in a short-lived httpOnly cookie (never the
URL) scoped to the /login pages that complete the second step.

### `export async function startMfaStep(body: unknown, next?: string | null): Promise<string...`

Returns the second-step route when `body` is an MFA challenge response
(and stores the challenge), or null when it carries a normal session.

## mistakes.ts

### `export interface PathMistake {`

A mistake the user logged against one problem of a path.

### `const MISTAKE_LIMIT = 500;`

The server caps a list at 500 entries (mistakes.MaxListLimit).

### `export async function getPathMistakes(pathId: string): Promise<PathMistake[]> {`

The mistakes logged on a path's problems, newest first.

### `export interface WeakSpot {`

One kind of mistake with every time it happened (mistakes.WeakSpot).

### `export const WEAK_SPOT_PAGE_SIZE = 30;`

Page size of the weak-spots list; "Next"/"Previous" move the offset by this much.

## paths-public.ts

### `export async function listDiscoverPathsAnon(): Promise<LearningPath[]> {`

Anonymous reads (no cookies forwarded) behind the signed-out /paths catalogue and /paths/<slug> guest view.

### `export async function listPublicListsAnon(): Promise<LearningPath[]> {`

The system lists anyone may open without signing in.

### `export const getPublicPathAnon = cache(async (slug: string): Promise<PublicPath> => {`

Same endpoint the signed-in detail page uses: the backend is auth-optional for a public path
(middleware.OptionalAuth), so no cookie means the read-only view. Throws for anything not public.

## paths.ts

### `export interface GroupMeta {`

Metadata of one grouping level; `LearningPath.group_meta` keys it by group path joined with "/".

### `estimated_weeks?: number | null;`

Phases (level 1).

### `estimated_hours?: number | null;`

Milestones (level 2).

### `icon?: string | null;`

Allow-listed icon name (see lib/paths/icons.ts).

### `mode?: "generated" | "defined" | null;`

Generation fields: set together on a path built from a goal, null/absent on a hand-made one.

### `icon?: string | null;`

Allow-listed icon name; null/absent = the default icon.

### `duration_days?: number | null;`

How long the path takes, in days; null/absent = open ended.

### `started_on?: string | null;`

The caller's "Day 1" (YYYY-MM-DD); null until they pick one.

### `remind_time?: string | null;`

The caller's daily reminder time (HH:MM, local); null/absent = no reminder.

### `current_day?: number;`

The caller's current day (1-based), progress-gated: it waits until the day before is done.

### `paused_since?: string | null;`

YYYY-MM-DD the path has been waiting on the current day since; null/absent = not paused.

### `status?: "active" | "archived";`

Archive / reactivate (completed is derived).

### `duration_days?: number;`

Days; 0 clears it.

### `target_role?: string;`

"" clears.

### `export interface GenerateProfileDefaults {`

Subset of the onboarding profile used to pre-fill the generate-a-path form.

### `group_path?: string[];`

Generated-path items: [] / [phase] / [phase, milestone].

### `resource_title?: string | null;`

Resolved from the catalog at read time.

### `day_offset?: number | null;`

Planned day, 0-based: shown as "Day N" with N = day_offset + 1.

### `cue_text?: string | null;`

When or where the item fits the day, e.g. "after breakfast".

### `due_on?: string | null;`

Date the viewer meets this day (YYYY-MM-DD): today while paused; null once the day has passed.

### `metadata?: Record<string, unknown> | null;`

Free-form per-item data; `day` is the planned day in a roadmap-style path.

### `reviews: string[];`

Date of each revision done, oldest first.

### `no_revision: boolean;`

The user marked this solved problem "no revision needed": it never comes due.

### `revision_intervals: number[];`

The caller's revision schedule for this path: days per step, e.g. [1, 3, 5, 7].

### `export interface UpdateItemInput {`

Edit request: a cleared planning field is sent as null.

### `group_path?: string[];`

[], [phase] or [phase, milestone].

### `export interface UpdateGroupInput {`

Edits one phase ([phase]) or milestone ([phase, milestone]); "" clears the description, 0 a span.

### `estimated_weeks?: number;`

Phases only.

### `estimated_hours?: number;`

Milestones only.

### `export async function getDiscoverPaths(): Promise<LearningPath[]> {`

The Discover gallery of published paths.

### `export interface PathPreferences {`

How the user likes to see paths, saved on their account; null = never chosen.

### `show_buddies: boolean | null;`

Show study buddies' progress on the path page; null = never chosen (off).

### `dismissed_notices: string[];`

Path-page notices the user closed.

### `export interface PlanItem {`

One scheduled item of a tracked path (GET /api/paths/today).

### `notes?: string;`

The user's own item notes as plain text, one line per block.

### `interface DayPlan {`

One tracked path's plan for the user's local date: today's items, and earlier ones still open ("carried over", never failed).

### `paused: boolean;`

Waiting on an unfinished day; nothing piles up while paused.

### `export interface PathBuddy {`

One study-buddy pair as the caller sees it.

### `shares_notes: boolean;`

The caller shares their notes with the buddy.

### `last_14_days: { date: string; done: number }[];`

14 entries, oldest first.

### `recent_done: { title: string; date: string }[];`

Latest finished items, newest first.

### `next_up: string;`

First unfinished item; "" when the path is complete.

### `done_tags: string[];`

Topic tags of the items the buddy finished, and of the first one they have not.

### `notes: { item_title: string; notes: string }[];`

Filled only when the buddy shares notes.

### `export interface BuddyInvitePreview {`

What a join link points at, shown before the request is sent.

### `export interface BuddyLink {`

The caller's own join link on a path; token only while it is on.

### `export async function getPathBuddies(pathId: string): Promise<{ buddies: PathBuddy[]; l...`

The caller's live (pending or accepted) buddies on a path, plus their join link.

### `export async function getDailyLog(pathId: string): Promise<string> {`

The day's study log text for a path ("" when none).

## payments.ts

### `const CURRENCY_REVALIDATE_SECONDS = 3600;`

Identical for every visitor and only changes on a backend redeploy, so it
lives in Next's shared Data Cache instead of costing a call per render.

### `interface PaymentsConfig {`

The currency every *_cents amount the API returns is denominated in, owned
by the backend's PAYMENTS_CURRENCY (see internal/payments/handler.go).
Fetched rather than mirrored into a NEXT_PUBLIC_ build var so there is only
one place it can be wrong.

### `const FALLBACK_CURRENCY = "INR";`

ISO-4217 fallback matching the backend's own PAYMENTS_CURRENCY default, used
only when the config call fails — a price rendered in the wrong currency is
worse than a page that still renders, but a page that doesn't render at all
because the catalog couldn't reach one endpoint is worse than both. Must
stay in step with config.go's getEnvDefault("PAYMENTS_CURRENCY", …).

### `export const getPaymentsCurrency = cache(async (): Promise<string> => {`

Resolved once per render tree via React `cache()`. Safe in the shared path
(unlike getFeatureConfig, this payload is identical for every visitor and
carries nothing per-user), and readable anonymously so the public catalog
can price courses before any session exists.

## permissions.ts

### `export async function requireAnyPermission(codes: readonly string[]): Promise<void> {`

Page-level guard: 404 unless the user holds at least one of the codes.

## platform-audit.ts

### `export async function getPlatformAuditLog(filters: PlatformAuditFilters): Promise<Platf...`

One keyset page of the platform audit log, newest first (platform owner only).

### `export async function getPlatformAuditActions(): Promise<string[]> {`

Distinct action names, for the filter dropdown.

## platform-overview.ts

### `export interface PlatformOverview {`

Mirrors platformoverview.Overview (backend/internal/platformoverview/overview.go).

### `ops: {`

Null unless the caller is the platform owner.

## presence.ts

### `visible: boolean;`

False while fewer people are learning it than the privacy threshold; all numbers are then zero.

### `median_progress: number;`

Median learner progress, percent.

### `buckets: number[];`

Learners per progress bucket: up to 24%, 25-49%, 50-74%, 75-99%, done.

### `export async function getPresenceStats(kind: string, ref: string): Promise<PresenceStat...`

Community stats of a public subject, or null when they can't be loaded (the page then omits the strip).

## pricing.ts

### `export async function getPublicPricingTiers(audience: "individual" | "org"): Promise<Pr...`

One landing page's pricing section — audience is required, there is no "both" case for a single page.
Anonymous + identical for every visitor, so it rides the Data Cache instead of
a no-store backend round trip on every landing-page view. Admin edits in
app/platform/pricing/actions.ts revalidatePath the pages that read this.

### `export async function getAdminPricingTiers(): Promise<PricingTier[]> {`

Every tier across both audiences, for the /platform/pricing admin page.

## projects.ts

### `export interface Project {`

Lightweight personal project list — a Linked Task Board link target, not
the org-scoped project_requirements marketplace board.

## public.ts

### `export type PublicSubmitResult = { duration_sec: number | null } & (`

What a candidate gets back on submit: scores only when the test shows results.

## revision-content.ts

### `export async function getRevisionContent(courseID: string): Promise<JSONContent | null> {`

Null means no revision document has been written for the course yet.

## revision-plan.ts

### `export async function getRevisionPlan(courseID: string): Promise<RevisionPlan | null> {`

Null means the learner hasn't requested a plan for this course yet — not
an error. The generate button (see components/revision-plan) is the only
way a row starts existing.

## rewards.ts

### `export interface AwardResult {`

AwardResult is piggybacked on assessment and course API responses.

## sessions.ts

### `export type SessionStatus = "scheduled" | "completed" | "cancelled" | "no_show";`

─────────────────────────────────────────────
Session booking wire-contract types — mirrors /api/session-booking/* and
/api/mentor-sessions/* in backend/internal/sessions.
Declared here rather than in lib/sessions/types.ts for the same reason
lib/server/calendar.ts declares its own: this is a shared-lib module and
the boundaries lint only lets shared-lib depend on shared-lib. They are
type-only exports, so Next's "every value export in a 'use server' module
must be an async function" rule does not apply — types are erased before
it runs.
Never `export type { ActionResult }` from this file (see CLAUDE.md): a
type-only re-export leaves a dangling server reference at runtime.
─────────────────────────────────────────────

### `weekday: number;`

0 = Sunday … 6 = Saturday, matching Go's time.Weekday.

### `start_minute: number;`

Minutes from local midnight in `timezone`.

### `on_date: string;`

YYYY-MM-DD, interpreted in `timezone`.

### `export interface Slot {`

One window on a mentor's grid. Taken slots are returned, not filtered —
the UI renders them as busy so a mentor's day reads as a real schedule
rather than one with unexplained gaps.

### `notes: SessionNotes | null;`

Null when there are no notes, or when they are private and the caller is the student.

### `my_feedback: SessionFeedback | null;`

The caller's own rating, so the form renders as an edit rather than inviting a duplicate.

### `price_cents: number;`

In PAYMENTS_CURRENCY minor units. For an INR deployment these are paise — never divide by 100 blindly, format via the payments config.

### `interface CancelResult {`

What a cancellation actually did, so the UI states the outcome rather than guessing.

### `student_id?: string;`

Omit when the caller is the student booking for themselves.

### `export async function getBookingConfig(): Promise<{ config: BookingConfig; balance: num...`

─────────────────────────────────────────────
Reads — throw on error, handled by error.tsx
─────────────────────────────────────────────
The org's booking policy plus the caller's own balance, in one round trip.

### `export async function getMentorSlotsAction(`

─────────────────────────────────────────────
Actions — return ActionResult, never throw
─────────────────────────────────────────────
Slots are fetched through an action rather than apiGet because the booking
dialog refetches them as the user pages between days, and a failure there
must render inline ("couldn't load times") instead of throwing the whole
page into error.tsx.

### `export async function setSessionOutcomeAction(`

Mentor-only: close a session out as attended or a no-show.

### `export async function saveSessionNotesAction(`

Mentor-only: the write-up of what happened, private unless explicitly shared.

### `export async function updateBookingConfigAction(`

─── admin surface (mentoring.manage_session_booking) ─────────────────────

## set-cookie.ts

### `type SameSite = "lax" | "strict" | "none";`

─────────────────────────────────────────────
Forward Set-Cookie headers from a backend response onto the browser.
Server actions fetch the Go API server-to-server, so the Set-Cookie headers
the API issues (access_token, refresh_token) never reach the browser on their
own. We parse them here and re-emit them through Next's cookie store so the
httpOnly auth cookies land on the user's browser with their original
attributes (Path, Max-Age, HttpOnly, Secure, SameSite) intact.
─────────────────────────────────────────────

### `case "max-age": {`

Domain intentionally omitted — strip it so cookies land on the
frontend's origin (first-party), not the backend's domain.

### `const accessor = (headers as Headers & { getSetCookie?: () => string[] })`

getSetCookie() is the only API that returns multiple Set-Cookie headers
unfolded. It exists on undici's Headers (Node runtime) — guard for safety.

## signup.ts

### `export async function getSignupMode(): Promise<SignupMode> {`

The saved sign-up mode (platform setting; SIGNUP_MODE only seeds it). "closed" turns /register into a request form.

### `export async function getPendingAccessRequests(cursor?: string): Promise<Page<AccessReq...`

Open requests for the /platform/access-requests review queue (super_admin).

### `export async function getAccessRequestNotify(): Promise<boolean> {`

Whether the signed-in super_admin is emailed when someone asks for access.

## site-status.ts

### `export async function getSiteStatus(): Promise<SiteStatus | null> {`

The public banner and maintenance state; null when the backend cannot be reached, so a notice never breaks a page.

### `return await apiGetPublic<SiteStatus>("/api/public/site-status", { revalidate: 30 });`

Short cache: a banner window opening or closing shows within half a minute.

### `export async function getAdminSiteStatus(): Promise<AdminSiteStatus> {`

The editor's view (platform owner): the saved banner, including a scheduled one.

## srs.ts

### `export function getDueCards(): Promise<CardsResponse> {`

Due cards, weakest first, uncapped.

### `export function getStrugglingCards(): Promise<CardsResponse> {`

Up to 5 cards the learner keeps failing (>= 4 lapses), most lapses first.
A failure is an empty list: the panel is an extra, never a blocker.

## tasks.ts

### `type PlanTaskStatus = "inbox" | "planned" | "active" | "paused" | "done" | "decayed";`

─────────────────────────────────────────────
Plan Day wire-contract types — mirrors the /api/tasks/* backend contract
used by the Plan Day page. Declared here (not in lib/tasks/types.ts)
because this is a shared-lib module (lib/server/**) and the boundaries
lint only allows shared-lib to depend on shared-lib, never a feature-lib —
same reason CalendarEvent is declared directly in lib/server/calendar.ts
rather than imported from lib/calendar/types.ts. The /now feature's own
Task type in lib/tasks/types.ts is untouched and unrelated to this one.
─────────────────────────────────────────────

### `scheduled_start?: string;`

RFC3339 start time of this task's time block; absent when unscheduled.

### `scheduled_start?: string | null;`

RFC3339 start time to schedule the block; null clears it (unschedule).

### `status?: "planned";`

Set to "planned" when promoting an inbox task straight onto the timeline.

### `export async function reorderBacklogAction(taskIds: string[]): Promise<ActionResult<Pla...`

Reorders (and/or grows) the planned queue. taskIds must include every
currently-planned task's ID, not just the ones being reordered — the
backend demotes any planned task omitted from this array back to inbox.

### `export type LinkTargetType = "task" | "diary_entry" | "journal_entry" | "project";`

─────────────────────────────────────────────
Linked Task Board — same tasks data as PlanTask above (one source
of truth shared with the Diary), extended with tags/urgency/importance/
body/links. A distinct BoardTask type (not a PlanTask extension) so /plan's
type doesn't widen with fields it never uses.
─────────────────────────────────────────────

### `function revalidateTaskViews() {`

The board and the diary checklist render the same tasks, so any write
refreshes both.

### `export async function getOpenTasks(): Promise<BoardTask[]> {`

Every open (not done/decayed) task, any kind — the diary checklist's source.

### `export async function captureBoardTaskAction(`

Quick-add: same free-text capture as /now (deadline/duration/#category
parsing included) — no separate create endpoint for plain board tasks.

## tickets.ts

### `export interface Ticket {`

Ticket mirrors tickets.Ticket (backend/internal/tickets/models.go). Fields
meaningful to only one kind are nullable: subject/category/priority are
support-only, course_id/purchase_id/escalation_level are mentorship-only.

### `export interface TicketMessage {`

TicketMessage mirrors tickets.Message.

### `export interface TicketDetail extends Ticket {`

TicketDetail mirrors tickets.TicketDetail — the ticket plus its full reply
thread, returned by Get in one round trip.

### `export function getMyTicketsPage(kind?: TicketKind, cursor?: string): Promise<Page<Tick...`

getMyTicketsPage returns one page of the caller's own tickets, newest first.
kind omitted returns support and mentorship tickets together — the merged
"my tickets" view.

### `export function getMyTickets(kind?: TicketKind): Promise<Ticket[]> {`

getMyTickets reads every page — for callers that derive state from the whole set.

### `export function getTicketQueuePage(`

getTicketQueuePage returns one page of the org's tickets of kind — the
staff/mentor queue. Requires kind's QueuePermission (support.manage or
mentoring.view_tickets); callers gate access before calling this.

### `export function getTicketQueue(kind: TicketKind, opts?: { status?: TicketStatus; mine?:...`

getTicketQueue reads every page — for the mentor queue and dashboard, which
filter and order the whole set.

### `export async function getTicket(ticketId: string): Promise<TicketDetail> {`

getTicket returns a single ticket's detail plus its full reply thread —
allowed for its own requester, its current assignee, or a caller holding
its kind's manage permission. The backend enforces this, so a caller
lacking access simply gets a 403, which apiGet turns into a redirect to
/unavailable?reason=permission ("Not available for your account").

## timeline.ts

### `export interface TimelineEvent {`

timeline.Item, events only (Kind/Status/Company/Round are set on events).

### `export async function getTimelineEvents(): Promise<{ events: TimelineEvent[]; error?: s...`

The calendar events in the default window (last 7 and next 14 days), by time ascending; `error` when the feed could not load.

## ui-prefs.ts

### `const fetchSavedUiPrefs = cache(async (): Promise<SavedUiPrefs | null> => {`

One fetch of the saved ui_prefs per request, shared by getUiPreferences and getKnowledgeChecksHidden.

### `export async function getUiPreferences(): Promise<UiPreferences> {`

The signed-in user's saved appearance; defaults when signed out, never saved, or the backend is down. Every value is checked against a fixed allow-list (it is written into an inline script).

### `const legacySize = p.density === "comfortable" ? 16 : d.fontSize;`

Accounts saved before text size existed only have the density.

## weekly-recap.ts

### `start: string;`

empty for the running week

## whats-new.ts

### `export async function getAdminWhatsNewEntries(): Promise<WhatsNewEntry[]> {`

Published entries for the /platform/whats-new admin editor's live preview context.

## wiki.ts

### `export function resolvePageIdFromPath(tree: WikiPageTreeNode[], path: string[]): string...`

Resolves a `[...path]` URL segment chain (page slugs from the space root)
against an already-fetched tree to the target page ID — avoids a dedicated
"resolve by path" backend endpoint. Returns null if the path doesn't match.
