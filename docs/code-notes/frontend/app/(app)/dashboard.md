# frontend/app/(app)/dashboard

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## loading.tsx

### `export default function DashboardLoading() {`

Mirrors LearnerDashboard (the most common persona): hero, up-next, then a 2/3 + 1/3 grid.
Sizes reuse the page's own Suspense fallbacks so the swap does not shift the layout.

## page.tsx

### `export default async function DashboardPage({ searchParams }: DashboardPageProps) {`

The persona (learn/teach/mentor/admin/support/viewer) is resolved from
permission codes plus the optional mf_persona cookie; see lib/auth/personas.ts.

## sections.tsx

### `async function fetchLeaderboardPreview(scope: LeaderboardScope, scopeId?: string) {`

getLeaderboard's response already embeds the caller's own rank (`me`) —
no separate getMyRank call needed just to show it alongside the preview.

### `export async function AIConnectorNudgeSection() {`

─── Streamed sections ─────────────────────────────────────────────────────────
Each section fetches its own data behind its own <Suspense> in page.tsx, so
the dashboard paints as soon as the header is ready and every section fills
in independently instead of all waiting on the slowest backend call.

### `const activeGroup =`

"Your standing" scope: global by default, or one of the user's groups, or
the parent a group sits under (Class above Section), which rolls up every
group beneath it.

### `const leaderboardPreview =`

Leaderboard only matters inside a group; others keep just their own XP/level.

### `{leaderboardPreview.entries.length > 0 ? (`

Progress-to-next-level and achievements render inline inside your
own highlighted row in the list below — no separate block needed.

### `interface UpcomingEventRowProps {`

─── Sub-components ────────────────────────────────────────────────────────────
