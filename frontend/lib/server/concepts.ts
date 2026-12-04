import "server-only";

import { notFound } from "next/navigation";
import { apiAction, apiGet } from "@/lib/server/api";
import { fetchAllPages, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import { fetchMyProfile } from "@/lib/profile/server";
import { NOTEBOOK_DEFAULTS, NOTEBOOK_GROUPS, NOTEBOOK_VIEWS, type NotebookPrefs } from "@/lib/learning/notebook";
import type { PointStatus } from "@/lib/server/knowledge";

export interface SubjectSummary {
  subject: string;
  concept_count: number;
  due_count: number;
  weak_count: number;
  last_activity: string | null;
}

export interface ConceptSummary {
  subject: string;
  concept: string;
  status: PointStatus;
  level: number;
  section_count: number;
  due_count: number;
  weak_count: number;
  last_activity: string | null;
}

export interface SectionView {
  id: string;
  kind: string;
  title: string;
  body: string;
  position: number;
  source: string;
  conn_id: string;
  created_at: string;
  updated_at: string;
}

interface ClientStats {
  client: string;
  attempts: number;
  hits: number;
  misses: number;
  hit_rate: number;
  level: number;
  last_at: string;
}

interface AttemptView {
  id: string;
  point: string;
  outcome: string;
  level: number;
  quality: number;
  source: string;
  client: string;
  err_sig: string;
  occurred_at: string;
}

interface MistakeGroup {
  point: string;
  label: string;
  err_type: string;
  err_sig: string;
  count: number;
  last_at: string;
  trend: "worsening" | "stable" | "improving";
}

interface ConceptPoint {
  point_key: string;
  label: string;
  status: PointStatus;
  level: number;
  hits: number;
  misses: number;
  due_at: string | null;
}

export interface ConceptDetail {
  concept: string;
  subject: string;
  status: PointStatus;
  level: number;
  sections: SectionView[];
  points: ConceptPoint[];
  due: ConceptPoint[];
  clients: ClientStats[];
  attempts: AttemptView[];
  mistakes: MistakeGroup[];
}

export const getSubjects = () => fetchAllPages((p) => apiGet<Page<SubjectSummary>>(p), "/api/concepts/subjects");
export const getConcepts = () => fetchAllPages((p) => apiGet<Page<ConceptSummary>>(p), "/api/concepts");
export async function getConcept(concept: string): Promise<ConceptDetail> {
  const res = await apiAction<ConceptDetail>("GET", `/api/concepts/${encodeURIComponent(concept)}`);
  if (res.status === 404) notFound();
  if (!res.ok || !res.data) throw new Error(res.error ?? "Could not load the concept.");
  return res.data;
}

export async function getNotebookPrefs(): Promise<NotebookPrefs> {
  const learning = (await fetchMyProfile() as { learning?: { notebook_view?: string; notebook_group?: string } | null } | null)?.learning;
  return {
    view: NOTEBOOK_VIEWS.find((v) => v === learning?.notebook_view) ?? NOTEBOOK_DEFAULTS.view,
    group: NOTEBOOK_GROUPS.find((g) => g === learning?.notebook_group) ?? NOTEBOOK_DEFAULTS.group,
  };
}
