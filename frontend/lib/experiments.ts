import "server-only";
import { apiGet } from "@/lib/server/api";

export interface Experiment {
  key: string;
  name: string;
  description: string;
  goal: string;
  status: "not_started" | "running" | "stopped";
  started_at: string | null;
  stopped_at: string | null;
  results: { variant: string; users: number; converted: number }[];
}

export async function getVariant(key: string): Promise<string> {
  return apiGet<{ variant: string }>(`/api/me/experiments/${key}`).then(
    (r) => r.variant,
    () => "control",
  );
}

export const getExperiments = (): Promise<Experiment[]> => apiGet<Experiment[]>("/api/admin/platform/experiments");
