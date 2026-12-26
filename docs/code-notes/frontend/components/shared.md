# frontend/components/shared

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## access-gate.tsx

### `type GateMode = "lock" | "badge" | "hide";`

─────────────────────────────────────────────
Access gate modes
lock  → show children blurred + lock overlay with upgrade/add-on CTA.
Use for feature sections and page content.
badge → render children with an inline badge ("Pro", "Add-on", etc.).
Use for sidebar links and nav items.
hide  → render nothing. Use for features that should not be
discoverable (e.g., org hasn't enabled the feature at all,
or role-restricted admin features).
─────────────────────────────────────────────

### `export function AccessGate({ feature, children, mode = "lock", className, collapsed = f...`

Single gate for all feature access control.

Checks two things in order:
 1. Is the feature enabled for this org? (org toggle)
    → No: render nothing (feature doesn't exist for them)
 2. Does the user have an entitlement for this feature?
    Entitlements are resolved by the backend from plan + add-ons.
    → No: apply the chosen mode (lock / badge / hide)

The lock overlay reads `lockedInfo` from context — the backend tells
us whether the path to unlock is a plan upgrade, an add-on, or both.
The frontend never hardcodes "upgrade to Pro" or any plan name.

### `if (!orgEnabled) return null;`

Feature not enabled for org → always hide, no CTA

### `if (entitled) return <>{children}</>;`

User has entitlement → render normally

### `if (mode === "hide") return null;`

Not entitled — apply mode

### `return (`

mode === "lock"

### `<div aria-hidden inert className="pointer-events-none select-none blur-sm opacity-40">`

inert removes the blurred content from the tab order and the
accessibility tree — without it, keyboard users tab into hidden,
unusable controls behind the lock overlay.

### `interface LockOverlayProps {`

─────────────────────────────────────────────
Lock overlay
The CTA text comes from lockedInfo (server-driven),
NOT from a hardcoded plan name.
─────────────────────────────────────────────

### `function UnlockBadge({ lockedInfo }: { lockedInfo: ReturnType<typeof useLockedInfo> }) {`

─────────────────────────────────────────────
Inline badge for nav/sidebar mode
Label also comes from lockedInfo so it can say
"Add-on" or "Pro" or "Enterprise" as appropriate.
─────────────────────────────────────────────

## ai-tool-icons.tsx

### `type IconProps = SVGProps<SVGSVGElement>;`

Brand marks of the AI tools the setup prompt works with (paths from the
MIT-licensed @lobehub/icons-static-svg set). Monochrome marks use
currentColor so they follow the theme; Claude keeps its brand color.

## app-motion-config.tsx

### `type Motion = "system" | "reduced" | "full";`

Wraps the whole app once so every framer-motion usage (nav-link-hint,
journal cards/timeline, etc.) follows the motion setting without each call
site opting in. It is framer-motion's equivalent of globals.css's reduced
motion rules, which only ever applied to CSS animations, not the JS-driven
`animate` prop. "system" follows the OS; Settings → Appearance can force
reduced or full motion through <html data-motion>, which this watches live.

## audit-log-entry.tsx

### `actor: React.ReactNode;`

The actor, already rendered (a profile link on the org page, plain text on the platform page).

### `children?: React.ReactNode;`

Extra detail under the row, e.g. the before/after state.

### `export function AuditLogEntry({ action, targetType, targetId, actor, createdAt, childre...`

One timeline row of an audit log; shared by the org and platform audit pages.

## back-guard.tsx

### `export function BackGuard() {`

Mounted once in the root layout: keeps the browser back button inside the platform.
When a visit starts from outside (external link, typed URL) its first history entry
is marked; going back onto that entry pushes home instead of letting the next back leave the site.

### `if (!cameFromThisApp()) {`

Browser history is an external system; no server or hook equivalent exists.

## brand-loader.tsx

### `label?: string;`

Visible caption under the mark, e.g. "Loading your path…".

### `export function BrandLoader({ size = "md", label, className }: BrandLoaderProps) {`

Generic branded loading indicator. CSS-only; fades in after 300 ms
(.brand-loader in globals.css) so fast loads never flash it, and is static
under prefers-reduced-motion. Server-component safe.

## brand-mark.tsx

### `nameClassName?: string;`

Extra classes for the name text, e.g. `sr-only sm:not-sr-only` to show only the glyph on phones.

### `iconClassName?: string;`

Override the flame glyph's own size — defaults to h-8 w-8.

### `const LANGUAGE_BADGES = [`

Language badges rising out of the neck: [x, y, size, rotation, background, text, label].

### `const LANGUAGE_BADGES_IMAGE = ...`

The badges are drawn as an SVG data-URI `<image>`, not `<text>` nodes, so "JS PY GO RS" stays out of the page
text, copy/paste, find-in-page and screen readers (aria-hidden alone does not keep it out of innerText).

### `function FlameGlyph({ className }: { className?: string }) {`

The MindForge mark — not a lucide icon: a lab flask tilted left (the simulator) holding
a `>_` prompt (code), with coding-language badges rising out of the neck (direction).
Same shapes as public/logo-mark.svg and the app icons. Keep them in sync if the mark
ever changes.

### `export function BrandMark({ className, showName = true, iconClassName, nameClassName }:...`

The product wordmark — glyph beside the name, unboxed to match the brand
mark. Reused across auth pages (and anywhere the brand needs to appear) so
the lockup is defined once. Renders the MindForge flame + "MindForge" by
default, or an org's own logo/name when that org has set one (white-label).

## breadcrumb.tsx

### `hint?: string;`

Small muted subtitle after the label (e.g. a group's level label).

### `export function Breadcrumb({ items }: BreadcrumbProps) {`

Trail of parent links ending in the current page (no href on the last item).
Use on any page nested under a list/detail parent where the sidebar alone
doesn't show where the page sits (e.g. groups/[groupId]/tests/[testId]).

## build-version.tsx

### `const VERSION = process.env.NEXT_PUBLIC_APP_VERSION;`

The build this page was served from, e.g. v0.2.0-dev.57+75cebb14. Baked in at image build time
(NEXT_PUBLIC_APP_VERSION); absent in local dev, where there is no build to name.

## duration-chip.tsx

### `export function DurationChip({ days, className }: { days: number | null | undefined; cl...`

"12 weeks" with a calendar icon, for a course or path that runs on a timeline; draws nothing without one.

## error-panel.tsx

### `export function ErrorPanel({ error, reset, title = "Something went wrong" }: ErrorPanel...`

Body for every route-level error.tsx; only the title differs per route.
The Error ID is Next's digest. reportClientError sends it to /api/client-errors, which logs it in
the backend's JSON log, so support can match it (#295). "Report this problem" opens the support
ticket form with the ID prefilled (`?error-ref=`, checked against the same character set the
backend accepts).

### `<Button`

reset() alone re-renders with the cached failed payload; refresh refetches the segment first.

### `<Link href={ROUTES.LAST_VISITED_RESET} prefetch={false}>Go home</Link>`

Leaving a failed page: forget it so "last visited" doesn't land back on it.

## focus-check-dialog.tsx

### `paused: string[];`

Items paused from this dialog, hidden from the list.

### `export function FocusCheckDialog({ request, onSettle }: FocusCheckDialogProps) {`

"Add one more?" shown by useFocusCheck. Lists what's in progress (nearest to done first) with a
pause per item; the learner can always go ahead. Progress is kept by both pause kinds.

## go-back-button.tsx

### `export function GoBackButton() {`

Back to the previous page of this app; from an external entry it goes home (see `useBackInApp`).

## last-opened-item.tsx

### `export function LastOpenedItem({ as: Tag, scope, id, className, children }: LastOpenedI...`

A list card's root element that remembers the card you opened and highlights + scrolls to it when you come back.

## lesson-floating-panel.tsx

### `export function LessonFloatingPanel({`

Shared shell for the small floating panels a lesson page can have open —
"My notes", "Ask your AI", and the highlight "AI Explanation" card (only
one at a time, coordinated via the `lessonPanel` URL param — see
HighlightProvider). Same corner, same card chrome, same close affordance,
so switching between them reads as one system instead of three
differently-shaped overlays. Callers own their own body layout (including
whether/where it scrolls) via `children` — this shell only owns the
positioning wrapper, the opaque card frame, the header row, and the
optional footer row.

### `<div className="bg-background border border-ai/20 rounded-xl shadow-raised overflow-hid...`

Floating overlay, not an inline card — needs an opaque backdrop of
its own (unlike .ai-surface panels, which already sit on the page's
solid bg-background). Border-only keeps the cyan AI accent without
a see-through fill bleeding whatever's behind it into the panel.

## load-more-button.tsx

### `hasMore: boolean;`

Only rendered when the last fetch returned a full page — a hint more rows exist.

### `param?: string;`

Search param to bump; pages with several lists use distinct names.

### `export function LoadMoreButton({ hasMore, defaultLimit, step, max, param = "limit" }: L...`

Bumps the `?limit=` search param (or `param`), which the server component this
renders under re-reads to fetch a bigger page — see journal/mistakes
pages. `shallow: false` forces the server round trip nuqs otherwise skips.

## mcq-question.tsx

### `interface MCQQuestionContent {`

Generic student-facing MCQ content — no correct-answer field, so this
shape is safe to pass straight from any question source (assessment
attempts, course final tests, ...) without a feature-specific import.

### `export function MCQQuestion({ content, selected, onToggle }: MCQQuestionProps) {`

MCQQuestion renders single- or multi-select questions. Prompts containing
fenced code blocks or inline backticks are rendered via PromptRenderer so
code-snippet MCQs display styled code instead of raw backtick text.

## mfa-enrollment.tsx

### `onComplete: (redirectTo?: string) => void;`

Called once the user has seen their recovery codes.

### `export function MfaEnrollment({`

Two-step TOTP enrolment shared by the mandatory sign-in flow and the
Settings card: start, add the key to an authenticator, confirm a code, save
recovery codes. Server actions are injected so each caller supplies its own
authentication (challenge cookie vs. session).

### `useEffect(() => {`

Rendered in the browser so the secret never leaves this page.

## nav-hub-grid.tsx

### `const CATALOGUES = {`

NavGroup items carry LucideIcon components, which are functions and can't
cross the server→client props boundary. The catalogue is looked up by a
plain string key instead of being passed in as a prop from a Server
Component page.

### `stats?: Record<string, string>;`

Short status line per card (e.g. "4 enrolled", "12 due"), keyed by the
nav item's href. A tile with no entry (or an empty string) just renders
without one.

### `export function NavHubGrid({ catalogue, stats = {} }: NavHubGridProps) {`

Renders a catalogue of content-type destinations as a dial-pad of round
keys, grouped by section, instead of a card grid, list, or table. Shared by
the Learn hub (/learn) and Teach hub (/teach) so both surfaces stay visually
and behaviorally identical.

## notification-bell.tsx

### `let sharedUnreadCount = 0;`

Module-level singleton: <NotificationBell> is mounted twice at once (desktop
sidebar + mobile header — see sidebar.tsx / mobile-nav.tsx, which are both
always in the DOM and only CSS-toggled per breakpoint, not conditionally
rendered). Without sharing state, each instance ran its own 60s poll,
doubling the request rate for the lifetime of every session. One shared
poll, ref-counted so it starts on first mount and stops when the last
<NotificationBell> unmounts.

### `let inFlightPoll: Promise<void> | null = null;`

Shared in-flight request: a StrictMode remount (unsubscribe + resubscribe)
or a visibilitychange landing mid-fetch would otherwise fire a duplicate.

### `if (document.visibilityState !== "visible") return Promise.resolve();`

A backgrounded/minimized tab has nobody to show the badge to — skip the
network call and pick it back up on the next tick (or immediately via
the visibilitychange listener below) once it's visible again.

### `export function NotificationBell() {`

Bell icon + unread badge, mounted in both the desktop sidebar and mobile
header (see components/layout/sidebar.tsx / mobile-nav.tsx — both always
in the DOM, CSS-toggled per breakpoint, not conditionally rendered) so two
instances exist per session. Polling itself is a module-level singleton
above, shared across instances via useSyncExternalStore, per
kind-herding-cookie.md §0.6's deliberate polling-over-SSE/WebSocket call.

### `void apiFetch('/notifications/${n.id}/read', { method: "POST" });`

Best-effort: the click's real job is to follow link_url below — a
failed mark-read isn't worth blocking navigation or a toast for.

## permission-name-list.tsx

### `export function PermissionNameList({ codes, catalog }: Props) {`

Effective-permission endpoints return bare codes (e.g. "admin.manage_members");
admins should see the human name, with the description on hover. Unknown
codes (inactive/removed permissions) fall back to the code itself.

## prompt-renderer.tsx

### `export function PromptRenderer({ text, textClassName }: PromptRendererProps) {`

Parses a prompt string and renders fenced code blocks (```lang\n…```) as
<pre><code>, inline `backtick` spans as <code>, and **bold** spans as
<strong>. Falls back to plain paragraphs when no markers are present, so
prompts without any markup are unaffected. Shared by assessment (MCQ,
subjective, coding) and course final-test question prompts so every
surface renders the same lightweight markup consistently instead of
leaking raw ``` and ** characters into the UI.

### `const parts = trimmed.split(/('[^'\n]+'|\*\*[^*\n]+\*\*)/g);`

Render inline `code` spans and **bold** spans within text segments

## razorpay-checkout.tsx

### `declare global {`

Razorpay's own Checkout.js attaches window.Razorpay — there is no npm
package for it, loading the script tag is the documented integration path.

### `export function RazorpayScript() {`

Loaded once, unconditionally, wherever a purchase button might open a
Razorpay checkout — cheap no-op until openRazorpayCheckout is actually
called, and avoids a useEffect-driven "load script then open" dance (the
frontend's no-useEffect rule): the script tag is just always present, and
opening the modal happens directly inside the button's click handler.

### `export function openRazorpayCheckout(`

Opens Razorpay's Checkout.js modal from client_params (see
courses.CheckoutSession). Its own success handler only calls onSuccess —
it never grants access itself, only a webhook-confirmed purchase-status
poll does (see the checkout return page), the same way a Stripe redirect
doesn't grant access on its own either.

## report-content-button.tsx

### `asMenuItem?: boolean;`

Renders as a DropdownMenuItem instead of a standalone Button — for use inside LessonMoreMenu.

## status-page.tsx

### `illustration: React.ReactNode;`

Illustration from `status-illustrations.tsx`.

### `code?: string;`

Large muted label above the title, e.g. "404".

### `export function StatusPage({ illustration, code, title, description, actions }: StatusP...`

One centred card for every "nothing to show" state (404, route errors) so
they match the rest of the app instead of a bare line of text.

### `<div className="flex-center min-h-[calc(100dvh-var(--header-height)-6rem)] flex-col">`

Viewport minus the shell's header and content padding (~6rem): centres in the content area without making the page scroll. Outside the shell it is just a little short of full height.

## tier-selector.tsx

### `currentTierId?: string;`

Selected tier id; omit for an action-only picker that shows the placeholder.

### `onSelect: (tierId: string) => Promise<ActionResult<unknown>>;`

Server action (bound to its target) that applies the chosen tier.

## tiptap-extensions.ts

### `export function buildDocumentExtensions(editable: boolean) {`

The document feature set (text, tables, tasks, images, links, code) shared by every TipTap editor.

## user-link.tsx

### `export function UserLink({ userId, className, children }: Props) {`

Same route the users list/audit log/roster tables link to
(frontend/app/(app)/users/[id]/page.tsx) — this just previews it on hover
instead of making every viewer click through to see if it was worth it.
Gated the same way the destination page is: viewers without the RBAC
permission just get plain, unlinked text, since the target would 404.

## viewer-switch.tsx

### `anonymous: ReactNode;`

Rendered for a signed-out visitor; it must do its own access check (public item, or redirect to /login).

### `member: ReactNode;`

Rendered for a signed-in user.

### `export async function ViewerSwitch({ anonymous, member }: ViewerSwitchProps) {`

One body for a signed-out visitor, another for a signed-in user, at the same URL. Only the chosen one renders.

## whats-new-dialog.tsx

### `interface ListState {`

Module-level singleton, same rationale as <NotificationBell>
(components/shared/notification-bell.tsx): this trigger is mounted twice
at once (desktop sidebar + mobile header), so the fetch is shared instead
of duplicated. Unlike notifications there's no polling — release notes
don't change mid-session, so one fetch on first mount is enough.

### `const hasUnseen = latestId !== undefined && localStorage.getItem(SEEN_KEY) !== latestId;`

Derived, not stored: the dot is only shown once entries have loaded (an
idle list has no latestId), and by then the render is client-only, so
localStorage can be read fresh on every render.

## list-search.tsx

### `export function ListSearch({ label, param = "q", refresh = true, className }: ListSearchProps) {`

Search box for one list page. Writes the text to the URL param the page's backend query reads (debounced 300 ms,
`refresh` re-renders the server page; `refresh={false}` when the list is fully loaded and filtered on the client,
like a group's people) and drops `page` so a new search starts at page 1.

## detail-skeleton.tsx

### `export function DetailSkeleton({ narrow = false, side }: DetailSkeletonProps) {`

Placeholder for a page about one thing (a contest, a ticket, a user). Without its own `loading.tsx` a detail page shows the skeleton
of the list above it and jumps when it loads. `narrow` matches `.page-container-sm`; `side` puts the side column where the page has it.

### `export function SectionSkeleton() {`

For a segment whose `layout.tsx` already draws the page frame, title and tabs. A `loading.tsx` inside such a layout must not use
`.page-container` or a page title again: that indents the content twice and it jumps when the page arrives.

## status-badge.tsx

### `export function StatusBadge`

One place that maps a status word to its colour and readable label, used by tables, tickets, orders and jobs. Add a new
status here, not as a per-page variant map.
