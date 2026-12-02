"use server";

import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";
import { baseURL } from "@/lib/server/api";
import { authFetchWithCookies } from "@/lib/server/auth-fetch";
import { formString } from "@/lib/form-data";

export interface VerifyEmailState {
  error?: string;
}

export interface ResendVerificationState {
  error?: string;
  sent?: boolean;
}

// Verifies by the emailed link token, or by the 6-digit code plus the address
// it was sent to. The backend accepts either; the form decides which to send.
export async function verifyEmailAction(
  _prev: VerifyEmailState,
  formData: FormData,
): Promise<VerifyEmailState> {
  const token = formString(formData, "token").trim();
  const email = formString(formData, "email").trim();
  const code = formString(formData, "code").replace(/\s+/g, "");
  if (!token && !code) return { error: "Enter the 6-digit code from your email." };
  if (!token && !email) return { error: "Enter the email address you registered with." };

  try {
    void baseURL();
  } catch {
    return { error: "Verification is temporarily unavailable. Please try again later." };
  }

  let response: Response;
  let body: unknown;
  try {
    const result = await authFetchWithCookies(
      "/api/auth/verify-email",
      token ? { token } : { email, code },
    );
    response = result.response;
    body = result.body;
  } catch {
    return { error: "We couldn't reach the server. Check your connection and try again." };
  }

  if (!response.ok) {
    const apiError =
      body && typeof body === "object"
        ? (body as Record<string, unknown>).error
        : undefined;
    return {
      error:
        typeof apiError === "string" && apiError.length > 0
          ? apiError
          : "Invalid or expired verification code.",
    };
  }

  redirect(`${ROUTES.LOGIN}?verified=1`);
}

// The backend answers 200 whether or not the address exists (no enumeration),
// so "sent" only means the request was accepted.
export async function resendVerificationAction(
  _prev: ResendVerificationState,
  formData: FormData,
): Promise<ResendVerificationState> {
  const email = formString(formData, "email").trim();
  if (!email) return { error: "Enter your email address first." };

  try {
    const { response } = await authFetchWithCookies("/api/auth/resend-verification", { email });
    if (response.status === 429) {
      return { error: "Too many requests. Please wait a bit before trying again." };
    }
    if (!response.ok) return { error: "We couldn't resend the email. Please try again." };
  } catch {
    return { error: "We couldn't reach the server. Check your connection and try again." };
  }
  return { sent: true };
}
