import "server-only";

import { CAPTCHA_BYPASS_HEADER, CAPTCHA_FORM_FIELD, CAPTCHA_TOKEN_HEADER } from "@nayanjaiswal1/kit/lib/captcha";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { apiGetPublic, clientIpHeaders } from "@/lib/server/api";

export async function getCaptchaSiteKey(): Promise<string> {
  const { site_key } = await apiGetPublic<{ site_key: string }>("/api/public/captcha", {
    revalidate: 0,
    headers: await clientIpHeaders(),
  });
  return site_key;
}

export function captchaHeaders(formData: FormData): Record<string, string> {
  return { [CAPTCHA_TOKEN_HEADER]: formString(formData, CAPTCHA_FORM_FIELD) };
}

export function captchaBypassHeaders(): Record<string, string> {
  const secret = process.env.CAPTCHA_BYPASS_SECRET;
  return secret ? { [CAPTCHA_BYPASS_HEADER]: secret } : {};
}
