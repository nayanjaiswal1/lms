"use server";

import { redirect } from "next/navigation";

import { resetPasswordSchema, AUTH_COPY } from "@/lib/validation/auth";
import { apiAction } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";

export interface ResetPasswordState {
  error?: string;
  fieldErrors?: { newPassword?: string; confirmPassword?: string };
}

export async function resetPasswordAction(
  _prev: ResetPasswordState,
  formData: FormData,
): Promise<ResetPasswordState> {
  const token = formString(formData, "token");
  if (!token) return { error: AUTH_COPY.invalidResetToken };

  const parsed = resetPasswordSchema.safeParse({
    newPassword: formString(formData, "newPassword"),
    confirmPassword: formString(formData, "confirmPassword"),
  });

  if (!parsed.success) {
    const fields = parsed.error.flatten().fieldErrors;
    return {
      fieldErrors: {
        newPassword: fields.newPassword?.[0],
        confirmPassword: fields.confirmPassword?.[0],
      },
    };
  }

  const result = await apiAction("POST", "/api/auth/reset-password", {
    token,
    new_password: parsed.data.newPassword,
  });

  if (!result.ok) {
    if (result.fieldErrors?.new_password) {
      return { fieldErrors: { newPassword: result.fieldErrors.new_password } };
    }
    return { error: result.error ?? AUTH_COPY.invalidResetToken };
  }

  redirect(`${ROUTES.LOGIN}?reset=1`);
}
