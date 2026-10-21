import "server-only";

import { apiGet } from "@/lib/server/api";

// Mirrors labs.LabEconomics (backend/internal/labs/handler_platform_economics.go). Money in paise.
export interface LabEconomics {
  window_days: number;
  host_monthly_cost_paise: number;
  lab_hours: number;
  active_learners: number;
  cost_per_lab_hour_paise: number;
  cost_per_active_learner_paise: number;
  ai_tokens: number;
  ai_tokens_per_learner: number;
  peak_concurrent_sessions: number;
  running_now: number;
  free_pool_max: number;
  abuse_kills: number;
  start_latency_p95_seconds: number;
  queue_rejections: number;
  queue_wait_p95_seconds: number;
}

export function getLabEconomics(): Promise<LabEconomics> {
  return apiGet<LabEconomics>("/api/admin/platform/lab-economics");
}
