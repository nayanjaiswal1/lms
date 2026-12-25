"use server";

import { apiActionPublic, type ActionResult } from "@/lib/server/api";
import type { PublicAnswer, PublicSession, PublicSubmitResult } from "@/lib/server/public";

export async function startPublicAttemptAction(
  code: string,
  body: { name: string; email: string; phone?: string },
): Promise<ActionResult<PublicSession>> {
  return apiActionPublic<PublicSession>("POST", `/api/p/${code}/start`, body);
}

export async function submitPublicAttemptAction(
  code: string,
  token: string,
  answers: Record<string, PublicAnswer>,
): Promise<ActionResult<PublicSubmitResult>> {
  return apiActionPublic<PublicSubmitResult>(
    "POST",
    `/api/p/${code}/submit`,
    { answers },
    { "X-Attempt-Token": token },
  );
}
