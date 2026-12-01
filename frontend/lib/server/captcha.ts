import "server-only";

import { CAPTCHA_BYPASS_HEADER, CAPTCHA_FORM_FIELD, CAPTCHA_TOKEN_HEADER } from "@/lib/captcha";
import { formString } from "@/lib/form-data";
import { apiGetPublic, clientIpHeaders } from "@/lib/server/api";

/** Turnstile site key the backend is enforcing; "" when the CAPTCHA is off. */
export async function getCaptchaSiteKey(): Promise<string> {
  // The visitor's IP keeps the public rate limit per visitor, not one bucket for this whole server.
  const { site_key } = await apiGetPublic<{ site_key: string }>("/api/public/captcha", {
    revalidate: 0,
    headers: await clientIpHeaders(),
  });
  return site_key;
}

// Header carrying the browser's Turnstile token to the backend gate.
export function captchaHeaders(formData: FormData): Record<string, string> {
  return { [CAPTCHA_TOKEN_HEADER]: formString(formData, CAPTCHA_FORM_FIELD) };
}

// Header for this server's own calls (demo login, admin password reset) that
// have no browser widget; empty when CAPTCHA_BYPASS_SECRET is unset.
export function captchaBypassHeaders(): Record<string, string> {
  const secret = process.env.CAPTCHA_BYPASS_SECRET;
  return secret ? { [CAPTCHA_BYPASS_HEADER]: secret } : {};
}
