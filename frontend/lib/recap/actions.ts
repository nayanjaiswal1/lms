"use server";

import { cookies } from "next/headers";
import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import { RECAP_SNOOZE_COOKIE } from "@/lib/constants";

export interface RecapAnswers {
  nightly?: boolean;
  weekly?: boolean;
}

export async function setRecapAction(answers: RecapAnswers): Promise<ActionResult> {
  const result = await apiAction("PUT", "/api/me/recap", answers);
  if (result.ok) revalidatePath("/", "layout");
  return result;
}

const RECAP_SNOOZE_SECONDS = 30 * 24 * 60 * 60;

export async function snoozeRecapPromptAction(): Promise<void> {
  (await cookies()).set(RECAP_SNOOZE_COOKIE, "1", {
    httpOnly: true,
    maxAge: RECAP_SNOOZE_SECONDS,
    path: "/",
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
  });
}
