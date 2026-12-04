export const MISSION_AUTO_SUBMIT_LEAD_SECONDS = 20

export const MISSION_WARNING_SECONDS = 120

export const ACTIVITY_FLUSH_INTERVAL_MS = 5_000
export const ACTIVITY_MAX_BATCH = 50

export const ACTIVITY_MIN_AWAY_MS = 1_000

export const ACTIVITY_TYPE = {
  TAB_AWAY: "tab_away",
  PASTE: "paste",
  FILE_OPEN: "file_open",
} as const

type ActivityType = (typeof ACTIVITY_TYPE)[keyof typeof ACTIVITY_TYPE]

export interface ActivityEventInput {
  type: ActivityType
  detail: string
  value: number
}

interface ActivityEvent extends ActivityEventInput {
  occurred_at: string
}

export interface ActivitySummary {
  tab_away_count: number
  tab_away_total_ms: number
  paste_count: number
  paste_chars: number
  files_opened: { path: string; opens: number }[]
  recent: ActivityEvent[]
}

export const ACTIVITY_DISCLOSURE =
  "The clock starts when you press Start. Time spent in another tab, large pastes and which files you open are recorded and shown with your result."

export const MISSION_BUILD_STEPS = [
  { label: "Reading the incident", atSeconds: 0 },
  { label: "Seeding the workspace", atSeconds: 6 },
  { label: "Wiring up the services", atSeconds: 14 },
  { label: "Starting your IDE", atSeconds: 24 },
] as const

export function formatMissionClock(totalSeconds: number): string {
  const s = Math.max(0, Math.floor(totalSeconds))
  const hours = Math.floor(s / 3600)
  const mm = String(Math.floor((s % 3600) / 60)).padStart(2, "0")
  const ss = String(s % 60).padStart(2, "0")
  return hours > 0 ? `${hours}:${mm}:${ss}` : `${mm}:${ss}`
}
