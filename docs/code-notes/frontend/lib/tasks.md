# frontend/lib/tasks

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## client.ts

### `import type {`

The ONE data-access file for What Now?. Every request goes through here.
If the real backend endpoints differ, edit only this file.
Auth: mindforge uses httpOnly cookie sessions (access_token + csrf_token),
not a browser-readable bearer token — so requests go same-origin through
the /api/tasks proxy route, which forwards cookies to the backend.

### `const TASKS_API_BASE = "/tasks";`

Single config value for the API base (suffix appended to /api by apiFetch).

### `const data = await apiFetch<T>('${TASKS_API_BASE}${path}', {`

Same-origin through the /api/tasks proxy route (which forwards cookies
to the backend) via the shared apiFetch helper — credentials:include and
the X-CSRF-Token double-submit header are handled there, not here.

### `captureTask: (raw: string) => request<Task>("POST", "", { raw }),`

capture

### `getNow: (energy: Energy, availableMin?: number) =>`

now

### `getInbox: () => request<Task[]>("GET", "/inbox"),`

inbox / edits

### `completeTask: (id: string) => request<PatchResult>("PATCH", '/${id}', { status: "done" }),`

focus lifecycle — status transitions are PATCHes of the task's status

### `proposeBreakdown: (id: string) =>`

breakdown

### `getPlanToday: () => request<PlanToday>("GET", "/plan/today"),`

plan

### `getDecayed: () => request<Task[]>("GET", "/archive/decayed"),`

archive / amnesty

### `putEnergy: (energy: Energy) => request<null>("PUT", "/me/energy", { energy }),`

energy

## day-math.ts

### `export const MINUTES_PER_SLOT = 15;`

Pure date/pixel math for the Plan Day timeline — native Date only, no date
library. Mirrors the minimal subset of app/(app)/calendar/calendar-math.ts
this page needs; duplicated rather than cross-imported since that file is
route-colocated (not a shared lib) and calendar/whatnow are separate

### `export function dateAtMinutes(dayStart: Date, minutes: number): Date {`

Builds a local Date at dayStart's calendar day, at `minutes` past midnight.

### `export function isoDateParam(date: Date): string {`

YYYY-MM-DD in local time — the wire format GetDayPlan's ?date= expects.

## types.ts

### `export type Energy = "sharp" | "tired";`

What Now? contract types — the single source of truth for everything the UI renders.

### `value?: string;`

machine value: ISO date for deadline, minutes for duration, etc.

### `export type PatchResult = Task & { unlocked_tasks?: Task[] };`

PATCH /tasks/{id} response: the task, plus the tasks a completion unblocked.

### `task?: Task;`

optional replacement/adjusted task the backend proposes

### `throughput: number;`

how many the user typically finishes in a day

### `pinned?: boolean;`

promote (true) or un-promote (false) this task as the hard "do this now" override
