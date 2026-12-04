"use server";

import { forgotPasswordSchema, AUTH_COPY } from "@/lib/validation/auth";
import { captchaHeaders } from "@/lib/server/captcha";
import { apiAction } from "@/lib/server/api";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";

export interface ForgotPasswordState {
  sent?: boolean;
  error?: string;
  fieldErrors?: { email?: string };
}

export async function forgotPasswordAction(
  _prev: ForgotPasswordState,
  formData: FormData,
): Promise<ForgotPasswordState> {
  const parsed = forgotPasswordSchema.safeParse({
    email: formString(formData, "email"),
  });

  if (!parsed.success) {
    const fields = parsed.error.flatten().fieldErrors;
    return { fieldErrors: { email: fields.email?.[0] } };
  }

  const result = await apiAction("POST", "/api/auth/forgot-password", parsed.data, captchaHeaders(formData));
  if (!result.ok) {
    return { error: result.error ?? AUTH_COPY.unexpected };
  }

  return { sent: true };
}
