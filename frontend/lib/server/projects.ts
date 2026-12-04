"use server";

import { apiGet } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";

export interface Project {
  id: string;
  name: string;
  description: string;
}

export async function listProjectsAction(): Promise<ActionResult<Project[]>> {
  try {
    const projects = await apiGet<Project[]>("/api/projects");
    return { ok: true, data: projects };
  } catch (err) {
    return { error: err instanceof Error ? err.message : "Could not load projects." };
  }
}

