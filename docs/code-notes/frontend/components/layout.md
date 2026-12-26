# frontend/components/layout

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## account-manage-dialog.tsx

### `export function AccountManageDialog() {`

Every account operation in one place: switch, sign out of one or all, add. Opened from the user menus' "Manage".

## account-switcher.tsx

### `export function useDeviceAccounts() {`

Loads the browser's linked accounts when a user menu opens (no request on pages that never open it).

### `export function AccountSwitcher({ list, onChanged }: AccountSwitcherProps) {`

Account list + per-account switch/remove items for the user dropdowns. Hidden when the org turned multi-account off.

### `if (list && others.length === 0) return null;`

nothing to switch to: no section at all (add / sign out stay in the bottom row)

### `export function AccountActionsRow({ list, onNavigate }: { list: DeviceAccountList | nul...`

Bottom row of both user menus: add an account (when multi-account is on) next to sign out of the current one.

## account-sync-guard.tsx

### `export function AccountSyncGuard({ userId }: { userId: string }) {`

Declares which account this page was rendered for (read by apiFetch to send
X-Account-Id) and blocks the page once another tab switched accounts.

### `{switchingTo !== null && (`

Covers the page from the click until the hard navigation replaces it, so the old account never flashes.

### `<output aria-live="polite" className="fixed inset-0 z-modal overflow-hidden bg-backgrou...`

Same skeleton the next page streams in, so the handoff reads as one loading state, not a spinner then a skeleton.

## adaptive-shell.tsx

### `export async function AdaptiveShell({ user, children }: { user: AuthUser | null; childr...`

The page frame for the viewer: the app shell (sidebar, header, bottom nav) when signed in, the slim public
shell on a route the proxy opened to anonymous visitors (lib/public-view.ts). Layouts use this; pages never
pick a shell themselves.

### `<div className="nav-side-only contents">`

Sidebar or top-bar navigation: both render, the account preference (data-nav on <html>) shows one

## content-column.tsx

### `export function ContentColumn({ children }: { children: React.ReactNode }) {`

Page content wrapper: in the top-bar layout it becomes a centred, width-bounded column (CSS keyed on the nav preference); the full-bleed course player is left as they are.

## device-timezone-sync.tsx

### `export function DeviceTimezoneSync({ user }: DeviceTimezoneSyncProps) {`

Mounted once in the authenticated app shell (app/(app)/layout.tsx). Accounts
with no saved time zone (created before onboarding captured it, or skipped
it) get the device's zone, so local-hour features such as the nightly digest
fire at the student's evening rather than at UTC. Never overwrites a zone the
student chose. Same documented no-useEffect exception as AnonProgressMigrator:
it reads a browser API once and syncs it to the server.

## hover-prefetch-link.tsx

### `export function HoverPrefetchLink({ onMouseEnter, onTouchStart, ...props }: HoverPrefet...`

Eager load on intent: the default viewport prefetch only fetches the route's
loading shell; on hover/touch this flips to prefetch={true}, which fetches the
full page data so it's usually in the router cache before the click lands.
Scoped to nav links — viewport-full-prefetching all ~40 of them on every
load would cost dozens of server renders per visit.

## labs-tabs.tsx

### `export async function LabsTabs() {`

Platform labs is owner-only; staff only reach Lab economics, so they get no tab strip.

## mobile-nav.tsx

### `<TopNavFinder`

Phones and tablets get the same finder in the header (brand shrinks to its icon to make room).

### `const isReady = (feature?: Feature) =>`

Bottom-nav slots are scarce (4 max) — only offer items that render as a
real, usable shortcut. A feature-gated item the org hasn't enabled (or
the user isn't entitled to) would otherwise occupy a slot and render
nothing, since AccessGate hides/locks it.

### `<Link`

Eager load: only a handful of always-visible tabs, and touch gives no
hover lead time — prefetch their full data up front.

## nav-link-hint.tsx

### `export function NavLinkHint({ className }: Props) {`

