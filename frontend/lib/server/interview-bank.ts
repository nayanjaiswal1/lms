import "server-only";

import { apiGet } from "@/lib/server/api";
import type { Analysis, AnalysisDetail, Overview, Question, QuestionDetail, QuestionFilter } from "@/lib/interview-bank/types";

export async function getBankOverview(): Promise<Overview> {
  return apiGet<Overview>("/api/question-bank/overview");
}

export async function listBankQuestions(f: QuestionFilter): Promise<{ questions: Question[]; has_more: boolean }> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(f)) if (v !== undefined && v !== "") params.set(k, String(v));
  return apiGet(`/api/question-bank?${params}`);
}

export async function getBankQuestion(id: string): Promise<QuestionDetail> {
  return apiGet<QuestionDetail>(`/api/question-bank/${encodeURIComponent(id)}`);
}

export async function listJDAnalyses(): Promise<Analysis[]> {
  const data = await apiGet<{ analyses: Analysis[] }>("/api/question-bank/jd");
  return data.analyses ?? [];
}

export async function getJDAnalysis(id: string): Promise<AnalysisDetail> {
  return apiGet<AnalysisDetail>(`/api/question-bank/jd/${encodeURIComponent(id)}`);
}
