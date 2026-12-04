import "server-only";
import { apiGet } from "@/lib/server/api";
import { getBootstrap } from "@/lib/server/bootstrap";
import type { ActiveLabSession, GetSessionResponse, Lab } from "@/lib/labs";

export async function getActiveLabSession(): Promise<ActiveLabSession | null> {
  return (await getBootstrap()).active_lab_sessions?.[0] ?? null;
}

export async function getModuleLab(
  moduleId: string,
): Promise<{ lab: Lab; initialSession: GetSessionResponse | null } | null> {
  let lab: Lab;
  try {
    lab = await apiGet<Lab>(`/api/modules/${moduleId}/lab`);
  } catch {
    return null;
  }

  const active = await getActiveLabSession();
  const initialSession =
    active && active.lab_id === lab.id
      ? await apiGet<GetSessionResponse>(`/api/labs/sessions/${active.session_id}`).catch(() => null)
      : null;

  return { lab, initialSession };
}
