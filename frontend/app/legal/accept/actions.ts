"use server";

import { redirect } from "next/navigation";

import { apiAction } from "@/lib/server/api";
import { safeNextPath } from "@/lib/utils";
import ROUTES from "@/lib/routes";

export interface AcceptLegalState {
  error?: string;
}

export async function acceptLegalDocsAction(
  docTypes: string[],
  next: string | undefined,
  _prev: AcceptLegalState,
): Promise<AcceptLegalState> {
  for (const docType of docTypes) {
    const result = await apiAction("POST", "/api/legal/accept", { doc_type: docType });
    if (result.error) return { error: result.error };
  }
  redirect(safeNextPath(next) ?? ROUTES.DASHBOARD);
}