Must render as a child of <Link> — useLinkStatus reads pending state from
the nearest ancestor Link's context. Next.js's own useLinkStatus guidance
favors a subtle, fixed-size, always-mounted hint (opacity-only, never
conditionally rendered) over a spinner — a spinner reads as "something is
wrong," a calm pulse reads as "hang on." Delayed 100ms so a fast,
already-prefetched navigation — the common case — never flashes it at all;
only a genuinely slow transition earns the pulse. Ease-out on the way out
(immediate, feels fast), ease-in-out for the breathing loop itself.

## nav-pill.ts

### `export const NAV_PILL = "flex items-center gap-1.5 whitespace-nowrap rounded-md px-3 py...`

One look for every clickable piece of the top bar (menus, links and breadcrumb crumbs), so they read as a
single toolbox. Selected = neutral ink tint (never the accent: navigation stays put when the accent changes); hover/focus = neutral accent, so the two never look alike.

## public-shell.tsx

### `export function PublicShell({ children }: { children: React.ReactNode }) {`

The slim shell a signed-out visitor gets on /paths pages: brand, catalogue link, sign in / up; no app navigation.

## recap-opt-in-dialog.tsx

### `export function RecapOptInDialog({ askNightly, askWeekly }: RecapOptInDialogProps) {`

Shown right after a student's first enrollment or path subscription (see
RecapOptInGate), once per question. Both switches start on; Save stores the
answers on the account in one request, so it is never asked twice. Closing
without saving only hides it for this visit.

## recap-opt-in-gate.tsx

### `export async function RecapOptInGate({ user }: RecapOptInGateProps) {`

Asks a student which recap emails they want once they have enrolled in
something. The backend decides what is still unanswered (and whether the org
offers the nightly recap), so this only renders what it returns. A failed
check means no prompt, never a broken page.

## sidebar-nav-content.tsx

### `onNavigate?: () => void;`

Called after a nav link is clicked — used to close the mobile drawer.

### `collapsed?: boolean;`

Icon-only rail mode — hides labels and group headings.

### `user?: AuthUser | null;`

Adds the Platform / Highlights subsections when the user is a platform
super_admin — a separate axis from org-scoped RBAC, so it can't be
expressed through the permission-filtered MAIN_NAV_GROUPS.

### `export function SidebarNavContent({ onNavigate, collapsed = false, user }: Props) {`

Renders the permission-filtered nav groups shared by the desktop sidebar
and the mobile drawer, so the two surfaces never drift apart.

## sidebar-user-menu.tsx

### `onNavigate?: () => void;`

Called after "Profile settings" is clicked — used to close the mobile drawer.

### `collapsed?: boolean;`

Icon-only rail mode — hides name/email, centers the avatar.

## sidebar.tsx

### `const collapseListeners = new Set<() => void>();`

Collapsed is a persisted layout preference read from localStorage as an
external store (useSyncExternalStore) rather than state + a mount effect, so
SSR and the first client render match (no hydration mismatch), cross-tab
storage events stay in sync, and the render never carries impure logic.

### `<Button aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}`

Edge-mounted toggle — straddles the sidebar/content border, à la Linear/Notion/VS Code

## site-banner.tsx

### `export async function SiteBanner() {`

Notice strip above every page, signed in or not: the maintenance message when read-only mode is on
(cannot be dismissed), otherwise the staff-written banner while it is inside its window and this
browser has not dismissed this version of it.

## suspended-org-notice.tsx

### `status: string;`

"archived" is an organization the platform has deleted and may still restore.

### `export function SuspendedOrgNotice({ orgName, status }: SuspendedOrgNoticeProps) {`

Shown instead of the app when every organization the user belongs to is blocked by the platform.

## top-bar.tsx

### `type PageSearch = { placeholder: string; param: string };`

Pages whose search filters the page's own list through a query param. Admin lists (users, roles,
assessments, group people, the labs catalog) are not here: each has its own search box above the list
(`components/shared/list-search.tsx`) that queries the backend, so the header box stays the global finder there.

### `export function TopBar({ user }: { user: AuthUser | null }) {`

Sidebar layout header: breadcrumb plus the same finder the top-bar layout uses (pages, courses incl. the
catalog, paths), without the finder's own crumbs since the breadcrumb is already beside it.

## top-nav-bar.tsx

### `export function TopNavBar({ user }: { user: AuthUser | null }) {`

