import "server-only"
import { cache } from "react"
import { cookies, headers } from "next/headers"
import { hi } from "@/lib/i18n/messages/hi"
import { appLocale, createI18n, LOCALE_COOKIE, resolveLocale, type AppLocale, type Locale, type Messages } from "@/lib/i18n/translate"
import { getAccountLocale } from "@/lib/server/ui-prefs"

export const getLocale = cache(async (): Promise<Locale> => {
  const [account, store, requestHeaders] = await Promise.all([getAccountLocale(), cookies(), headers()])
  return resolveLocale({
    account,
    cookie: store.get(LOCALE_COOKIE)?.value,
    acceptLanguage: requestHeaders.get("accept-language"),
    allowPseudo: process.env.NODE_ENV !== "production",
  })
})

export function localeMessages(locale: Locale): Messages | null {
  return locale === "hi" ? hi : null
}

export const getI18n = cache(async () => {
  const locale = await getLocale()
  return createI18n(locale, localeMessages(locale))
})

export async function staleLocaleCookie(): Promise<AppLocale | null> {
  const [account, store] = await Promise.all([getAccountLocale(), cookies()])
  const saved = appLocale(account)
  return saved && store.get(LOCALE_COOKIE)?.value !== saved ? saved : null
}
