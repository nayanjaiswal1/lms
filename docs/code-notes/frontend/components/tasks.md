# frontend/components/tasks

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## capture-sheet.tsx

### `import { useRef, useState } from "react";`

The capture bar — one line in, chips out. Never asks a follow-up question.
Dismissing the field (Escape, or clicking away) with text still in it submits
rather than discards; a failed capture keeps the text and offers a retry.

## focus-overlay.tsx

### `import { useEffect, useState } from "react";`

Focus — the world extinguishes. Fixed overlay above the app shell:
one task, a soft timer, and three honest exits (Done / Pause / Stuck).

### `onExit: (message: string | null) => void;`

message is surfaced as a toast by the parent; refresh=true reloads Now

## now-stage.tsx

### `import { Button } from "@nayanjaiswal1/kit/ui/button";`

The answer to the only question: one primary task, two quiet alternatives.

## plan-backlog.tsx

### `import { useState } from "react";`

The unscheduled backlog — drag to rank (persisted as plan_position via
onReorder), drag onto the timeline to time-block. The Inbox section lets a
task join the plan without leaving this page.

## plan-block.tsx

### `import type { CSSProperties } from "react";`

One scheduled task's time block on the Plan Day timeline. Presentational —
PlanTimeline owns the pixel math and resize/drag commit logic, mirroring
calendar/event-block.tsx's "time" variant.

### `onPointerCancel: (e: React.PointerEvent) => void;`

Pointer was lost (e.g. touch cancelled) — abandon the resize without committing.

## plan-day-app.tsx

### `import { useEffect, useReducer } from "react";`

Plan Day — root client component. Orchestrates the unscheduled backlog
(ranked by plan_position) and the day timeline (tasks with a
scheduled_start) via one reducer, mirroring calendar-grid.tsx's pattern
rather than task-app.tsx's multiple useState calls.

### `function tzOffsetMin(date: string): number {`

Client's UTC offset in minutes east of UTC, evaluated *at that date* so DST is respected.

### `if (`

Compare against the *view* date (the grid the drop landed on), not
state.plan.date — that lags at the server-guessed day until the mount
refetch resolves, and a mismatch here silently wiped the task from
every list even though the PATCH persisted fine.

### `return { ...state, plan: { ...state.plan, scheduled, unscheduled }, inbox };`

else: scheduled for a different day — it belongs to that day's view, not this one.

### `initialDateExplicit: boolean;`

Whether ?date= was explicitly in the URL (vs. server-guessed "today").

### `pathsToday: TodayResponse | null;`

Today's planned items from the user's paths; null when they could not be loaded.

### `if (!initialDateExplicit) {`

With no explicit ?date=, the server guessed "today" in *its* zone (UTC in
Docker). Past local midnight that's the browser's *yesterday*, so tasks
just added to the real today silently vanish on reload. Snap to the
browser's today; the refetch effect below then loads the right window.

### `}, []);`

Mount-only: correcting the server's guess must not re-run on later state.

### `if (date === initialDate && tz === 0) return;`

The server-rendered plan was fetched with a UTC day window (the server
can't know the browser's zone), so blocks before local-midnight-vs-UTC
divergence are missing. Refetch with the real offset unless we're in
UTC, where the initial data is already correct.

### `void setDate(isoDateParam(addDays(new Date('${date}T00:00:00'), direction)));`

`new Date("YYYY-MM-DD")` parses as UTC midnight, which is the *previous*
local day in negative UTC offsets — Prev/Next would get stuck. Parse as
local time instead.

### `async function createTaskAt(title: string, minutes: number) {`

Click-to-create: capture a brand-new task, then time-block it at `minutes` past midnight.

## plan-paths-lane.tsx

### `const KEY_SEPARATOR = ":";`

the queue is keyed by one string, so a row is "<pathId>:<topicTag>" and the batch is split per path on send

### `const noteLine = (item: PlanItem) => (item.notes?.includes("\n") ? null : (item.notes ?...`

the backend flattens notes one line per block, so a newline means a richer note than the one-line box may edit

### `export function PlanPathsLane({ today }: { today: TodayResponse | null }) {`

"From your paths": today's planned items across every path, ticked through the same save queue as the path page.

### `useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);`

subscribing also makes the queue send on tab hide and on leaving the page

## plan-timeline.tsx

### `import * as React from "react";`

The day timeline — an hour grid where scheduled tasks render as absolutely
positioned blocks. Drop targets accept drags from the backlog, the inbox,
or another slot on this same grid (a move). Mirrors the structure of
calendar/time-grid-view.tsx: PX_PER_HOUR pixel math, native HTML5 drag for
move, pointer events for resize.

### `return Math.min(24 * 60 - MINUTES_PER_SLOT, raw);`

Clamp inside the day so a drop/click at the very bottom edge can't produce
a next-day start (which would silently vanish from this day's view).

### `if (!resizeOrigin.current) return;`

Touch was interrupted (scroll takeover, palm rejection) — abandon
without committing, otherwise the preview sticks forever.

### `<Button aria-label="Add a task at a chosen time"`

Full-height native button behind the blocks: click an empty slot
to quick-create there. Blocks/form render later (and z-raised),
so their clicks never reach it.

### `setDraftMinutes(e.detail === 0 ? 9 * 60 : minutesFromPointer(e.currentTarget, e.clientY));`

detail === 0 → keyboard activation carries no pointer position; default to 9:00 AM.

### `style={{ top: '${Math.min((draftMinutes / 60) * PX_PER_HOUR, 24 * PX_PER_HOUR - 140)}px...`

Clamp so a late-evening click doesn't push the card past the
bottom of the 24h grid (card is ~130px tall).

### `className="h-9 px-2.5 text-sm shadow-none"`

Base Input is h-11/py-2.5 for touch targets; keep this draft
card compact so it covers as little of the day as possible.

## shelf.tsx

### `import { useEffect, useState } from "react";`

The shelf — everything that isn't Now: today's plan, the inbox,
the amnesty pile, and the weekly recap. Opens as a slide-over so the
stage stays the main character.

### `onChanged: () => void;`

anything that could change what "Now" answers

## task-app.tsx

### `import { useCallback, useEffect, useState } from "react";`

What Now? — root client component. Owns the scene, the energy dial,
the Now answer, and the focus/shelf/toast orchestration. Lives inside
the mindforge app shell; only Focus escapes it (fixed overlay).

## task-switch.tsx

### `import Link from "next/link";`

The only nav surface for switching between What Now?'s two views — the
sidebar links to /now alone; this icon is how a user reaches /plan and
back. Also carries the Focus Wall and Habits shortcuts, since neither has
a sidebar entry of its own. Absolutely positioned inside each page's own
`relative` wrapper (not `fixed` to the viewport) — a transformed ancestor
anywhere in the app shell would silently rebase a `fixed` element's
containing block, which is exactly what broke click targeting on /now
during manual testing.

## use-scene.ts

### `import { useEffect, useState } from "react";`

Scene = the room's lighting. Dawn / day / evening follow the clock;
focus overrides everything while a task is running.
