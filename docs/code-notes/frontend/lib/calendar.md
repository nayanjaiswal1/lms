# frontend/lib/calendar

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## types.ts

### `export type {`

─────────────────────────────────────────────
Calendar domain types — the wire-contract shapes (Event, Attendee, enums)
are the canonical source in lib/server/calendar.ts (a shared-lib module);
they're re-exported here (type-only, so it's erased at compile time and
never touches that file's "use server" runtime exports) for the calendar
UI, which also needs the option lists derived from them. Boundaries lint
forbids a shared-lib file depending on a feature-lib one, so the
dependency only ever points this direction: feature-lib → shared-lib.
─────────────────────────────────────────────

### `export const CALENDAR_PRIORITY_OPTIONS: {`

Only meaningful on event_type: "task" rows — badge/swatch classes reuse the
same categorical token palette CALENDAR_LAYER_OPTIONS draws from.

### `export const CALENDAR_PRIORITY_RANK: Record<CalendarEventPriority, number> = Object.fro...`

Lower rank sorts first (urgent → low); an unset priority always sorts last.

### `export const CALENDAR_VIEW = {`

── UI-only option sets (view toggle, layer filters) — never referenced by
the server action layer, so these live only here. ──────────────────────

### `export const CALENDAR_LAYER_OPTIONS: {`

Swatch/text classes are drawn from the existing token palette only — the
same reuse pattern as globals.css .difficulty-* (primary/success/warning/
destructive as categorical hues, not literal severity). --ai is deliberately
excluded: it is reserved app-wide for AI-generated content, and none of
these layers are AI-generated.
