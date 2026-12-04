# frontend/components/labs/kinds/debug/mission

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## mission-banner.tsx

### `export function MissionBanner({ phase }: MissionBannerProps) {`

Strip under the header while the final submit is imminent or running.

## mission-briefing.tsx

### `budgetSeconds: number`

The full time budget the clock counts down from once Start is pressed.

### `export function MissionBriefing({ lab, brief, budgetSeconds, isStarting, onStart }: Mis...`

Blocking briefing shown before the clock starts. It cannot be dismissed: the
only way into the workspace is Start, which starts the server-side clock.

## mission-card.tsx

### `label: string`

Small mono caption (ALERT, MISSION, LIVE STATUS).

### `aside?: ReactNode`

Right end of the caption row (a status chip, a toggle).

### `export function MissionCard({ label, aside, tone = "default", children }: MissionCardPr...`

One dense card of the mission rail: caption row, then content.

## mission-header.tsx

### `secondsLeft: number | null`

Seconds to the server deadline; MISSION_CLOCK_UNKNOWN until measured, null before Start.

### `actions: ReactNode`

Check, Ship, Reset, rail toggle.

### `export function MissionHeader({ title, secondsLeft, actions }: MissionHeaderProps) {`

Slim mission bar: mission caption + title, the countdown, then the actions.

## mission-live-status.tsx

### `export function MissionLiveStatus({`

Numbers from the last real Check — nothing here is estimated.

## mission-rail.tsx

### `export function MissionRail({ lab, brief, sessionId, debug, className }: MissionRailPro...`

Right rail of the mission workspace, replacing the classic Ticket / Checks /
Write-up tabs with one scroll of dense cards: the alert, the mission and its
checks, live status, and the write-up (collapsed until needed).

## mission-ship-button.tsx

### `isBusy: boolean`

A Check or the final submit is running.

### `isGrading: boolean`

The final submit is running ("Grading…").

### `export function MissionShipButton({ passed, total, isBusy, isGrading, onShip }: Mission...`

Ship ends the mission: the sandbox is torn down and the result opens. Confirms first.

## mission-workspace.tsx

### `export function MissionWorkspace(props: LabKindWorkspaceProps) {`

Workspace of the "debug" lab kind for orgs on the new UI: a briefing the
student starts (the server-side clock runs from Start), a slim mission bar,
the IDE / live preview full width and a dense rail. The clock state lives
here, above the reset remount, so a reset never re-shows the briefing.

### `async function submitFinal() {`

Ship and the deadline both do the same thing: a final Check, then end the session.
