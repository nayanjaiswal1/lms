import "server-only";

import { notFound } from "next/navigation";
import { apiAction, apiGet } from "@/lib/server/api";
import { fetchAllPages, type Page } from "@/lib/pagination";
import { fetchMyProfile } from "@/lib/profile/server";
import { NOTEBOOK_DEFAULTS, NOTEBOOK_GROUPS, NOTEBOOK_VIEWS, type NotebookPrefs } from "@/lib/learning/notebook";
import type { PointStatus } from "@/lib/server/knowledge";

/** knowledge.SubjectSummary */
export interface SubjectSummary {
  subject: string;
  concept_count: number;
  due_count: number;
  weak_count: number;
  last_activity: string | null;
}

/** knowledge.ConceptSummary */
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

/** knowledge.SectionView */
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

/** knowledge.ClientStats */
interface ClientStats {
  client: string;
  attempts: number;
  hits: number;
  misses: number;
  hit_rate: number;
  level: number;
  last_at: string;
}

/** knowledge.AttemptView */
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

/** knowledge.MistakeGroup */
interface MistakeGroup {
  point: string;
  label: string;
  err_type: string;
  err_sig: string;
  count: number;
  last_at: string;
  trend: "worsening" | "stable" | "improving";
}

/** The slice of knowledge.PointState the page shows. */
interface ConceptPoint {
  point_key: string;
  label: string;
  status: PointStatus;
  level: number;
  hits: number;
  misses: number;
  due_at: string | null;
}

/** knowledge.ConceptDetail */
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

/** The notebook is rendered whole in the sidebar, so it reads every page (the server caps one at 200). */
export const getSubjects = () => fetchAllPages((p) => apiGet<Page<SubjectSummary>>(p), "/api/concepts/subjects");
export const getConcepts = () => fetchAllPages((p) => apiGet<Page<ConceptSummary>>(p), "/api/concepts");
/** One concept by its key (encoded once here; the router already decoded the URL). An unknown key is a 404 page. */
export async function getConcept(concept: string): Promise<ConceptDetail> {
  const res = await apiAction<ConceptDetail>("GET", `/api/concepts/${encodeURIComponent(concept)}`);
  if (res.status === 404) notFound();
  if (!res.ok || !res.data) throw new Error(res.error ?? "Could not load the concept.");
  return res.data;
}

/** The saved view and grouping from the account; a missing or unknown value falls back to the default. */
export async function getNotebookPrefs(): Promise<NotebookPrefs> {
  const learning = (await fetchMyProfile() as { learning?: { notebook_view?: string; notebook_group?: string } | null } | null)?.learning;
  return {
    view: NOTEBOOK_VIEWS.find((v) => v === learning?.notebook_view) ?? NOTEBOOK_DEFAULTS.view,
    group: NOTEBOOK_GROUPS.find((g) => g === learning?.notebook_group) ?? NOTEBOOK_DEFAULTS.group,
  };
}
