"use server"

import { revalidatePath } from "next/cache"
import { cookies } from "next/headers"
import { appLocale, LOCALE_COOKIE, LOCALE_COOKIE_MAX_AGE } from "@/lib/i18n/translate"
import { apiAction } from "@/lib/server/api"

export async function setLocaleAction(value: string): Promise<{ ok: boolean; error?: string }> {
  const locale = appLocale(value)
  if (!locale) return { ok: false, error: "That language is not available." }
  const store = await cookies()
  if (store.get("access_token")?.value) {
    const result = await apiAction("POST", "/api/user/onboarding", { ui_prefs: { locale } })
    if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your language." }
  }
  store.set(LOCALE_COOKIE, locale, {
    path: "/",
    maxAge: LOCALE_COOKIE_MAX_AGE,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
  })
  revalidatePath("/", "layout")
  return { ok: true }
}
