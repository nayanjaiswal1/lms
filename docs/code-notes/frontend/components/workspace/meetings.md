# frontend/components/workspace/meetings

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## action-item-dialog.tsx

### `export function ActionItemDialog({ workspaceId, meeting, open, onOpenChange }: ActionIt...`

"Convert to ticket" for a meeting action item — mirrors create-item-dialog's
duplicate-check UX, but the check runs server-side on submit (ListSimilarItems,
contract-phase3.md's ConvertActionItem) instead of a debounced live search,
since there's no title field to watch until the manager starts typing one
anyway. A first submit with hits and Force=false creates nothing (item.id
is empty) — "Create anyway" resubmits the same input with force:true.

## attendance-dialog.tsx

### `export function AttendanceDialog({ workspaceId, meeting, members, open, onOpenChange }:...`

Manager+ attendance sheet. Meeting occurrences (recurring meetings) aren't
enumerated anywhere in the API, so `occurrence_at` starts at the meeting's
`starts_at` but stays editable — the manager picks the occurrence being
recorded (contract-phase3.md's upsert-per-occurrence rule).

## schedule-meeting-dialog.tsx

### `function localInputToIso(value: string): string | null {`

datetime-local <-> ISO — same convention as checkpoint-dialog.tsx.

## standup-form.tsx

### `mine: Standup | null;`

Today's own standup, if already posted — prefills for editing (PostStandup upserts).

### `export function StandupForm({ workspaceId, mine, onPosted }: StandupFormProps) {`

Own-standup composer — raw state + a single submit, same convention as
the sibling clarify/question-composer.tsx and comments-panel.tsx (short,
unvalidated-beyond-length text, no multi-field schema worth a react-hook-form).

## standup-list.tsx

### `export function StandupList({ workspaceId, standups }: StandupListProps) {`

Read-only — today's standups from everyone. BlockerKeys are resolved
ticket links only, no status change (models_phase3.go D12).
