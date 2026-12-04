# frontend/components/interview-prep

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## new-plan-form.tsx

### `export function NewPlanForm() {`

One field: quick vs targeted is
auto-classified from what the user typed (see lib/interview-prep/classify),
with a one-click override if the guess is wrong. Advanced options only
apply to quick mode — targeted mode's difficulty/skills come from AI
extraction on the pasted text, not a manual picker.

## practice-again-button.tsx

### `modeOverride: "targeted" as const,`

Force targeted — a short job title alone could otherwise misclassify
as quick, and "practice again" must always regenerate a full mock test.

## round-list.tsx

### `function Round({ planId, id, children }: { planId: string; id: string; children: ReactN...`

A round card that remembers it was opened, so coming back from the practice page highlights where you left off.

### `export async function RoundList({ plan }: RoundListProps) {`

The primary round is whichever practice-session-backed round starts the
plan — "conceptual" for technical plans, "behavioral" for non-technical
ones. Both are answered through the same /practice/[sessionId] UI, just
with different generated content. A secondary "coding" round only exists
for technical, targeted plans — quick plans and non-technical targeted
plans are single-round.

### `{plan.plan_type === "targeted" && readyForReport && (`

Quick plans never generate a report; non-technical targeted plans do.