Top bar for the "navigation in the top bar" layout: brand, the page finder (search + Learn menu in one), other nav menus and account, with back and the breadcrumb right after the brand. Replaces the sidebar and its breadcrumb bar.

## top-nav-crumbs.tsx

### `scope: FinderGroup[];`

Courses, paths and the current object's contents; the › lists them as the choices at its level.

### `onMenuOpen: () => void;`

A › menu is about to open: load `scope` if it is not loaded yet.

### `onSearch: () => void;`

Opens the search; the current (last) step is its button.

### `export function TopNavCrumbs({ crumbs, allItems, scope, onMenuOpen, onSearch }: TopNavC...`

The whole path to where you are (Learn › Paths › Python › Two Sum), drawn inside the finder box. A step is a link.
The › after a step opens a menu under it of what else sits at the next level (your other paths, the course's other
modules, the other pages of a section) and picking one switches there. The path stays put while a menu is open; the
last step (the current page) opens the search.

## top-nav-dropdown.tsx

### `export function TopNavDropdown({ label, sections, current, onPath }: TopNavDropdownProp...`

One top-bar dropdown: pill trigger plus its sectioned menu.

## top-nav-finder.tsx

### First-visit tip (`showTip`)

Desktop only (`lg:flex`): it teaches the Ctrl K shortcut, and on a phone it covered the page title.

### `sections: NavGroup[];`

Listed while the box is empty: the browsable menu.

### `allItems: Item[];`

Searched once the user types: every page they can reach.

### `picked: string;`

Row moved to with the arrows; typing clears it so the first row is selected again.

### `scope: FinderGroup[];`

Courses, paths and what is inside the current one; loaded the first time the box or a › opens.

### `level: number;`

Index into the levels, 0 = everything.

### `trail: Inside[];`

The objects Tab stepped into, outermost first (Labs, then Django); the last one is listed.

### `visits: VisitLists;`

Your most recent and most opened pages; refreshed each time the box opens.

### `crumbs?: boolean;`

Draw the path inside the box at rest. Off in the sidebar header (it has its own breadcrumb) and on phones.

### `found: FinderGroup | null;`

Catalog courses matching the typed text (`searchFinderCoursesAction`, backend `?q=`, 20 at most), merged into
Courses after your enrolled ones (`mergeScope`), so search finds courses you have not joined yet.

### `const isFinderShortcut = (e: KeyboardEvent) =>`

one width for every level chip, so the sliding pill fits each

### `export function TopNavFinder({ sections, allItems, onPath }: TopNavFinderProps) {`

The top bar's one box for "where am I" and "take me there".

- At rest it draws the whole path to where you are (Learn › Paths › Python). Click a step to go there, or the ›
  after it for a menu of what else is at that level; the path stays put. See `TopNavCrumbs`.
