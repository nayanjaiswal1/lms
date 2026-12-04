# frontend/app/onboarding

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `timezone?: string;`

IANA zone read from the device; nightly emails send at the student's local hour.

### `timeline?: string;`

Legacy fields — kept for backward compatibility

## onboarding-parts.tsx

### `type LearningGoalValue = "get_promotion" | "switch_careers" | "build_project" | "stay_c...`

─── Types ────────────────────────────────────────────────────────────────────

### `export const LEARNING_GOAL_OPTIONS: { value: LearningGoalValue; title: string; subtitle...`

─── Constants ────────────────────────────────────────────────────────────────

### `interface SelectionCardProps {`

─── SelectionCard ────────────────────────────────────────────────────────────

## onboarding-wizard.tsx

### `const schema = z.object({`

─── Schema ───────────────────────────────────────────────────────────────────
Only fields an existing feature actually reads back (roadmap-creation defaults)
are asked here — everything else can be collected later, in context, when a
feature needs it.

### `const deviceTimezone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;`

Not asked: the browser already knows it, and every local-hour feature (nightly digest, reminders, streaks) needs it.

### `function StatusPill({ label, done }: { label: string; done: boolean }) {`

─── StatusPill ───────────────────────────────────────────────────────────────

### `export function OnboardingWizard() {`

─── Wizard ───────────────────────────────────────────────────────────────────

### `<div className="relative flex flex-1 flex-col items-center overflow-y-auto overflow-x-h...`

overflow-x-hidden is required: overflow-y-auto forces overflow-x from
`visible` to `auto`, so the bleeding decorative flame below would
otherwise open a horizontal scrollbar on every viewport.

### `<Flame aria-hidden className="pointer-events-none absolute -right-10 -top-10 h-56 w-56 ...`

Decorative forge flame — same signature mark used on the auth pages

### `<div className="safe-bottom sticky bottom-0 border-t border-border bg-background/95 bac...`

Sticky action bar — always visible, independent of how tall the content is
