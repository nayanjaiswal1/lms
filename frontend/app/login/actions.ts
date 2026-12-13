"use server";

import { redirect } from "next/navigation";
import { AUTH_COPY, loginSchema } from "@/lib/validation/auth";
import { asString, getField, resolveLoginDestination } from "@/lib/server/login-destination";
import { startMfaStep } from "@/lib/server/mfa-challenge";
import { apiAction, type ActionResult, baseURL } from "@/lib/server/api";
import { captchaHeaders } from "@/lib/server/captcha";
import { authFetchWithCookies } from "@/lib/server/auth-fetch";
import type { WebAuthnRequestOptions } from "@nayanjaiswal1/kit/lib/webauthn";
import { safeNextPath } from "@/lib/utils";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";

export interface LoginState {
  error?: string;
  email?: string;
  fieldErrors?: { email?: string; password?: string };
}

function resolveError(status: number, body: unknown): string {
  const apiMessage = asString(getField(body, "error"));
  switch (status) {
    case 400:
    case 401:
      return apiMessage ?? AUTH_COPY.invalidCredentials;
    case 403:
      return apiMessage ?? AUTH_COPY.ssoRequired;
    case 429:
      return AUTH_COPY.rateLimited;
    default:
      return apiMessage ?? AUTH_COPY.unexpected;
  }
}

export async function loginAction(
  _prev: LoginState,
  formData: FormData,
): Promise<LoginState> {
  const parsed = loginSchema.safeParse({
    email: formString(formData, "email"),
    password: formString(formData, "password"),
  });

  if (!parsed.success) {
    const fields = parsed.error.flatten().fieldErrors;
    return {
      fieldErrors: { email: fields.email?.[0], password: fields.password?.[0] },
    };
  }

  let apiUrl: string;
  try {
    apiUrl = baseURL();
  } catch {
    console.error("[login] BACKEND_URL is not set");
    return { error: AUTH_COPY.configMissing, email: parsed.data.email };
  }

  let response: Response;
  let body: unknown;
  try {
    const result = await authFetchWithCookies("/api/auth/login", parsed.data, {
      headers: captchaHeaders(formData),
    });
    response = result.response;
    body = result.body;
  } catch {
    return { error: AUTH_COPY.network, email: parsed.data.email };
  }

  if (!response.ok) {
    return { error: resolveError(response.status, body), email: parsed.data.email };
  }

  const next = safeNextPath(formString(formData, "next"));
  const mfaStep = await startMfaStep(body, next);
  if (mfaStep) redirect(mfaStep);
  const dest = await resolveLoginDestination(apiUrl, response, body, next);
  redirect(dest);
}

interface WebAuthnLoginBeginResult {
  handle: string;
  options: WebAuthnRequestOptions;
}

export async function loginPasskeyBeginAction(
  email?: string,
): Promise<ActionResult<WebAuthnLoginBeginResult>> {
  return apiAction<WebAuthnLoginBeginResult>(
    "POST",
    "/api/auth/webauthn/login/begin",
    { email: email ?? "" },
  );
}

interface PasskeyLoginResult {
  error?: string;
  redirectTo?: string;
}

export async function loginPasskeyFinishAction(
  handle: string,
  credentialResponse: unknown,
  next?: string,
): Promise<PasskeyLoginResult> {
  let apiUrl: string;
  try {
    apiUrl = baseURL();
  } catch {
    console.error("[login] BACKEND_URL is not set");
    return { error: AUTH_COPY.configMissing };
  }

  let response: Response;
  let body: unknown;
  try {
    const result = await authFetchWithCookies("/api/auth/webauthn/login/finish", {
      handle,
      response: credentialResponse,
    });
    response = result.response;
    body = result.body;
  } catch {
    return { error: AUTH_COPY.network };
  }

  if (!response.ok) {
    return { error: resolveError(response.status, body) };
  }

  const redirectTo = await resolveLoginDestination(apiUrl, response, body, safeNextPath(next));
  return { redirectTo };
}

