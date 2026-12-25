import "server-only";

import { apiGet } from "@/lib/server/api";

export interface RecapStat {
  kind: string;
  label: string;
  count: number;
  previous: number;
}

export interface RecapStreak {
  name: string;
  streak: number;
  cadence: "daily" | "weekly" | "monthly";
}

interface RecapPath {
  path_title: string;
  days_active: number;
  notes: { title: string; notes: string }[];
  most_slipped?: string;
}

export interface WeeklyRecap {
  week: string;
  prev_week: string;
  next_week: string;
  start: string;
  end: string;
  stats: RecapStat[];
  streaks: RecapStreak[];
  paths: RecapPath[];
}

export function getWeeklyRecap(week?: string): Promise<WeeklyRecap> {
  return apiGet<WeeklyRecap>(week ? `/api/me/weekly-recap?week=${encodeURIComponent(week)}` : "/api/me/weekly-recap");
}

interface MonthlyRecap {
  month: string;
  prev_month: string;
  next_month: string;
  start: string;
  stats: RecapStat[];
  streaks: RecapStreak[];
}

export function getMonthlyRecap(month?: string): Promise<MonthlyRecap> {
  return apiGet<MonthlyRecap>(month ? `/api/me/monthly-recap?month=${encodeURIComponent(month)}` : "/api/me/monthly-recap");
}
