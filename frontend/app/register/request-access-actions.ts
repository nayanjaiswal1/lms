"use server";

import { apiActionPublic, type ActionResult } from "@/lib/server/api";
import { captchaHeaders } from "@/lib/server/captcha";
import { requestAccessSchema } from "@/lib/validation/auth";

function field(formData: FormData, key: string): string {
  const value = formData.get(key);
  return typeof value === "string" ? value : "";
}

// Shown on /register while sign-ups are closed. The backend answers the same
// for every email, so a success here never says whether an account exists.
export async function requestAccessAction(formData: FormData): Promise<ActionResult<{ message: string }>> {
  const parsed = requestAccessSchema.safeParse({
    name: field(formData, "name"),
    email: field(formData, "email"),
    reason: field(formData, "reason"),
  });
  if (!parsed.success) {
    const fields = parsed.error.flatten().fieldErrors;
    return {
      fieldErrors: Object.fromEntries(
        Object.entries(fields).map(([key, messages]) => [key, messages?.[0] ?? ""]),
      ),
    };
  }
  return apiActionPublic<{ message: string }>(
    "POST",
    "/api/public/access-requests",
    parsed.data,
    captchaHeaders(formData),
  );
}
