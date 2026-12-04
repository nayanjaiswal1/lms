# frontend/app/(app)/dashboard/_components/mentor

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## mentor-briefing.tsx

### `const JOIN_SOON_MINUTES = 15;`

Join turns primary this close to the start, as on the session card's call link.

### `label: string;`

Plural label on the tile; `one` is the singular used in the summary sentence.

### `export async function MentorBriefing({ scope }: { scope: MentorScope }) {`

The page's one loud element: today's workload as a sentence plus jump-links, and the next call.

## mentor-data.ts

### `const ANALYTICS_GROUP_LIMIT = 6;`

Every mentor-dashboard section reads through these request-scoped loaders, so the
briefing row and the sections below it share one fetch per resource. Args are
primitives because React cache() keys on argument identity.

### `const GRADING_LIMIT = 1;`

The briefing needs only the total; the list itself comes from GradingQueue.

### `export interface MentorScope {`

What the viewer may see, resolved once from permission codes in MentorDashboard.

### `canResults: boolean;`

assessments.view_results: group progress and analytics.

### `canListGroups: boolean;`

May call /api/groups (view_results or mentoring.manage_batches).

### `export const loadMentorGroups = cache(async (canList: boolean): Promise<MentorGroup[]> ...`

/api/groups carries unresolved_count; mentors without a list permission fall back to /api/my/groups.

### `needsOutcome: past.filter((s) => mine(s) && s.status === "scheduled"),`

A scheduled session whose end has passed still needs completed / no-show.

### `function riskReason(m: MemberProgress): string {`

Mirrors the backend buckets (assessment.MemberStatus): no activity at all, or a course completion ratio.

### `export function atRiskStudents(pulse: GroupPulse[]): AtRiskStudent[] {`

Students not on track across the mentor's groups, least engaged and longest idle first.

## mentor-inbox.tsx

### `export async function MentorInbox({ scope }: { scope: MentorScope }) {`

Everything a student is waiting on a reply for, oldest first: own tickets, unclaimed tickets, group questions.

### `const names = new Map(pulse.flatMap(({ analytics }) => analytics.roster.map((m) => [m.u...`

Tickets carry only requester ids; the group rosters already loaded for the pulse name most of them.

## mentor-pulse.tsx

### `export async function MentorPulse({ canList, canResults }: { canList: boolean; canResul...`

Right rail: one health bar per group, then the chapters that cost students the most hints.

## mentor-sessions.tsx

### `export async function MentorSessions({ userId }: { userId: string }) {`

Sessions to close out (past, still "scheduled") first, then what's coming up.

## mentor-students.tsx

### `export async function MentorStudents({ canList }: { canList: boolean }) {`

Who to check in with: every not-on-track student, each with the reason and a direct way in.
