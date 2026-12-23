import "server-only";

import { apiGet } from "@/lib/server/api";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES, type Feature } from "@/lib/features";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";
import type { Analysis, AnalysisDetail, Overview, Question, QuestionDetail, QuestionFilter } from "@/lib/questions/types";

export async function getQuestionsOverview(): Promise<Overview> {
  return apiGet<Overview>("/api/learning/questions/overview");
}

export interface Learner {
  behavior: { active_days: number; peak_hour?: number; avg_session_min?: number; hit_rate?: number; hit_rate_7d?: number; top_err?: string; top_err_pct?: number };
  notes: string[];
  insights: string[];
}

export async function getLearner(): Promise<Learner> {
  return apiGet<Learner>("/api/knowledge/learner");
}

export async function listQuestions(f: QuestionFilter): Promise<{ questions: Question[]; has_more: boolean }> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(f)) if (v !== undefined && v !== "") params.set(k, String(v));
  return apiGet(`/api/learning/questions?${params}`);
}

export async function countDuplicateQuestions(): Promise<{ groups: number; extra: number }> {
  const data = await apiGet<{ groups: { questions: unknown[] }[] | null }>("/api/learning/questions/duplicates");
  const groups = data.groups ?? [];
  return { groups: groups.length, extra: groups.reduce((n, g) => n + g.questions.length - 1, 0) };
}

export async function getQuestion(id: string): Promise<QuestionDetail> {
  return apiGet<QuestionDetail>(`/api/learning/questions/${encodeURIComponent(id)}`);
}

export async function listJDAnalyses(): Promise<Analysis[]> {
  const data = await apiGet<{ analyses: Analysis[] }>("/api/learning/jd");
  return data.analyses ?? [];
}

export async function getJDAnalysis(id: string): Promise<AnalysisDetail> {
  return apiGet<AnalysisDetail>(`/api/learning/jd/${encodeURIComponent(id)}`);
}

export async function learningAccess(): Promise<{ questions: boolean; ai: boolean; knowledge: boolean; revise: boolean }> {
  const [{ orgFeatures, entitlements }, perms] = await Promise.all([getFeatureConfig(), getMyPermissions()]);
  const on = (f: Feature) => orgFeatures.includes(f) && entitlements.includes(f);
  const questions = perms.includes(PERMISSIONS.PRACTICE.USE);
  return { questions, ai: questions && on(FEATURES.PRACTICE_AI), knowledge: on(FEATURES.KNOWLEDGE_MEMORY), revise: perms.includes(PERMISSIONS.CONTENT.SRS) };
}

export async function learningHome(): Promise<string> {
  const access = await learningAccess();
  if (access.questions) return ROUTES.LEARNING_SUBJECTS;
  if (access.revise) return ROUTES.WEEKLY_RECAP;
  return `${ROUTES.UNAVAILABLE}?reason=permission`;
}
