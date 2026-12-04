# frontend/components/groups

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## assign-course-panel.tsx

### `const [query] = useQueryState("q", { defaultValue: "" });`

Top-bar search drives this list (`?q=`).

## create-group-panel.tsx

### `export function CreateGroupPanel({`

Client island hosting the create-group dialog: the page-level "New group"
button and each tree node's "add sub-group" affordance (via presetParentId).

## engagement-scatter-chart-inner.tsx

### `function quadrantColor(point: EngagementPoint, daysMedian: number, solvedMedian: number...`

Quadrant color follows the point's identity (Stars/Struggling/etc), split
at the group's own median activity and solve-count — no fixed thresholds.

## group-avatar.tsx

### `editable?: boolean;`

Shows the upload/remove controls. Only meaningful for staff on the group's own pages.

### `<div`

Deterministic hash-based color, guarantees every group without a
custom image still gets a stable, visually distinct fallback.

## group-form.tsx

### `function isoToLocalInput(iso: string | null): string {`

datetime-local inputs work in local time with no timezone suffix; the API
exchanges UTC ISO strings, so convert at the edges.

### `editingGroup?: Group;`

When set, the form edits this group in place instead of creating a new one.

### `export function GroupForm({ groups, orgMembers = [], presetParentId, onDone, editingGro...`

One form for creating and editing a group. The parent and first mentor are
only chosen at creation: later they change through the drag/move control and
the Members tab.

## groups-area-switch.tsx

### `const TAB_WIDTH = { width: "6rem" } as const;`

Equal-width tabs so the sliding pill (translateX(i * 100%)) lines up with the active one.

### `showProjects: boolean;`

Whether the viewer may open Projects (GitLab flag and projects.manage).

### `export function GroupsAreaSwitch({ area, showProjects }: GroupsAreaSwitchProps) {`

Segmented switcher between the two halves of the Groups area. Renders
nothing when only Groups is available, since a one-option switch is noise.

## leaderboard-group-picker.tsx

### `export function LeaderboardGroupPicker({ roots, allGroups, selectedId }: LeaderboardGro...`

Thin client wrapper around GroupTree. GroupTree itself has no
"use client" directive, so the router.push callback lives here, keeping
the client boundary as deep (leaf) as possible. Mirrors ScopeTabs'
pathname + URLSearchParams push exactly, so both controls agree on the URL
contract the leaderboard page reads from.

## member-status.ts

### `export const MEMBER_STATUS_BADGE: Record<MemberStatus, { label: string; variant: "defau...`

One label/badge per roster status, shared by the group progress table and the mentor dashboard.

## move-group-select.tsx

### `export function MoveGroupSelect({ groupId, groupName, currentParentId, options, classNa...`

Keyboard/touch equivalent of dragging a group onto another. The group itself
is not offered as a target; the server rejects moves under its own subtree.

## ungrouped-drop-zone.tsx

### `export function UngroupedDropZone() {`

Drop target for pulling a group out to the top level — the tree itself
has no "top level" node to drop on.
