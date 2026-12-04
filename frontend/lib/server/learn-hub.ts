import { apiGet } from "@/lib/server/api";

export interface HubStats {
  enrollment_count: number;
  has_roadmap: boolean;
  roadmap_module_count: number;
  roadmap_completed_count: number;
  prep_plan_count: number;
  pending_assessment_count: number;
  saved_highlight_count: number;
  due_card_count: number;
  path_total_count: number;
  path_solved_count: number;
  interview_exp_post_count: number;
}

export async function getLearnHubStats(): Promise<HubStats> {
  return apiGet<HubStats>("/api/learn/hub-stats");
}
