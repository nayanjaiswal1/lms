# frontend/components/workspace/items

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## ai-tools-panel.tsx

### `export function AIToolsPanel({ workspaceId, item, tracks, canManage }: AIToolsPanelProp...`

contract-phase5.md 5c: manager+/track-lead only, feature-scoped AI tools —
task breakdown, "why is this late", and change impact. Every result is
suggest-only text/data; "Create" per breakdown suggestion still goes
through CreateItemDialog's normal create path.

## assignee-picker.tsx

### `const canManageAssignees = atLeast("manager") || (item.track_id !== null && isLeadOf(it...`

Manager+ or lead of the item's track may assign/remove anyone (contract-phase2.md "Assignees").

## conflict-dialog.tsx

### `current: WorkItem | null;`

The current row the backend returned on the 409 (ActionResult.conflict).

### `fields: ConflictField[];`

Only the fields the caller was actually editing — see 04-frontend.md §7 "Stale edit".

### `canOverwrite: boolean;`

Owner/manager only — resubmits with `current.version`.

### `export function ConflictDialog({ open, onOpenChange, current, fields, canOverwrite, pen...`

Shown whenever an update/move/transition 409s because someone else changed
the item first (D17: ActionResult.conflict carries the current row).

## create-item-dialog.tsx

### `allowedTypes: ItemType[];`

Role-gated by the caller (epic/feature: manager+ or track lead; task/bug/subtask: member+).

### `defaultParentId?: string;`

Set when opened as "Add child" from an existing item — locks the parent and hides the picker.

### `defaultTitle?: string;`

Pre-fills title/description/type — an AI suggestion's own "Create" button
(contract-phase5.md: "Create per suggestion going through the normal
create path"), never auto-submitted, the human still confirms.

## doc-tab.tsx

### `const STALE_MARKER = "changed since you opened it";`

ErrStaleDocVersion's message text (models_phase3.go) — matched to swap the
generic toast for a persistent "reload" banner instead.

### `export function DocTab({ workspaceId, item, doc, members }: DocTabProps) {`

Feature-only Doc tab (item-overview-tabs.tsx gates rendering by
item.type === "feature"). Submit / approve / request-changes / stale
reload / design-review scheduling all live here (contract-phase3.md's
Frontend Phase 3 doc-review-bar).

## duplicate-check-panel.tsx

### `export function DuplicateCheckPanel({ workspaceId, similar, searching }: DuplicateCheck...`

Purely presentational — create-item-dialog.tsx owns the debounced search
(wired into the title field's onChange, not a useEffect watcher, per
frontend/CLAUDE.md's "no fetch() in useEffect" rule) and passes results
down. "Link as duplicate instead" navigates to the existing item — it does
not create anything (04-frontend.md §7 "Duplicate check").

## gitlab-tab.tsx

### `const large = total > 400;`

Mirrors backend MRSizeFlagLines (400) — a large MR gets flagged the same
way the dashboard's Quality.LargeMRs count does.

## item-banners.tsx

### `export function ItemBanners({ workspaceId, item }: ItemBannersProps) {`

Change-request / blocked / duplicate state callouts (04-frontend.md §4).

## item-board.tsx

### `export function ItemBoard({ workspaceId, items, wipLimit }: ItemBoardProps) {`

"Backlog board" (never bare "board" — see 04-frontend.md §1 naming collision
with the marketplace board). Mobile: one column + segment control. Desktop:
all columns side by side (no drag — status changes go through the card's menu
either way, so drag would just be a second path to the same call).

## item-card.tsx

### `ownerWip?: { count: number; limit: number };`

"n/limit" badge for this card's owner, shown only when set (in-progress column).

## item-children.tsx

### `const childTypes = ITEM_CHILD_TYPES[item.type].filter((t) => (t === "epic" || t === "fe...`

epic/feature creation is manager+ only from this shortcut (the general
"New item" flow on board/list still lets a track lead create a feature
with their own track_id, per contract-phase2.md's "manager+ or lead of
track_id" rule — approximated here to keep this picker simple).

## item-danger-actions.tsx

### `export function ItemDangerActions({ workspaceId, item }: ItemDangerActionsProps) {`

Delete only when can_delete (todo, single create event, creator/manager+);
everything else falls back to Archive (contract-phase2.md "Delete"/"Archive").

## item-filters.tsx

### `showStatus: boolean;`

List view also filters by status; the board is already split into status columns.

### `export function ItemFilters({ tracks, members, showStatus }: ItemFiltersProps) {`

URL-driven filter bar shared by the Backlog board and the List view
(frontend/CLAUDE.md "URL-Driven UI State") — each page's server component
reads the same searchParams and refetches.

## item-overview-tabs.tsx

### `doc: DocView | null;`

Only set for type === "feature" (page.tsx skips the fetch otherwise).

## item-search-picker.tsx

### `export function ItemSearchPicker({ workspaceId, filterTypes, excludeItemId, value, onCh...`

Plain input + inline (non-portaled) results list — deliberately not a
Radix Popover/Command combobox: this picker is used inside AlertDialogs,
and a portaled Popper would hit the Popover-in-Dialog scroll lock gotcha
(docs/frontend-gotchas.md) for no benefit here since there's no multi-select
or keyboard-nav need. Debounced search is wired straight into the input's
onChange (no useEffect), same pattern as components/messaging/ask-question.tsx.

## log-time-dialog.tsx

### `const Schema = z.object({`

Mirrors backend/internal/workspace/models_phase4.go's TimeLogMaxMinutes (720)
and TimeLogNoteMaxLen (1000) — the client-side bound is a UX nicety, the
server re-validates regardless. Minutes stays a string field (same
string-then-Number()-at-submit pattern as checkpoint-dialog.tsx) rather
than z.coerce.number(), which react-hook-form's generic resolver typing
can't reconcile with a plain <input type="number"> value.

### `editing?: TimeLog;`

Set to edit an existing (still-editable) log instead of creating one.

## schedule-design-review-dialog.tsx

### `function localInputToIso(value: string): string {`

datetime-local <-> ISO — same convention as checkpoint-dialog.tsx.

### `reviewerIds: string[];`

Current doc reviewers — pre-checked as attendees (contract-phase3.md
"design review … with reviewers as attendees"), still adjustable.

## suggest-assignees-button.tsx

### `export function SuggestAssigneesButton({ workspaceId, itemId, onAssign }: SuggestAssign...`

AI-suggested candidates for this item (contract-phase5.md 5c, D20 — never
cached, always a fresh live-WIP read). Suggest-only: "Assign" still goes
through the normal setAssigneesAction path via the caller's onAssign.

## suggest-epics-button.tsx

### `export function SuggestEpicsButton({ workspaceId, tracks }: SuggestEpicsButtonProps) {`

contract-phase5.md 5c: manager+, brief agreed — a first pass at epic/
feature breakdown from the requirement text. Suggest-only: each "Create"
still goes through CreateItemDialog's normal create path.

## transition-buttons.tsx

### `export function TransitionButtons({ workspaceId, item }: TransitionButtonsProps) {`

Right rail status control — the only place items actually move on the
detail page (the header shows status as a read-only badge). Only
`legal_transitions`/`locked_transitions` from the server are trusted here;
the static ITEM_STATUS_NEXT map is for the board, which has no per-item
server-computed set to work from.

## transition-reason-dialog.tsx

### `excludeItemId?: string;`

Exclude this item itself from the blocker picker.

### `export function TransitionReasonDialog({ open, onOpenChange, to, pending, workspaceId, ...`

Collects the reason (blocked/wont_do/reopened) and, for `blocked`, the
blocking item — statemachine.go requires both before the transition call.
