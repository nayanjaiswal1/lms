import "server-only";

import { apiGet } from "@/lib/server/api";

type DuplicateKind = "entry" | "path_item" | "category";

export interface DuplicateSide {
  id: string;
  title: string;
  where: string;
  link: string;
  category: string;
  date?: string;
  body: string;
  notes?: string;
  status?: string;
  count?: number;
  updated_at?: string;
}

export interface DuplicateCandidate {
  id: string;
  kind: DuplicateKind;
  score: number;
  reason: "same_title" | "similar_meaning" | "similar_title" | "shared_terms" | "same_name" | "similar_name";
  detail: string;
  created_at: string;
  a: DuplicateSide;
  b: DuplicateSide;
}

export interface DuplicatePage {
  items: DuplicateCandidate[];
  next_offset: number | null;
}

export async function getDuplicates(offset = 0): Promise<DuplicatePage> {
  return apiGet<DuplicatePage>(`/api/review/duplicates?offset=${offset}`);
}

export async function getDuplicateCount(): Promise<number> {
  return (await apiGet<{ count: number }>("/api/review/duplicates/count")).count;
}
