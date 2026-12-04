# frontend/lib

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## access-requests.ts

### `export interface AccessRequest {`

One row of the backend's access_requests queue (internal/accessrequests).

## accounts.ts

### `export interface DeviceAccount {`

One signed-in account linked to this browser (GET /api/auth/accounts).

### `export const MAX_DEVICE_ACCOUNTS = 5;`

Mirrors the backend cap (auth.MaxDeviceAccounts).

### `export const ADD_ACCOUNT_PARAM = "add";`

Query flag on /login and the OAuth start URLs: add an account instead of redirecting a signed-in user away.

### `export const ACCOUNT_MISMATCH_MESSAGE = "You switched accounts in another tab. Reload t...`

Body of the backend's 409 when X-Account-Id no longer matches the session (middleware.AccountMismatchMessage).

## branding-context.tsx

### `export interface Branding {`

─────────────────────────────────────────────
Provider — placed once in app/layout.tsx next to TerminologyProvider.
Root layout (server) resolves the current org's name/logo override and
passes it here as props; BrandMark (and anything else showing the
product's identity) reads it through useBranding instead of hardcoding
"MindForge".
─────────────────────────────────────────────

### `export function useBranding(): Branding {`

Org-overridden product name/logo, falling back to the MindForge defaults.

## captcha.ts

### `export const CAPTCHA_FORM_FIELD = "captchaToken";`

FormData key the client forms use to hand the Turnstile token to server actions.

### `export const CAPTCHA_TOKEN_HEADER = "X-Captcha-Token";`

Backend request headers (see kit captcha.TokenHeader / BypassHeader).

## change-requests.ts

### `export interface ChangeRequest {`

A gated org change awaiting (or past) platform review. Mirrors the backend change-request envelope.

### `export interface GatedState {`

Result of a form action that may be routed through platform approval.

### `export function toGatedState(result: ActionResult<unknown>, fallbackError: string): Gat...`

Maps a gated backend call onto what the user should see: 200 applied the
change, 202 queued a change request, 409 means an identical one is already
waiting. Anything else is a real error.

### `export function summarizeChangeRequest(cr: Pick<ChangeRequest, "kind" | "payload">): st...`

One-line plain-English description of what the request would change.

## constants.ts

### `import ROUTES from "@/lib/routes";`

─────────────────────────────────────────────
App-wide constants & option lists.
Never define these inside a component.
Import the *_OPTIONS arrays as `options` props.
─────────────────────────────────────────────

### `export const DEFAULT_LANDING_PAGE_OPTIONS = [`

Sidebar/mobile-nav logo click destination and post-login/app-open landing, user-configurable in Settings >
Profile > Preferences. Mirrors backend/internal/profile/models.go's
ValidDefaultLandingPages and the user_profiles_default_landing_page_check
DB constraint — keep all three in sync. Restricted to routes with no
feature/permission gate (lib/nav.ts's ALL_NAV_ITEMS) so the chosen page is
always reachable regardless of the user's org features or RBAC permissions.

### `export const LAST_PAGE_COOKIE = "last_page";`

Cookie the proxy keeps current with the last app page viewed; read by the
ROUTES.LAST_VISITED route handler.

### `export const GUEST_SHELL_HEADER = "x-mf-guest-shell";`

Request header the proxy sets on signed-out /paths pages so the layout renders the public shell.

### `export const SIGNED_IN_REDIRECT_PATHS: ReadonlySet<string> = new Set([ROUTES.HOME, ROUT...`

Public entry pages that bounce a signed-in user straight to their landing page. They must never be remembered as
the "last page": /last-visited would send the user there and the page would send them back, looping forever.

### `export const LAST_PAGE_SYNC_COOKIE = "last_page_sync";`

Epoch-ms of the last DB sync of that page; throttles the cross-device write.

### `export const ACTIVE_LAB_PILL_COPY = {`

─────────────────────────────────────────────
Floating running-lab pill shown outside the lab's own page (components/labs/active-labs-bar.tsx).

### `export const BROWSE_MORE_COPY = {`

Closing card of My Courses (components/courses/browse-more-card.tsx).

### `export const COURSE_CARD_HOVER_DELAY_MS = 500`

Learner archive / unenroll copy (components/courses/course-actions-menu.tsx, archived list).
Hover time before an enrolled course card opens its enlarged popover.

### `export const COURSE_CARD_LEAVE_DELAY_MS = 200`

Grace period after the pointer leaves, so a slip off the edge does not snap the popover shut.

### `basicDescription:   (difficulty: string, tags: string[]) =>`

Shown in the card's hover panel for a course that has no description of its own.

### `export const DURATION_UNIT_OPTIONS = [`

Units a path's duration can be entered in; days per unit is in lib/paths/duration.ts.

### `const ORG_MEMBER_STATUS = {`

─────────────────────────────────────────────

### `const CODE_LANGUAGE = {`

─────────────────────────────────────────────
─────────────────────────────────────────────

### `const USER_ROLE = {`

─────────────────────────────────────────────
─────────────────────────────────────────────
─────────────────────────────────────────────
─────────────────────────────────────────────
─────────────────────────────────────────────
─────────────────────────────────────────────

### `export const QUESTION_TYPE = {`

─────────────────────────────────────────────
Assessment & Evaluation domain (mirrors backend enums)
─────────────────────────────────────────────

### `export const WHATS_NEW_ICON = {`

─────────────────────────────────────────────
Mirrors whats_new_entries_icon_check (backend/db/migrations/032_whats_new.sql)
and AllowedIcons (backend/internal/whatsnew/models.go) — the fixed icon set
WHATS_NEW_ICON_MAP (lib/whats-new.ts) can render, so an admin can't pick an
icon the sidebar panel doesn't ship.

### `export const ASSESSMENT_MANUAL_STATUS_OPTIONS = [`

Subset of statuses the backend accepts on the generic manual status-move
endpoint (POST /api/assessments/{id}/status — see the `allowed` map in
handler_assessment.go SetAssessmentStatus). "published" and "scheduled"
are deliberately excluded — those only happen via the dedicated /publish
flow, never a manual status move.

### `const EXPERIENCE_LEVEL = {`

─────────────────────────────────────────────

### `const SKILL_LEVEL = {`

─────────────────────────────────────────────

### `export const ROADMAP_LIMITS = {`

Server limits on the roadmap generate request (backend paths.GenerateRequest); the form mirrors them.

### `const LEARNING_STYLE = {`

─────────────────────────────────────────────

### `const LEARNING_GOAL = {`

─────────────────────────────────────────────

### `const LEARNING_DOMAIN = {`

─────────────────────────────────────────────

### `const MODULE_CONTENT_TYPE = {`

─────────────────────────────────────────────
─────────────────────────────────────────────
Course content module types (Phase 5)
─────────────────────────────────────────────

### `const COURSE_DIFFICULTY = {`

─────────────────────────────────────────────

### `export const PRACTICE_CATEGORY_OPTIONS = [`

─────────────────────────────────────────────
Practice / AI Interview Prep (Phase 8)
─────────────────────────────────────────────

### `export const MENTOR_REPORT_REASON = {`

─────────────────────────────────────────────
─────────────────────────────────────────────
Mentoring — tickets, reports, ratings
─────────────────────────────────────────────

### `export const WARM_POOL_MODE = {`

─────────────────────────────────────────────
Reported by the backend's warm-pool reconciler, never selected by a user:
pool sizing is automatic, with `fixed`/`off` reachable only through the
operator's LABS_WARM_POOL_OVERRIDES. No options list here for that reason.

### `export const ORG_TYPE = {`

─────────────────────────────────────────────

### `export const SUGGESTED_SKILLS = [`

─────────────────────────────────────────────

### `export const RECAP_PROMPT_COPY = {`

─────────────────────────────────────────────
Copy for the one-time recap-email prompt shown after a first enrollment (components/layout/recap-opt-in-dialog.tsx).

### `export const REVISION_MAX_STEPS = 10;`

Path revision schedule: an ordered list of step lengths in days (after the solve, then after
each revision). Mirrors backend/internal/paths/schedule.go — keep both in sync.

### `export const REVISION_PRESETS: readonly { label: string; days: readonly number[] }[] = [`

Ready-made schedules offered in the path's revision settings; the first is the default.

### `export const SRS_SOURCE_LABEL: Record<string, string> = {`

─────────────────────────────────────────────
Spaced revision (/review): card source chips (srs_cards.source_type), the
session-length estimate and the highlight-to-queue confirmation.

### `const PROJECT_VISIBILITY = {`

─────────────────────────────────────────────
GitLab project assignments & teams (Batch 2 — mirrors backend/internal/
gitlab/models.go's constants; keep both in sync).
─────────────────────────────────────────────

### `export const PROVISION_FAILED = "failed";`

ProjectTeam.provision_status value that allows a re-provision.

### `export const PROVISION_VARIANT: Record<string, "default" | "secondary" | "destructive" ...`

Badge variant per ProjectTeam.provision_status — shared by every surface
that renders a team's provisioning state (project workspace list)
so the color mapping only needs to be right in one place.

### `export const CHECKPOINT_KIND_LABEL: Record<string, string> = {`

project_checkpoints.kind label + select-field options (Batch 7 / Phase B) —
mirrors backend/internal/gitlab/models.go's CheckpointKind* constants.

### `export const CHECKPOINT_STATUS_LABEL: Record<string, string> = {`

project_team_checkpoints.status / ci_status label + badge-variant maps —
mirrors backend/internal/gitlab/models.go's Batch 5 constants. Shared by
checkpoint-submissions.tsx (staff) and any student-facing surface so the
color/label mapping stays in one place.

### `export const ORIGINALITY_STATUS_LABEL: Record<string, string> = {`

Batch 6: originality report status + capstone handoff label/variant maps —
mirrors backend/internal/gitlab/models.go's OriginalityStatus*/HandoffStatus*
constants. Both lifecycles share the same four states, but stay separate
maps since they describe unrelated jobs (a table shared by coincidence
would drift the moment one gains a state the other doesn't).

### `export const HANDOFF_MODE_OPTIONS = [`

Fork pre-selected for multi-member teams, transfer for solo teams (per
kind-herding-cookie.md §0.5) — TeamHandoffDialog picks the default, this is
just the option list/labels.

### `export const WEEKDAY_OPTIONS = [`

─────────────────────────────────────────────
Mentor session booking — weekday labels (0 = Sunday … 6 = Saturday,
matching Go's time.Weekday and AvailabilityRule.weekday) + the slot-length
choices offered on both the weekly editor and one-off overrides.
─────────────────────────────────────────────

### `const NOTE_COLOR = {`

─────────────────────────────────────────────
Focus Wall — sticky-note color + category (mirrors backend/internal/
focuswall/models.go's Color/Category constants and the focus_wall_notes
CHECK constraints; keep all three in sync).
─────────────────────────────────────────────

### `const HABIT_COLOR = {`

Habit tracker's per-habit color. Fixed 8-hue categorical set (not free-form
hex) so every combination stays CVD-safe — see the `--habit-*` tokens and
`bg-habit-*`/`fill-habit-*` utilities in globals.css. Order matches the
backend's ColorPalette (habit/models.go), which is also the default
rotation a new habit is assigned.

### `export const TICKET_KIND = {`

─────────────────────────────────────────────
Tickets — shared support + mentorship ticket lifecycle
(backend/internal/tickets; kind=support|mentorship)
─────────────────────────────────────────────

### `const TICKET_STATUS = {`

Union of both kinds' status vocabularies — in_progress/resolved are
support-only, assigned is mentorship-only (mirrors tickets.IsValidStatus).

### `const TICKET_CATEGORY = {`

Category/priority — support tickets only.

### `export const DNS_VERIFICATION_LABEL = "_mindforge-verification";`

Org domain verification: the TXT record an org publishes at
`${DNS_VERIFICATION_LABEL}.<domain>`. Mirrors backend orgs.DNSVerificationLabel.

### `export const PLACEHOLDER_DOMAIN = "mindforge.test";`

Domain used for sample addresses and URLs in form placeholders and hints.

### `export const ANALYTICS_DEFAULT_DAYS = 30;`

Instructor & org analytics. Defaults mirror the backend query defaults.

### `export const DEBUG_UI_MODE = {`

Workspace a debug lab renders, picked per organization (Org settings > Labs).
Mirrors labs.DebugUIOld/DebugUINew in backend/internal/labs/mission.go; the
backend resolves it per session (GET /sessions/:id -> lab_ui) and defaults to old.

### `export const LANGUAGE_OPTIONS = [`

Notification preference labels (Settings > Profile > Preferences).

### `export const UI_ACCENT_OPTIONS = [`

─────────────────────────────────────────────
Interface preferences (Settings → Appearance); mirror user_profiles.ui_* columns
─────────────────────────────────────────────
Named accents and ready-made colours; a custom #rrggbb is also allowed (see lib/ui-accent.ts).

### `export const UI_FONT_SIZE_MIN = 12;`

Interface text size in px (the root font size; every rem scales with it).

### `export const UI_FONT_SIZE_PRESETS = [`

Text size presets: the old "compact" and "comfortable" densities.

### `type UiAccent = string;`

"ink", "amber" or a custom lowercase #rrggbb.

### `export const FOCUS_IN_PROGRESS_LIMIT = 3;`

Courses, roadmaps and practice lists a learner can have in progress before starting another
asks "add one more?". Not a cap: the learner can always continue. Tune from completion data.

### `export const PATH_ITEM_LIMITS = {`

Path item planning (day / cue / minutes). Mirrors the backend limits in backend/internal/paths; the server is authoritative.

### `dayOffsetMax: 1095,`

Largest day_offset; the UI shows offset + 1 as "Day N".

### `export const PATH_ITEM_TYPE_OPTIONS = [`

What a path item is; the API's item_type values.

### `export const PATH_SOLVED_ELSEWHERE = {`

A problem done on another sheet but not confirmed on this one: shown unticked, one click confirms it here.

### `export const LEARNING_LIMITS = {`

Soft limits of the day-by-day plan: they warn, they never block.

### `export const BRAND_LOADER_COPY = {`

Brand loader copy. The 300 ms show-delay lives in globals.css (.brand-loader).

## content-approval.ts

### `export const APPROVAL_COMMENT_MAX = 1000;`

Backend bound on an approval or rejection comment (contentrelease.MaxApprovalCommentBytes).

### `export interface PendingApproval {`

A verified release waiting for an approver (GET /api/orgs/{id}/content/approvals/pending).

### `export const shortId = (value: string): string => value.replace(/^sha256:/, "").slice(0...`

First characters of a digest or id, enough to tell releases apart.

## csp.ts

### `const RAZORPAY_ORIGINS = "https://api.razorpay.com https://checkout.razorpay.com https:...`

The lab IDE and app preview are iframes served by labproxy: its own origin plus the
per-session preview subdomains (p<port>-<session>.<preview domain>), hence the wildcard.
Razorpay Checkout.js opens its modal as an iframe from api.razorpay.com and posts
telemetry to lumberjack; the script itself is trusted via the nonce + strict-dynamic.

### `function buildLabConnectSource(): string {`

The lab terminal opens a WebSocket straight to labproxy (hooks/use-lab-terminal.ts),
so connect-src needs that one origin rather than every ws:/wss: host. The IDE's
reachability probe (hooks/use-ide-frame-load.ts) is a fetch to a preview URL that
redirects to the per-session subdomain, so connect-src also needs the frame origins.

### `export function buildCsp(nonce: string): string {`

Per-request Content-Security-Policy. Scripts run only with this request's nonce
('strict-dynamic' extends trust to scripts those load), so no 'unsafe-inline'.

### `'script-src 'self' 'nonce-${nonce}' 'strict-dynamic' 'wasm-unsafe-eval' ${TURNSTILE_ORI...`

'wasm-unsafe-eval' allows WebAssembly.instantiate only (in-browser runtimes), not JS eval;
unsafe-eval is dev-only (React/Turbopack debugging).

### `"style-src 'self' 'unsafe-inline'",`

unsafe-inline required by Tailwind CSS-in-JS + shadcn

### `["img-src 'self' data: blob: https://avatars.githubusercontent.com https://lh3.googleus...`

Allow avatars from OAuth providers + data URIs + blob URLs (canvas export) + user-uploaded media (MinIO/S3) + CNCF brand assets for seeded dev course covers + GitHub-hosted lesson screenshots (markdown-authored course content)

### `"font-src 'self' data:",`

data: for Monaco, whose stylesheet embeds its icon font (folding arrows, find and suggest widgets)

### `["connect-src 'self'", TURNSTILE_ORIGIN, RAZORPAY_ORIGINS, apiUrl, buildLabConnectSourc...`

labproxy WebSocket for the lab terminal

### `"worker-src 'self' blob:",`

Worker required by Monaco Editor

### `['frame-src https://www.youtube-nocookie.com ${TURNSTILE_ORIGIN} ${RAZORPAY_ORIGINS}', ...`

YouTube block embeds (course content + wizard preview) — youtube-nocookie only

## currency-context.tsx

### `const CurrencyContext = createContext<string>("INR");`

─────────────────────────────────────────────
Provider — placed once in app/layout.tsx next to TerminologyProvider.
Root layout (server) resolves the deployment's PAYMENTS_CURRENCY and passes
it here, so no client component has to fetch it or assume a symbol.
─────────────────────────────────────────────
Matches the backend's PAYMENTS_CURRENCY default; only reached by a client
component rendered outside the root layout's provider.

### `export function useCurrency(): string {`

The ISO-4217 code every *_cents amount from the API is denominated in.

### `export function useMoney(): (minorUnits: number) => string {`

Formats a minor-unit amount in the deployment's currency — `money(1999)`.

## debounced-saver.test.ts

### `release();`

typed while the first request is out

## debounced-saver.ts

### `export type SendChanges<T> = (changes: Partial<T>) => Promise<{ ok: boolean; error?: st...`

Sends one merged set of changes; resolves with whether the server saved them.

### `delayMs?: number;`

Quiet time after the last change before it is sent.

### `maxWaitMs?: number;`

The longest the first change waits, however busy the user keeps it.

### `onError?: (message: string, failed: Partial<T>) => void;`

A send was rejected; the saver forgets what it believed was saved. `failed` is what that request held.

### `export class DebouncedSaver<T extends object> {`

Saves a settings-like record with the fewest requests: changes made in quick succession are merged (the last
value of each field wins) and sent once after a quiet moment, a field that already holds the value is not
sent at all, and only one request is in flight at a time. Fields not in a change are left as they were on
the server, so it suits a partial `PUT`.

### `queue(changes: Partial<T>, saved: Partial<T> = {}): void {`

Queues `changes`. `saved` is what the server is known to hold (e.g. from the page load): a field equal to
it, or to what this saver last sent, is dropped, and a change back to that value cancels a queued one.

### `flush(): Promise<void> {`

Sends what is queued now; resolves when it and any request already on its way are settled.

### `flushWhenHidden(): () => void {`

Flushes whenever the page is hidden (tab switch, close, navigating away), since a hidden page may not get
another chance to send what is waiting. Returns the unsubscribe, so it fits a `useEffect`. Browser only.

### `this.sent = {};`

Not saved: the server's value is unknown again, so the next change is sent whatever it is.

### `this.options.onError?.(result.error ?? "Couldn't save your changes.", changes);`

Changes queued while it was in flight are separate edits: they still go out.

## design-library.ts

### `const SHAPES: { name: string; color: string }[] = [`

Pre-made, labeled system-design components for the whiteboard's Library
panel — drag one onto the canvas the same way the reference product's
"Client / Server / API Gateway / Load Balancer / DB / Cache / Queue /
Message Queue / CDN" shelf works. Built via Excalidraw's own
convertToExcalidrawElements skeleton helper rather than hand-authoring
every element field (ids, seeds, versions, bound-text linkage, ...).
DATA-ONLY palette: these hex values are canvas stroke/fill data passed to
Excalidraw element payloads, never Tailwind classes or CSS — they do not
participate in the app theme (light/dark) by design, same as Excalidraw's
own default stroke palette. Mapped 1:1 to --habit-* categorical tokens
(validated CVD-safe order in globals.css) so canvas hues stay consistent
with the habit tracker when rendered side-by-side.

## design.ts

### `export interface DesignScene {`

Mirrors backend/internal/systemdesign/models.go Scene — round-tripped
verbatim through the API, so the element/appState types come straight
from Excalidraw rather than being redeclared here.

## editor-echo.ts

### `export class EditorEcho {`

Tells the editor's own typing, coming back through React, apart from a change made elsewhere
(reset, loaded submission). The first can arrive a keystroke late; writing it into the editor
would undo the newer keystrokes and throw the cursor to the end of the file.

### `typed(value: string): void {`

The editor produced this value.

### `isExternal(value: string): boolean {`

Whether the editor must be overwritten with a value the parent just passed in.

### `this.pending = at === -1 ? [] : this.pending.slice(at + 1);`

React may skip renders, so everything typed before the echoed value is settled too.

## feature-context.tsx

### `interface FeatureFlagContextValue {`

─────────────────────────────────────────────
Context shape
entitlements — flat set of features the user can actually USE,
resolved by the backend from plan + add-ons.
Frontend NEVER re-derives this from a plan tier.
orgFeatures  — features the org has enabled (org-level toggle).
A feature can be in orgFeatures but not in entitlements
(e.g., org has wiki enabled but user's plan doesn't include it).
lockedInfo   — for each feature NOT in entitlements, the backend
tells us HOW to unlock it (plan upgrade / add-on / both).
Drives lock overlay CTAs without hardcoding plan names.
─────────────────────────────────────────────

### `interface FeatureFlagProviderProps {`

─────────────────────────────────────────────
Provider — placed once in app/layout.tsx.
Root layout (server) fetches org config + user
entitlements, passes here as props.
─────────────────────────────────────────────

### `export function useIsOrgFeatureEnabled(feature: Feature): boolean {`

─────────────────────────────────────────────
Hooks — for client components only.
Server components call lib/server/features.ts directly.
─────────────────────────────────────────────
Is this feature enabled for the org at all?

### `export function useIsEntitled(feature: Feature): boolean {`

Does this user have an entitlement for this feature?
Entitlements are resolved server-side from plan + add-ons.
This is the primary access check — never compare plan tier directly.

### `export function useLockedInfo(feature: Feature): LockedFeatureInfo | undefined {`

How to unlock a feature the user doesn't currently have.

### `export function useFeatureFlags() {`

Full context — use when you need multiple values.

## feature-groups.ts

### `export interface FeatureGroup {`

Mirrors backend features.Group / features.GroupMember.

### `available_features: string[];`

Keys enforced on pages, API and MCP, so a group can restrict them.

## features.ts

### `export const FEATURES = {`

─────────────────────────────────────────────
FEATURE KEYS
Typed constants for every feature the platform has.
Never use raw strings — always FEATURES.X.
─────────────────────────────────────────────

### `SOCIAL_AUTH:       'social_auth',`

Auth methods

### `CODING_PROBLEMS:   'coding_problems',`

Core learning

### `MENTORS:           'mentors',`

Collaboration

### `SYSTEM_DESIGN:     'system_design',`

Advanced tools

### `PAYMENTS:          'payments',`

Platform

### `COURSES:           'courses',`

Phase 5–8

### `WHAT_NOW:          'what_now',`

Personal — no org/plan concept, gated by direct per-user grant

### `REVISION_DIGEST:   'revision_digest',`

Nightly AI revision digest — per-user opt-in beta via direct permission
grant, same shape as WHAT_NOW above (no unlock path to advertise).

### `GITLAB_INTEGRATION: 'gitlab_integration',`

GitLab integration — inert until an org admin connects an installation

### `AI_CONNECTOR: 'ai_connector',`

AI Connector (MCP) — org-admin togglable, defaults on

### `SESSION_BOOKING: 'session_booking',`

Mentor session booking — org-admin togglable, defaults on. What a
student may do with it is bounded by their credit balance and the org's
booking policy, not by an entitlement.

### `LESSON_COMPILER_BOTTOM_DOCK: 'lesson_compiler_bottom_dock',`

Lesson compiler bottom-dock — code-level toggle (see alwaysOrgEnabled in
backend/internal/features/service.go), no admin UI yet

### `PATH_LIST_VIEW: 'path_list_view',`

The list view of a path — default OFF (the table is the default view); a platform admin turns it on per org.

### `MULTI_ACCOUNT: 'multi_account',`

Multi-account switcher — org-admin togglable, defaults on. Enforced on
POST /api/auth/accounts/switch; removing an account stays available.

### `type UnlockVia = 'plan' | 'addon' | 'plan_or_addon';`

─────────────────────────────────────────────
PLAN TIERS
Used for display (billing page, upgrade prompts)
and by the BACKEND to resolve entitlements.
Frontend components NEVER compare plan tier
to decide if a feature is accessible.
─────────────────────────────────────────────
─────────────────────────────────────────────
PLAN TIER DISPLAY
UI-only — there is no plan/entitlement/payment
backend yet (every feature is currently free for
every org, see internal/features/service.go).
Pro/Enterprise are presentational placeholders,
not tied to any real feature gate or price.
─────────────────────────────────────────────
─────────────────────────────────────────────
LOCKED FEATURE INFO
The backend tells the frontend HOW to unlock
each feature the user currently can't access.
The frontend shows the right CTA without
knowing whether it's a plan upgrade or add-on.
─────────────────────────────────────────────

### `cta_label:     string;`

Human-readable label for the upgrade/add-on button

### `reason:        string;`

Short reason shown in the lock overlay

### `export const FEATURE_META: Record<Feature, { label: string; description: string }> = {`

─────────────────────────────────────────────
FEATURE DISPLAY METADATA
Names and descriptions used in lock overlays
and billing pages. The single source for labels.
─────────────────────────────────────────────

## labs.ts

### `type SessionEndReason = 'time_limit' | 'idle_timeout' | 'no_capacity'`

Set only by the lab.expire_sessions background job — distinguishes an
automatic reaper termination from a normal user-driven end/completion
(which leaves the session's end_reason null).

### `grader: LabTaskGrader`

'script' tasks are graded by Check; 'writeup_review' tasks by submitting
a write-up (no hints, no Check).

### `language: LabCodeLanguage | null`

Authoritative language for "code" type labs; null for other lab types.
The editor locks to this value instead of offering an independent
language switcher that can drift from what the tasks actually verify.

### `preview_port: number`

Container port of the lab's running app; 0 = no live preview pane.

### `has_run_script: boolean`

Whether the lab has an instructor-authored sample-test script (sandbox
Run button). The script body itself never reaches the client.

### `has_cluster: boolean`

Whether the lab's environment image bundles kubectl/a cluster — gates
the Resources tab and the file editor's Validate button, both
meaningless on a plain container (e.g. mindforge/lab-docker).

### `export interface LabPort {`

One listening TCP port detected inside the session container.

### `process_name?: string`

Best-effort process name (e.g. "node", "postgres") resolved server-side
via a /proc fd inode walk; empty when the owning process couldn't be
identified.

### `export interface LabRunResult {`

Response of POST /sessions/:id/run — raw sample-test output.

### `stdout?: string`

Failure hint context (verification scripts echo hints to stdout).

### `export interface LabSubmitResult {`

Response of POST /sessions/:id/submit — batch hidden-test outcome.

### `export interface HintResult {`

Response of POST /sessions/:id/tasks/:taskId/hint. hint_penalty_pct
mirrors the lab's own (Lab.hint_penalty_pct) — included per-response so
the hint drawer's warning never needs a second prop plumbed down just for
this.

### `task_version_id: string`

The task version this session is pinned to (a later republish does not change it).

### `provision_error?: string | null`

Student-safe explanation; trust it only when end_reason is 'no_capacity' (other failures carry internal detail).

### `variant_key?: string | null`

Set only for composed lab kinds (e.g. debug) once a scenario variant is picked.

### `module_id?: string | null`

The course module that launched the session; absent for a standalone start.

### `required_passed_at?: string | null`

Set once every required task passed but the session awaits Finish
(kinds with the 'finish' completion policy).

### `mission_started_at?: string | null`

When the student pressed Start on the mission briefing; null while the
briefing is still showing. Always set outside mission mode.

### `interface DebugSessionBlock {`

Student-safe workspace block of a "debug" lab (GET /sessions/:id) — never
the root cause, fix or rubric.

### `export interface LabKindBlocks {`

Kind-specific blocks GET /sessions/:id returns, keyed by lab_type. A new
lab kind adds one optional entry here.

### `lab_ui?: DebugUiMode`

The org's debug workspace mode, resolved server-side; only on kind labs.

### `type LabCatalogStatus = 'not_started' | 'in_progress' | 'completed'`

One catalog row (GET /api/labs/catalog) — the caller's best status included.

### `best_score: number | null`

Highest score over completed attempts; null when never passed.

### `export const LAB_CHECK_CLIENT_TIMEOUT_MS = 310_000`

Longest a Check may stay pending client-side: the backend's 5-minute batch
deadline (maxSubmitAllDuration) plus slack. Past it the UI shows a retryable error.

### `export const LAB_ERROR_CODES = {`

Machine-readable error codes from the API error envelope ({"error","code"}).
Mirrors the Go constants in backend/internal/labs/codes.go — keep in sync.

### `export function isLabSessionAlreadyEnded(code: string | undefined): boolean {`

The session already reached a terminal state (e.g. an auto-expiry job won
the race against the client's end request, or the user ended it from a
different surface). It is ended either way, so callers treat this as
success, not an error.

### `export function isLabSessionGone(code: string | undefined): boolean {`

The session no longer exists as a live one (ended elsewhere, expired, killed): a terminal reconnect can never succeed.

### `export function isLabCompletedAtDeadline(code: string | undefined): boolean {`

A request noticed the hard deadline and the lab closed as completed
(required tasks had passed): the lab succeeded, time just ran out.

### `export function isLabSessionExpired(code: string | undefined): boolean {`

The session hit its deadline and closed without completing.

### `export function isLabSessionActive(status: SessionStatus): boolean {`

A session is "live" (occupying a workspace) while running or paused —
provisioning/completed/expired/failed/terminated all mean no active UI.

## legal-constants.ts

### `export const PRIVACY_LAST_UPDATED = "October 28, 2026";`

Facts the legal pages state about how MindForge handles data. Keep these in
sync with the code and hosting config (k8s/chart/mindforge/values-ideapad.yaml,
docs/public-domain.md, docs/ai-connector.md, docs/captures.md), not with
marketing copy.

### `export const PROJECT_DISCLAIMER =`

Shown in the site footer, the Terms and the Contact page.

### `export function grievanceContact(): { name: string; email: string } | null {`

Where users send privacy complaints. Read on the server at render time.

### `export function securityContactEmail(): string | null {`

Security reports go here. Read on the server at render time.

### `export function dpaContactEmail(): string | null {`

Data processing agreement requests from organizations go here.

### `export function supportContactEmail(): string | null {`

General help with accounts, courses and billing. Read on the server at render time.

## money.ts

### `function minorUnitFactor(fmt: Intl.NumberFormat): number {`

Money formatting. Every amount the API returns is in the currency's *minor
unit* (cents for USD, paise for INR, yen for JPY) — the `_cents` suffix on
the API fields is historical, not a claim that a hundredth always exists.
Which is why nothing here divides by 100: JPY and KRW have no minor unit at
all, and dividing ¥1000 by 100 would price a course at ¥10. Intl already
knows each currency's exponent, so the divisor is derived from it.
Minor units per major unit for a currency — 100 for USD, 1 for JPY.

### `export function formatMoney(minorUnits: number, currency: string, locale?: string): str...`

Formats a minor-unit amount in the given ISO-4217 currency, localized to the
viewer. `currency` comes from the server (see lib/server/payments.ts) — never
hardcode a symbol at a call site, since the deployment's currency is a
PAYMENTS_CURRENCY setting, not a constant.

### `export function toMinorUnits(majorUnits: number, currency: string, locale?: string): nu...`

Converts a major-unit amount an admin typed (₹499, not 49900) into the
minor-unit integer the API stores — the input-side inverse of formatMoney.
Never hand-roll `* 100`: JPY/KRW have no minor unit, so the exponent must
come from Intl the same way formatMoney derives it.

### `export function toMajorUnits(minorUnits: number, currency: string, locale?: string): nu...`

The inverse convenience — pre-fills an edit form with the major-unit value.

## nav.test.ts

### `const ROLES = {`

Copied from backend/internal/authz/testdata/role_matrix.golden.json (the
authoritative role matrix). Re-copy when that file changes.

### `expect(l).toEqual(expect.arrayContaining(["Paths", "Revision", "Saved Highlights", "Wor...`

Labs is author-only (ACCESS.LABS) and intentionally absent for members.

### `for (const tool of ["Revision", "Diary", "Captures", "Saved Highlights", "Algorithm Vis...`

Labs is intentionally visible: courses.edit also opens the labs catalog.

### `expect(listed(true, false, false)).toBe(false); // turned off for this member`

off for the org

### `expect(listed(true, false, true)).toBe(true); // upgrade badge`

turned off for this member

### `expect(listed(true, true, false)).toBe(true);`

upgrade badge

### `const hrefs = groups.flatMap((g) => g.items.filter((i) => !i.hideForPermission).map((i)...`

Items with hideForPermission are mutually exclusive with their twin (none today).

## nav.ts

### `interface NavItem {`

─────────────────────────────────────────────
Nav item shape
`feature`          — if present, item is wrapped in <AccessGate> automatically.
`requiredPermission` — RBAC permission code(s); item hidden unless the user
holds it. An array is an any-of check (e.g. a hub
entry that should show if the user can reach any one
of the pages it links to).
`hideForPermission`  — inverse of the above; item hidden if user holds it (or,
for an array, ANY of them) — e.g. the learner-facing
mentor directory is hidden from instructors, mentors
and admins, who have their own mentoring surfaces.
`hub`              — entry point to a hub page: visible only if at least one
of the hub's own items is visible to the user.
`coveredBy`        — hidden while that item is listed, because its page links to this one.
`mode`             — how to gate: badge (show with badge), hide (remove entirely).
`hideFromBottomNav` — item stays in the sidebar/drawer but never occupies
one of the 4 mobile bottom-nav slots (e.g. Help &
Support — reachable via the Menu drawer instead).
─────────────────────────────────────────────

### `description?:        string;`

One line shown under the title in the top-bar menus.

### `export const SETTINGS_NAV: NavGroup[] = [`

─────────────────────────────────────────────
SETTINGS SIDEBAR
─────────────────────────────────────────────

### `{ label: "Billing",      href: ROUTES.BILLING,               icon: CreditCard, exact: t...`

public: every signed-in user sees their own plan, entitlements and usage.

### `export const ALL_NAV_ITEMS: Record<string, NavItem> = {`

─────────────────────────────────────────────
ALL NAV ITEMS — permission-keyed catalogue
The sidebar renders items from this map filtered by the current user's
effective RBAC permissions. No role names ever appear here.
The backend returns permission codes; the frontend renders only items
whose requiredPermission is in that set.
─────────────────────────────────────────────

### `dashboard: {`

public: every signed-in user lands here; it only shows what they can access.

### `hideForPermission:  [`

Learner directory only: instructors, mentors and admins have their own
mentoring surfaces.

### `support: {`

public: every signed-in user can raise a ticket.

### `coveredBy:           () => ALL_NAV_ITEMS.interview_prep,`

Reached through the Interview hub's Experiences tab for anyone who has that hub.

### `instructor_assessments: {`

system_design / interview_board / load_test nav items removed: those
routes (/design, /interview, /load-test) have no page.tsx yet. Re-add
once each ships. FEATURES.SYSTEM_DESIGN etc. stay defined — still used
by the in-course design canvas (components/courses/design-canvas.tsx).

### `groups: {`

One entry for the whole Groups area (rosters, courses, assessments,
projects). Mentors reach the same page as managers, scoped to the groups
they mentor; the Projects half is a switcher inside the area, not a nav item.

### `workspaces: {`

Gated on projects.view, not projects.create: creating a workspace needs
create, but anyone who can view can be invited into someone else's
workspace — the create button on /workspaces is what's gated on create.

### `tickets: {`

One inbox for mentorship questions and support tickets; /tickets shows
the kinds the viewer's permissions allow.

### `const BATCH_LABEL_HREFS = new Set<string>([ROUTES.GROUPS]);`

─────────────────────────────────────────────
VISIBLE NAV GROUPS — shared filtering logic.
Used by the desktop sidebar, the mobile drawer/bottom-nav and both hub pages
so permission filtering lives in exactly one place.
─────────────────────────────────────────────
Nav items whose label carries the word "Group"/"Groups" — the org-flavored
noun (Class/Cohort/Team depending on org type). A word-boundary replace
(not a full label swap) so prefixed labels like "My Groups" keep their
"My " and become "My Classes". Scoped to the groups item only:
the separate 1:1 mentoring-ticket system (ROUTES.MENTORS directory, and the
per-ticket chat reached from a mentor's profile) is a distinct support
feature, not the class-teacher concept, so it keeps its own wording.

### `function isFeatureListed({ feature, mode }: NavItem, flags: FeatureFlags): boolean {`

Same outcome as requireAccess on the page: an item stays only if its page opens, or offers an unlock.

### `export function filterNavGroups(`

Pure: permission + feature + hub + terminology filtering, then drops empty groups.

### `export function withPlatformGroups(`

Platform groups (owner: all, staff: non-owner-only) sit on a separate axis
from org RBAC, so they are appended after filtering. Used by the sidebar,
mobile nav and tests.

### `const ALL_GROUPS = () => [MAIN_NAV_GROUPS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS].flat();`

Every nav destination the user can reach (sidebar + both hubs), first label
per href wins. Used for breadcrumbs and page search so hub-only pages
(Revision, Journal, Question Bank, ...) resolve like sidebar ones.

### `export const LEARN_HUB_GROUPS: NavGroup[] = [`

─────────────────────────────────────────────
LEARN HUB — every content-type destination (courses, assessments, practice,
wiki, ...) lives behind one sidebar
entry (ALL_NAV_ITEMS.learn_hub → /learn) instead of each having its own
permanent slot. Rendered as cards on that page via useVisibleNavGroups
(frontend/app/(app)/learn/page.tsx), so it's gated exactly like the sidebar.
─────────────────────────────────────────────

### `];`

"Tools" group (System Design, Interview Board, Load Test) removed: those
routes have no page.tsx yet, so the cards 404'd. Re-add once each ships.

### `export const TEACHING_HUB_GROUPS: NavGroup[] = [`

─────────────────────────────────────────────
TEACH HUB — course/lab/assessment authoring, question bank, mentoring and
delivery for the /teach page, reached via the "Instructor" sidebar entry
(ALL_NAV_ITEMS.teach_hub). Groups is also a direct sidebar
link — a roster tool used constantly. Rendered as cards on /teach via
useVisibleNavGroups (frontend/app/(app)/teach/page.tsx).
─────────────────────────────────────────────

## org-settings-nav.ts

### `requiredPermission: string;`

Mirrors the page's own server guard — keep in sync with that page.

### `const ORG_SETTINGS_NAV: OrgSettingsNavItem[] = [`

Domains, Authentication and Integrations decide who gets in and which
credentials the org holds, and Data lets the org take everything out, so only
owners (MANAGE_SECURITY) see them.

### `export const ORG_SETTINGS_ACCESS: readonly string[] = [`

Any-of set the layout guard uses: holding none means no entry is visible.

## pagination.ts

### `export interface Page<T> {`

The API list envelope: GET ...?limit=&cursor= → { items, next_cursor }.
 next_cursor is absent on the last page (backend internal/pagination).

### `export function entriesToPage<T>(envelope: { entries?: T[] | null; next_cursor?: string...`

Some list endpoints (activity, MCP action log) name the array `entries`
 instead of `items`; this puts them in the standard Page shape.

### `export const OFFSET_PAGE_SIZE = 100;`

Page size of the limit/offset lists below.

### `export function offsetPage<T>(items: T[], offset = 0): Page<T> {`

Puts one limit/offset response into the Page shape; the cursor is the next offset.

### `const MAX_PAGE_LIMIT = 200;`

Backend pagination.MaxLimit — the largest page one request can ask for.

### `export function withCursor(path: string, cursor?: string): string {`

Appends ?cursor= (and keeps any existing query) when a cursor is given.

### `export async function fetchAllPages<T>(get: (path: string) => Promise<Page<T>>, path: s...`

Reads every page of a small, bounded collection (a lesson's highlights, an
 org's FAQ list) that the UI renders whole. Unbounded user-generated feeds
 scroll through the UI with useInfinitePage() instead.

## platform-ai-usage.ts

### `export const AI_BUDGET_MAX_USD = 1_000_000;`

Largest monthly budget the API accepts (USD).

### `cost_micros: number;`

USD micro-dollars (1e-6 USD), not paise.

### `export interface AiUsageReport {`

`GET /api/admin/platform/ai-usage`

### `export interface AiUsageOrg extends AiUsageTotals {`

`GET /api/admin/platform/ai-usage/orgs` row.

### `budget_micros: number | null;`

Monthly budget in USD micro-dollars; null = no limit.

### `export function formatUsd(micros: number): string {`

Costs are USD micro-dollars: whole cents above $1, finer below so a cheap call is not shown as $0.00.

### `export function budgetUsedPct(org: Pick<AiUsageOrg, "budget_micros" | "month_spent_micr...`

Share of the monthly budget used, 0 when there is no budget.

## platform-audit.ts

### `interface PlatformAuditRow {`

One row of GET /api/admin/audit-log (platform_audit_logs joined to its actor).

### `export interface PlatformAuditFilters {`

Filters the audit-log page accepts, all optional; names match the backend query params.

## platform-email.ts

### `export const EMAIL_STATUS_OPTIONS = [`

Delivery statuses (mirrors email_log.status), in lifecycle order.

### `export interface PlatformEmail {`

`GET /api/admin/platform/email/log` row.

### `resendable: boolean;`

True for a failed email whose job can be re-queued.

### `export interface EmailSuppression {`

`GET /api/admin/platform/email/suppressions` row.

## platform-nav.ts

### `ownerOnly?: boolean;`

Hidden from platform staff; only the Platform owner sees it.

### `staffHref?: string;`

Where staff land instead of `href` for an item that is owner-only at `href` but has a staff-visible part.

### `const PLATFORM_NAV_GROUPS: PlatformNavGroup[] = [`

Static — the owner sees every item, staff only the non-`ownerOnly` ones.
Unlike the tenant sidebar (lib/nav.ts), there is no per-item RBAC/feature
axis here: the /platform namespace is gated at app/platform/layout.tsx and
each owner-only page repeats its own owner guard.
Highlights (ROUTES.PLATFORM_HIGHLIGHTS) has no row here — it's reached via
the "Confusing Content" tab on the tenant /highlights page (platform staff
only), merged with Saved Highlights into one sidebar entry instead of two.

### `{ label: "Email",           href: ROUTES.PLATFORM_EMAIL,           icon: Mail },`

Delivery log and suppression list: staff answer "did my email arrive?" tickets.

### `{ label: "Organizations",   href: ROUTES.PLATFORM_ORGS,            icon: Building2, own...`

Owner-only: suspend, transfer and delete are owner actions (the API rejects staff).

### `{ label: "Site status", href: ROUTES.PLATFORM_SITE_STATUS, icon: Megaphone, ownerOnly: ...`

Owner-only: maintenance mode stops every learner's writes (the API rejects staff).

### `{ label: "Payments", href: ROUTES.PLATFORM_PAYMENTS, icon: CreditCard, ownerOnly: true },`

Owner-only: refunds move money and replays re-run webhook side effects (the API rejects staff).

### `{ label: "AI usage", href: ROUTES.PLATFORM_AI_USAGE, icon: Cpu },`

Staff read the spend; only the owner sets org budgets (the budget form is hidden for staff, the API rejects them).

### `{ label: "Labs", href: ROUTES.PLATFORM_LABS, icon: FlaskConical, staffHref: ROUTES.PLAT...`

Platform labs + Lab economics share one entry for the owner (tabs in
components/layout/labs-tabs.tsx); staff only get Lab economics.

### `{ label: "Jobs",      href: ROUTES.PLATFORM_JOBS,      icon: Briefcase, ownerOnly: true },`

Jobs + Worker health share one entry; tabs live in app/platform/jobs/layout.tsx.

### `{ label: "Audit log", href: ROUTES.PLATFORM_AUDIT_LOG, icon: ScrollText, ownerOnly: tru...`

Owner-only: the log records staff actions, so staff do not review their own trail.

### `export function platformGroupsFor(user: { platform_role?: string | null }): PlatformNav...`

The platform groups a user may see: the owner gets everything, staff the non-owner-only items.

## platform-orgs.ts

### `export const ORG_DELETION_GRACE_DAYS = 30;`

Days a deleted organization stays restorable (mirrors platformorgs.DeletionGrace).

### `export const ORG_STATUS_OPTIONS = [`

Every status an org can be filtered on, in lifecycle order.

### `export function isOrgBlocked(status: string): boolean {`

An org the platform has blocked: its members cannot use it.

### `export interface PlatformOrgSummary {`

`GET /api/admin/platform/orgs` row.

### `export interface PlatformOrgDetail {`

`GET /api/admin/platform/orgs/{id}`.

## platform-payments.ts

### `export const PURCHASE_STATUS_OPTIONS = [`

Purchase statuses, in lifecycle order (mirrors purchases.status).

### `export function isRefundable(status: string): boolean {`

A purchase an operator may still refund: paid, or a refund that stopped part-way.

### `export interface PlatformPurchase {`

`GET /api/admin/platform/payments/purchases` row. Amounts are minor units (paise).

### `export interface PlatformPaymentEvent {`

One gateway delivery (a `payment_events` row).

### `export interface PlatformPurchaseDetail extends PlatformPurchase {`

`GET /api/admin/platform/payments/purchases/{id}`.

### `export interface RevenueReport {`

`GET /api/admin/platform/payments/revenue`.

### `export interface ReplayResult {`

What a replay leaves the event with: empty `error` means it applied.

### `export function eventState(e: PlatformPaymentEvent): { label: string; variant: "default...`

One-line state of an event, for the webhook tables.

## platform-users.ts

### `export const SESSION_LIMIT_MIN = 1;`

Mirrors auth.MinLoginSessions / auth.MaxLoginSessions in the backend.

### `session_limit_override: number | null;`

null = the user follows their plan's device limit.

### `export function parseSessionLimit(raw: string): number | null | undefined {`

Device-limit input: blank means "use the plan" (null); undefined means invalid.

### `export function capSelection(ids: Iterable<string>): { ids: string[]; capped: boolean } {`

Cap check for the bulk toolbar: the first `USER_BULK_MAX` ids, and whether any were dropped.

### `export interface PlatformUserDetail {`

`GET /api/admin/platform/users/{id}`: the owner's support view of one account.

### `export interface ErasedAccount {`

An account that asked for deletion; erasure is immediate, so only the id and time remain.

## platform.ts

### `export type PlatformRole = "user" | "platform_admin" | "super_admin";`

Platform-tier roles. The DB value `super_admin` is labelled "Platform owner" in the UI.

### `export function isPlatformStaff(user: WithPlatformRole | null | undefined): boolean {`

Staff = platform_admin or the owner.

## public-view.ts

### `interface PublicViewRoute {`

Routes an anonymous visitor may open at the same address a signed-in user gets the app page at. This list is
the single place to open a route: the proxy lets cookie-less visitors through, and the layout gives them the
slim public shell (components/layout/adaptive-shell.tsx). Authorization stays with each page (see
components/shared/viewer-switch.tsx): a page that is not public for the visitor sends them to /login.
`:name` matches one path segment. `except` lists values of the (first) param that belong to a different,
signed-in-only route, e.g. /paths/new is not a path called "new".

### `export function isPublicViewRoute(pathname: string): boolean {`

True when an anonymous visitor may request `pathname` (the page still decides what, if anything, they see).

## review-options.ts

### `export const MCQ_DISTRACTORS = 3;`

Multiple-choice options for a review card: its own answer plus answers of other cards as distractors.

### `export function buildOptions(card: OptionCard, pool: OptionCard[]): string[] | null {`

Returns the card's answer shuffled in among distractors, or null when the other cards
can't supply enough distinct wrong answers (the caller falls back to flashcard mode).
The order is a pure function of the card id, so server and client render the same list.

## routes.ts

### `HOME:                "/",`

Public

### `LOGIN:               "/login",`

Auth

### `ORG_JOIN:            "/orgs/join",`

Invite-email landing pages (links built by backend jobs/handlers).

### `ONBOARDING:          "/onboarding",`

Onboarding

### `DASHBOARD:           "/dashboard",`

Student

### `gitlabPlanningTask:  (section?: string) => (section ? '/gitlab/planning/task/${section}...`

The mobile "Active Task" pane and its section: /gitlab/planning/task[/<section>]

### `learningSubject:     (subject: string) => '/learning/subjects/${encodeURIComponent(subj...`

Subject and concept keys can hold "/", so each is one encoded path segment.

### `JOURNAL:             "/diary/journal",`

The journal is the second view of /diary (diary/layout.tsx switches between them); /journal redirects here.

### `MENTORING:               "/mentoring",`

Mentoring

### `MENTORS:             "/mentors",`

Mentor directory

### `SESSION_CREDITS:          "/sessions/credits",`

Mentor session booking

### `COURSE_NEW:              "/courses/new",`

Courses — "/courses" already serves both students and staff, branching
by permission (see app/(app)/courses/page.tsx)

### `ASSESSMENT_NEW:          "/assessments/new",`

Assessments — "/assessments" now serves both students and staff,
branching by permission (see app/(app)/assessments/page.tsx)

### `QUESTION_BANK:           "/question-bank",`

Question bank

### `GROUPS:                  "/groups",`

Groups (rosters, courses, assessments, projects)

### `WORKSPACES:     "/workspaces",`

Project Workspace — corporate-style project lifecycle (distinct from the
GitLab-assignment PROJECTS_* routes above and the marketplace PROJECTS_*
routes below them).

### `ASSESSMENTS:         "/assessments",`

Assessments — student

### `INTERVIEW_PREP:      "/interview-prep",`

Interview Prep — single entry point for both quick topic drills and a
full job-title/JD-derived scored mock test (see plan_type on PrepPlan)

### `INTERVIEW_PROGRESS:  "/interview/progress",`

Interview practice readiness

### `WIKI:                "/wiki",`

Tools (feature-gated)

### `ALGO_VISUALIZER:     "/algo-visualizer",`

Algorithm Visualizer — personal tool, ungated

### `INTERVIEW_EXP:       "/interview-exp",`

Interview Experiences — crowd-sourced company/position Q&A board.

### `BILLING:             "/billing",`

Platform

### `HIGHLIGHTS:          "/learning/highlights",`

Highlights (AI-assisted text selection + saved revision)

### `SUPPORT:             "/support",`

Support — general-purpose helpdesk tickets. /support is the learner's own
tickets; /support/queue is the staff queue (support.manage).

### `FOCUS_WALL:          "/focus-wall",`

Focus Wall — personal sticky-note corkboard

### `SETTINGS_PROFILE:               "/settings/profile",`

Settings

### `LEGAL_ACCEPT:        "/legal/accept",`

Legal — consent holding page shown when a policy version changes

### `ADMIN_RBAC_ROLES:        "/admin/rbac/roles",`

Admin — RBAC

### `ADMIN_LABS_WARM_POOLS:   "/admin/labs/warm-pools",`

Admin — Labs

### `ADMIN_COUPONS:           "/admin/coupons",`

Admin — Payments

### `ADMIN_CONTENT_REPORTS:   "/admin/content-reports",`

Admin — Moderation

### `PLATFORM_HOME:           "/platform",`

Platform Admin (super_admin console — cross-tenant)

### `ORG_CREATE:              "/org/create",`

Org management

### `course:                   (slug: string)                      => '/courses/${slug}',`

Dynamic builders

### `projectTab:               (groupId: string | null, projectId: string, tab: string): str...`

Group-less (workspace-origin) projects live under /groups/projects/<id>; a null group id picks that space.

### `LABS:                     "/labs",`

Labs

### `LAB_BUILDER:              "/teach/labs",`

Debug lab builder (instructor)

### `hireLanding:              (code: string)                      => '/hire/${code}',`

Hiring / public assessment (no login required)

### `calendarInviteAccept:     (token: string)                     => '/calendar/invite/${to...`

Calendar invite acceptance (no login required)

### `workspace:              (id: string) => '/workspaces/${id}',`

Project Workspace

### `joinWorkspace:          (token: string) => '/join/${token}',`

Public workspace share link (no login required)

### `export function isCourseLearnRoute(pathname: string): boolean {`

True for the course module reader (`/courses/:slug/learn/:moduleId`) — the
one page that hides the product sidebar for a distraction-free read.

### `export function isProctoredAssessmentRoute(pathname: string): boolean {`

True for the proctored assessment-taking flow (`/assessments/:id/take`) —
camera/mic capture and monitoring rules, so no floating global UI (e.g. the
active-lab resume bar) should render on top of it.

### `export function homeHref(landing: string | null | undefined): string {`

Where the brand mark goes: the saved landing page, or the dashboard when none is saved or it is "last visited" (that one only applies when the app opens; as a click target it bounces back to the current page).

## seo.ts

### `export function plainSummary(markdown: string | null | undefined, max = SUMMARY_MAX): s...`

First sentence-ish chunk of a markdown body as plain text, for a meta description.

### `export function pageMeta(title: string, description: string): Metadata {`

Title and description for the page and for its link preview (a page-level openGraph replaces the layout's, so both are set together).

## site-status.ts

### `export type BannerSeverity = "info" | "warn" | "critical";`

Site-wide banner and read-only maintenance switch (backend internal/platformsettings).

### `version: string;`

Changes whenever staff save the banner, so an edit shows it again to people who dismissed it.

### `export interface SiteStatus {`

What every visitor gets: the banner only while inside its window.

### `export interface AdminBanner {`

What the platform owner edits: the banner as saved, even when outside its window.

### `export const BANNER_DISMISSED_COOKIE = "site_banner_dismissed";`

Cookie holding the version of the banner this browser dismissed.

## site.ts

### `export const SITE_URL = (process.env.NEXT_PUBLIC_APP_URL ?? "http://localhost:3002").re...`

The one place that knows the public origin and the brand copy search engines and link previews show.
NEXT_PUBLIC_APP_URL is baked in at build time (https://<domain> for deploys).

## srs-quality.ts

### `export const SRS_QUALITY = {`

SM-2 grades sent to POST /api/srs/review (see backend internal/srs SM2).

## terminology-context.tsx

### `const TerminologyContext = createContext<Terminology>(resolveTerminology(null));`

─────────────────────────────────────────────
Provider — placed once in app/layout.tsx next to FeatureFlagProvider.
Root layout (server) resolves the current org's org_type and passes
it here as a prop; this context does the label lookup once per render.
─────────────────────────────────────────────

### `export function useTerminology(): Terminology {`

Org-flavored words for teacher/class/student — e.g. t.teacher, t.classPlural.

## terminology.ts

### `export interface Terminology {`

─────────────────────────────────────────────
Org-level display wording. "default" reproduces the app's existing
copy exactly, so an org with no org_type set sees no visual change.
─────────────────────────────────────────────

## ui-accent.ts

### `export const ACCENT_HEX = /^#[0-9a-f]{6}$/;`

Accent colour (Settings → Appearance): "ink" and "amber" are named in globals.css; anything else is a
custom #rrggbb. A custom colour is adjusted per theme until it reads on that theme's surface and carries
the button text at 4.5:1, so any pick stays usable.

### `const LIGHT_SURFACE = luminance([250, 250, 247]);`

Surfaces the accent is drawn on as text: the page backgrounds in globals.css.

### `function settle(hsl: [number, number, number], step: number, ok: (l: number) => boolean...`

Moves lightness one step at a time until `ok` holds; the colour keeps its hue and saturation.

### `export function accentTriples(hex: string): { light: string; dark: string } {`

The `--primary` triples for light and dark mode (white button text on light, black on dark).

### `export function setAccent(root: HTMLElement, accent: string): void {`

Puts an accent on `<html>`: the attribute, and for a custom colour the two triples the stylesheet reads.

## ui-prefs-actions.ts

### `export async function saveUiPreferencesAction(changes: Partial<UiPreferences>): Promise...`

Saves appearance fields in one request (one statement on the backend). Omitted fields stay as they are.

### `const prefs = {`

Keys are registered on the backend (onboarding uiPrefSpecs); only the ones being changed are sent.

### `density: changes.fontSize === undefined ? undefined : changes.fontSize >= comfortable ?...`

Older clients and exports still read the density: keep it in step with the text size.

## ui-prefs-client.ts

### `export function showUiPreferences(changes: Partial<UiPreferences>): void {`

Puts appearance choices on `<html>` (the attributes and size the root layout sets) without saving. Browser only.

## use-avatar-upload.ts

### `export function useAvatarUpload({ uploadAction }: Options) {`

Owns the select → crop → upload flow for a single avatar input.

## use-breadcrumb-trail.ts

### `export function useBreadcrumbTrail(pathname: string) {`

Trail derived from the URL: Home / Segment / … / Current. Labels come from
the sidebar nav where a segment is a nav destination, else the humanized slug.

## use-image-crop.ts

### `export function useImageCrop(viewportSize: number) {`

Drives a pan/zoom square-crop preview. Pan is kept in a ref (not state) and
applied to the image directly via the DOM so dragging stays at pointer
frame rate instead of re-rendering React on every pointermove.

### `async function getCroppedBlob(): Promise<Blob | null> {`

Renders the current crop selection onto an OUTPUT_SIZE square JPEG blob.

## use-infinite-page.ts

### `export type LoadMorePage<T> = (cursor: string) => Promise<ActionResult<Page<T>>>;`

Fetches the page after `cursor` — a server action wrapping apiActionPage().

### `export function useInfinitePage<T>(initial: Page<T>, loadMore: LoadMorePage<T>) {`

Infinite scroll for a cursor-paginated list (lib/pagination.ts): `initial` is
 the server-rendered first page, `loadMore` fetches the rest as the sentinel
 (<InfiniteSentinel>) scrolls into view. A fresh `initial` (filter change,
 router.refresh() after a mutation) restarts the list from its first page.

### `function setItems(update: (items: T[]) => T[]) {`

Local edits (a new comment, a removed row) on top of the loaded pages.

### `export function apiFetchLoader<T>(pathFor: (cursor: string) => string): LoadMorePage<T> {`

LoadMorePage for lists served by a client-readable GET (`apiFetch`) instead of a server action.

## utils.ts

### `export { cn, safeNextPath } from "@nayanjaiswal1/kit/lib/utils";`

cn and safeNextPath live in the shared kit so every product gets the same fixes.

### `export function formatBytes(bytes: number): string {`

Human-readable file size, e.g. 542000 -> "529.3 KB".

## view-as.ts

### `export const VIEW_AS_REASON_MAX = 500;`

Longest reason the backend accepts for a "view as user" session (impersonation.ReasonMax).

### `export interface ViewAsHistoryEntry {`

One past support view of the signed-in account, newest first.

## webauthn.ts

### `function base64urlToBuffer(value: string): ArrayBuffer {`

Passkey (WebAuthn) ceremony helpers. The browser's native
navigator.credentials API works directly with ArrayBuffers, but the Go
backend (go-webauthn) sends/expects base64url strings for every binary
field. These functions bridge the two — no third-party WebAuthn library
needed, the platform API already covers it.
The shapes below mirror go-webauthn's protocol.CredentialCreation /
protocol.CredentialAssertion JSON exactly: the actual options always sit
under a nested "publicKey" key (that's the wire format the WebAuthn spec
itself defines for navigator.credentials.create/get), not flattened.

### `export function prepareCreationOptions(`

── Registration (navigator.credentials.create) ──────────────────────────────

### `publicKey: {`

Note: CredentialCreationOptions has no "mediation" field — that only
applies to retrieval (.get()), not creation. go-webauthn still sends
one on the creation response; it's intentionally unused here.
Cast bridges go-webauthn's plain-string enums (residentKey,
userVerification, attestation, transports) to the DOM lib's literal-union
types — same spec strings, no runtime risk, just a JSON-vs-buffer shape gap.

### `export function prepareRequestOptions(`

── Login (navigator.credentials.get) ─────────────────────────────────────────

### `publicKey: {`

See cast note in prepareCreationOptions above.

### `export interface WebAuthnCreationOptions {`

── Shapes matching the JSON go-webauthn sends (base64url strings, not buffers) ─
Mirrors protocol.CredentialCreation: { publicKey: {...}, mediation? }

### `export interface WebAuthnRequestOptions {`

Mirrors protocol.CredentialAssertion: { publicKey: {...}, mediation? }

## whats-new.ts

### `export const WHATS_NEW_ICON_MAP: Record<string, LucideIcon | undefined> = {`

Maps a whats_new_entries.icon value (WHATS_NEW_ICON_OPTIONS, lib/constants.ts)
to the lucide component that renders it in whats-new-dialog.tsx. Keyed by
plain string, not WhatsNewIcon — the value arrives over the wire from the
API response, not as a narrowed literal type.
