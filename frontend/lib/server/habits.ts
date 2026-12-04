import { apiGet } from "@/lib/server/api"
import type { HabitColorValue } from "@/lib/constants"

export type HabitCadence = "daily" | "weekly" | "monthly"

export type HabitType = "generic" | "gym" | "sleep" | "reading" | "custom"

export interface CustomField {
  key: string
  label: string
  kind: "text" | "number" | "textarea" | "time" | "slider"
}

export interface Habit {
  id: string
  user_id: string
  name: string
  cadence: HabitCadence
  sort_order: number
  color: HabitColorValue
  target_count: number
  weekdays: number[]
  type: HabitType
  custom_fields: CustomField[]
  icon: string
  tags: string[]
  created_at: string
}

export interface HabitCompletion {
  habit_id: string
  period_start: string
  count: number
  metadata: Record<string, unknown>
}

interface HabitMonthView {
  habits: Habit[]
  completions: HabitCompletion[]
}

export async function getHabitMonth(month: string): Promise<HabitMonthView> {
  const [year, mon] = month.split("-").map(Number)
  const lastDay = new Date(Date.UTC(year, mon, 0)).getUTCDate()
  return apiGet<HabitMonthView>(`/api/habits?from=${month}-01&to=${month}-${String(lastDay).padStart(2, "0")}`)
}