- Ctrl/Cmd+K, or the last step (the current page), turns the box into search and drops the list down: the object
  you are on, then the menu. Typing searches pages and your courses and paths (first match pre-selected, Enter
  opens it, arrows move). Pressing Ctrl K again steps through the levels (all, the object's lists, pages).
- A course, path or lab stack has a › on its row (or press Tab): it lists what is inside and a trail along the top
  shows the way. Click a step of the trail, or press Backspace on an empty box, to go back out.

### `const selected = picked || groups[0]?.rows[0]?.href || "";`

cmdk does not re-select when the list changes under a controlled query, so always drive the selection.

### `useKeyboardShortcut(`

First press focuses the box; pressing again while it is open steps to the next level.

### `() => {`

an instance hidden by the layout (other nav mode, phone header on desktop) ignores it

### `const applyToPage = (text: string) => {`

Pages with their own list (courses, wiki, journal, ...) are filtered by the same text, through their URL param.

### `const next = new URLSearchParams(window.location.search);`

navigated away meanwhile

### `} else if (e.key === "Enter" && pageSearch && !inside && !picked) {`

On a page whose list the box filters, Enter only applies the filter; it opens a row only after the arrows picked one.

### `const findOnPage = (text: string) => {`

No page filter of its own: find the typed text on the page itself, like Ctrl+F.

### `if (!next) {`

Closing keeps what was loaded, so the crumbs' menus still have it.

### `const goTo = (depth: number) => setSearch((s) => ({ ...s, trail: s.trail.slice(0, depth...`

Keep the first `depth` steps of the trail; 0 is back to the top.

### `const step = e.shiftKey ? -1 : 1;`

The level chips and trail live in a popover outside the page's tab order, so Tab/Shift+Tab step through them
from the box. At either end focus moves on as usual, so keyboard users are never trapped.

### `onOpenChange(false);`

opening a page must not filter the one we leave

### `if (rowId && page === pathname) {`

A row of the page you are on: bring it into view (opening its group) instead of reloading the page.

### `if (revealRow(rowId)) window.history.replaceState(null, "", href);`

Only the List view rows can be scrolled to; from another view (table, notes, map) switch to it.

### `className={cn(`

Compact for the bar; the global focus ring (2px, offset) would float away from the box, so hug it.
At rest the path is drawn over the box, so the input's own text and caret are hidden; clicking any
empty part of the box still reaches it and turns it into search.

### `onInteractOutside={(e) => {`

The box keeps focus; clicks on it are not "outside".

### `size="sm"`

keeps focus (and the typed text) in the search box

### `onClick={() => setSearch((s) => ({ ...s, level: i, picked: "" }))}`

keeps focus (and the typed text) in the search box

### `className={cn(`

A rule and a bold uppercase heading mark where one group ends and the next begins.

### `enter(row);`

do not also open the row's page

## top-nav-menu.tsx

### `export function TopNavMenuContent({ label, sections, onPath }: TopNavMenuContentProps) {`

A top-bar dropdown panel: sections divided by a rule and a label, scrolling (scrollbar always shown) when taller than the screen.

## top-nav-strip.tsx

### `export function TopNavStrip({ user, children }: { user: AuthUser | null; children?: Rea...`

Brand, pinned pills, dropdown menus and flat links for the "navigation in the top bar" layout. The layout of the
strip comes from lib/nav-strip.ts so it can be tested without rendering; this file only draws it.

### `const menuCurrent = (menu: StripMenu) => menu.sections.some((s) => s.items.some((i) =>...`

A pinned page can also sit inside a menu; only the pill lights up for it, not the menu as well.

### `usePageVisitTracker(pathname, allItems.map((i) => i.href));`

Visits are counted here, once per app shell, not in the finder: the finder is mounted three times (phone
header, sidebar header, top bar) and would count each visit three times.

### `<TopNavFinder allItems={allItems} onPath={onPath} sections={learn?.sections ?? [{ item...`

The finder searches every page the user can open (useSearchablePages), not just the strip's entries.

### `grid-cols-[auto_minmax(10rem,1fr)_auto]`

The pills column sizes to its content and the finder takes what is left (never under 10rem), so a long strip
(a mentor's "My availability" pill at 1440 px) can no longer slide under the search box. The finder is centred in
the space between the pills and the account menu, not in the bar.

## top-user-menu.tsx

### `export function TopUserMenu({ user }: { user: AuthUser }) {`

Account menu for the top-bar navigation layout: just the avatar; name and email show inside the menu.

## use-account-actions.ts

### `export function useAccountActions(onChanged: () => void) {`

Every account operation, shared by the user menus and the manage-accounts dialog.

### `beginAccountSwitch(account.name);`

The overlay (AccountSyncGuard) stays up until the hard navigation replaces the page: no flash of the old account.

### `return;`

a dead session drops out of the list

### `window.location.assign(result.data.redirectTo);`

Full navigation: every cached server render belongs to the old account.

## view-as-banner.tsx

### `export function ViewAsBanner({ userId, name, email, reason, expiresAt }: ViewAsBannerPr...`

Permanent strip across the app while a platform owner views an account read-only.

## view-as-exit-button.tsx

### `export function ViewAsExitButton({ userId }: { userId: string }) {`

Ends the view and goes back to the user's support page.

## top-nav-strip.tsx (notebook menu)

### `{vscode && (<nav aria-label="Main navigation">`

The notebook's VS Code-style bar hides the nav pills to make room for the centred finder. One "Menu"
dropdown keeps the whole main nav reachable there (QA #816: the notebook dropped the main nav).
